// Package session runs one live speaking-practice conversation over a
// WebSocket: browser microphone → Deepgram → Gemini (text) → Gemini TTS →
// browser speaker, with barge-in, exam timing and an end-of-session report.
package session

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/coder/websocket"

	"sprechzeit/internal/assets"
	"sprechzeit/internal/catalog"
	"sprechzeit/internal/claude"
	"sprechzeit/internal/config"
	"sprechzeit/internal/deepgram"
	"sprechzeit/internal/gemini"
	"sprechzeit/internal/speech"
)

type Mode string

const (
	ModeFree     Mode = "free"
	ModeRoleplay Mode = "roleplay"
	ModeExam     Mode = "exam"
)

// Settings chosen on the setup screen.
type Settings struct {
	Lang        catalog.Lang `json:"lang"`
	UILang      string       `json:"uiLang"`
	Level       string       `json:"level"`
	Voice       string       `json:"voice"`
	Register    string       `json:"register"`
	Corrections bool         `json:"corrections"`
	Mode        Mode         `json:"mode"`
	Topic       string       `json:"topic"`
	CustomTopic string       `json:"customTopic"`
	Scenario    string       `json:"scenario"`
	Exam        string       `json:"exam"`
}

// Validate checks and normalises settings from the browser.
func (s *Settings) Validate() error {
	if !s.Lang.Valid() {
		return errors.New("unknown language")
	}
	if _, ok := catalog.UILanguages[s.UILang]; !ok {
		s.UILang = "en"
	}
	if !catalog.ValidLevel(s.Level) {
		return errors.New("unknown level")
	}
	if _, ok := catalog.FindVoice(s.Lang, s.Voice); !ok {
		return errors.New("unknown voice")
	}
	if catalog.HasRegister(s.Lang) {
		if s.Register != "sie" {
			s.Register = "du"
		}
	} else {
		s.Register = ""
	}
	s.CustomTopic = sanitize(s.CustomTopic, 120)
	switch s.Mode {
	case ModeFree:
		if s.CustomTopic == "" && s.Topic != "" {
			if _, ok := catalog.FindTopic(s.Lang, s.Topic); !ok {
				return errors.New("unknown topic")
			}
		}
	case ModeRoleplay:
		if _, ok := catalog.FindScenario(s.Lang, s.Scenario); !ok {
			return errors.New("unknown scenario")
		}
	case ModeExam:
		ok := false
		for _, id := range catalog.ExamIDs[s.Lang] {
			ok = ok || id == s.Exam
		}
		if !ok {
			return errors.New("unknown exam")
		}
		s.Corrections = false
		if catalog.HasRegister(s.Lang) {
			s.Register = "sie"
		}
	default:
		return errors.New("unknown mode")
	}
	return nil
}

func sanitize(s string, max int) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '"' || r == '[' || r == ']' {
			return ' '
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > max {
		s = string(r[:max])
	}
	return s
}

// Deps are shared services.
type Deps struct {
	Cfg     config.Config
	Gemini  *gemini.Client
	Claude  *claude.Client // nil: Gemini generates all text
	Assets  *assets.Store
	Log     *slog.Logger
	Metrics *Metrics
}

// Line is one transcript entry.
type Line struct {
	Role string  `json:"role"` // "user" or "partner"
	Text string  `json:"text"`
	At   float64 `json:"at"` // seconds since session start
}

type clientMsg struct {
	Type    string  `json:"type"`
	Muted   bool    `json:"muted"`
	Turn    int     `json:"turn"`
	Event   string  `json:"event"`
	DelayMs float64 `json:"delayMs"`
	RTTMs   float64 `json:"rttMs"`
	T       float64 `json:"t"`
}

type (
	evGenDone struct {
		g      *generation
		llmErr error
		ttsErr error
	}
	evAudioStarted struct{ g *generation }
	evPhaseTimeout struct{ idx int }
	evForceAdvance struct{ idx int }
	evSpecTimeout  struct{ g *generation }
	evFluxStable   struct{ seq int } // the words of a Flux turn stopped changing
	evMuted        struct{}          // muted long enough for the transcript to be flushed
	evReaderClosed struct{ err error }
)

