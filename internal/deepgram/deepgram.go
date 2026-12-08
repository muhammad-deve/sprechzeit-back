// Package deepgram streams microphone audio to Deepgram's live transcription
// API and decodes its events. Languages that Flux supports use it: it decides
// from words and sound together when the speaker is done, so background noise
// does not delay the end of a turn. The others use Nova-3, which waits for
// silence. The connection reconnects by itself if it drops mid-session;
// timestamps stay continuous across reconnects.
package deepgram

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/coder/websocket"
)

// BytesPerSecond of 16 kHz mono linear16 audio.
const BytesPerSecond = 16000 * 2

type Word struct {
	Word           string  `json:"word"`
	PunctuatedWord string  `json:"punctuated_word"`
	Start          float64 `json:"start"`
	End            float64 `json:"end"`
	Confidence     float64 `json:"confidence"`
}

// Event is one decoded message. Times are seconds since the session's first
// audio byte, continuous across reconnects.
type Event struct {
	// Nova-3: "Results", "UtteranceEnd", "SpeechStarted". Flux: "Results" (never
	// final, the whole turn so far), "EagerEndOfTurn" (the turn is probably
	// over), "TurnResumed" (it was not), "EndOfTurn". Both: "Reconnected", "Closed".
	Type        string
	Transcript  string
	Words       []Word
	IsFinal     bool
	SpeechFinal bool
	AudioEnd    float64 // Results: end of the audio this result covers
	LastWordEnd float64 // UtteranceEnd
	Timestamp   float64 // SpeechStarted
	Err         error   // Closed
}

// wireMsg covers the fields we use. "channel" is an object in Results but an
// array in UtteranceEnd/SpeechStarted, so it is decoded separately.
type wireMsg struct {
	Type        string          `json:"type"`
	IsFinal     bool            `json:"is_final"`
	SpeechFinal bool            `json:"speech_final"`
	Start       float64         `json:"start"`
	Duration    float64         `json:"duration"`
	LastWordEnd float64         `json:"last_word_end"`
	Timestamp   float64         `json:"timestamp"`
	Channel     json.RawMessage `json:"channel"`

	// Flux
	Event          string  `json:"event"`
	Transcript     string  `json:"transcript"`
	Words          []Word  `json:"words"`
	AudioWindowEnd float64 `json:"audio_window_end"`
}

type resultsChannel struct {
	Alternatives []struct {
		Transcript string `json:"transcript"`
		Words      []Word `json:"words"`
	} `json:"alternatives"`
}

// decode turns one Deepgram message into an Event (ok=false for messages we ignore).
func decode(data []byte, offset float64) (Event, bool) {
	var m wireMsg
	if json.Unmarshal(data, &m) != nil {
		return Event{}, false
	}
	switch m.Type {
	case "Results":
		e := Event{Type: "Results", IsFinal: m.IsFinal, SpeechFinal: m.SpeechFinal, AudioEnd: m.Start + m.Duration + offset}
		var ch resultsChannel
		if json.Unmarshal(m.Channel, &ch) == nil && len(ch.Alternatives) > 0 {
			alt := ch.Alternatives[0]
			e.Transcript = alt.Transcript
			e.Words = alt.Words
			for i := range e.Words {
				e.Words[i].Start += offset
				e.Words[i].End += offset
			}
		}
		return e, true
	case "UtteranceEnd":
		return Event{Type: "UtteranceEnd", LastWordEnd: m.LastWordEnd + offset}, true
	case "SpeechStarted":
		return Event{Type: "SpeechStarted", Timestamp: m.Timestamp + offset}, true
	case "TurnInfo":
		e := Event{Type: "Results", Transcript: m.Transcript, Words: m.Words, AudioEnd: m.AudioWindowEnd + offset}
		for i := range e.Words {
			e.Words[i].Start += offset
			e.Words[i].End += offset
		}
		switch m.Event {
		case "EagerEndOfTurn", "TurnResumed", "EndOfTurn":
			e.Type = m.Event
		}
		return e, true
	}
	return Event{}, false
}

// SilenceAfter returns the seconds of audio without words after the last word
// of a result, or 0 if the result has no words.
func (e Event) SilenceAfter() float64 {
	if len(e.Words) == 0 {
		return 0
	}
	return max(0, e.AudioEnd-e.Words[len(e.Words)-1].End)
}

type Options struct {
	Language string // Deepgram language code, e.g. "de", "en", "zh-CN"
}

// Flux reports whether the language uses the Flux model.
func (o Options) Flux() bool {
	switch o.Language {
	case "en", "de", "es", "ru":
		return true
	}
	return false
}

