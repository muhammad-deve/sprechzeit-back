package speech

import (
	"math"
	"sort"
	"strings"
)

// TimedWord is one recognised word with timestamps in seconds.
type TimedWord struct {
	Word  string  `json:"w"`
	Start float64 `json:"s"`
	End   float64 `json:"e"`
}

// Fluency summarises how the learner spoke, computed from word timestamps.
type Fluency struct {
	Words          int       `json:"words"`
	SpeakingSecs   float64   `json:"speakingSeconds"`
	WordsPerMinute float64   `json:"wordsPerMinute"`
	LongPauses     int       `json:"longPauses"`
	LongPauseSecs  []float64 `json:"longPauseSeconds"`
	AvgLongPause   float64   `json:"avgLongPauseSeconds"`
	MaxLongPause   float64   `json:"maxLongPauseSeconds"`
	Fillers        int       `json:"fillers"`
	FillerRate     float64   `json:"fillersPer100Words"`
	FillerExamples []string  `json:"fillerExamples"`
	Turns          int       `json:"turns"`
}

// LongPause is the threshold for a long pause inside a turn.
const LongPause = 1.0

// ComputeFluency measures speaking rate, long pauses inside a turn and filler
// words. Each element of turns is the word sequence of one learner turn; gaps
// between turns (when the partner speaks) are not counted as pauses.
func ComputeFluency(turns [][]TimedWord, isFiller func(string) bool) Fluency {
	f := Fluency{LongPauseSecs: []float64{}, FillerExamples: []string{}}
	seenFiller := map[string]bool{}
	for _, t := range turns {
		words := make([]TimedWord, 0, len(t))
		for _, w := range t {
			if strings.TrimSpace(w.Word) != "" && w.End >= w.Start {
				words = append(words, w)
			}
		}
		if len(words) == 0 {
			continue
		}
		sort.SliceStable(words, func(i, j int) bool { return words[i].Start < words[j].Start })
		f.Turns++
		f.SpeakingSecs += words[len(words)-1].End - words[0].Start
		for i, w := range words {
			if isFiller(w.Word) {
				f.Fillers++
				k := strings.ToLower(strings.Trim(w.Word, ".,!?;:"))
				if !seenFiller[k] && len(f.FillerExamples) < 5 {
					seenFiller[k] = true
					f.FillerExamples = append(f.FillerExamples, k)
				}
			} else {
				f.Words++
			}
			if i > 0 {
				gap := w.Start - words[i-1].End
				if gap > LongPause {
					f.LongPauses++
					f.LongPauseSecs = append(f.LongPauseSecs, round1(gap))
					f.AvgLongPause += gap
					if gap > f.MaxLongPause {
						f.MaxLongPause = gap
					}
				}
			}
		}
	}
	if f.LongPauses > 0 {
		f.AvgLongPause = round1(f.AvgLongPause / float64(f.LongPauses))
	}
	f.MaxLongPause = round1(f.MaxLongPause)
	if f.SpeakingSecs > 0 {
		f.WordsPerMinute = math.Round(float64(f.Words) / f.SpeakingSecs * 60)
	}
	if total := f.Words + f.Fillers; total > 0 {
		f.FillerRate = round1(float64(f.Fillers) / float64(total) * 100)
	}
	f.SpeakingSecs = round1(f.SpeakingSecs)
	return f
}

func round1(x float64) float64 { return math.Round(x*10) / 10 }
