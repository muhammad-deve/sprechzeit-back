// Package server exposes the web app, its small JSON API, the voice preview
// files and the session WebSocket on one origin.
package server

import (
	"encoding/json"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"

	"sprechzeit/internal/assets"
	"sprechzeit/internal/catalog"
	"sprechzeit/internal/session"
)

type Server struct {
	deps   session.Deps
	static fs.FS
	lim    *limiter
}

func New(deps session.Deps, static fs.FS) *Server {
	return &Server{deps: deps, static: static, lim: newLimiter(deps.Cfg.SessionsPerHour, deps.Cfg.MaxConcurrent)}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ws", s.handleWS)
	mux.HandleFunc("GET /api/config", s.handleConfig)
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"ok": true})
	})
	mux.HandleFunc("GET /api/latency", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, s.deps.Metrics.Snapshot())
	})
	mux.Handle("GET /voices/", http.StripPrefix("/voices/", voiceFiles(s.deps.Cfg.VoicesDir)))
	mux.Handle("GET /", s.spa())
	return s.secure(mux)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}

func (s *Server) secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Permissions-Policy", "microphone=(self), camera=(), geolocation=()")
		h.Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; media-src 'self' blob:; connect-src 'self'; worker-src 'self' blob:; font-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'")
		// Only the API and the session socket cost anything; static files
		// (pages, flags, voice samples) are not rate limited.
		if strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/ws" {
			if !s.lim.allowRequest(clientIP(r)) {
				http.Error(w, "Too many requests", http.StatusTooManyRequests)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// voiceFiles serves pre-generated previews from disk.
func voiceFiles(dir string) http.Handler {
	fsrv := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clean := path.Clean("/" + r.URL.Path)
		if strings.HasSuffix(clean, "/") || filepath.Ext(clean) != ".mp3" {
			http.NotFound(w, r)
			return
		}
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(clean))); err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=86400")
		fsrv.ServeHTTP(w, r)
	})
}

func (s *Server) spa() http.Handler {
	files := http.FileServer(http.FS(s.static))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if p != "" {
			if st, err := fs.Stat(s.static, p); err == nil && !st.IsDir() {
				if strings.HasPrefix(p, "assets/") {
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				} else {
					w.Header().Set("Cache-Control", "no-cache")
				}
				files.ServeHTTP(w, r)
				return
			}
			if path.Ext(p) != "" {
				http.NotFound(w, r)
				return
			}
		}
		idx, err := fs.ReadFile(s.static, "index.html")
		if err != nil {
			http.Error(w, "Frontend not built. Run `make build`.", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.Write(idx)
	})
}

type voiceOut struct {
	catalog.Voice
	Preview      string `json:"preview"`
	PreviewReady bool   `json:"previewReady"`
}

type scenarioOut struct {
	ID    string            `json:"id"`
	Title catalog.Localized `json:"title"`
	Task  catalog.Localized `json:"task"`
}

func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	langs := map[string]any{}
	for _, lang := range catalog.Languages {
		var voices []voiceOut
		for _, v := range catalog.Voices[lang] {
			_, err := os.Stat(filepath.Join(s.deps.Cfg.VoicesDir, string(lang), strings.ToLower(v.ID)+".mp3"))
			voices = append(voices, voiceOut{Voice: v, Preview: assets.PreviewURL(lang, v.ID), PreviewReady: err == nil})
		}
		var scen []scenarioOut
		for _, sc := range catalog.Scenarios[lang] {
			scen = append(scen, scenarioOut{sc.ID, sc.Title, sc.Task})
		}
		langs[string(lang)] = map[string]any{
			"voices":    voices,
			"topics":    catalog.Topics[lang],
			"scenarios": scen,
			"exams":     catalog.ExamSummaries(lang),
		}
	}
	w.Header().Set("Cache-Control", "no-cache")
	writeJSON(w, map[string]any{
		"levels":            catalog.Levels,
		"practiceLanguages": catalog.Languages,
		"languages":         langs,
		"maxSessionMinutes": int(s.deps.Cfg.MaxSession / time.Minute),
	})
}

