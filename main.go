// Sprechzeit: live AI speaking practice for German and English learners.
//
// One binary serves the web app, the voice previews and the session
// WebSocket. See README.md for setup.
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"sprechzeit/internal/assets"
	"sprechzeit/internal/claude"
	"sprechzeit/internal/config"
	"sprechzeit/internal/deepgram"
	"sprechzeit/internal/gemini"
	"sprechzeit/internal/server"
	"sprechzeit/internal/session"
	"sprechzeit/web"
)

func main() {
	assetsOnly := flag.Bool("assets-only", false, "generate voice previews and greetings, then exit")
	flag.Parse()

	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	loaded := config.LoadDotEnv(".env", "../.env")
	if len(loaded) > 0 {
		log.Info("loaded environment file", "paths", strings.Join(loaded, ", "))
	}
	cfg, err := config.Load()
	if err != nil {
		log.Error("configuration error", "err", err)
		os.Exit(1)
	}

	gm := gemini.New(cfg.GeminiKey)
	gm.HedgeAfter = cfg.HedgeAfter
	var cl *claude.Client
	if cfg.ClaudeKey != "" {
		cl = claude.New(cfg.ClaudeKey)
		// One line per request, so costs and prompt-cache hits can be checked.
		cl.OnUsage = func(u claude.Usage) {
			log.Info("claude usage", "model", u.Model, "input", u.Input, "cache_read", u.CacheRead, "cache_write", u.CacheWrite, "output", u.Output)
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if !cfg.SkipSmokeTest {
		if err := smokeTest(ctx, cfg, gm, cl, log); err != nil {
			log.Error("startup smoke test failed: check your API keys in .env", "err", err)
			os.Exit(1)
		}
	}

	store := assets.New(cfg.VoicesDir, cfg.CacheDir)
	store.Load(log) // existing previews and greetings are available immediately
	switch {
	case *assetsOnly:
		if err := store.Ensure(ctx, gm, cfg.TTSModel, log); err != nil {
			log.Error("some voice assets are missing", "err", err)
			os.Exit(1)
		}
		return
	case os.Getenv("SKIP_ASSET_GENERATION") != "1":
		// Generate missing ones in the background so the site is up at once;
		// retry later (e.g. after a quota reset) without a restart.
		go func() {
			for {
				err := store.Ensure(ctx, gm, cfg.TTSModel, log)
				if err == nil {
					return
				}
				log.Warn("some voice assets are missing, retrying in 15 minutes", "err", err)
				select {
				case <-ctx.Done():
					return
				case <-time.After(15 * time.Minute):
				}
			}
		}()
	}

	deps := session.Deps{Cfg: cfg, Gemini: gm, Claude: cl, Assets: store, Log: log, Metrics: session.NewMetrics()}
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           server.New(deps, web.Dist()).Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		MaxHeaderBytes:    32 << 10,
	}
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(sctx)
	}()
	chatModel, examModel, reportModel := cfg.ChatModel, cfg.ChatModel, cfg.ReportModel
	if cl != nil {
		chatModel, examModel, reportModel = cfg.ClaudeChat, cfg.ClaudeExamChat, cfg.ClaudeReport
	}
	log.Info("listening", "url", "http://localhost:"+cfg.Port, "chat_model", chatModel, "exam_chat_model", examModel, "tts_model", cfg.TTSModel, "report_model", reportModel)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

// smokeTest makes one tiny request to each external API. Invalid keys or
// unknown models fail startup; temporary overload only logs a warning, and so
// does any Claude error, as Gemini takes over.
func smokeTest(ctx context.Context, cfg config.Config, gm *gemini.Client, cl *claude.Client, log *slog.Logger) error {
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	type result struct {
		name string
		err  error
		took time.Duration
	}
	checks := map[string]func() error{
		"deepgram nova-3": func() error { return deepgram.SmokeTest(ctx, cfg.DeepgramKey) },
		"gemini text (" + cfg.ChatModel + ")": func() error {
			var got strings.Builder
			err := gm.StreamChat(ctx, gemini.ChatRequest{Model: cfg.ChatModel, Contents: []gemini.Content{gemini.Text("user", "Reply with the single word OK.")}, MaxOutputTokens: 5}, func(t string) { got.WriteString(t) })
			if err == nil && got.Len() == 0 {
				err = errors.New("empty reply")
			}
			return err
		},
		"gemini tts (" + cfg.TTSModel + ")": func() error {
			n := 0
			err := gm.StreamTTS(ctx, gemini.TTSRequest{Model: cfg.TTSModel, Voice: "Kore", Text: "Hallo."}, func(b []byte) { n += len(b) })
			if err == nil && n == 0 {
				err = errors.New("no audio")
			}
			return err
		},
	}
	const claudeCheck = "claude text"
	if cl != nil {
		// Chat requests to each configured conversation model, so a mistyped
		// model name shows up at startup. The report model is checked with a
		// lookup only, as a generation request to it would cost more.
		checks[claudeCheck+" ("+cfg.ClaudeChat+")"] = func() error {
			return cl.StreamChat(ctx, gemini.ChatRequest{Model: cfg.ClaudeChat, Contents: []gemini.Content{gemini.Text("user", "Reply with the single word OK.")}, MaxOutputTokens: 16}, func(string) {})
		}
		if cfg.ClaudeExamChat != cfg.ClaudeChat {
			checks[claudeCheck+" ("+cfg.ClaudeExamChat+")"] = func() error {
				return cl.StreamChat(ctx, gemini.ChatRequest{Model: cfg.ClaudeExamChat, Contents: []gemini.Content{gemini.Text("user", "Reply with the single word OK.")}, MaxOutputTokens: 16}, func(string) {})
			}
		}
		checks[claudeCheck+" ("+cfg.ClaudeReport+")"] = func() error { return cl.Warm(ctx, cfg.ClaudeReport) }
	}
	results := make(chan result, len(checks))
	var wg sync.WaitGroup
	for name, fn := range checks {
		wg.Add(1)
		go func() {
			defer wg.Done()
			t := time.Now()
			results <- result{name, fn(), time.Since(t)}
		}()
	}
	wg.Wait()
	close(results)
	var fatal []string
	for r := range results {
		switch {
		case r.err == nil:
			log.Info("smoke test ok", "api", r.name, "took", r.took.Round(time.Millisecond))
		case strings.HasPrefix(r.name, claudeCheck):
			log.Warn("smoke test: claude unavailable, gemini will generate text", "api", r.name, "fix_config", claude.IsConfig(r.err), "err", r.err)
		case gemini.IsBusy(r.err):
			log.Warn("smoke test: service busy, continuing", "api", r.name, "err", r.err)
		default:
			log.Error("smoke test failed", "api", r.name, "err", r.err)
			fatal = append(fatal, r.name)
		}
	}
	if len(fatal) > 0 {
		return errors.New("failed: " + strings.Join(fatal, ", "))
	}
	return nil
}