type Session struct {
	id    string
	deps  Deps
	log   *slog.Logger
	conn  *websocket.Conn
	set   Settings
	voice catalog.Voice
	exam  *catalog.Exam

	ctx    context.Context
	cancel context.CancelFunc
	events chan any
	dg     *deepgram.Stream
	clk    clock
	start  time.Time

	// Owned by the event loop.
	history        []gemini.Content
	transcript     []Line
	userTurns      [][]speech.TimedWord
	pendingText    []string
	pendingWords   []speech.TimedWord
	lastWordEnd    float64
	flux           bool    // Deepgram decides when the learner's turn ends
	fluxTaken      float64 // end of the last word already used by a finished turn
	echoTurn       bool    // the current Flux turn began while the partner was speaking
	lastInterim    string
	fluxSeq        int // counts changes of the current Flux turn's words
	muted          bool
	finalizedWord  float64 // end of the last word we asked Deepgram to finalize after
	finalAt        time.Time
	gen            *generation
	turnSeq        int
	playing        bool
	playingTurn    int
	lastPartner    string
	state          string
	lats           map[int]*TurnLatency
	phaseIdx       int
	phaseTimer     *time.Timer
	advancePending bool
	examEnding     bool
	dgEvents       map[string]int
	openerStarted  bool
	ended          bool
	busyNotified   time.Time
}

// Run serves one session on an accepted WebSocket until it ends.
func Run(ctx context.Context, conn *websocket.Conn, deps Deps, ip string) {
	conn.SetReadLimit(64 << 10)
	id := newID()
	log := deps.Log.With("session", id)
	s := &Session{id: id, deps: deps, log: log, conn: conn, events: make(chan any, 512), lats: map[int]*TurnLatency{}, phaseIdx: -1}
	s.ctx, s.cancel = context.WithCancel(ctx)
	defer s.cancel()

	set, err := s.readStart()
	if err != nil {
		s.send(map[string]any{"type": "error", "code": "bad_request", "message": err.Error()})
		conn.Close(websocket.StatusPolicyViolation, "bad start message")
		return
	}
	s.set = set
	s.voice, _ = catalog.FindVoice(set.Lang, set.Voice)
	if set.Mode == ModeExam {
		e, _ := catalog.BuildExam(set.Exam, int(time.Now().UnixNano()/1e6))
		s.exam = &e
	}
	log.Info("session start", "ip", ip, "lang", set.Lang, "level", set.Level, "voice", set.Voice, "mode", set.Mode, "scenario", set.Scenario, "exam", set.Exam)

	go func() {
		wctx, cancel := context.WithTimeout(s.ctx, 5*time.Second)
		defer cancel()
		if err := deps.Gemini.Warm(wctx, deps.Cfg.ChatModel); err != nil {
			log.Warn("gemini warm-up failed", "err", err)
		}
	}()
	if deps.Claude != nil {
		go func() {
			wctx, cancel := context.WithTimeout(s.ctx, 5*time.Second)
			defer cancel()
			if err := deps.Claude.Warm(wctx, deps.Cfg.ClaudeChat); err != nil {
				log.Warn("claude warm-up failed", "err", err)
			}
		}()
	}

	dg, err := deepgram.Open(s.ctx, deps.Cfg.DeepgramKey, deepgram.Options{Language: set.Lang.STTCode()}, log)
	if err != nil {
		log.Error("deepgram open failed", "err", err)
		s.send(map[string]any{"type": "error", "code": "stt_unavailable"})
		conn.Close(websocket.StatusTryAgainLater, "speech recognition unavailable")
		return
	}
	s.dg = dg
	s.flux = deepgram.Options{Language: set.Lang.STTCode()}.Flux()
	defer dg.Close()
	s.start = time.Now()

	ready := map[string]any{"type": "ready", "sessionId": id, "maxSeconds": int(deps.Cfg.MaxSession / time.Second)}
	if s.exam != nil {
		ready["exam"] = s.exam
	}
	s.send(ready)
	s.setState("thinking")

	go s.readLoop()
	if s.exam != nil {
		s.startPhase(0)
	} else {
		s.startOpener("")
	}
	s.loop()
}

func newID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *Session) readStart() (Settings, error) {
	ctx, cancel := context.WithTimeout(s.ctx, 15*time.Second)
	defer cancel()
	typ, data, err := s.conn.Read(ctx)
	if err != nil {
		return Settings{}, err
	}
	if typ != websocket.MessageText {
		return Settings{}, errors.New("expected start message")
	}
	var m struct {
		Type     string   `json:"type"`
		Settings Settings `json:"settings"`
	}
	if err := json.Unmarshal(data, &m); err != nil || m.Type != "start" {
		return Settings{}, errors.New("expected start message")
	}
	if err := m.Settings.Validate(); err != nil {
		return Settings{}, err
	}
	return m.Settings, nil
}

