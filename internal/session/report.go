package session

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"sprechzeit/internal/catalog"
	"sprechzeit/internal/speech"
)

type Mistake struct {
	Original    string `json:"original"`
	Corrected   string `json:"corrected"`
	Explanation string `json:"explanation"`
}

type Vocab struct {
	Phrase      string `json:"phrase"`
	Translation string `json:"translation"`
	Example     string `json:"example,omitempty"`
}

type LevelEstimate struct {
	CEFR      string `json:"cefr"`
	Rationale string `json:"rationale"`
}

// Report is the end-of-session feedback sent to (and stored by) the browser.
type Report struct {
	ID              string            `json:"id"`
	CreatedAt       string            `json:"createdAt"`
	Lang            catalog.Lang      `json:"lang"`
	Level           string            `json:"level"`
	Mode            Mode              `json:"mode"`
	Title           catalog.Localized `json:"title"`
	Voice           string            `json:"voice"`
	DurationSeconds int               `json:"durationSeconds"`
	Transcript      []Line            `json:"transcript"`
	Fluency         speech.Fluency    `json:"fluency"`
	Summary         string            `json:"summary"`
	Estimate        *LevelEstimate    `json:"estimate,omitempty"`
	Mistakes        []Mistake         `json:"mistakes"`
	Vocabulary      []Vocab           `json:"vocabulary"`
	Tips            []string          `json:"tips"`
	NotEnoughSpeech bool              `json:"notEnoughSpeech,omitempty"`
	Error           string            `json:"error,omitempty"`
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func (s *Session) title() catalog.Localized {
	switch s.set.Mode {
	case ModeRoleplay:
		if sc, ok := catalog.FindScenario(s.set.Lang, s.set.Scenario); ok {
			return sc.Title
		}
	case ModeExam:
		if s.exam != nil {
			return s.exam.Title
		}
	}
	if s.set.CustomTopic != "" {
		return catalog.Localized{EN: s.set.CustomTopic, DE: s.set.CustomTopic}
	}
	if t, ok := catalog.FindTopic(s.set.Lang, s.set.Topic); ok {
		return t.Label
	}
	return catalog.Localized{EN: "Free conversation", DE: "Freies Gespräch"}
}

func (s *Session) buildReport(ctx context.Context) Report {
	rep := Report{
		ID:              s.id,
		CreatedAt:       time.Now().UTC().Format(time.RFC3339),
		Lang:            s.set.Lang,
		Level:           s.set.Level,
		Mode:            s.set.Mode,
		Title:           s.title(),
		Voice:           s.voice.Name,
		DurationSeconds: int(s.elapsed()),
		Transcript:      s.transcript,
		Fluency:         speech.ComputeFluency(s.userTurns, catalog.IsFiller),
		Mistakes:        []Mistake{},
		Vocabulary:      []Vocab{},
		Tips:            []string{},
	}
	if rep.Transcript == nil {
		rep.Transcript = []Line{}
	}
	if rep.Fluency.Words < 8 {
		rep.NotEnoughSpeech = true
		return rep
	}

	var tb strings.Builder
	for _, l := range s.transcript {
		who := "Partner"
		if l.Role == "user" {
			who = "Learner"
		}
		fmt.Fprintf(&tb, "%s: %s\n", who, l.Text)
	}
	trans := "en"
	if s.set.UILang != string(s.set.Lang) {
		trans = s.set.UILang
	} else if s.set.Lang == catalog.English {
		trans = "de"
	}
	fl := rep.Fluency
	fl.LongPauseSecs = nil
	prompt := reportPrompt(s.set, tb.String(), fl, s.set.UILang, trans)

	var out struct {
		Summary    string         `json:"summary"`
		Level      *LevelEstimate `json:"level"`
		Mistakes   []Mistake      `json:"mistakes"`
		Vocabulary []Vocab        `json:"vocabulary"`
		Tips       []string       `json:"tips"`
	}
	var lastErr error
	// Each model has its own quota: fall back to a different model, not a retry of the same one.
	// Claude goes first when configured.
	type attempt struct {
		model    string
		timeout  time.Duration
		generate func(ctx context.Context, model, system, prompt string, schema map[string]any) ([]byte, error)
	}
	var attempts []attempt
	if s.deps.Claude != nil {
		// 60 s: the default report model (Opus) always thinks before writing,
		// and a 20-minute transcript makes a long report.
		attempts = append(attempts, attempt{s.deps.Cfg.ClaudeReport, 60 * time.Second, s.deps.Claude.GenerateJSON})
	}
	var models []string
	for _, m := range append([]string{s.deps.Cfg.ReportModel}, s.deps.Cfg.ChatModels()...) {
		if !slices.Contains(models, m) {
			models = append(models, m)
			attempts = append(attempts, attempt{m, 35 * time.Second, s.deps.Gemini.GenerateJSON})
		}
	}
	for _, a := range attempts {
		mctx, cancel := context.WithTimeout(ctx, a.timeout)
		raw, err := a.generate(mctx, a.model, reportSystem(), prompt, reportSchema)
		cancel()
		if err == nil {
			err = json.Unmarshal(raw, &out)
		}
		if err == nil {
			lastErr = nil
			break
		}
		lastErr = err
		s.log.Warn("report generation failed", "model", a.model, "err", err)
		if ctx.Err() != nil {
			break
		}
	}
	if lastErr != nil {
		rep.Error = "report_failed"
		return rep
	}
	rep.Summary = out.Summary
	rep.Estimate = out.Level
	if out.Mistakes != nil {
		rep.Mistakes = out.Mistakes
	}
	if out.Vocabulary != nil {
		rep.Vocabulary = out.Vocabulary
	}
	if out.Tips != nil {
		rep.Tips = out.Tips
	}
	return rep
}