// Stream is a live transcription session.
type Stream struct {
	key    string
	opts   Options
	events chan Event
	log    *slog.Logger

	mu       sync.Mutex
	conn     *websocket.Conn
	offset   float64 // seconds of audio sent on previous connections
	sentConn int64   // bytes sent on the current connection
	buf      []byte  // Flux: audio waiting to fill a chunk
	lastSend time.Time
	closed   bool

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// fluxChunk is the 80 ms of audio per message that Flux works best with.
const fluxChunk = BytesPerSecond * 80 / 1000

func listenURL(o Options) string {
	q := url.Values{}
	if o.Flux() {
		q.Set("model", "flux-general-multi")
		q.Set("language_hint", o.Language)
		q.Set("encoding", "linear16")
		q.Set("sample_rate", "16000")
		// Learners pause to think: 0.8 is stricter than the default of 0.7.
		q.Set("eot_threshold", "0.8")
		q.Set("eager_eot_threshold", "0.5")
		q.Set("eot_timeout_ms", "3000")
		return "wss://api.deepgram.com/v2/listen?" + q.Encode()
	}
	q.Set("model", "nova-3")
	q.Set("language", o.Language)
	q.Set("encoding", "linear16")
	q.Set("sample_rate", "16000")
	q.Set("channels", "1")
	q.Set("interim_results", "true")
	q.Set("smart_format", "true")
	q.Set("punctuate", "true")
	q.Set("filler_words", "true")
	q.Set("endpointing", "300")
	q.Set("utterance_end_ms", "1000")
	q.Set("vad_events", "true")
	return "wss://api.deepgram.com/v1/listen?" + q.Encode()
}

// Open dials Deepgram and starts reading events.
func Open(ctx context.Context, key string, opts Options, log *slog.Logger) (*Stream, error) {
	sctx, cancel := context.WithCancel(ctx)
	s := &Stream{key: key, opts: opts, events: make(chan Event, 256), log: log, ctx: sctx, cancel: cancel}
	conn, err := s.dial(ctx)
	if err != nil {
		cancel()
		return nil, err
	}
	s.conn = conn
	s.lastSend = time.Now()
	s.wg.Add(2)
	go s.readLoop(conn, 0)
	if opts.Flux() {
		go s.fillSilence()
	} else {
		go s.keepAlive()
	}
	return s, nil
}

func (s *Stream) dial(ctx context.Context) (*websocket.Conn, error) {
	dctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	h := http.Header{}
	h.Set("Authorization", "Token "+s.key)
	conn, resp, err := websocket.Dial(dctx, listenURL(s.opts), &websocket.DialOptions{HTTPHeader: h})
	if err != nil {
		if resp != nil {
			return nil, fmt.Errorf("deepgram: dial failed with HTTP %d: %w", resp.StatusCode, err)
		}
		return nil, fmt.Errorf("deepgram: dial failed: %w", err)
	}
	conn.SetReadLimit(1 << 20)
	return conn, nil
}

// Events delivers transcription events until the stream is closed.
func (s *Stream) Events() <-chan Event { return s.events }

func (s *Stream) emit(e Event) {
	select {
	case s.events <- e:
	case <-s.ctx.Done():
	}
}

func (s *Stream) readLoop(conn *websocket.Conn, offset float64) {
	defer s.wg.Done()
	for {
		_, data, err := conn.Read(s.ctx)
		if err != nil {
			if s.ctx.Err() != nil {
				return
			}
			s.log.Warn("deepgram connection dropped, reconnecting", "err", err)
			s.reconnect(conn)
			return
		}
		if e, ok := decode(data, offset); ok {
			s.emit(e)
		}
	}
}

func (s *Stream) reconnect(old *websocket.Conn) {
	old.CloseNow()
	backoff := []time.Duration{0, 300 * time.Millisecond, 1 * time.Second, 2 * time.Second, 4 * time.Second}
	var lastErr error
	for _, b := range backoff {
		select {
		case <-time.After(b):
		case <-s.ctx.Done():
			return
		}
		conn, err := s.dial(s.ctx)
		if err != nil {
			lastErr = err
			continue
		}
		s.mu.Lock()
		if s.closed {
			s.mu.Unlock()
			conn.CloseNow()
			return
		}
		s.offset += float64(s.sentConn) / BytesPerSecond
		s.sentConn = 0
		s.buf = nil
		s.conn = conn
		offset := s.offset
		s.mu.Unlock()
		s.wg.Add(1)
		go s.readLoop(conn, offset)
		s.emit(Event{Type: "Reconnected"})
		return
	}
	s.emit(Event{Type: "Closed", Err: fmt.Errorf("deepgram: could not reconnect: %w", lastErr)})
}

// Send forwards 16 kHz linear16 audio.
func (s *Stream) Send(ctx context.Context, pcm []byte) error {
	s.mu.Lock()
	conn := s.conn
	if s.closed {
		s.mu.Unlock()
		return errors.New("deepgram: stream closed")
	}
	s.sentConn += int64(len(pcm))
	s.lastSend = time.Now()
	if s.opts.Flux() {
		s.buf = append(s.buf, pcm...)
		n := len(s.buf) / fluxChunk * fluxChunk
		pcm, s.buf = s.buf[:n:n], append([]byte(nil), s.buf[n:]...)
	}
	s.mu.Unlock()
	if len(pcm) == 0 {
		return nil
	}
	wctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	err := conn.Write(wctx, websocket.MessageBinary, pcm)
	if err != nil && s.ctx.Err() == nil {
		// The read loop notices the drop and reconnects; audio sent meanwhile is lost.
		return nil
	}
	return err
}

// AudioPosition returns seconds of audio sent so far.
func (s *Stream) AudioPosition() float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.offset + float64(s.sentConn)/BytesPerSecond
}

