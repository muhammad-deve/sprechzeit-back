// Package gemini is a small client for the Gemini REST API (v1beta) covering
// streamed chat, structured JSON generation and streamed text-to-speech.
//
// Every request reuses one HTTP/2 connection to Google, retries 429/5xx with a
// short backoff and can hedge a slow request by starting a second attempt.
package gemini

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const baseURL = "https://generativelanguage.googleapis.com/v1beta/models/"

// APIError is a non-2xx response from the Gemini API.
type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string { return fmt.Sprintf("gemini: HTTP %d: %s", e.Status, e.Message) }

// Retryable reports whether the request may succeed when repeated.
func (e *APIError) Retryable() bool { return e.Status == 429 || e.Status >= 500 }

// IsAuth reports whether the error means the key is missing, invalid or lacks access.
func IsAuth(err error) bool {
	var ae *APIError
	if errors.As(err, &ae) {
		return ae.Status == 401 || ae.Status == 403 ||
			(ae.Status == 400 && strings.Contains(strings.ToLower(ae.Message), "api key"))
	}
	return false
}

// IsBusy reports whether the error is an overload/rate-limit condition.
func IsBusy(err error) bool {
	var ae *APIError
	if errors.As(err, &ae) {
		return ae.Retryable()
	}
	return false
}

var retryInRe = regexp.MustCompile(`retry in ((?:[0-9.]+[hms])+)`)

// RetryAfter returns the wait suggested by a 429 response, or 0.
func RetryAfter(err error) time.Duration {
	var ae *APIError
	if !errors.As(err, &ae) || ae.Status != 429 {
		return 0
	}
	if m := retryInRe.FindStringSubmatch(ae.Message); m != nil {
		if d, perr := time.ParseDuration(m[1]); perr == nil {
			return d + 500*time.Millisecond
		}
	}
	return 0
}

// IsDailyQuota reports that a per-day quota is exhausted (nothing to gain by
// retrying today).
func IsDailyQuota(err error) bool {
	var ae *APIError
	return errors.As(err, &ae) && ae.Status == 429 && strings.Contains(ae.Message, "per day")
}

// IsQuota reports a rate-limit/quota error (as opposed to server overload).
func IsQuota(err error) bool {
	var ae *APIError
	return errors.As(err, &ae) && ae.Status == 429
}

type Client struct {
	key  string
	http *http.Client
	// HedgeAfter starts a second, parallel attempt when the first one has not
	// produced any output after this long. Zero disables hedging.
	HedgeAfter time.Duration

	compatMu sync.Mutex
	compatBy map[string]ttsCompat
}

func New(key string) *Client {
	tr := &http.Transport{
		Proxy:               http.ProxyFromEnvironment,
		DialContext:         (&net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		ForceAttemptHTTP2:   true,
		MaxIdleConns:        64,
		MaxIdleConnsPerHost: 32,
		IdleConnTimeout:     5 * time.Minute,
		TLSHandshakeTimeout: 5 * time.Second,
	}
	return &Client{key: key, http: &http.Client{Transport: tr}, HedgeAfter: 1800 * time.Millisecond}
}

// Content is one turn of conversation history.
type Content struct {
	Role  string `json:"role"` // "user" or "model"
	Parts []Part `json:"parts"`
}

type Part struct {
	Text           string          `json:"text,omitempty"`
	SpeechMetadata *SpeechMetadata `json:"speechMetadata,omitempty"`
}

type SpeechMetadata struct {
	Style string `json:"style,omitempty"`
}

func Text(role, text string) Content { return Content{Role: role, Parts: []Part{{Text: text}}} }

type streamResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text       string `json:"text"`
				Thought    bool   `json:"thought"`
				InlineData *struct {
					MimeType string `json:"mimeType"`
					Data     string `json:"data"`
				} `json:"inlineData"`
			} `json:"parts"`
		} `json:"content"`
		FinishReason string `json:"finishReason"`
	} `json:"candidates"`
	PromptFeedback *struct {
		BlockReason string `json:"blockReason"`
	} `json:"promptFeedback"`
	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func (c *Client) post(ctx context.Context, url string, body any) (*http.Response, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", c.key)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode/100 != 2 {
		defer resp.Body.Close()
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<10))
		msg := strings.TrimSpace(string(raw))
		var e struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal(raw, &e) == nil && e.Error.Message != "" {
			msg = e.Error.Message
		}
		return nil, &APIError{Status: resp.StatusCode, Message: msg}
	}
	return resp, nil
}