func (s *Server) handleWS(w http.ResponseWriter, r *http.Request) {
	if !sameOrigin(r) {
		http.Error(w, "Cross-origin WebSocket requests are not allowed", http.StatusForbidden)
		return
	}
	ip := clientIP(r)
	release, reason := s.lim.startSession(ip)
	if release == nil {
		w.Header().Set("Retry-After", "60")
		http.Error(w, reason, http.StatusTooManyRequests)
		return
	}
	defer release()
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true}) // origin checked above
	if err != nil {
		return
	}
	defer conn.CloseNow()
	session.Run(r.Context(), conn, s.deps, ip)
}

// sameOrigin accepts the WebSocket only from a page served by this host. A
// tunnel may rewrite Host, so X-Forwarded-Host is accepted as well.
func sameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return false
	}
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	for _, h := range []string{r.Host, r.Header.Get("X-Forwarded-Host")} {
		for _, part := range strings.Split(h, ",") {
			if part = strings.TrimSpace(part); part != "" && strings.EqualFold(stripDefaultPort(part, u.Scheme), stripDefaultPort(u.Host, u.Scheme)) {
				return true
			}
		}
	}
	return false
}

func stripDefaultPort(host, scheme string) string {
	if (scheme == "https" && strings.HasSuffix(host, ":443")) || (scheme == "http" && strings.HasSuffix(host, ":80")) {
		return host[:strings.LastIndex(host, ":")]
	}
	return host
}

// clientIP returns the caller's address. Forwarding headers are only trusted
// when the request arrives from the local tunnel process.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			if last := strings.TrimSpace(parts[len(parts)-1]); last != "" {
				return last
			}
		}
		if xr := strings.TrimSpace(r.Header.Get("X-Real-IP")); xr != "" {
			return xr
		}
	}
	return host
}

// limiter enforces per-IP session starts per hour, concurrent sessions and a
// general request rate.
type limiter struct {
	mu            sync.Mutex
	perHour       int
	maxConcurrent int
	starts        map[string][]time.Time
	active        map[string]int
	reqs          map[string]*bucket
}

type bucket struct {
	tokens float64
	last   time.Time
}

func newLimiter(perHour, concurrent int) *limiter {
	l := &limiter{perHour: perHour, maxConcurrent: concurrent, starts: map[string][]time.Time{}, active: map[string]int{}, reqs: map[string]*bucket{}}
	go func() {
		for range time.Tick(10 * time.Minute) {
			l.gc()
		}
	}()
	return l
}

func (l *limiter) gc() {
	l.mu.Lock()
	defer l.mu.Unlock()
	cut := time.Now().Add(-time.Hour)
	for ip, ts := range l.starts {
		if len(ts) == 0 || ts[len(ts)-1].Before(cut) {
			delete(l.starts, ip)
		}
	}
	for ip, b := range l.reqs {
		if time.Since(b.last) > 10*time.Minute {
			delete(l.reqs, ip)
		}
	}
}

func (l *limiter) startSession(ip string) (func(), string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.active[ip] >= l.maxConcurrent {
		return nil, "Too many sessions open at the same time"
	}
	cut := time.Now().Add(-time.Hour)
	ts := l.starts[ip]
	i := 0
	for i < len(ts) && ts[i].Before(cut) {
		i++
	}
	ts = ts[i:]
	if len(ts) >= l.perHour {
		l.starts[ip] = ts
		return nil, "Session limit reached for this hour"
	}
	l.starts[ip] = append(ts, time.Now())
	l.active[ip]++
	var once sync.Once
	return func() {
		once.Do(func() {
			l.mu.Lock()
			l.active[ip]--
			if l.active[ip] <= 0 {
				delete(l.active, ip)
			}
			l.mu.Unlock()
		})
	}, ""
}

// allowRequest is a token bucket: 120 requests per minute, bursts of 60.
func (l *limiter) allowRequest(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	b := l.reqs[ip]
	if b == nil {
		b = &bucket{tokens: 60, last: now}
		l.reqs[ip] = b
	}
	b.tokens = min(60, b.tokens+now.Sub(b.last).Seconds()*2)
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}