// keepAlive sends KeepAlive while no audio is flowing (muted mic, partner
// speaking with the mic paused) so Deepgram doesn't close the socket.
func (s *Stream) keepAlive() {
	defer s.wg.Done()
	t := time.NewTicker(3 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-t.C:
			s.mu.Lock()
			idle := time.Since(s.lastSend) > 2500*time.Millisecond
			conn := s.conn
			s.mu.Unlock()
			if idle {
				wctx, cancel := context.WithTimeout(s.ctx, 2*time.Second)
				conn.Write(wctx, websocket.MessageText, []byte(`{"type":"KeepAlive"}`))
				cancel()
			}
		}
	}
}

// fillSilence keeps a Flux stream running in real time while no audio arrives
// (muted mic), so the turn can end and the socket stays open.
func (s *Stream) fillSilence() {
	defer s.wg.Done()
	t := time.NewTicker(80 * time.Millisecond)
	defer t.Stop()
	silence := make([]byte, fluxChunk)
	idle := false
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-t.C:
			s.mu.Lock()
			gap := time.Since(s.lastSend)
			s.mu.Unlock()
			switch {
			case !idle && gap < 400*time.Millisecond:
			case idle && gap < 40*time.Millisecond: // audio is back
				idle = false
			default:
				idle = true
				s.Send(s.ctx, silence)
			}
		}
	}
}

// Finalize asks Deepgram to end the current utterance now.
func (s *Stream) Finalize(ctx context.Context) {
	msg := `{"type":"Finalize"}`
	if s.opts.Flux() {
		msg = `{"type":"ForceEndTurn"}`
	}
	s.mu.Lock()
	conn := s.conn
	s.mu.Unlock()
	wctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	conn.Write(wctx, websocket.MessageText, []byte(msg))
}

// Close ends the stream.
func (s *Stream) Close() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	conn := s.conn
	s.mu.Unlock()
	wctx, cancel := context.WithTimeout(context.Background(), time.Second)
	conn.Write(wctx, websocket.MessageText, []byte(`{"type":"CloseStream"}`))
	cancel()
	s.cancel()
	conn.Close(websocket.StatusNormalClosure, "")
	s.wg.Wait()
}

// SmokeTest transcribes half a second of silence with the prerecorded API to
// verify that the key is valid and Nova-3 is available.
func SmokeTest(ctx context.Context, key string) error {
	var buf bytes.Buffer
	n := 8000 * 2
	buf.WriteString("RIFF")
	binary.Write(&buf, binary.LittleEndian, uint32(36+n))
	buf.WriteString("WAVEfmt ")
	binary.Write(&buf, binary.LittleEndian, uint32(16))
	binary.Write(&buf, binary.LittleEndian, uint16(1))
	binary.Write(&buf, binary.LittleEndian, uint16(1))
	binary.Write(&buf, binary.LittleEndian, uint32(16000))
	binary.Write(&buf, binary.LittleEndian, uint32(32000))
	binary.Write(&buf, binary.LittleEndian, uint16(2))
	binary.Write(&buf, binary.LittleEndian, uint16(16))
	buf.WriteString("data")
	binary.Write(&buf, binary.LittleEndian, uint32(n))
	buf.Write(make([]byte, n))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.deepgram.com/v1/listen?model=nova-3&language=de", &buf)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Token "+key)
	req.Header.Set("Content-Type", "audio/wav")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("deepgram: request failed: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("deepgram: HTTP %d: %s", resp.StatusCode, bytes.TrimSpace(body))
	}
	return nil
}
