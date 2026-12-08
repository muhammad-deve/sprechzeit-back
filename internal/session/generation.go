package session

import (
	"context"
	"strings"
	"sync"
	"time"

	"sprechzeit/internal/catalog"
	"sprechzeit/internal/gemini"
	"sprechzeit/internal/speech"
)

// generation is one spoken partner turn: streamed LLM text split into
// sentences, each synthesised as soon as it is complete, forwarded in order.
//
// A speculative generation starts uncommitted: its output is held back until
// commit() (the learner's turn is confirmed) or discarded by cancel().
type generation struct {
	s        *Session
	turn     int
	kind     string // "reply", "opener", "note"
	model    string // Claude model for this turn, chosen when the generation starts
	userText string
	contents []gemini.Content
	lat      *TurnLatency

	prefixText string // spoken before the generated text (cached greeting)
	prefixPCM  []byte

	ctx      context.Context
	cancelFn context.CancelFunc

	gate      sync.Mutex
	committed bool
	confirmed chan struct{} // closed once committed
	held      []func()

	mu       sync.Mutex
	full     strings.Builder
	spoken   []string
	audio    bool
	seq      uint32
	runStart bool
}

func (s *Session) newGeneration(kind string, committed bool) *generation {
	s.turnSeq++
	ctx, cancel := context.WithCancel(s.ctx)
	g := &generation{s: s, turn: s.turnSeq, kind: kind, model: s.claudeModel(), ctx: ctx, cancelFn: cancel, committed: committed, confirmed: make(chan struct{}), lat: &TurnLatency{Turn: s.turnSeq, Kind: kind}}
	if committed {
		close(g.confirmed)
	}
	if kind == "reply" {
		s.lats[g.turn] = g.lat
		for t := range s.lats {
			if t < g.turn-50 {
				delete(s.lats, t)
			}
		}
	}
	return g
}

func (g *generation) cancel() { g.cancelFn() }

func (g *generation) isCommitted() bool {
	g.gate.Lock()
	defer g.gate.Unlock()
	return g.committed
}

func (g *generation) started() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.runStart
}

// out runs fn now if committed, otherwise queues it for commit.
func (g *generation) out(fn func()) {
	g.gate.Lock()
	defer g.gate.Unlock()
	if g.ctx.Err() != nil {
		return
	}
	if g.committed {
		fn()
		return
	}
	g.held = append(g.held, fn)
}

func (g *generation) commit() {
	g.gate.Lock()
	defer g.gate.Unlock()
	if g.committed {
		return
	}
	g.committed = true
	close(g.confirmed)
	for _, fn := range g.held {
		if g.ctx.Err() != nil {
			break
		}
		fn()
	}
	g.held = nil
}

func (g *generation) fullText() string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.full.String()
}

func (g *generation) spokenText() string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return strings.Join(g.spoken, " ")
}

func (g *generation) hasAudio() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.audio
}

func (g *generation) emitText(text string) {
	g.out(func() {
		g.mu.Lock()
		g.spoken = append(g.spoken, text)
		g.mu.Unlock()
		g.s.send(map[string]any{"type": "partner_text", "turn": g.turn, "text": text})
	})
}

const maxAudioFrame = 9600 // 200 ms at 24 kHz

func (g *generation) emitPCM(pcm []byte) {
	for len(pcm) > 0 {
		n := min(len(pcm), maxAudioFrame)
		chunk := pcm[:n]
		pcm = pcm[n:]
		g.out(func() {
			g.mu.Lock()
			first := !g.audio
			g.audio = true
			seq := g.seq
			g.seq++
			g.mu.Unlock()
			if first {
				g.lat.mark(&g.lat.FirstSent)
				g.s.post(evAudioStarted{g})
			}
			g.s.sendAudio(g.turn, seq, chunk)
		})
	}
}

type ttsItem struct {
	text string
	pcm  chan []byte
	err  chan error
}

