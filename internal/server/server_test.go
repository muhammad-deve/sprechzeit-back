package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"sprechzeit/internal/config"
	"sprechzeit/internal/session"
)

func testServer(t *testing.T) http.Handler {
	t.Helper()
	deps := session.Deps{Cfg: config.Config{VoicesDir: t.TempDir(), SessionsPerHour: 2, MaxConcurrent: 1, MaxSession: 1200e9}, Metrics: session.NewMetrics()}
	static := fstest.MapFS{"index.html": {Data: []byte("<!doctype html><title>t</title>")}, "assets/app.js": {Data: []byte("1")}}
	return New(deps, static).Handler()
}

func TestSameOrigin(t *testing.T) {
	r := httptest.NewRequest("GET", "http://localhost:8081/ws", nil)
	r.Host = "localhost:8081"
	r.Header.Set("Origin", "http://localhost:8081")
	if !sameOrigin(r) {
		t.Error("same origin rejected")
	}
	r.Header.Set("Origin", "https://evil.example")
	if sameOrigin(r) {
		t.Error("foreign origin accepted")
	}
	r.Header.Set("Origin", "https://abc.goport.uz")
	r.Header.Set("X-Forwarded-Host", "abc.goport.uz")
	if !sameOrigin(r) {
		t.Error("tunnel origin rejected")
	}
	r.Header.Del("Origin")
	if sameOrigin(r) {
		t.Error("missing origin accepted")
	}
}

func TestClientIP(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "203.0.113.9:5555"
	r.Header.Set("X-Forwarded-For", "1.2.3.4")
	if got := clientIP(r); got != "203.0.113.9" {
		t.Errorf("forwarding header must be ignored from remote peers, got %s", got)
	}
	r.RemoteAddr = "127.0.0.1:5555"
	r.Header.Set("X-Forwarded-For", "6.6.6.6, 198.51.100.7")
	if got := clientIP(r); got != "198.51.100.7" {
		t.Errorf("want tunnel-added address, got %s", got)
	}
}

func TestLimiter(t *testing.T) {
	l := newLimiter(2, 1)
	rel, _ := l.startSession("a")
	if rel == nil {
		t.Fatal("first session refused")
	}
	if r2, _ := l.startSession("a"); r2 != nil {
		t.Fatal("concurrent limit not enforced")
	}
	rel()
	rel() // idempotent
	rel2, _ := l.startSession("a")
	if rel2 == nil {
		t.Fatal("second session refused")
	}
	rel2()
	if r3, _ := l.startSession("a"); r3 != nil {
		t.Fatal("hourly limit not enforced")
	}
	if r4, _ := l.startSession("b"); r4 == nil {
		t.Fatal("limits must be per IP")
	}
}

func TestRoutes(t *testing.T) {
	h := testServer(t)
	cases := []struct {
		path string
		code int
	}{
		{"/", 200}, {"/assets/app.js", 200}, {"/some/route", 200}, {"/missing.js", 404},
		{"/voices/de/none.mp3", 404}, {"/voices/../../etc/passwd", 301 /* mux cleans the path and redirects; nothing is read */}, {"/api/health", 200},
	}
	for _, c := range cases {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", c.path, nil))
		if w.Code != c.code {
			t.Errorf("%s: got %d want %d", c.path, w.Code, c.code)
		}
		if w.Header().Get("Content-Security-Policy") == "" {
			t.Errorf("%s: missing CSP", c.path)
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/config", nil))
	var cfg struct {
		Levels    []string `json:"levels"`
		Languages map[string]struct {
			Voices []struct {
				ID, Preview string
			} `json:"voices"`
			Scenarios []any `json:"scenarios"`
			Exams     []any `json:"exams"`
		} `json:"languages"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &cfg); err != nil {
		t.Fatal(err)
	}
	if len(cfg.Levels) != 7 || len(cfg.Languages["de"].Voices) < 6 || len(cfg.Languages["en"].Voices) < 6 {
		t.Fatalf("config incomplete: %+v", cfg)
	}
	if len(cfg.Languages["de"].Scenarios) != 6 || len(cfg.Languages["en"].Scenarios) != 5 || len(cfg.Languages["de"].Exams) != 2 || len(cfg.Languages["en"].Exams) != 2 {
		t.Fatal("scenarios/exams missing")
	}
	w = httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/ws", nil)
	r.Header.Set("Origin", "https://evil.example")
	h.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Errorf("cross-origin ws: got %d", w.Code)
	}
}
