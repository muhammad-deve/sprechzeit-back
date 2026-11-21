package gemini

import (
	"testing"
	"time"
)

func TestRetryAfter(t *testing.T) {
	cases := map[string]time.Duration{
		"Quota exceeded ... Please retry in 28.016011909s.": 28016011909*time.Nanosecond + 500*time.Millisecond,
		"Please retry in 15h43m36.48s.":                     15*time.Hour + 43*time.Minute + 36480*time.Millisecond + 500*time.Millisecond,
		"no hint":                                           0,
	}
	for msg, want := range cases {
		if got := RetryAfter(&APIError{Status: 429, Message: msg}); got != want {
			t.Errorf("%q: got %v want %v", msg, got, want)
		}
	}
	if RetryAfter(&APIError{Status: 500, Message: "retry in 3s"}) != 0 {
		t.Error("only 429 carries retry hints")
	}
	if !IsDailyQuota(&APIError{Status: 429, Message: "Generate content requests per day limit exceeded"}) {
		t.Error("daily quota not detected")
	}
}

func TestTTSCompat(t *testing.T) {
	c := New("k")
	r := TTSRequest{Model: "m", Voice: "Kore", Text: "Hallo.", Style: "warm", MimeType: "AUDIO_L16"}
	b := ttsBodyCompat(r, c.compat("m"))
	if _, ok := b["generationConfig"].(map[string]any)["responseFormat"]; !ok {
		t.Fatal("responseFormat expected by default")
	}
	if !c.learnCompat("m", &APIError{Status: 400, Message: "Audio MIME type AUDIO_L16 is not supported for models/m"}) {
		t.Fatal("mime rejection not learned")
	}
	b = ttsBodyCompat(r, c.compat("m"))
	if _, ok := b["generationConfig"].(map[string]any)["responseFormat"]; ok {
		t.Fatal("responseFormat must be dropped after rejection")
	}
	if c.learnCompat("m", &APIError{Status: 400, Message: "something else"}) {
		t.Fatal("unrelated 400 must not be retried")
	}
	if c.compat("other").noFormat {
		t.Fatal("compat is per model")
	}
}