// readLoop forwards microphone audio straight to Deepgram and control
// messages to the event loop.
func (s *Session) readLoop() {
	var windowStart time.Time
	var windowBytes int
	for {
		typ, data, err := s.conn.Read(s.ctx)
		if err != nil {
			s.post(evReaderClosed{err})
			return
		}
		if typ == websocket.MessageBinary {
			if len(data) > 16<<10 || len(data)%2 != 0 {
				continue
			}
			now := time.Now()
			if now.Sub(windowStart) > time.Second {
				windowStart, windowBytes = now, 0
			}
			windowBytes += len(data)
			if windowBytes > 3*deepgram.BytesPerSecond { // far faster than real time: drop
				continue
			}
			s.dg.Send(s.ctx, data)
			s.clk.add(s.dg.AudioPosition(), now)
			continue
		}
		var m clientMsg
		if json.Unmarshal(data, &m) == nil {
			if m.Type == "ping" {
				s.send(map[string]any{"type": "pong", "t": m.T})
				continue
			}
			s.post(m)
		}
	}
}

func (s *Session) post(ev any) {
	select {
	case s.events <- ev:
	case <-s.ctx.Done():
	}
}

func (s *Session) send(v any) {
	b, err := json.Marshal(v)
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(s.ctx, 5*time.Second)
	defer cancel()
	s.conn.Write(ctx, websocket.MessageText, b)
}

func (s *Session) sendAudio(turn int, seq uint32, pcm []byte) {
	buf := make([]byte, 9+len(pcm))
	buf[0] = 1
	binary.LittleEndian.PutUint32(buf[1:], uint32(turn))
	binary.LittleEndian.PutUint32(buf[5:], seq)
	copy(buf[9:], pcm)
	ctx, cancel := context.WithTimeout(s.ctx, 5*time.Second)
	defer cancel()
	s.conn.Write(ctx, websocket.MessageBinary, buf)
}

func (s *Session) setState(st string) {
	if s.state == st {
		return
	}
	s.state = st
	s.send(map[string]any{"type": "state", "state": st})
}

func (s *Session) elapsed() float64 {
	return float64(time.Since(s.start).Milliseconds()) / 1000
}

func (s *Session) loop() {
	limit := time.NewTimer(s.deps.Cfg.MaxSession)
	defer limit.Stop()
	for !s.ended {
		select {
		case <-s.ctx.Done():
			return
		case <-limit.C:
			s.finish("time_limit")
		case e := <-s.dg.Events():
			s.onTranscript(e)
		case ev := <-s.events:
			s.onEvent(ev)
		}
	}
}

func (s *Session) onEvent(ev any) {
	switch e := ev.(type) {
	case evReaderClosed:
		s.log.Info("client disconnected", "err", e.err, "audioSeconds", int(s.dg.AudioPosition()), "sttEvents", s.dgEvents)
		s.ended = true
		s.cancel()
	case clientMsg:
		s.onClient(e)
	case evAudioStarted:
		if e.g == s.gen || (s.gen == nil && !s.playing) {
			s.playing = true
			s.playingTurn = e.g.turn
			s.setState("speaking")
		}
	case evGenDone:
		s.onGenDone(e)
	case evSpecTimeout:
		if s.gen == e.g && !e.g.isCommitted() {
			s.endUserTurn()
		}
	case evFluxStable:
		if e.seq == s.fluxSeq && len(s.pendingText) > 0 && !s.partnerActive() {
			s.log.Warn("flux did not end the turn, ending it here")
			s.endUserTurn()
		}
	case evMuted:
		if s.muted && !s.flux {
			s.endUserTurn()
		}
	case evPhaseTimeout:
		s.onPhaseTimeout(e.idx)
	case evForceAdvance:
		if s.exam != nil && e.idx == s.phaseIdx && s.advancePending {
			s.advance()
		}
	}
}

