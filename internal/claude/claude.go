// Package claude generates text with the Claude API: streamed conversation
// replies and schema-constrained JSON. It has no speech synthesis. Callers
// fall back to Gemini on any error, so requests fail fast instead of retrying
// for long.
package claude

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"sprechzeit/internal/gemini"
)

// ErrSlow means no text arrived within Client.FirstToken.
var ErrSlow = errors.New("claude: no text before the first-token deadline")

type Client struct {
	api anthropic.Client
	// FirstToken bounds the wait for the first text of a streamed reply, so a
	// slow request leaves the caller time to use its fallback. Zero disables it.
	FirstToken time.Duration
}

func New(key string, opts ...option.RequestOption) *Client {
	// Only the configured key is used: ANTHROPIC_* variables of the host must
	// not redirect requests or change the credentials.
	opts = append([]option.RequestOption{option.WithoutEnvironmentDefaults(), option.WithAPIKey(key)}, opts...)
	return &Client{api: anthropic.NewClient(opts...), FirstToken: 3 * time.Second}
}

// IsConfig reports an error that will not go away by itself: a bad key, no
// credit, an unknown model or a rejected request.
func IsConfig(err error) bool {
	var ae *anthropic.Error
	if !errors.As(err, &ae) {
		return false
	}
	switch ae.StatusCode {
	case 408, 409, 429:
		return false
	}
	return ae.StatusCode >= 400 && ae.StatusCode < 500
}

func messages(contents []gemini.Content) []anthropic.MessageParam {
	out := make([]anthropic.MessageParam, 0, len(contents))
	for _, c := range contents {
		var sb strings.Builder
		for _, p := range c.Parts {
			sb.WriteString(p.Text)
		}
		block := anthropic.NewTextBlock(sb.String())
		if c.Role == "model" {
			out = append(out, anthropic.NewAssistantMessage(block))
		} else {
			out = append(out, anthropic.NewUserMessage(block))
		}
	}
	return out
}

func system(text string) []anthropic.TextBlockParam {
	if text == "" {
		return nil
	}
	return []anthropic.TextBlockParam{{Text: text}}
}

// thinkingRoom is added to the reply limit of models that always think, as
// thinking counts toward max_tokens.
const thinkingRoom = 1024

func chatParams(r gemini.ChatRequest) anthropic.MessageNewParams {
	p := anthropic.MessageNewParams{
		Model:        r.Model,
		MaxTokens:    int64(r.MaxOutputTokens),
		System:       system(r.System),
		Messages:     messages(r.Contents),
		OutputConfig: anthropic.OutputConfigParam{Effort: anthropic.OutputConfigEffortLow},
	}
	// r.Temperature is dropped on purpose: current models reject it.
	switch {
	case strings.HasPrefix(r.Model, "claude-haiku-5"):
		p.Thinking.OfDisabled = &anthropic.ThinkingConfigDisabledParam{}
	case strings.HasPrefix(r.Model, "claude-sonnet-5-5"):
		p.Thinking.OfBetweenTools = &anthropic.ThinkingConfigBetweenToolsParam{}
	default:
		p.MaxTokens += thinkingRoom
	}
	return p
}

// StreamChat streams generated text deltas to onText. A reply without any
// text (such as a refusal) is an error.
func (c *Client) StreamChat(ctx context.Context, r gemini.ChatRequest, onText func(string)) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	var slow *time.Timer
	if c.FirstToken > 0 {
		slow = time.AfterFunc(c.FirstToken, func() { cancel(ErrSlow) })
		defer slow.Stop()
	}
	stream := c.api.Messages.NewStreaming(ctx, chatParams(r), option.WithMaxRetries(0))
	defer stream.Close()
	got := false
	var stop anthropic.StopReason
	for stream.Next() {
		switch ev := stream.Current().AsAny().(type) {
		case anthropic.ContentBlockDeltaEvent:
			d, ok := ev.Delta.AsAny().(anthropic.TextDelta)
			if !ok || d.Text == "" {
				continue
			}
			if !got {
				if slow != nil && !slow.Stop() {
					return ErrSlow // the deadline fired at the same moment
				}
				got = true
			}
			onText(d.Text)
		case anthropic.MessageDeltaEvent:
			stop = ev.Delta.StopReason
		}
	}
	if err := stream.Err(); err != nil {
		if errors.Is(context.Cause(ctx), ErrSlow) {
			return ErrSlow
		}
		return fmt.Errorf("claude: %w", err)
	}
	if stop == anthropic.StopReasonRefusal || !got {
		return fmt.Errorf("claude: no complete reply (stop reason %q)", stop)
	}
	return nil
}

// GenerateJSON returns JSON text that matches schema, which uses the Gemini
// dialect shared with the fallback (see jsonSchema).
func (c *Client) GenerateJSON(ctx context.Context, model, sys, prompt string, schema map[string]any) ([]byte, error) {
	msg, err := c.api.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     model,
		MaxTokens: 16000,
		System:    system(sys),
		Messages:  []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(prompt))},
		OutputConfig: anthropic.OutputConfigParam{
			Effort: anthropic.OutputConfigEffortLow,
			Format: anthropic.JSONOutputFormatParam{Schema: jsonSchema(schema)},
		},
	}, option.WithMaxRetries(1))
	if err != nil {
		return nil, fmt.Errorf("claude: %w", err)
	}
	if msg.StopReason != anthropic.StopReasonEndTurn {
		return nil, fmt.Errorf("claude: incomplete JSON (stop reason %q)", msg.StopReason)
	}
	var sb strings.Builder
	for _, b := range msg.Content {
		if t, ok := b.AsAny().(anthropic.TextBlock); ok {
			sb.WriteString(t.Text)
		}
	}
	if sb.Len() == 0 {
		return nil, errors.New("claude: empty response")
	}
	return []byte(sb.String()), nil
}

// jsonSchema converts Gemini's schema dialect (upper-case type names) to JSON
// Schema and closes every object, as structured outputs require.
func jsonSchema(s map[string]any) map[string]any {
	out := make(map[string]any, len(s)+1)
	for k, v := range s {
		out[k] = v
	}
	if t, ok := s["type"].(string); ok {
		out["type"] = strings.ToLower(t)
		if out["type"] == "object" {
			out["additionalProperties"] = false
		}
	}
	if props, ok := s["properties"].(map[string]any); ok {
		conv := make(map[string]any, len(props))
		for name, p := range props {
			if m, ok := p.(map[string]any); ok {
				conv[name] = jsonSchema(m)
			} else {
				conv[name] = p
			}
		}
		out["properties"] = conv
	}
	if items, ok := s["items"].(map[string]any); ok {
		out["items"] = jsonSchema(items)
	}
	return out
}

// Warm opens the connection to the Claude API so the next latency-sensitive
// request skips DNS, TCP and TLS setup. It uses no tokens.
func (c *Client) Warm(ctx context.Context, model string) error {
	_, err := c.api.Models.Get(ctx, model, anthropic.ModelGetParams{}, option.WithMaxRetries(0))
	return err
}
