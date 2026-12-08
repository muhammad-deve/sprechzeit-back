package deepgram

import (
	"math"
	"testing"
)

func TestDecode(t *testing.T) {
	res := `{"type":"Results","channel_index":[0,1],"duration":1.2,"start":3.0,"is_final":true,"speech_final":true,"channel":{"alternatives":[{"transcript":"Hallo Welt","confidence":0.9,"words":[{"word":"hallo","start":3.1,"end":3.4,"confidence":0.9,"punctuated_word":"Hallo"},{"word":"welt","start":3.5,"end":3.9,"confidence":0.9,"punctuated_word":"Welt"}]}]}}`
	e, ok := decode([]byte(res), 10)
	if !ok || e.Type != "Results" || !e.IsFinal || !e.SpeechFinal || e.Transcript != "Hallo Welt" || len(e.Words) != 2 || e.Words[1].End != 13.9 || math.Abs(e.AudioEnd-14.2) > 1e-9 || math.Abs(e.SilenceAfter()-0.3) > 1e-9 {
		t.Fatalf("results: %+v", e)
	}
	ue := `{"type":"UtteranceEnd","channel":[0,1],"last_word_end":3.9}`
	e, ok = decode([]byte(ue), 10)
	if !ok || e.Type != "UtteranceEnd" || e.LastWordEnd != 13.9 {
		t.Fatalf("utterance end (channel is an array): %+v ok=%v", e, ok)
	}
	ss := `{"type":"SpeechStarted","channel":[0],"timestamp":2.5}`
	e, ok = decode([]byte(ss), 0)
	if !ok || e.Type != "SpeechStarted" || e.Timestamp != 2.5 {
		t.Fatalf("speech started: %+v ok=%v", e, ok)
	}
	ti := `{"type":"TurnInfo","event":"EagerEndOfTurn","turn_index":0,"audio_window_start":0,"audio_window_end":2.5,"transcript":"Hi there.","words":[{"word":"Hi","confidence":1,"start":1.0,"end":1.2},{"word":"there.","confidence":1,"start":1.3,"end":1.5}],"end_of_turn_confidence":0.6}`
	e, ok = decode([]byte(ti), 10)
	if !ok || e.Type != "EagerEndOfTurn" || e.IsFinal || e.Transcript != "Hi there." || e.Words[1].End != 11.5 || e.SilenceAfter() != 1 {
		t.Fatalf("flux turn: %+v ok=%v", e, ok)
	}
	e, ok = decode([]byte(`{"type":"TurnInfo","event":"Update","audio_window_end":1,"transcript":"","words":[]}`), 0)
	if !ok || e.Type != "Results" || e.IsFinal {
		t.Fatalf("flux update: %+v ok=%v", e, ok)
	}
	if !(Options{Language: "ru"}).Flux() || (Options{Language: "zh-CN"}).Flux() {
		t.Fatal("Flux must be used for ru but not for Chinese")
	}
	if _, ok := decode([]byte(`{"type":"Metadata","channel":[0]}`), 0); ok {
		t.Fatal("metadata should be ignored")
	}
}
