package speech

import (
	"reflect"
	"strings"
	"testing"

	"sprechzeit/internal/catalog"
)

func splitAll(chunks ...string) []string {
	var s Splitter
	var out []string
	for _, c := range chunks {
		out = append(out, s.Push(c)...)
	}
	if rest := s.Flush(); rest != "" {
		out = append(out, rest)
	}
	return out
}

func TestSplitterStreaming(t *testing.T) {
	got := splitAll("Das klingt ", "schön! Was hast du", " gegessen? Ich ", "esse gern Pizza.")
	want := []string{"Das klingt schön!", "Was hast du gegessen?", "Ich esse gern Pizza."}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestSplitterEmitsBeforeStreamEnds(t *testing.T) {
	var s Splitter
	if got := s.Push("Super gemacht."); len(got) != 0 {
		t.Fatalf("must wait for following char, got %q", got)
	}
	if got := s.Push(" Und"); !reflect.DeepEqual(got, []string{"Super gemacht."}) {
		t.Fatalf("got %q", got)
	}
}

func TestSplitterAbbreviationsAndOrdinals(t *testing.T) {
	got := splitAll("Wir treffen uns am 3. Mai, z.B. um 10 Uhr. Passt das?")
	want := []string{"Wir treffen uns am 3. Mai, z.B. um 10 Uhr.", "Passt das?"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
	got = splitAll("Dr. Weber hat morgen Zeit. Gut?")
	if len(got) != 2 || !strings.HasPrefix(got[0], "Dr. Weber") {
		t.Fatalf("got %q", got)
	}
}

func TestSplitterQuotesAndEllipsis(t *testing.T) {
	got := splitAll(`Sie sagte: „Hallo!“ Dann ging sie… Warum?`)
	want := []string{`Sie sagte: „Hallo!“`, "Dann ging sie…", "Warum?"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestClean(t *testing.T) {
	if got := Clean("**Toll!** 😀 Weiter *lacht* so"); got != "Toll! Weiter so" {
		t.Fatalf("got %q", got)
	}
}

func w(word string, s, e float64) TimedWord { return TimedWord{word, s, e} }

func TestFluency(t *testing.T) {
	turns := [][]TimedWord{
		{w("Ich", 0, 0.3), w("habe", 0.35, 0.6), w("ähm", 0.7, 1.0), w("gestern", 2.5, 2.9), w("gekocht.", 3.0, 3.6)},
		{w("Pasta", 10, 10.5), w("mit", 10.6, 10.8), w("Tomaten.", 10.9, 11.4)},
		{},
	}
	f := ComputeFluency(turns, catalog.IsFiller)
	if f.Turns != 2 || f.Words != 7 || f.Fillers != 1 {
		t.Fatalf("counts: %+v", f)
	}
	if f.LongPauses != 1 || f.LongPauseSecs[0] != 1.5 {
		t.Fatalf("pauses: %+v", f)
	}
	// speaking time 3.6 + 1.4 = 5.0 s → 7 words → 84 wpm
	if f.SpeakingSecs != 5.0 || f.WordsPerMinute != 84 {
		t.Fatalf("rate: %+v", f)
	}
	if f.FillerRate != 12.5 || f.FillerExamples[0] != "ähm" {
		t.Fatalf("filler: %+v", f)
	}
}

func TestFluencyEmpty(t *testing.T) {
	f := ComputeFluency(nil, catalog.IsFiller)
	if f.Words != 0 || f.WordsPerMinute != 0 || f.LongPauseSecs == nil {
		t.Fatalf("%+v", f)
	}
}

func TestSplitterChineseAndSpanish(t *testing.T) {
	got := splitAll("你好！我是", "李娜。你今天", "想聊什么？我们开始吧")
	want := []string{"你好！", "我是李娜。", "你今天想聊什么？", "我们开始吧"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("zh: got %q want %q", got, want)
	}
	got = splitAll("¡Hola! ¿Qué tal", " estás? Bien.")
	want = []string{"¡Hola!", "¿Qué tal estás?", "Bien."}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("es: got %q want %q", got, want)
	}
}