func (s *Session) onClient(m clientMsg) {
	switch m.Type {
	case "mute":
		s.log.Info("mute", "muted", m.Muted)
		s.muted = m.Muted
		if m.Muted {
			// No more audio follows, so Deepgram would never see the silence
			// that ends the turn: flush the transcript and end it here.
			go s.dg.Finalize(s.ctx)
			time.AfterFunc(800*time.Millisecond, func() { s.post(evMuted{}) })
		}
	case "barge_in":
		if s.partnerActive() {
			s.bargeIn("client-vad")
		}
	case "playback":
		switch m.Event {
		case "started":
			if l := s.lats[m.Turn]; l != nil {
				l.markSound(time.Now(), m.RTTMs, m.DelayMs)
				s.reportLatency(l)
			}
		case "ended":
			if s.playing && m.Turn == s.playingTurn {
				s.playing = false
				if s.gen == nil {
					s.setState("listening")
				}
				s.afterPartnerIdle()
			}
		}
	case "done_speaking":
		if s.exam != nil && s.phaseIdx >= 0 && s.exam.Phases[s.phaseIdx].Kind != catalog.PhaseDialog {
			s.advance()
		}
	case "end":
		s.finish("user")
	}
}

// partnerActive reports whether the partner is speaking or about to speak.
func (s *Session) partnerActive() bool {
	return s.playing || (s.gen != nil && s.gen.isCommitted())
}

func (s *Session) replyAllowed() bool {
	if s.examEnding {
		return false
	}
	if s.exam != nil {
		return s.phaseIdx >= 0 && s.exam.Phases[s.phaseIdx].Kind == catalog.PhaseDialog
	}
	return true
}

func (s *Session) onTranscript(e deepgram.Event) {
	if s.dgEvents == nil {
		s.dgEvents = map[string]int{}
	}
	s.dgEvents[e.Type]++
	if s.flux && e.Type != "Reconnected" && e.Type != "Closed" {
		s.onFlux(e)
		return
	}
	switch e.Type {
	case "Results":
		text := strings.TrimSpace(e.Transcript)
		if text == "" {
			if e.IsFinal && e.SpeechFinal && len(s.pendingText) > 0 {
				s.speculate()
			}
			return
		}
		if s.partnerActive() {
			partner := s.lastPartner
			if s.gen != nil {
				partner += " " + s.gen.fullText()
			}
			if isEcho(text, partner) || !substantial(text) {
				return // our own voice leaking into the mic, or a short backchannel
			}
			s.bargeIn("stt")
		}
		if s.gen != nil && !s.gen.isCommitted() {
			// The learner kept talking: drop the speculative reply.
			s.gen.cancel()
			s.gen = nil
		}
		if !e.IsFinal {
			s.send(map[string]any{"type": "transcript", "role": "user", "text": strings.TrimSpace(strings.Join(append(append([]string{}, s.pendingText...), text), " ")), "final": false})
			if end, ok := needsFinalize(e, s.finalizedWord, wordGap); ok {
				s.finalizedWord = end
				go s.dg.Finalize(s.ctx)
			}
			return
		}
		s.pendingText = append(s.pendingText, text)
		for _, w := range e.Words {
			word := w.PunctuatedWord
			if word == "" {
				word = w.Word
			}
			s.pendingWords = append(s.pendingWords, speech.TimedWord{Word: word, Start: w.Start, End: w.End})
			s.lastWordEnd = w.End
		}
		s.send(map[string]any{"type": "transcript", "role": "user", "text": strings.Join(s.pendingText, " "), "final": false})
		if s.muted {
			s.finalAt = time.Now()
			s.endUserTurn()
			return
		}
		if e.SpeechFinal {
			s.finalAt = time.Now()
			s.speculate()
		}
	case "UtteranceEnd":
		s.endUserTurn()
	case "Reconnected":
		s.log.Info("deepgram reconnected")
		if s.flux {
			s.endUserTurn() // the new connection knows nothing of this turn
		}
	case "Closed":
		s.log.Error("deepgram lost", "err", e.Err)
		s.send(map[string]any{"type": "error", "code": "stt_lost"})
		s.finish("stt_lost")
	}
}

