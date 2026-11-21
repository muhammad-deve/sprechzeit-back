package session

import (
	"log/slog"
	"sort"
	"sync"
	"time"
)

// StageMs is one reply's timeline in milliseconds after the learner stopped speaking.
type StageMs struct {
	Session    string  `json:"session"`
	Turn       int     `json:"turn"`
	At         string  `json:"at"`
	Final      float64 `json:"finalTranscript"`
	Commit     float64 `json:"utteranceEnd"`
	FirstToken float64 `json:"firstToken"`
	FirstTTS   float64 `json:"firstTtsAudio"`
	FirstSent  float64 `json:"firstAudioSent"`
	FirstSound float64 `json:"firstSound"`
}

// Metrics keeps the most recent reply latencies across sessions.
type Metrics struct {
	mu    sync.Mutex
	turns []StageMs
}

func NewMetrics() *Metrics { return &Metrics{} }

func ms(from, to time.Time) float64 {
	if from.IsZero() || to.IsZero() {
		return -1
	}
	return float64(to.Sub(from).Microseconds()) / 1000
}

func (l *TurnLatency) stages(session string) StageMs {
	l.mu.Lock()
	defer l.mu.Unlock()
	return StageMs{
		Session:    session,
		Turn:       l.Turn,
		At:         l.SpeechEnd.Format(time.RFC3339),
		Final:      ms(l.SpeechEnd, l.Final),
		Commit:     ms(l.SpeechEnd, l.Commit),
		FirstToken: ms(l.SpeechEnd, l.FirstToken),
		FirstTTS:   ms(l.SpeechEnd, l.FirstTTS),
		FirstSent:  ms(l.SpeechEnd, l.FirstSent),
		FirstSound: ms(l.SpeechEnd, l.FirstSound),
	}
}

// reportLatency logs a completed reply timeline once the browser confirmed playback.
func (s *Session) reportLatency(l *TurnLatency) {
	l.mu.Lock()
	if l.reported || l.SpeechEnd.IsZero() {
		l.mu.Unlock()
		return
	}
	l.reported = true
	l.mu.Unlock()
	st := l.stages(s.id)
	s.log.Info("turn latency (ms after end of learner speech)",
		"turn", st.Turn, "final_transcript", st.Final, "utterance_end", st.Commit, "first_llm_token", st.FirstToken,
		"first_tts_audio", st.FirstTTS, "first_audio_sent", st.FirstSent, "first_sound_in_browser", st.FirstSound)
	s.send(map[string]any{"type": "latency", "stages": st})
	s.deps.Metrics.add(st)
}

func (m *Metrics) add(st StageMs) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.turns = append(m.turns, st)
	if len(m.turns) > 500 {
		m.turns = m.turns[len(m.turns)-500:]
	}
}

// Summary holds p50/p90 per stage over the given turns.
type Summary struct {
	Turns int                `json:"turns"`
	P50   map[string]float64 `json:"p50"`
	P90   map[string]float64 `json:"p90"`
	Last  []StageMs          `json:"recent"`
}

func percentile(xs []float64, p float64) float64 {
	if len(xs) == 0 {
		return -1
	}
	sort.Float64s(xs)
	idx := int(p*float64(len(xs)-1) + 0.5)
	return xs[idx]
}

func summarize(turns []StageMs) Summary {
	cols := map[string][]float64{}
	for _, t := range turns {
		for k, v := range map[string]float64{"finalTranscript": t.Final, "utteranceEnd": t.Commit, "firstToken": t.FirstToken, "firstTtsAudio": t.FirstTTS, "firstAudioSent": t.FirstSent, "firstSound": t.FirstSound} {
			if v >= 0 {
				cols[k] = append(cols[k], v)
			}
		}
	}
	s := Summary{Turns: len(turns), P50: map[string]float64{}, P90: map[string]float64{}}
	for k, v := range cols {
		s.P50[k] = percentile(append([]float64{}, v...), 0.5)
		s.P90[k] = percentile(append([]float64{}, v...), 0.9)
	}
	return s
}

// Snapshot returns the summary of recent turns across all sessions.
func (m *Metrics) Snapshot() Summary {
	m.mu.Lock()
	turns := append([]StageMs{}, m.turns...)
	m.mu.Unlock()
	s := summarize(turns)
	if len(turns) > 20 {
		turns = turns[len(turns)-20:]
	}
	s.Last = turns
	return s
}

// LogSummary prints the session's latency percentiles.
func (m *Metrics) LogSummary(log *slog.Logger, lats map[int]*TurnLatency) {
	var turns []StageMs
	for _, l := range lats {
		l.mu.Lock()
		ok := l.reported
		l.mu.Unlock()
		if ok {
			turns = append(turns, l.stages(""))
		}
	}
	if len(turns) == 0 {
		return
	}
	s := summarize(turns)
	log.Info("session latency p50 (ms after end of learner speech)", "turns", s.Turns,
		"final_transcript", s.P50["finalTranscript"], "utterance_end", s.P50["utteranceEnd"], "first_llm_token", s.P50["firstToken"],
		"first_tts_audio", s.P50["firstTtsAudio"], "first_sound", s.P50["firstSound"])
}
