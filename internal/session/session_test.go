package session

import (
	"strings"
	"testing"
	"time"

	"sprechzeit/internal/catalog"
	"sprechzeit/internal/gemini"
)

func TestSettingsValidate(t *testing.T) {
	s := Settings{Lang: "de", Level: "B1", Voice: "Kore", Mode: ModeExam, Exam: "goethe-b1", Corrections: true, Register: "du"}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	if s.Corrections || s.Register != "sie" || s.UILang != "en" {
		t.Fatalf("exam must force Sie and no corrections: %+v", s)
	}
	bad := []Settings{
		{Lang: "fr", Level: "B1", Voice: "Kore", Mode: ModeFree},
		{Lang: "de", Level: "C3", Voice: "Kore", Mode: ModeFree},
		{Lang: "de", Level: "B1", Voice: "Iapetus", Mode: ModeFree}, // English voice
		{Lang: "en", Level: "B1", Voice: "Iapetus", Mode: ModeRoleplay, Scenario: "baeckerei"},
		{Lang: "en", Level: "B1", Voice: "Iapetus", Mode: ModeExam, Exam: "goethe-b1"},
	}
	for i, b := range bad {
		if err := b.Validate(); err == nil {
			t.Errorf("case %d should fail", i)
		}
	}
	c := Settings{Lang: "en", Level: "A1", Voice: "Iapetus", Mode: ModeFree, CustomTopic: "  my [new]\n job \"x\" " + strings.Repeat("a", 200)}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if strings.ContainsAny(c.CustomTopic, "[]\"\n") || len([]rune(c.CustomTopic)) > 120 || c.Register != "" {
		t.Fatalf("custom topic not sanitised: %q", c.CustomTopic)
	}
}

func TestEchoAndSubstantial(t *testing.T) {
	partner := "Das klingt super! Was hast du am Wochenende gemacht?"
	if !isEcho("was hast du am Wochenende", partner) {
		t.Error("partner words should be echo")
	}
	if isEcho("Ich war im Kino mit Freunden", partner) {
		t.Error("new words are not echo")
	}
	if substantial("äh ja") || !substantial("Moment mal") || !substantial("Entschuldigung") {
		t.Error("substantial classification wrong")
	}
}

func TestContentsMergeAndCap(t *testing.T) {
	s := &Session{}
	s.history = append(s.history, gemini.Text("user", "[SESSION START]"), gemini.Text("model", "Hallo!"))
	for i := 0; i < 40; i++ {
		s.history = append(s.history, gemini.Text("user", "u"), gemini.Text("model", "m"))
	}
	s.history = append(s.history, gemini.Text("user", "monolog 1"))
	got := s.contents(gemini.Text("user", "monolog 2"))
	if len(got) > 2+24+1 {
		t.Fatalf("history not capped: %d", len(got))
	}
	if got[0].Role != "user" || got[0].Parts[0].Text != "[SESSION START]" {
		t.Fatal("head must be kept")
	}
	for i := 1; i < len(got); i++ {
		if got[i].Role == got[i-1].Role {
			t.Fatalf("roles must alternate at %d", i)
		}
	}
	last := got[len(got)-1]
	if last.Role != "user" || last.Parts[0].Text != "monolog 1\nmonolog 2" {
		t.Fatalf("consecutive user turns must merge: %q", last.Parts[0].Text)
	}
}

func TestClock(t *testing.T) {
	var c clock
	base := time.Unix(1000, 0)
	for i := 1; i <= 100; i++ { // 20 ms frames
		c.add(float64(i)*0.02, base.Add(time.Duration(i)*20*time.Millisecond))
	}
	got := c.wall(1.0)
	if d := got.Sub(base.Add(time.Second)); d < -time.Millisecond || d > time.Millisecond {
		t.Fatalf("wall(1.0) off by %v", d)
	}
	if got := c.wall(5); got.Before(base.Add(2 * time.Second)) {
		t.Fatal("positions beyond the last frame extrapolate forward")
	}
}

func TestPromptsCoverModes(t *testing.T) {
	v, _ := catalog.FindVoice("de", "Kore")
	s := Settings{Lang: "de", Level: "A1", Voice: "Kore", Mode: ModeRoleplay, Scenario: "baeckerei", Register: "sie", Corrections: true}
	p := systemPrompt(s, v, nil)
	for _, want := range []string{"Katrin", "German", "\"Sie\"", "Role-play", "Bäckerei Hoffmann", "recast"} {
		if !strings.Contains(p, want) {
			t.Errorf("system prompt lacks %q", want)
		}
	}
	e, _ := catalog.BuildExam("ielts-academic", 1)
	pe := systemPrompt(Settings{Lang: "en", Level: "B2", Voice: "Iapetus", Mode: ModeExam, Exam: "ielts-academic"}, v, &e)
	if !strings.Contains(pe, "[EXAM]") || strings.Contains(pe, "CORRECTIONS") {
		t.Error("exam prompt must use exam notes and no corrections")
	}
}

func TestBuildExamPhases(t *testing.T) {
	for _, id := range []string{"goethe-b1", "goethe-b2", "ielts-academic", "ielts-general"} {
		e, ok := catalog.BuildExam(id, 7)
		if !ok || len(e.Phases) < 3 {
			t.Fatalf("%s: bad exam", id)
		}
		for i, p := range e.Phases {
			if p.Seconds <= 0 || p.Card == "" {
				t.Errorf("%s phase %d incomplete", id, i)
			}
			if p.Kind == catalog.PhasePrep && (i+1 >= len(e.Phases) || e.Phases[i+1].Kind != catalog.PhaseMonologue) {
				t.Errorf("%s: prep must be followed by a monologue", id)
			}
		}
	}
}

func TestUILanguages(t *testing.T) {
	if len(catalog.UILanguages) != 30 {
		t.Fatalf("want 30 interface languages, got %d", len(catalog.UILanguages))
	}
	s := Settings{Lang: "en", Level: "auto", Voice: "Iapetus", Mode: ModeFree, UILang: "uz"}
	if err := s.Validate(); err != nil || s.UILang != "uz" {
		t.Fatalf("uz must be accepted: %v %q", err, s.UILang)
	}
	s.UILang = "xx"
	if err := s.Validate(); err != nil || s.UILang != "en" {
		t.Fatalf("unknown interface language must fall back to en, got %q", s.UILang)
	}
	p := reportPrompt(Settings{Lang: "en", Level: "B1", Mode: ModeFree}, "Learner: hi", nil, "uz", "uz")
	if !strings.Contains(p, "Uzbek") {
		t.Fatal("report prompt must name the interface language")
	}
}

func TestEchoAndSubstantialChinese(t *testing.T) {
	if !isEcho("你今天想聊什么", "你好，我是李娜。你今天想聊什么？") {
		t.Error("Chinese echo of the partner's words must be detected")
	}
	if isEcho("我想聊我的工作", "你好，我是李娜。你今天想聊什么？") {
		t.Error("a real Chinese answer is not an echo")
	}
	if substantial("嗯") || !substantial("我想去北京") {
		t.Error("substantial must ignore a filler and accept a short sentence")
	}
}