// onFlux handles the events of a Flux stream. Each one carries the whole turn
// so far, so the pending text is replaced rather than extended. It is kept up
// to date during the turn because an exam phase can end in the middle of it.
func (s *Session) onFlux(e deepgram.Event) {
	text, words := freshText(e, s.fluxTaken)
	ended := e.Type == "EndOfTurn"
	if ended {
		defer func() { s.echoTurn, s.lastInterim = false, "" }()
	}
	if e.Type == "TurnResumed" {
		s.dropSpeculation() // the learner kept talking
	}
	if text == "" {
		return
	}
	if s.partnerActive() {
		partner := s.lastPartner
		if s.gen != nil {
			partner += " " + s.gen.fullText()
		}
		if isEcho(text, partner) || !substantial(text) {
			s.echoTurn = true
			if len(words) >= 3 && isEcho(text, partner) {
				s.fluxTaken = words[len(words)-1].End // keep it out of what the learner says next
			}
			return // our own voice leaking into the mic, or a short backchannel
		}
		s.bargeIn("stt")
	} else if s.echoTurn && isEcho(text, s.lastPartner) {
		return // the tail of it, after the partner stopped
	}
	if s.gen != nil && s.gen.userText != text {
		s.dropSpeculation()
	}
	if len(s.pendingText) != 1 || s.pendingText[0] != text {
		s.fluxSeq++
		seq := s.fluxSeq
		time.AfterFunc(fluxStable, func() { s.post(evFluxStable{seq}) })
	}
	s.pendingText = []string{text}
	s.pendingWords = make([]speech.TimedWord, 0, len(words))
	for _, w := range words {
		s.pendingWords = append(s.pendingWords, speech.TimedWord{Word: w.Word, Start: w.Start, End: w.End})
		s.lastWordEnd = w.End
	}
	switch e.Type {
	case "EagerEndOfTurn":
		s.finalAt = time.Now()
		s.speculate()
	case "EndOfTurn":
		s.finalAt = time.Now()
		s.endUserTurn()
	default:
		if text != s.lastInterim {
			s.lastInterim = text
			s.send(map[string]any{"type": "transcript", "role": "user", "text": text, "final": false})
		}
		// Flux can hesitate for seconds when others talk in the background.
		if end, ok := needsFinalize(e, s.finalizedWord, fluxWordGap); ok {
			s.finalizedWord = end
			go s.dg.Finalize(s.ctx)
		}
	}
}

// freshText returns the part of a Flux turn after the words that end at taken,
// which a finished turn has already used.
func freshText(e deepgram.Event, taken float64) (string, []deepgram.Word) {
	i := 0
	for i < len(e.Words) && e.Words[i].End <= taken+0.05 {
		i++
	}
	if i == 0 {
		return strings.TrimSpace(e.Transcript), e.Words
	}
	var parts []string
	for _, w := range e.Words[i:] {
		parts = append(parts, w.Word)
	}
	return strings.Join(parts, " "), e.Words[i:]
}

func (s *Session) dropSpeculation() {
	if s.gen != nil && !s.gen.isCommitted() {
		s.gen.cancel()
		s.gen = nil
	}
}

// fluxWordGap is the backstop for Flux, which normally ends turns by itself.
const fluxWordGap = 1.3

// fluxStable is the last resort: no new words for this long end the turn even
// if Flux stays silent about it.
const fluxStable = 2200 * time.Millisecond

// wordGap is the silence after the last word that ends an utterance even if
// Deepgram's endpointing does not react.
const wordGap = 0.5

// needsFinalize reports whether Deepgram should be told to end the utterance:
// its endpointing listens for silence and can miss the end of speech for
// several seconds over a fan, traffic or other low noise, while the transcript
// already shows that no words follow. asked is the last word end it was told
// about; the returned value is the new one.
func needsFinalize(e deepgram.Event, asked, gap float64) (float64, bool) {
	if e.IsFinal || e.SilenceAfter() < gap {
		return asked, false
	}
	end := e.Words[len(e.Words)-1].End
	return end, end > asked+0.1 // word ends move slightly between interim results
}

// speculate starts generating the reply as soon as Deepgram detects the end
// of speech. Output is held back until UtteranceEnd confirms the turn is over,
// so a short thinking pause never triggers a reply.
func (s *Session) speculate() {
	if !s.replyAllowed() || s.gen != nil || len(s.pendingText) == 0 {
		return
	}
	text := strings.Join(s.pendingText, " ")
	g := s.newGeneration("reply", false)
	g.userText = text
	g.contents = s.contents(gemini.Text("user", text))
	g.lat.SpeechEnd = s.clk.wall(s.lastWordEnd)
	g.lat.Final = s.finalAt
	s.gen = g
	go g.run()
	if !s.flux { // Flux always confirms or resumes the turn itself
		time.AfterFunc(1400*time.Millisecond, func() { s.post(evSpecTimeout{g}) })
	}
}

