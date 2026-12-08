package claude

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"sprechzeit/internal/gemini"
)

func testClient(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return New("test-key", option.WithBaseURL(srv.URL))
}

func event(w http.ResponseWriter, name, data string) {
	fmt.Fprintf(w, "event: %s\ndata: %s\n\n", name, data)
	w.(http.Flusher).Flush()
}

func reply(w http.ResponseWriter, stop string, texts ...string) {
	w.Header().Set("Content-Type", "text/event-stream")
	event(w, "message_start", `{"type":"message_start","message":{"id":"m","type":"message","role":"assistant","content":[],"model":"x","usage":{"input_tokens":1,"output_tokens":1}}}`)
	event(w, "content_block_start", `{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`)
	for _, s := range texts {
		event(w, "content_block_delta", fmt.Sprintf(`{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":%q}}`, s))
	}
	event(w, "content_block_stop", `{"type":"content_block_stop","index":0}`)
	event(w, "message_delta", fmt.Sprintf(`{"type":"message_delta","delta":{"stop_reason":%q},"usage":{"output_tokens":2}}`, stop))
	event(w, "message_stop", `{"type":"message_stop"}`)
}

var chat = gemini.ChatRequest{
	Model: "claude-haiku-5-5", System: "sys", MaxOutputTokens: 220, Temperature: 0.8,
	Contents: []gemini.Content{gemini.Text("user", "a"), gemini.Text("model", "b"), gemini.Text("user", "c")},
}

func TestStreamChat(t *testing.T) {
	var body map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Error("missing key")
		}
		json.NewDecoder(r.Body).Decode(&body)
		reply(w, "end_turn", "Hallo ", "du.")
	})
	var got string
	if err := c.StreamChat(context.Background(), chat, func(s string) { got += s }); err != nil || got != "Hallo du." {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, ok := body["temperature"]; ok {
		t.Error("temperature must not be sent")
	}
	if th, _ := body["thinking"].(map[string]any); th["type"] != "disabled" {
		t.Errorf("thinking = %v", body["thinking"])
	}
	var roles []string
	for _, m := range body["messages"].([]any) {
		roles = append(roles, m.(map[string]any)["role"].(string))
	}
	if strings.Join(roles, ",") != "user,assistant,user" {
		t.Errorf("roles = %v", roles)
	}
}

func TestStreamChatCachingAndUsage(t *testing.T) {
	var body map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&body)
		w.Header().Set("Content-Type", "text/event-stream")
		event(w, "message_start", `{"type":"message_start","message":{"id":"m","type":"message","role":"assistant","content":[],"model":"x","usage":{"input_tokens":12,"cache_read_input_tokens":900,"cache_creation_input_tokens":150,"output_tokens":1}}}`)
		event(w, "content_block_start", `{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`)
		event(w, "content_block_delta", `{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Hallo."}}`)
		event(w, "content_block_stop", `{"type":"content_block_stop","index":0}`)
		event(w, "message_delta", `{"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":40}}`)
		event(w, "message_stop", `{"type":"message_stop"}`)
	})
	var got []Usage
	c.OnUsage = func(u Usage) { got = append(got, u) }
	if err := c.StreamChat(context.Background(), chat, func(string) {}); err != nil {
		t.Fatal(err)
	}
	if cc, _ := body["cache_control"].(map[string]any); cc["type"] != "ephemeral" {
		t.Errorf("top-level cache_control = %v", body["cache_control"])
	}
	sys, _ := body["system"].([]any)
	if len(sys) != 1 {
		t.Fatalf("system = %v", body["system"])
	}
	if cc, _ := sys[0].(map[string]any)["cache_control"].(map[string]any); cc["type"] != "ephemeral" {
		t.Errorf("system block is not a cache breakpoint: %v", sys[0])
	}
	want := Usage{Model: "claude-haiku-5-5", Input: 12, CacheRead: 900, CacheWrite: 150, Output: 40}
	if len(got) != 1 || got[0] != want {
		t.Errorf("usage = %+v, want %+v", got, want)
	}
}

func TestStreamChatFailures(t *testing.T) {
	status := func(code int) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(code)
			fmt.Fprint(w, `{"type":"error","error":{"type":"x","message":"no"}}`)
		}
	}
	for name, tc := range map[string]struct {
		h      http.HandlerFunc
		config bool
	}{
		"bad key":    {status(401), true},
		"no credit":  {status(400), true},
		"rate limit": {status(429), false},
		"overloaded": {status(529), false},
		"refusal":    {func(w http.ResponseWriter, r *http.Request) { reply(w, "refusal") }, false},
		"empty":      {func(w http.ResponseWriter, r *http.Request) { reply(w, "end_turn") }, false},
	} {
		t.Run(name, func(t *testing.T) {
			calls := 0
			c := testClient(t, func(w http.ResponseWriter, r *http.Request) { calls++; tc.h(w, r) })
			err := c.StreamChat(context.Background(), chat, func(string) { t.Error("unexpected text") })
			if err == nil || IsConfig(err) != tc.config {
				t.Errorf("err = %v, IsConfig = %v", err, IsConfig(err))
			}
			if calls != 1 {
				t.Errorf("%d calls, want 1", calls)
			}
		})
	}
}

func TestStreamChatFirstTokenDeadline(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
		reply(w, "end_turn", "late")
	})
	c.FirstToken = 50 * time.Millisecond
	if err := c.StreamChat(context.Background(), chat, func(string) {}); !errors.Is(err, ErrSlow) {
		t.Fatalf("err = %v", err)
	}
	// A caller's own cancellation is not a slow reply.
	c.FirstToken = time.Second
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if err := c.StreamChat(ctx, chat, func(string) {}); err == nil || errors.Is(err, ErrSlow) {
		t.Fatalf("err = %v", err)
	}
}

func TestJSONSchema(t *testing.T) {
	in := map[string]any{"type": "OBJECT", "required": []string{"l"}, "properties": map[string]any{
		"l": map[string]any{"type": "ARRAY", "items": map[string]any{"type": "OBJECT", "properties": map[string]any{
			"s": map[string]any{"type": "STRING", "enum": []string{"A"}}}}}}}
	b, _ := json.Marshal(jsonSchema(in))
	want := `{"additionalProperties":false,"properties":{"l":{"items":{"additionalProperties":false,"properties":{"s":{"enum":["A"],"type":"string"}},"type":"object"},"type":"array"}},"required":["l"],"type":"object"}`
	if string(b) != want {
		t.Errorf("got %s", b)
	}
	if in["type"] != "OBJECT" {
		t.Error("input was modified")
	}
}