// sse calls fn for each decoded server-sent event of a streamGenerateContent response.
func sse(r io.Reader, fn func(*streamResponse) error) error {
	br := bufio.NewReaderSize(r, 256<<10)
	var data bytes.Buffer
	flush := func() error {
		if data.Len() == 0 {
			return nil
		}
		var sr streamResponse
		err := json.Unmarshal(data.Bytes(), &sr)
		data.Reset()
		if err != nil {
			return fmt.Errorf("gemini: bad stream event: %w", err)
		}
		if sr.Error != nil {
			return &APIError{Status: sr.Error.Code, Message: sr.Error.Message}
		}
		return fn(&sr)
	}
	for {
		line, err := br.ReadBytes('\n')
		trimmed := bytes.TrimRight(line, "\r\n")
		if len(trimmed) == 0 {
			if ferr := flush(); ferr != nil {
				return ferr
			}
		} else if bytes.HasPrefix(trimmed, []byte("data:")) {
			data.Write(bytes.TrimSpace(trimmed[5:]))
		}
		if err == io.EOF {
			return flush()
		}
		if err != nil {
			return err
		}
	}
}

func retryable(err error) bool {
	if err == nil {
		return false
	}
	var ae *APIError
	if errors.As(err, &ae) {
		return ae.Retryable()
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	return true // network errors
}

// withRetry runs attempt up to 3 times while it fails before emitting output.
func withRetry(ctx context.Context, attempt func(ctx context.Context, emitted *bool) error) error {
	backoff := []time.Duration{250 * time.Millisecond, 700 * time.Millisecond}
	var err error
	for i := 0; ; i++ {
		emitted := false
		err = attempt(ctx, &emitted)
		if err == nil || emitted || !retryable(err) || i >= len(backoff) || ctx.Err() != nil {
			return err
		}
		if RetryAfter(err) > 2*time.Second {
			return err // quota exhausted for a while: retrying now only burns more quota
		}
		select {
		case <-time.After(backoff[i]):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// hedge runs stream; if no output arrived after c.HedgeAfter it starts a second
// copy. The first copy to produce output wins; the other is cancelled. emit is
// only ever called by the winner.
func (c *Client) hedge(ctx context.Context, stream func(ctx context.Context, emit func([]byte) bool) error, emit func([]byte)) error {
	return c.hedgeAfter(ctx, c.HedgeAfter, stream, emit)
}

func (c *Client) hedgeAfter(ctx context.Context, after time.Duration, stream func(ctx context.Context, emit func([]byte) bool) error, emit func([]byte)) error {
	ctx, cancelAll := context.WithCancel(ctx)
	defer cancelAll()
	var winner atomic.Int32
	winner.Store(-1)
	type result struct {
		id  int32
		err error
	}
	results := make(chan result, 2)
	cancels := make([]context.CancelFunc, 0, 2)
	var mu sync.Mutex
	// On cancel this returns while a stream may still be reading its response.
	// The caller may then close what emit writes to (a barge-in did, and the
	// server panicked), so no emit may run once this function has returned.
	var emitMu sync.Mutex
	returned := false
	defer func() {
		emitMu.Lock()
		returned = true
		emitMu.Unlock()
	}()
	start := func(id int32) {
		actx, cancel := context.WithCancel(ctx)
		mu.Lock()
		cancels = append(cancels, cancel)
		mu.Unlock()
		go func() {
			err := stream(actx, func(b []byte) bool {
				if winner.Load() != id && !winner.CompareAndSwap(-1, id) {
					return false
				}
				emitMu.Lock()
				defer emitMu.Unlock()
				if returned {
					return false
				}
				emit(b)
				return true
			})
			results <- result{id, err}
		}()
	}
	start(0)
	running := 1
	var timer <-chan time.Time
	if after > 0 {
		t := time.NewTimer(after)
		defer t.Stop()
		timer = t.C
	}
	var lastErr error
	for {
		select {
		case <-timer:
			timer = nil
			if winner.Load() == -1 {
				start(1)
				running++
			}
		case r := <-results:
			running--
			w := winner.Load()
			if w == r.id || (r.err == nil && winner.CompareAndSwap(-1, r.id)) {
				return r.err
			}
			if r.err != nil {
				lastErr = r.err
			}
			if running == 0 && timer == nil {
				if lastErr == nil {
					lastErr = errors.New("gemini: no output")
				}
				return lastErr
			}
			if running == 0 && timer != nil && winner.Load() == -1 {
				// First attempt failed before the hedge fired: return its error
				// (retries already happened inside the attempt).
				return lastErr
			}
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// ChatRequest describes a streamed text generation.
type ChatRequest struct {
	Model           string
	System          string
	Contents        []Content
	MaxOutputTokens int
	Temperature     float64
}

func chatBody(r ChatRequest) map[string]any {
	gen := map[string]any{
		"thinkingConfig": map[string]any{"thinkingBudget": 0},
	}
	if r.MaxOutputTokens > 0 {
		gen["maxOutputTokens"] = r.MaxOutputTokens
	}
	if r.Temperature > 0 {
		gen["temperature"] = r.Temperature
	}
	body := map[string]any{"contents": r.Contents, "generationConfig": gen}
	if r.System != "" {
		body["systemInstruction"] = map[string]any{"parts": []Part{{Text: r.System}}}
	}
	return body
}

// StreamChat streams generated text deltas to onText.
func (c *Client) StreamChat(ctx context.Context, r ChatRequest, onText func(string)) error {
	body := chatBody(r)
	url := baseURL + r.Model + ":streamGenerateContent?alt=sse"
	return c.hedge(ctx, func(ctx context.Context, emit func([]byte) bool) error {
		return withRetry(ctx, func(ctx context.Context, emitted *bool) error {
			resp, err := c.post(ctx, url, body)
			if err != nil {
				return err
			}
			defer resp.Body.Close()
			return sse(resp.Body, func(sr *streamResponse) error {
				if sr.PromptFeedback != nil && sr.PromptFeedback.BlockReason != "" {
					return &APIError{Status: 400, Message: "blocked: " + sr.PromptFeedback.BlockReason}
				}
				for _, cand := range sr.Candidates {
					for _, p := range cand.Content.Parts {
						if p.Thought || p.Text == "" {
							continue
						}
						if !emit([]byte(p.Text)) {
							return context.Canceled
						}
						*emitted = true
					}
				}
				return nil
			})
		})
	}, func(b []byte) { onText(string(b)) })
}

// GenerateJSON runs a non-streamed request constrained to a JSON schema and
// returns the raw JSON text.
func (c *Client) GenerateJSON(ctx context.Context, model, system, prompt string, schema map[string]any) ([]byte, error) {
	body := map[string]any{
		"contents": []Content{Text("user", prompt)},
		"generationConfig": map[string]any{
			"responseMimeType": "application/json",
			"responseSchema":   schema,
			"temperature":      0.3,
		},
	}
	if system != "" {
		body["systemInstruction"] = map[string]any{"parts": []Part{{Text: system}}}
	}
	url := baseURL + model + ":generateContent"
	var out []byte
	// Reports are not latency critical, but a stalled request should not
	// cost the learner their feedback: hedge after 10 s.
	after := time.Duration(0)
	if c.HedgeAfter > 0 {
		after = 10 * time.Second
	}
	err := c.hedgeAfter(ctx, after, func(ctx context.Context, emit func([]byte) bool) error {
		return withRetry(ctx, func(ctx context.Context, _ *bool) error {
			resp, err := c.post(ctx, url, body)
			if err != nil {
				return err
			}
			defer resp.Body.Close()
			var sr streamResponse
			if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&sr); err != nil {
				return err
			}
			var sb strings.Builder
			for _, cand := range sr.Candidates {
				for _, p := range cand.Content.Parts {
					if !p.Thought {
						sb.WriteString(p.Text)
					}
				}
			}
			if sb.Len() == 0 {
				return &APIError{Status: 502, Message: "empty response"}
			}
			if !emit([]byte(sb.String())) {
				return context.Canceled
			}
			return nil
		})
	}, func(b []byte) { out = b })
	return out, err
}

// TTSRequest describes one speech synthesis call.
type TTSRequest struct {
	Model string
	Voice string
	Text  string // read verbatim
	Style string // delivery direction, never read aloud
	// MimeType is AUDIO_L16 (raw 24 kHz mono s16le, default), AUDIO_MP3 or AUDIO_WAV.
	MimeType string
}

// SampleRate of raw PCM returned by StreamTTS.
const SampleRate = 24000

// ttsCompat remembers per model which optional request fields it rejected,
// so GEMINI_TTS_MODEL can point at TTS models with an older schema.
type ttsCompat struct {
	noFormat   bool // model rejects responseFormat; its streamed default is 24 kHz L16
	noMetadata bool // model rejects speechMetadata
}

func (c *Client) compat(model string) ttsCompat {
	c.compatMu.Lock()
	defer c.compatMu.Unlock()
	return c.compatBy[model]
}

// learnCompat inspects a 400 error and records an incompatibility. It returns
// true when the request should be retried without the rejected field.
func (c *Client) learnCompat(model string, err error) bool {
	var ae *APIError
	if !errors.As(err, &ae) || ae.Status != 400 {
		return false
	}
	msg := strings.ToLower(ae.Message)
	c.compatMu.Lock()
	defer c.compatMu.Unlock()
	if c.compatBy == nil {
		c.compatBy = map[string]ttsCompat{}
	}
	cur := c.compatBy[model]
	switch {
	case !cur.noFormat && (strings.Contains(msg, "mime type") || strings.Contains(msg, "response_format") || strings.Contains(msg, "responseformat")):
		cur.noFormat = true
	case !cur.noMetadata && (strings.Contains(msg, "speech_metadata") || strings.Contains(msg, "speechmetadata") || strings.Contains(msg, "speech metadata")):
		cur.noMetadata = true
	default:
		return false
	}
	c.compatBy[model] = cur
	return true
}

func ttsBodyCompat(r TTSRequest, cp ttsCompat) map[string]any {
	if cp.noMetadata {
		r.Style = ""
	}
	b := ttsBody(r)
	if cp.noFormat {
		delete(b["generationConfig"].(map[string]any), "responseFormat")
	}
	return b
}

func ttsBody(r TTSRequest) map[string]any {
	part := Part{Text: r.Text}
	if r.Style != "" {
		part.SpeechMetadata = &SpeechMetadata{Style: r.Style}
	}
	mime := r.MimeType
	if mime == "" {
		mime = "AUDIO_L16"
	}
	audio := map[string]any{"mimeType": mime}
	if mime == "AUDIO_L16" || mime == "AUDIO_WAV" {
		audio["sampleRate"] = SampleRate
	}
	return map[string]any{
		"contents": []Content{{Role: "user", Parts: []Part{part}}},
		"generationConfig": map[string]any{
			"responseModalities": []string{"AUDIO"},
			"speechConfig": map[string]any{
				"voiceConfig": map[string]any{"prebuiltVoiceConfig": map[string]any{"voiceName": r.Voice}},
			},
			"responseFormat": map[string]any{"audio": audio},
		},
	}
}

// StreamTTS streams raw PCM (24 kHz, mono, signed 16-bit little endian) to
// onPCM. Chunks always contain whole samples.
func (c *Client) StreamTTS(ctx context.Context, r TTSRequest, onPCM func([]byte)) error {
	r.MimeType = "AUDIO_L16"
	url := baseURL + r.Model + ":streamGenerateContent?alt=sse"
	// No hedging: TTS is limited by requests per minute (10 on Tier 1), and a
	// second copy of a slow request costs one of them.
	return c.hedgeAfter(ctx, 0, func(ctx context.Context, emit func([]byte) bool) error {
		return withRetry(ctx, func(ctx context.Context, emitted *bool) error {
			resp, err := c.post(ctx, url, ttsBodyCompat(r, c.compat(r.Model)))
			for i := 0; i < 2 && err != nil && c.learnCompat(r.Model, err); i++ {
				resp, err = c.post(ctx, url, ttsBodyCompat(r, c.compat(r.Model)))
			}
			if err != nil {
				return err
			}
			defer resp.Body.Close()
			var carry []byte
			err = sse(resp.Body, func(sr *streamResponse) error {
				for _, cand := range sr.Candidates {
					for _, p := range cand.Content.Parts {
						if p.InlineData == nil || p.InlineData.Data == "" {
							continue
						}
						pcm, err := base64.StdEncoding.DecodeString(p.InlineData.Data)
						if err != nil {
							return fmt.Errorf("gemini: bad audio chunk: %w", err)
						}
						if strings.Contains(p.InlineData.MimeType, "wav") && len(pcm) > 44 && string(pcm[:4]) == "RIFF" {
							pcm = pcm[44:]
						}
						if len(carry) > 0 {
							pcm = append(carry, pcm...)
							carry = nil
						}
						if len(pcm)%2 == 1 {
							carry = []byte{pcm[len(pcm)-1]}
							pcm = pcm[:len(pcm)-1]
						}
						if len(pcm) == 0 {
							continue
						}
						if !emit(pcm) {
							return context.Canceled
						}
						*emitted = true
					}
				}
				return nil
			})
			if err == nil && !*emitted {
				return &APIError{Status: 502, Message: "speech response contained no audio"}
			}
			return err
		})
	}, onPCM)
}

// Synthesize returns the complete audio for a request in the requested format.
func (c *Client) Synthesize(ctx context.Context, r TTSRequest) ([]byte, string, error) {
	url := baseURL + r.Model + ":generateContent"
	var out []byte
	var mime string
	err := withRetry(ctx, func(ctx context.Context, _ *bool) error {
		resp, err := c.post(ctx, url, ttsBodyCompat(r, c.compat(r.Model)))
		for i := 0; i < 2 && err != nil && c.learnCompat(r.Model, err); i++ {
			resp, err = c.post(ctx, url, ttsBodyCompat(r, c.compat(r.Model)))
		}
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		var sr streamResponse
		if err := json.NewDecoder(io.LimitReader(resp.Body, 32<<20)).Decode(&sr); err != nil {
			return err
		}
		var buf bytes.Buffer
		for _, cand := range sr.Candidates {
			for _, p := range cand.Content.Parts {
				if p.InlineData == nil {
					continue
				}
				b, err := base64.StdEncoding.DecodeString(p.InlineData.Data)
				if err != nil {
					return err
				}
				buf.Write(b)
				mime = p.InlineData.MimeType
			}
		}
		if buf.Len() == 0 {
			return &APIError{Status: 502, Message: "speech response contained no audio"}
		}
		out = buf.Bytes()
		return nil
	})
	return out, mime, err
}

// Warm opens (or keeps open) the HTTP/2 connection to Google so the next
// latency-sensitive request skips DNS, TCP and TLS setup.
func (c *Client) Warm(ctx context.Context, model string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+model, nil)
	if err != nil {
		return err
	}
	req.Header.Set("x-goog-api-key", c.key)
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return &APIError{Status: resp.StatusCode, Message: "model lookup failed for " + model}
	}
	return nil
}