func (s *Session) endUserTurn() {
	if len(s.pendingText) == 0 {
		return
	}
	s.fluxTaken = s.lastWordEnd
	text := strings.Join(s.pendingText, " ")
	s.transcript = append(s.transcript, Line{Role: "user", Text: text, At: s.elapsed()})
	s.history = append(s.history, gemini.Text("user", text))
	s.userTurns = append(s.userTurns, s.pendingWords)
	s.send(map[string]any{"type": "transcript", "role": "user", "text": text, "final": true})
	s.pendingText, s.pendingWords = nil, nil

	if !s.replyAllowed() {
		s.afterPartnerIdle()
		return
	}
	now := time.Now()
	if g := s.gen; g != nil && !g.isCommitted() && g.userText == text {
		g.lat.Commit = now
		g.commit()
		if !g.hasAudio() {
			s.setState("thinking")
		}
		return
	}
	if s.gen != nil {
		s.gen.cancel()
	}
	g := s.newGeneration("reply", true)
	g.userText = text
	// History already contains the user turn.
	g.contents = s.contents()
	g.lat.SpeechEnd = s.clk.wall(s.lastWordEnd)
	g.lat.Final = s.finalAt
	if g.lat.Final.IsZero() || g.lat.Final.Before(g.lat.SpeechEnd) {
		g.lat.Final = now
	}
	g.lat.Commit = now
	s.gen = g
	s.setState("thinking")
	go g.run()
}

func (s *Session) bargeIn(source string) {
	turn := s.playingTurn
	if g := s.gen; g != nil && g.isCommitted() {
		turn = g.turn
		g.cancel()
		s.gen = nil
		if spoken := g.spokenText(); spoken != "" {
			s.history = append(s.history, gemini.Text("model", spoken+" …"))
			s.transcript = append(s.transcript, Line{Role: "partner", Text: spoken + " …", At: s.elapsed()})
			s.lastPartner = spoken
		}
	}
	s.playing = false
	s.send(map[string]any{"type": "barge_in", "turn": turn})
	s.setState("listening")
	s.log.Info("barge-in", "source", source, "turn", turn)
}

func (s *Session) onGenDone(e evGenDone) {
	g := e.g
	if g != s.gen {
		return
	}
	s.gen = nil
	text := g.spokenText()
	if text != "" {
		s.history = append(s.history, gemini.Text("model", text))
		s.transcript = append(s.transcript, Line{Role: "partner", Text: text, At: s.elapsed()})
		s.lastPartner = text
	}
	err := e.llmErr
	if err == nil {
		err = e.ttsErr
	}
	if err != nil && !errors.Is(err, context.Canceled) {
		code := "generation_failed"
		switch {
		case gemini.IsDailyQuota(err):
			code = "quota" // the API key's daily limit is used up
		case gemini.IsBusy(err):
			code = "busy"
		}
		s.log.Error("generation failed", "turn", g.turn, "kind", g.kind, "err", err)
		s.send(map[string]any{"type": "error", "code": code})
	}
	if !g.hasAudio() {
		if !s.playing {
			s.setState("listening")
		}
		s.afterPartnerIdle()
	}
	if s.examEnding && !s.playing {
		s.finishExam()
	}
}

// afterPartnerIdle runs deferred work once nobody is speaking.
func (s *Session) afterPartnerIdle() {
	if s.partnerActive() || s.gen != nil {
		return
	}
	if s.examEnding {
		s.finishExam()
		return
	}
	if s.advancePending && len(s.pendingText) == 0 {
		s.advance()
	}
}

func (s *Session) finishExam() {
	if s.ended || s.partnerActive() || s.gen != nil {
		return
	}
	s.send(map[string]any{"type": "exam_complete"})
	s.finish("exam_complete")
}

// claudeModel picks the Claude model for the next turn: the cheaper exam
// model for exam parts that mostly ask set questions, and the conversation
// model for free conversation, role-play and the discussion parts of exams.
func (s *Session) claudeModel() string {
	cfg := s.deps.Cfg
	if s.exam == nil || cfg.ClaudeExamChat == "" {
		return cfg.ClaudeChat
	}
	if s.phaseIdx >= 0 && s.phaseIdx < len(s.exam.Phases) && s.exam.Phases[s.phaseIdx].Discussion {
		return cfg.ClaudeChat
	}
	return cfg.ClaudeExamChat
}

// The request history keeps the first historyHead messages (the session
// start) and a window of at most historyWindow recent messages. The window
// moves forward historyStep messages at a time, so the start of the request
// stays identical for several turns and the prompt cache can reuse it. A
// window that moved every turn would change everything after the head on each
// request, and every cache read would become a cache write.
const historyHead, historyWindow, historyStep = 2, 24, 12