func (g *generation) run() {
	s := g.s
	g.mu.Lock()
	g.runStart = true
	g.mu.Unlock()
	g.lat.mark(&g.lat.Start)

	sentences := make(chan string, 16)
	llmErr := make(chan error, 1)
	go func() {
		defer close(sentences)
		if g.contents == nil {
			llmErr <- nil
			return
		}
		var sp speech.Splitter
		push := func(sen string) {
			if c := speech.Clean(sen); c != "" {
				select {
				case sentences <- c:
				case <-g.ctx.Done():
				}
			}
		}
		onText := func(t string) {
			g.lat.mark(&g.lat.FirstToken)
			g.mu.Lock()
			g.full.WriteString(t)
			g.mu.Unlock()
			for _, sen := range sp.Push(t) {
				push(sen)
			}
		}
		err := s.streamReply(g, onText)
		if err == nil {
			push(sp.Flush())
		}
		llmErr <- err
	}()

	// At most two speech requests per reply (see ttsTexts), synthesised in
	// parallel; audio is forwarded strictly in order.
	queue := make(chan ttsItem, 1)
	go func() {
		defer close(queue)
		for text := range ttsTexts(g.ctx, sentences, g.confirmed) {
			it := ttsItem{text: text, pcm: make(chan []byte, 512), err: make(chan error, 1)}
			select {
			case queue <- it:
			case <-g.ctx.Done():
				return
			}
			go func() {
				err := s.deps.Gemini.StreamTTS(g.ctx, gemini.TTSRequest{
					Model: s.deps.Cfg.TTSModel,
					Voice: s.voice.ID,
					Text:  it.text,
					Style: speechStyle(s),
				}, func(b []byte) {
					select {
					case it.pcm <- b:
					case <-g.ctx.Done():
					}
				})
				close(it.pcm)
				it.err <- err
			}()
		}
	}()

	if g.prefixText != "" {
		g.emitText(g.prefixText)
		if len(g.prefixPCM) > 0 {
			g.emitPCM(g.prefixPCM)
		} else {
			// No cached greeting (generation failed at startup): synthesise it now.
			s.deps.Gemini.StreamTTS(g.ctx, gemini.TTSRequest{Model: s.deps.Cfg.TTSModel, Voice: s.voice.ID, Text: g.prefixText, Style: speechStyle(s)}, g.emitPCM)
		}
	}
	var ttsErr error
	for it := range queue {
		g.emitText(it.text)
		for b := range it.pcm {
			g.lat.mark(&g.lat.FirstTTS)
			g.emitPCM(b)
		}
		if err := <-it.err; err != nil && g.ctx.Err() == nil {
			s.log.Warn("tts failed for sentence", "turn", g.turn, "err", err)
			ttsErr = err
		}
	}
	err := <-llmErr
	g.out(func() { s.send(map[string]any{"type": "audio_end", "turn": g.turn}) })
	g.lat.mark(&g.lat.Done)
	if g.ctx.Err() == nil && ttsErr != nil && g.hasAudio() {
		ttsErr = nil // partial audio is better than an error banner
	}
	s.post(evGenDone{g: g, llmErr: err, ttsErr: ttsErr})
}

// ttsTexts groups the sentences of a reply into speech requests. Gemini limits
// TTS requests per minute (10 on Tier 1), and one request per sentence used that
// up within two or three turns. So the first sentence goes alone, letting the
// partner start speaking quickly, and the rest of the reply follows as one
// request once its text is complete. While the first sentence plays, the rest
// is usually ready. A speculative reply may still be dropped, so its second
// request waits until the turn is confirmed.
func ttsTexts(ctx context.Context, sentences <-chan string, confirmed <-chan struct{}) <-chan string {
	out := make(chan string, 1)
	go func() {
		defer close(out)
		send := func(text string) bool {
			select {
			case out <- text:
				return true
			case <-ctx.Done():
				return false
			}
		}
		var rest []string
		first := true
		for sen := range sentences {
			if first {
				first = false
				if !send(sen) {
					return
				}
				continue
			}
			rest = append(rest, sen)
		}
		if len(rest) == 0 {
			return
		}
		select {
		case <-confirmed:
		case <-ctx.Done():
			return
		}
		send(strings.Join(rest, " "))
	}()
	return out
}

// streamReply generates the text of g: Claude first when configured, then the
// Gemini models. A model that already produced text is never replaced, as that
// text may have been spoken.
func (s *Session) streamReply(g *generation, onText func(string)) error {
	req := gemini.ChatRequest{
		System:          systemPrompt(s.set, s.voice, s.exam),
		Contents:        g.contents,
		MaxOutputTokens: 220,
		Temperature:     0.8,
	}
	got := false
	emit := func(t string) {
		got = true
		onText(t)
	}
	if s.deps.Claude != nil {
		req.Model = g.model
		err := s.deps.Claude.StreamChat(g.ctx, req, emit)
		if err == nil || got || g.ctx.Err() != nil {
			return err
		}
		s.log.Warn("claude reply failed, using gemini", "turn", g.turn, "model", req.Model, "err", err)
	}
	var err error
	// If a model's quota is exhausted before it produced any text, try the next one.
	for i, model := range s.deps.Cfg.ChatModels() {
		if i > 0 {
			s.log.Warn("chat model quota exhausted, using fallback", "model", model)
		}
		req.Model = model
		err = s.deps.Gemini.StreamChat(g.ctx, req, emit)
		if err == nil || got || !gemini.IsQuota(err) {
			break
		}
	}
	return err
}

func speechStyle(s *Session) string {
	return "You are " + s.voice.SpokenName() + ", a friendly conversation partner. " + catalog.SpeechStyle(s.set.Level)
}

// TurnLatency records the per-stage timeline of one reply.
type TurnLatency struct {
	mu         sync.Mutex
	Turn       int
	Kind       string
	SpeechEnd  time.Time // learner's last word (audio arrival time)
	Final      time.Time // Deepgram final result with speech_final
	Commit     time.Time // turn confirmed (UtteranceEnd)
	Start      time.Time // LLM request sent
	FirstToken time.Time
	FirstTTS   time.Time // first TTS audio received from Google
	FirstSent  time.Time // first audio frame written to the browser
	FirstSound time.Time // browser started playback (estimated server time)
	Done       time.Time
	reported   bool
}

func (l *TurnLatency) mark(t *time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if t.IsZero() {
		*t = time.Now()
	}
}

func (l *TurnLatency) markSound(recv time.Time, rttMs, delayMs float64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.FirstSound.IsZero() {
		return
	}
	if rttMs < 0 || rttMs > 5000 {
		rttMs = 0
	}
	if delayMs < 0 || delayMs > 2000 {
		delayMs = 0
	}
	l.FirstSound = recv.Add(time.Duration((delayMs - rttMs/2) * float64(time.Millisecond)))
}
