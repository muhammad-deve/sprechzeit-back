// Package config loads runtime settings from the environment and .env files.
package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Port            string
	GeminiKey       string
	DeepgramKey     string
	ClaudeKey       string // optional: without it Gemini generates all text
	ClaudeChat      string // conversation, role-play and exam discussion parts; tried before ChatModels
	ClaudeExamChat  string // the other exam parts, which mostly ask set questions
	ClaudeReport    string // report model tried before ReportModel
	ChatModel       string
	ChatFallback    string // used when ChatModel's quota is exhausted
	ReportModel     string
	TTSModel        string
	VoicesDir       string // generated voice previews (served at /voices/)
	CacheDir        string // generated greetings (raw PCM, never served directly)
	MaxSession      time.Duration
	SessionsPerHour int // per IP
	MaxConcurrent   int // per IP
	SkipSmokeTest   bool
	HedgeAfter      time.Duration // 0 disables hedged requests
}

// LoadDotEnv reads KEY=VALUE lines from the first files that exist. Values
// already present in the process environment win.
func LoadDotEnv(paths ...string) []string {
	var loaded []string
	for _, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			k, v, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			k = strings.TrimSpace(strings.TrimPrefix(k, "export "))
			v = strings.Trim(strings.TrimSpace(v), `"'`)
			if _, exists := os.LookupEnv(k); !exists {
				os.Setenv(k, v)
			}
		}
		f.Close()
		abs, _ := filepath.Abs(p)
		loaded = append(loaded, abs)
	}
	return loaded
}

func env(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(key)); err == nil && v > 0 {
		return v
	}
	return def
}

func Load() (Config, error) {
	c := Config{
		Port:            env("PORT", "8080"),
		GeminiKey:       env("GEMINI_API_KEY", ""),
		DeepgramKey:     env("DEEPGRAM_API_KEY", ""),
		ClaudeKey:       env("CLAUDE_API_KEY", ""),
		ClaudeChat:      env("CLAUDE_CHAT_MODEL", "claude-sonnet-5-5"),
		ClaudeExamChat:  env("CLAUDE_EXAM_CHAT_MODEL", "claude-haiku-5-5"),
		ClaudeReport:    env("CLAUDE_REPORT_MODEL", "claude-opus-5-5"),
		ChatModel:       env("GEMINI_CHAT_MODEL", "gemini-3-flash-preview"),
		ChatFallback:    env("GEMINI_CHAT_FALLBACK_MODEL", "gemini-3.1-flash-lite"),
		ReportModel:     env("GEMINI_REPORT_MODEL", "gemini-3-flash-preview"),
		TTSModel:        env("GEMINI_TTS_MODEL", "gemini-3.8-flash-lite-tts"),
		VoicesDir:       env("VOICES_DIR", filepath.Join("web", "public", "voices")),
		CacheDir:        env("CACHE_DIR", filepath.Join("web", "cache")),
		MaxSession:      time.Duration(envInt("MAX_SESSION_MINUTES", 20)) * time.Minute,
		SessionsPerHour: envInt("SESSIONS_PER_HOUR_PER_IP", 20),
		MaxConcurrent:   envInt("MAX_CONCURRENT_SESSIONS_PER_IP", 2),
		SkipSmokeTest:   env("SKIP_SMOKE_TEST", "") == "1",
		HedgeAfter:      1800 * time.Millisecond,
	}
	if v, err := strconv.Atoi(os.Getenv("GEMINI_HEDGE_MS")); err == nil && v >= 0 {
		c.HedgeAfter = time.Duration(v) * time.Millisecond
	}
	var missing []string
	if c.GeminiKey == "" {
		missing = append(missing, "GEMINI_API_KEY")
	}
	if c.DeepgramKey == "" {
		missing = append(missing, "DEEPGRAM_API_KEY")
	}
	if len(missing) > 0 {
		return c, errors.New(fmt.Sprintf("missing required environment variable(s): %s (set them in .env, see .env.example)", strings.Join(missing, ", ")))
	}
	return c, nil
}

// ChatModels is the conversation model followed by its quota fallback.
func (c Config) ChatModels() []string {
	if c.ChatFallback == "" || c.ChatFallback == c.ChatModel {
		return []string{c.ChatModel}
	}
	return []string{c.ChatModel, c.ChatFallback}
}