// contents builds the request history (capped for speed) plus extra turns.
func (s *Session) contents(extra ...gemini.Content) []gemini.Content {
	h := s.history
	if over := len(h) - historyHead - historyWindow; over > 0 {
		drop := (over + historyStep - 1) / historyStep * historyStep
		tail := h[historyHead+drop:]
		for len(tail) > 0 && tail[0].Role != "user" {
			tail = tail[1:]
		}
		h = append(append([]gemini.Content{}, h[:historyHead]...), tail...)
	} else {
		h = append([]gemini.Content{}, h...)
	}
	h = append(h, extra...)
	// Gemini expects alternating roles: merge consecutive turns of one role.
	var out []gemini.Content
	for _, c := range h {
		if n := len(out); n > 0 && out[n-1].Role == c.Role {
			out[n-1] = gemini.Text(c.Role, out[n-1].Parts[0].Text+"\n"+c.Parts[0].Text)
			continue
		}
		out = append(out, c)
	}
	return out
}

// startOpener plays the cached greeting immediately and follows it with a
// generated first line. note is the hidden instruction for that line; empty
// means the mode's default opener.
func (s *Session) startOpener(note string) {
	s.openerStarted = true
	key := catalog.GreetingKey{Lang: s.set.Lang, Register: s.set.Register}
	greeting := catalog.GreetingText(key, s.voice)
	if note == "" {
		note = openerNote(s.set, greeting)
	} else {
		note = fmt.Sprintf("[SESSION START] You have just greeted the candidate with: %q. Continue directly without greeting again. ", greeting) + note
	}
	g := s.newGeneration("opener", true)
	g.prefixText = greeting
	if pcm, ok := s.deps.Assets.Greeting(key, s.voice.ID); ok {
		g.prefixPCM = pcm
	}
	s.history = append(s.history, gemini.Text("user", note))
	g.contents = s.contents()
	s.gen = g
	go g.run()
}

// Exam phases.

func (s *Session) startPhase(i int) {
	s.phaseIdx = i
	s.advancePending = false
	ph := s.exam.Phases[i]
	s.send(map[string]any{"type": "phase", "index": i, "phase": ph})
	if s.phaseTimer != nil {
		s.phaseTimer.Stop()
	}
	s.phaseTimer = time.AfterFunc(ph.Duration, func() { s.post(evPhaseTimeout{i}) })
	var note string
	switch ph.Kind {
	case catalog.PhaseDialog:
		note = fmt.Sprintf("[EXAM] %s begins now. Task card shown to the candidate: %q. Your role: %s Introduce this part in one or two short sentences (if a previous part just ended, thank the candidate briefly first) and then start it.", ph.Title.EN, ph.Card, ph.Brief)
	case catalog.PhasePrep:
		next := s.exam.Phases[i+1]
		note = fmt.Sprintf("[EXAM] In one or two short sentences, tell the candidate that the next part is %q, that the task is now on their screen, and that they have %s to prepare. Then stay silent.", next.Title.EN, prepTime(next.Seconds))
	case catalog.PhaseMonologue:
		note = "[EXAM] The preparation time is over. In one short sentence, ask the candidate to begin now. Then stay silent while they speak."
	}
	s.speakNote(note)
}

// speakNote has the partner say something prompted by a hidden instruction.
func (s *Session) speakNote(note string) {
	if !s.openerStarted {
		s.startOpener(note)
		return
	}
	if s.gen != nil {
		s.gen.cancel()
		s.gen = nil
	}
	g := s.newGeneration("note", true)
	s.history = append(s.history, gemini.Text("user", note))
	g.contents = s.contents()
	s.gen = g
	s.setState("thinking")
	go g.run()
}

func (s *Session) onPhaseTimeout(idx int) {
	if s.exam == nil || idx != s.phaseIdx {
		return
	}
	if s.partnerActive() || s.gen != nil || len(s.pendingText) > 0 {
		s.advancePending = true
		time.AfterFunc(20*time.Second, func() { s.post(evForceAdvance{idx}) })
		return
	}
	s.advance()
}

