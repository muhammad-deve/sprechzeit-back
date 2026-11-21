// Package assets pre-generates voice previews (served as static MP3 files) and
// opening greetings (raw PCM kept in memory) so neither needs an API call when
// a learner clicks a voice or starts a session.
package assets

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"sprechzeit/internal/catalog"
	"sprechzeit/internal/gemini"
)

const greetingStyle = "Warm, friendly and welcoming, at a calm natural pace."

type Store struct {
	voicesDir string
	cacheDir  string
	mu        sync.RWMutex
	greetings map[string][]byte
}

func New(voicesDir, cacheDir string) *Store {
	return &Store{voicesDir: voicesDir, cacheDir: cacheDir, greetings: map[string][]byte{}}
}

// PreviewPath is the file path of a voice preview.
func (s *Store) PreviewPath(lang catalog.Lang, voiceID string) string {
	return filepath.Join(s.voicesDir, string(lang), strings.ToLower(voiceID)+".mp3")
}

// PreviewURL is where the browser fetches a preview.
func PreviewURL(lang catalog.Lang, voiceID string) string {
	return "/voices/" + string(lang) + "/" + strings.ToLower(voiceID) + ".mp3"
}

func greetingName(k catalog.GreetingKey, voiceID string) string {
	reg := k.Register
	if reg == "" {
		reg = "x"
	}
	return fmt.Sprintf("%s-%s-%s", k.Lang, reg, strings.ToLower(voiceID))
}

// Greeting returns cached raw PCM (24 kHz s16le) for a greeting, if available.
func (s *Store) Greeting(k catalog.GreetingKey, voiceID string) ([]byte, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, ok := s.greetings[greetingName(k, voiceID)]
	return b, ok
}

type job struct {
	desc string
	path string
	run  func(ctx context.Context) ([]byte, error)
	keep func([]byte)
}

// Ensure generates every missing preview and greeting. Existing files are
// loaded, not regenerated.
func (s *Store) Ensure(ctx context.Context, gm *gemini.Client, ttsModel string, log *slog.Logger) error {
	return s.ensure(ctx, gm, ttsModel, log, true)
}

// Load reads the assets that already exist without generating missing ones.
func (s *Store) Load(log *slog.Logger) {
	s.ensure(context.Background(), nil, "", log, false)
}

func (s *Store) ensure(ctx context.Context, gm *gemini.Client, ttsModel string, log *slog.Logger, generate bool) error {
	var jobs []job
	for lang, voices := range catalog.Voices {
		for _, v := range voices {
			v, lang := v, lang
			jobs = append(jobs, job{
				desc: "preview " + string(lang) + "/" + v.ID,
				path: s.PreviewPath(lang, v.ID),
				run: func(ctx context.Context) ([]byte, error) {
					b, _, err := gm.Synthesize(ctx, gemini.TTSRequest{Model: ttsModel, Voice: v.ID, Text: catalog.PreviewText(lang, v), Style: greetingStyle, MimeType: "AUDIO_MP3"})
					return b, err
				},
			})
		}
	}
	for _, k := range catalog.GreetingKeys() {
		for _, v := range catalog.Voices[k.Lang] {
			k, v := k, v
			name := greetingName(k, v.ID)
			jobs = append(jobs, job{
				desc: "greeting " + name,
				path: filepath.Join(s.cacheDir, "greetings", name+".pcm"),
				run: func(ctx context.Context) ([]byte, error) {
					b, _, err := gm.Synthesize(ctx, gemini.TTSRequest{Model: ttsModel, Voice: v.ID, Text: catalog.GreetingText(k, v), Style: greetingStyle, MimeType: "AUDIO_L16"})
					return b, err
				},
				keep: func(b []byte) {
					s.mu.Lock()
					s.greetings[name] = b
					s.mu.Unlock()
				},
			})
		}
	}

	var missing []job
	for _, j := range jobs {
		if b, err := os.ReadFile(j.path); err == nil && len(b) > 1000 {
			if j.keep != nil {
				j.keep(b)
			}
			continue
		}
		missing = append(missing, j)
	}
	if len(missing) == 0 {
		log.Info("voice previews and greetings ready", "files", len(jobs))
		return nil
	}
	if !generate {
		log.Warn("voice assets missing, generation skipped", "missing", len(missing))
		return nil
	}
	log.Info("generating voice previews and greetings", "missing", len(missing), "total", len(jobs))
	start := time.Now()
	sem := make(chan struct{}, 2)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var failed []string
	for _, j := range missing {
		j := j
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			var b []byte
			var err error
			// Free-tier keys allow only a few speech requests per minute: wait
			// for the quota window instead of giving up.
			for attempt := 0; attempt < 8; attempt++ {
				jctx, cancel := context.WithTimeout(ctx, 60*time.Second)
				b, err = j.run(jctx)
				cancel()
				if err == nil || !gemini.IsQuota(err) || gemini.IsDailyQuota(err) || ctx.Err() != nil {
					break
				}
				wait := gemini.RetryAfter(err)
				if wait > 2*time.Minute {
					break
				}
				if wait <= 0 {
					wait = 30 * time.Second
				}
				log.Info("speech quota reached, waiting", "asset", j.desc, "wait", wait.Round(time.Second))
				select {
				case <-time.After(wait):
				case <-ctx.Done():
				}
			}
			if err == nil {
				err = writeAtomic(j.path, b)
			}
			if err != nil {
				log.Error("asset generation failed", "asset", j.desc, "err", err)
				mu.Lock()
				failed = append(failed, j.desc)
				mu.Unlock()
				return
			}
			if j.keep != nil {
				j.keep(b)
			}
		}()
	}
	wg.Wait()
	log.Info("asset generation finished", "generated", len(missing)-len(failed), "failed", len(failed), "took", time.Since(start).Round(time.Millisecond))
	if len(failed) > 0 {
		return fmt.Errorf("%d asset(s) could not be generated: %s (they will be retried on next start)", len(failed), strings.Join(failed, ", "))
	}
	return nil
}

func writeAtomic(path string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
