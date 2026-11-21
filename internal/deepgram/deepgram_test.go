package deepgram

import "testing"

func TestDecode(t *testing.T) {
	res := `{"type":"Results","channel_index":[0,1],"duration":1.2,"start":3.0,"is_final":true,"speech_final":true,"channel":{"alternatives":[{"transcript":"Hallo Welt","confidence":0.9,"words":[{"word":"hallo","start":3.1,"end":3.4,"confidence":0.9,"punctuated_word":"Hallo"},{"word":"welt","start":3.5,"end":3.9,"confidence":0.9,"punctuated_word":"Welt"}]}]}}`
	e, ok := decode([]byte(res), 10)
	if !ok || e.Type != "Results" || !e.IsFinal || !e.SpeechFinal || e.Transcript != "Hallo Welt" || len(e.Words) != 2 || e.Words[1].End != 13.9 {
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
	if _, ok := decode([]byte(`{"type":"Metadata","channel":[0]}`), 0); ok {
		t.Fatal("metadata should be ignored")
	}
}