func (s *Session) advance() {
	if s.exam == nil || s.examEnding {
		return
	}
	s.endUserTurn()
	if s.phaseIdx+1 < len(s.exam.Phases) {
		s.startPhase(s.phaseIdx + 1)
		return
	}
	if s.phaseTimer != nil {
		s.phaseTimer.Stop()
	}
	s.send(map[string]any{"type": "phase", "index": len(s.exam.Phases), "done": true})
	s.speakNote("[EXAM] The exam is now over. Thank the candidate in one or two sentences and say goodbye. Do not give any feedback or score.")
	s.examEnding = true
}

// finish ends the session and sends the report.
func (s *Session) finish(reason string) {
	if s.ended {
		return
	}
	s.ended = true
	if s.gen != nil {
		s.gen.cancel()
		s.gen = nil
	}
	if s.phaseTimer != nil {
		s.phaseTimer.Stop()
	}
	if len(s.pendingText) > 0 {
		text := strings.Join(s.pendingText, " ")
		s.transcript = append(s.transcript, Line{Role: "user", Text: text, At: s.elapsed()})
		s.userTurns = append(s.userTurns, s.pendingWords)
	}
	s.send(map[string]any{"type": "ended", "reason": reason})
	s.setState("reporting")
	go s.dg.Close()
	s.deps.Metrics.LogSummary(s.log, s.lats)

	// Room for the Claude report (60 s) plus one Gemini fallback (35 s).
	ctx, cancel := context.WithTimeout(s.ctx, 110*time.Second)
	defer cancel()
	rep := s.buildReport(ctx)
	s.send(map[string]any{"type": "report", "report": rep})
	s.log.Info("session end", "reason", reason, "seconds", int(s.elapsed()), "userTurns", len(s.userTurns), "audioSeconds", int(s.dg.AudioPosition()), "sttEvents", s.dgEvents, "reportError", rep.Error)
	s.conn.Close(websocket.StatusNormalClosure, "session ended")
	s.cancel()
}

// clock maps Deepgram audio positions to the wall-clock time the audio
// arrived from the browser.
type clock struct {
	mu  sync.Mutex
	pos []float64
	at  []time.Time
}

func (c *clock) add(pos float64, t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.pos = append(c.pos, pos)
	c.at = append(c.at, t)
	if len(c.pos) > 6000 {
		c.pos = append([]float64{}, c.pos[3000:]...)
		c.at = append([]time.Time{}, c.at[3000:]...)
	}
}

func (c *clock) wall(pos float64) time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := len(c.pos)
	if n == 0 {
		return time.Now()
	}
	lo, hi := 0, n-1
	if pos >= c.pos[hi] {
		return c.at[hi].Add(-time.Duration((c.pos[hi] - pos) * float64(time.Second)))
	}
	for lo < hi {
		mid := (lo + hi) / 2
		if c.pos[mid] < pos {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return c.at[lo].Add(-time.Duration((c.pos[lo] - pos) * float64(time.Second)))
}

// normWords splits text into comparable tokens: words, or for Chinese (no
// spaces between words) pairs of neighbouring characters.
func normWords(s string) []string {
	f := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	var out []string
	for _, w := range f {
		rs := []rune(w)
		if len(rs) < 2 || !unicode.Is(unicode.Han, rs[0]) {
			out = append(out, w)
			continue
		}
		for i := 0; i+1 < len(rs); i++ {
			out = append(out, string(rs[i:i+2]))
		}
	}
	return out
}

// isEcho reports whether heard text is mostly words the partner just said.
func isEcho(heard, partner string) bool {
	hw := normWords(heard)
	if len(hw) == 0 {
		return true
	}
	set := map[string]bool{}
	for _, w := range normWords(partner) {
		set[w] = true
	}
	match := 0
	for _, w := range hw {
		if set[w] {
			match++
		}
	}
	return float64(match)/float64(len(hw)) >= 0.6
}

// substantial filters out single short sounds ("ja", "mhm") that should not
// interrupt the partner.
func substantial(text string) bool {
	var words []string
	for _, w := range normWords(text) {
		if !catalog.IsFiller(w) {
			words = append(words, w)
		}
	}
	return len(words) >= 2 || (len(words) == 1 && len([]rune(words[0])) >= 5)
}

// prepTime says a preparation time the way an examiner would ("one minute").
func prepTime(secs int) string {
	m := (secs + 30) / 60
	switch {
	case secs < 60:
		return fmt.Sprintf("%d seconds", secs)
	case m == 1:
		return "one minute"
	default:
		return fmt.Sprintf("%d minutes", m)
	}
}
