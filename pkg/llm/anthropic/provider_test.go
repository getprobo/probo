// Copyright (c) 2026 Probo Inc <hello@probo.com>.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package anthropic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/llm"
)

func TestResolveThinkingBudget(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		maxTokens int
		thinking  *llm.ThinkingConfig
		want      int
		wantOK    bool
	}{
		{
			name:      "disabled",
			maxTokens: 4096,
			thinking:  &llm.ThinkingConfig{Enabled: false, BudgetTokens: 4000},
		},
		{
			name:      "leaves valid budget unchanged",
			maxTokens: 49152,
			thinking:  &llm.ThinkingConfig{Enabled: true, BudgetTokens: 40000},
			want:      40000,
			wantOK:    true,
		},
		{
			name:      "caps oversized default budget",
			maxTokens: 4096,
			thinking:  &llm.ThinkingConfig{Enabled: true, BudgetTokens: 40000},
			want:      3072,
			wantOK:    true,
		},
		{
			name:      "caps oversized raised budget",
			maxTokens: 32768,
			thinking:  &llm.ThinkingConfig{Enabled: true, BudgetTokens: 40000},
			want:      31744,
			wantOK:    true,
		},
		{
			name:      "omits thinking when max tokens cannot hold minimum budget",
			maxTokens: 1024,
			thinking:  &llm.ThinkingConfig{Enabled: true, BudgetTokens: 4000},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, ok := resolveThinkingBudget(tt.maxTokens, tt.thinking)

			assert.Equal(t, tt.wantOK, ok)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestBuildParamsNormalizesThinkingBudget(t *testing.T) {
	t.Parallel()

	maxTokens := 32768
	params, err := buildParams(&llm.ChatCompletionRequest{
		Model: "claude-sonnet-test",
		Messages: []llm.Message{
			{
				Role:  llm.RoleUser,
				Parts: []llm.Part{llm.TextPart{Text: "assess this vendor"}},
			},
		},
		MaxTokens: &maxTokens,
		Thinking: &llm.ThinkingConfig{
			Enabled:      true,
			BudgetTokens: 40000,
		},
	})
	require.NoError(t, err)

	budgetTokens := params.Thinking.GetBudgetTokens()
	require.NotNil(t, budgetTokens)
	assert.Equal(t, int64(31744), *budgetTokens)
	assert.Less(t, *budgetTokens, params.MaxTokens)
}

func TestBuildParamsOmitsInvalidThinkingBudget(t *testing.T) {
	t.Parallel()

	maxTokens := 1024
	params, err := buildParams(&llm.ChatCompletionRequest{
		Model: "claude-sonnet-test",
		Messages: []llm.Message{
			{
				Role:  llm.RoleUser,
				Parts: []llm.Part{llm.TextPart{Text: "assess this vendor"}},
			},
		},
		MaxTokens: &maxTokens,
		Thinking: &llm.ThinkingConfig{
			Enabled:      true,
			BudgetTokens: 4000,
		},
	})
	require.NoError(t, err)

	assert.Nil(t, params.Thinking.GetBudgetTokens())
}

func TestBuildMessagesSkipsForeignThinking(t *testing.T) {
	t.Parallel()

	messages := buildMessages(
		[]llm.Message{
			{
				Role: llm.RoleAssistant,
				Parts: []llm.Part{
					llm.ThinkingPart{Signature: `[{"id":"rs_1","encrypted_content":"enc"}]`, Provider: "openai"},
					llm.ThinkingPart{Text: "legacy", Signature: "sig-legacy"},
					llm.ThinkingPart{Text: "current", Signature: "sig-current", Provider: "anthropic"},
					llm.TextPart{Text: "answer"},
				},
				// Stored before ToolCallPart existed: the call has no marker.
				ToolCalls: []llm.ToolCall{{ID: "toolu_1", Function: llm.FunctionCall{Name: "search", Arguments: "{}"}}},
			},
			{
				Role: llm.RoleAssistant,
				Parts: []llm.Part{
					llm.ThinkingPart{Signature: `[{"id":"rs_2","encrypted_content":"enc"}]`, Provider: "openai"},
					llm.TextPart{Text: ""},
				},
			},
		},
	)

	require.Len(t, messages, 1)
	require.Len(t, messages[0].Content, 4)
	assert.Equal(t, "sig-legacy", messages[0].Content[0].OfThinking.Signature)
	assert.Equal(t, "sig-current", messages[0].Content[1].OfThinking.Signature)
	assert.Equal(t, "answer", messages[0].Content[2].OfText.Text)
	require.NotNil(t, messages[0].Content[3].OfToolUse)
	assert.Equal(t, "toolu_1", messages[0].Content[3].OfToolUse.ID)
}

func TestMapResponse_TagsThinkingProvider(t *testing.T) {
	t.Parallel()

	var msg anthropic.Message
	require.NoError(
		t,
		json.Unmarshal(
			[]byte(`{
				"id": "msg_1",
				"type": "message",
				"role": "assistant",
				"model": "claude-sonnet-test",
				"content": [
					{"type": "thinking", "thinking": "reasoning", "signature": "sig"},
					{"type": "text", "text": "answer"}
				],
				"stop_reason": "end_turn",
				"usage": {"input_tokens": 1, "output_tokens": 1}
			}`),
			&msg,
		),
	)

	resp := mapResponse(&msg)

	require.NotEmpty(t, resp.Message.Parts)
	assert.Equal(
		t,
		llm.ThinkingPart{Text: "reasoning", Signature: "sig", Provider: "anthropic"},
		resp.Message.Parts[0],
	)
}

func TestMapStreamEvent_TagsThinkingProvider(t *testing.T) {
	t.Parallel()

	var event anthropic.MessageStreamEventUnion
	require.NoError(
		t,
		json.Unmarshal(
			[]byte(`{"type":"content_block_delta","index":0,"delta":{"type":"signature_delta","signature":"sig"}}`),
			&event,
		),
	)

	stream := &anthropicStream{}
	got, ok := stream.mapStreamEvent(&event)

	require.True(t, ok)
	assert.Equal(
		t,
		llm.MessageDelta{ThinkingSignature: "sig", ThinkingProvider: "anthropic"},
		got.Delta,
	)
}

func TestProvider_SendsProviderOptions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		call func(p *Provider, req *llm.ChatCompletionRequest) error
	}{
		{
			name: "blocking",
			call: func(p *Provider, req *llm.ChatCompletionRequest) error {
				_, err := p.ChatCompletion(context.Background(), req)

				return err
			},
		},
		{
			name: "streaming",
			call: func(p *Provider, req *llm.ChatCompletionRequest) error {
				stream, err := p.ChatCompletionStream(context.Background(), req)
				if err != nil {
					return err
				}

				for stream.Next() {
				}

				return errors.Join(stream.Err(), stream.Close())
			},
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				var (
					header http.Header
					body   map[string]any
				)

				server := httptest.NewServer(
					http.HandlerFunc(
						func(w http.ResponseWriter, r *http.Request) {
							header = r.Header

							err := json.NewDecoder(r.Body).Decode(&body)
							assert.NoError(t, err)

							// Only the request matters: a stream may end at once.
							if body["stream"] == true {
								w.Header().Set("Content-Type", "text/event-stream")

								return
							}

							w.Header().Set("Content-Type", "application/json")
							_, err = fmt.Fprint(w, `{"id": "msg_1", "type": "message", "role": "assistant", "model": "claude-test", "content": [{"type": "text", "text": "done"}], "stop_reason": "end_turn", "usage": {"input_tokens": 1, "output_tokens": 1}}`)
							assert.NoError(t, err)
						},
					),
				)
				t.Cleanup(server.Close)

				maxTokens := 1024
				provider := NewProvider("test-key", WithBaseURL(server.URL), WithMaxRetries(0))

				err := tt.call(
					provider,
					&llm.ChatCompletionRequest{
						Model:     "claude-test",
						Messages:  []llm.Message{{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: "Hi"}}}},
						MaxTokens: &maxTokens,
						ProviderOptions: map[string]llm.ProviderOptions{
							ProviderName: {
								Headers: map[string]string{"anthropic-beta": "test-beta"},
								Body: map[string]any{
									"max_tokens":       2048,
									"extra_field":      map[string]any{"enabled": true},
									"extra_field.mode": "auto",
								},
							},
							"other": {
								Headers: map[string]string{"x-other": "ignored"},
								Body:    map[string]any{"other_field": true},
							},
						},
					},
				)

				require.NoError(t, err)
				assert.Equal(t, "test-beta", header.Get("anthropic-beta"))
				assert.Empty(t, header.Get("x-other"))
				assert.Equal(t, "claude-test", body["model"])
				assert.Equal(t, float64(2048), body["max_tokens"], "Body replaces a field the provider sets")
				assert.Equal(t, map[string]any{"enabled": true, "mode": "auto"}, body["extra_field"], "a field is set before a path inside it")
				assert.NotContains(t, body, "other_field")
			},
		)
	}
}

func TestProvider_TypesErrors(t *testing.T) {
	t.Parallel()

	request := func() *llm.ChatCompletionRequest {
		maxTokens := 1024

		return &llm.ChatCompletionRequest{
			Model:     "claude-test",
			Messages:  []llm.Message{{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: "Hi"}}}},
			MaxTokens: &maxTokens,
		}
	}

	tests := []struct {
		name      string
		status    int
		errorType string
		check     func(t *testing.T, err error)
	}{
		{
			name:      "529 is an overload",
			status:    529,
			errorType: "overloaded_error",
			check: func(t *testing.T, err error) {
				e, ok := errors.AsType[*llm.ErrOverloaded](err)
				require.True(t, ok, "got %v", err)
				assert.Equal(t, 3*time.Second, e.RetryAfter)
			},
		},
		{
			name:      "500 is a server error",
			status:    http.StatusInternalServerError,
			errorType: "api_error",
			check: func(t *testing.T, err error) {
				_, ok := errors.AsType[*llm.ErrServer](err)
				assert.True(t, ok, "got %v", err)
			},
		},
		{
			name:      "408 is a server error",
			status:    http.StatusRequestTimeout,
			errorType: "timeout_error",
			check: func(t *testing.T, err error) {
				_, ok := errors.AsType[*llm.ErrServer](err)
				assert.True(t, ok, "got %v", err)
			},
		},
		{
			name:      "409 is a server error",
			status:    http.StatusConflict,
			errorType: "conflict_error",
			check: func(t *testing.T, err error) {
				_, ok := errors.AsType[*llm.ErrServer](err)
				assert.True(t, ok, "got %v", err)
			},
		},
		{
			name:      "429 is a rate limit",
			status:    http.StatusTooManyRequests,
			errorType: "rate_limit_error",
			check: func(t *testing.T, err error) {
				e, ok := errors.AsType[*llm.ErrRateLimit](err)
				require.True(t, ok, "got %v", err)
				assert.Equal(t, 3*time.Second, e.RetryAfter)
			},
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				server := httptest.NewServer(
					http.HandlerFunc(
						func(w http.ResponseWriter, _ *http.Request) {
							w.Header().Set("Content-Type", "application/json")
							w.Header().Set("Retry-After", "3")
							w.WriteHeader(tt.status)
							_, err := fmt.Fprintf(w, `{"type": "error", "error": {"type": %q, "message": "failed"}}`, tt.errorType)
							assert.NoError(t, err)
						},
					),
				)
				t.Cleanup(server.Close)

				provider := NewProvider("test-key", WithBaseURL(server.URL), WithMaxRetries(0))

				_, err := provider.ChatCompletion(context.Background(), request())

				tt.check(t, err)
			},
		)
	}

	t.Run(
		"an overload inside a stream is an overload",
		func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(
				http.HandlerFunc(
					func(w http.ResponseWriter, _ *http.Request) {
						w.Header().Set("Content-Type", "text/event-stream")
						_, err := fmt.Fprint(
							w,
							"event: error\n"+
								`data: {"type": "error", "error": {"type": "overloaded_error", "message": "Overloaded"}}`+
								"\n\n",
						)
						assert.NoError(t, err)
					},
				),
			)
			t.Cleanup(server.Close)

			provider := NewProvider("test-key", WithBaseURL(server.URL), WithMaxRetries(0))

			stream, err := provider.ChatCompletionStream(context.Background(), request())
			require.NoError(t, err)

			defer func() { _ = stream.Close() }()

			assert.False(t, stream.Next())

			_, ok := errors.AsType[*llm.ErrOverloaded](stream.Err())
			assert.True(t, ok, "got %v", stream.Err())
		},
	)
}

func TestProvider_RetriesAnOverloadAfterMessageStart(t *testing.T) {
	t.Parallel()

	const (
		messageStart = "event: message_start\n" +
			`data: {"type": "message_start", "message": {"id": "msg_1", "type": "message", "role": "assistant", "model": "claude-test", "content": [], "stop_reason": null, "usage": {"input_tokens": 1, "output_tokens": 0}}}` + "\n\n"
		overloaded = "event: ping\ndata: {\"type\": \"ping\"}\n\n" +
			"event: error\n" +
			`data: {"type": "error", "error": {"type": "overloaded_error", "message": "Overloaded"}}` + "\n\n"
		answer = "event: content_block_start\n" +
			`data: {"type": "content_block_start", "index": 0, "content_block": {"type": "text", "text": ""}}` + "\n\n" +
			"event: content_block_delta\n" +
			`data: {"type": "content_block_delta", "index": 0, "delta": {"type": "text_delta", "text": "done"}}` + "\n\n" +
			"event: content_block_stop\n" +
			`data: {"type": "content_block_stop", "index": 0}` + "\n\n" +
			"event: message_delta\n" +
			`data: {"type": "message_delta", "delta": {"stop_reason": "end_turn"}, "usage": {"output_tokens": 1}}` + "\n\n" +
			"event: message_stop\n" +
			`data: {"type": "message_stop"}` + "\n\n"
	)

	var hits atomic.Int32

	// The API reports an overload after message_start, as it does in
	// production: the first stream fails, the second answers.
	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, _ *http.Request) {
				body := messageStart + overloaded
				if hits.Add(1) > 1 {
					body = messageStart + answer
				}

				w.Header().Set("Content-Type", "text/event-stream")
				_, err := fmt.Fprint(w, body)
				assert.NoError(t, err)
			},
		),
	)
	t.Cleanup(server.Close)

	maxTokens := 1024
	provider := llm.RetryProvider(
		NewProvider("test-key", WithBaseURL(server.URL), WithMaxRetries(0)),
		llm.RetryPolicy{InitialDelay: time.Millisecond},
	)

	stream, err := provider.ChatCompletionStream(
		context.Background(),
		&llm.ChatCompletionRequest{
			Model:     "claude-test",
			Messages:  []llm.Message{{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: "Hi"}}}},
			MaxTokens: &maxTokens,
		},
	)
	require.NoError(t, err)

	defer func() { _ = stream.Close() }()

	acc := llm.NewStreamAccumulator(stream)
	for acc.Next() {
	}

	require.NoError(t, acc.Err())
	assert.Equal(t, "done", acc.Response().Message.Text())
	assert.Equal(t, int32(2), hits.Load())
}

func TestProvider_ReplaysAssistantBlocksUnchanged(t *testing.T) {
	t.Parallel()

	// A turn with interleaved thinking, as current Claude models answer
	// when they call several tools.
	const turn = `[
		{"type": "thinking", "thinking": "I should search first.", "signature": "sig-1"},
		{"type": "tool_use", "id": "toolu_1", "name": "search", "input": {"q": "soc2"}},
		{"type": "thinking", "thinking": "Then read the policy.", "signature": "sig-2"},
		{"type": "redacted_thinking", "data": "encrypted"},
		{"type": "text", "text": "Reading the policy."},
		{"type": "tool_use", "id": "toolu_2", "name": "fetch", "input": {"url": "https://example.com"}}
	]`

	for _, streaming := range []bool{false, true} {
		t.Run(
			fmt.Sprintf("streaming=%t", streaming),
			func(t *testing.T) {
				t.Parallel()

				var replayed json.RawMessage

				server := httptest.NewServer(
					http.HandlerFunc(
						func(w http.ResponseWriter, r *http.Request) {
							var body struct {
								Stream   bool `json:"stream"`
								Messages []struct {
									Content json.RawMessage `json:"content"`
								} `json:"messages"`
							}
							assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))

							if len(body.Messages) > 1 {
								replayed = body.Messages[1].Content
							}

							if body.Stream {
								w.Header().Set("Content-Type", "text/event-stream")
								_, err := fmt.Fprint(w, sseTurn(t, turn))
								assert.NoError(t, err)

								return
							}

							w.Header().Set("Content-Type", "application/json")
							_, err := fmt.Fprintf(
								w,
								`{"id": "msg_1", "type": "message", "role": "assistant", "model": "claude-test", "content": %s, "stop_reason": "tool_use", "usage": {"input_tokens": 1, "output_tokens": 1}}`,
								turn,
							)
							assert.NoError(t, err)
						},
					),
				)
				t.Cleanup(server.Close)

				provider := NewProvider("test-key", WithBaseURL(server.URL), WithMaxRetries(0))
				maxTokens := 1024
				user := llm.Message{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: "Check our SOC 2 policy"}}}
				req := &llm.ChatCompletionRequest{Model: "claude-test", Messages: []llm.Message{user}, MaxTokens: &maxTokens}

				var answer llm.Message

				if streaming {
					stream, err := provider.ChatCompletionStream(context.Background(), req)
					require.NoError(t, err)

					acc := llm.NewStreamAccumulator(stream)
					for acc.Next() {
					}

					require.NoError(t, acc.Err())
					require.NoError(t, stream.Close())

					answer = acc.Response().Message
				} else {
					resp, err := provider.ChatCompletion(context.Background(), req)
					require.NoError(t, err)

					answer = resp.Message
				}

				// A checkpoint stores the turn as JSON between the calls.
				data, err := json.Marshal(answer)
				require.NoError(t, err)

				var restored llm.Message
				require.NoError(t, json.Unmarshal(data, &restored))

				req.Messages = []llm.Message{
					user,
					restored,
					{Role: llm.RoleTool, ToolCallID: "toolu_1", Parts: []llm.Part{llm.TextPart{Text: "found"}}},
					{Role: llm.RoleTool, ToolCallID: "toolu_2", Parts: []llm.Part{llm.TextPart{Text: "policy"}}},
				}

				_, err = provider.ChatCompletion(context.Background(), req)
				require.NoError(t, err)

				assert.JSONEq(t, turn, string(replayed))
			},
		)
	}
}

// sseTurn streams the content blocks of turn as the Messages API does.
func sseTurn(t *testing.T, turn string) string {
	t.Helper()

	var blocks []map[string]any
	require.NoError(t, json.Unmarshal([]byte(turn), &blocks))

	var b strings.Builder

	event := func(name string, data any) {
		encoded, err := json.Marshal(data)
		require.NoError(t, err)

		fmt.Fprintf(&b, "event: %s\ndata: %s\n\n", name, encoded)
	}

	delta := func(index int, delta map[string]any) {
		event("content_block_delta", map[string]any{"type": "content_block_delta", "index": index, "delta": delta})
	}

	event(
		"message_start",
		map[string]any{
			"type": "message_start",
			"message": map[string]any{
				"id": "msg_1", "type": "message", "role": "assistant", "model": "claude-test",
				"content": []any{}, "usage": map[string]any{"input_tokens": 1, "output_tokens": 0},
			},
		},
	)

	for i, block := range blocks {
		start := map[string]any{"type": block["type"]}

		switch block["type"] {
		case "thinking":
			start["thinking"], start["signature"] = "", ""
		case "redacted_thinking":
			start["data"] = block["data"]
		case "text":
			start["text"] = ""
		case "tool_use":
			start["id"], start["name"], start["input"] = block["id"], block["name"], map[string]any{}
		}

		event("content_block_start", map[string]any{"type": "content_block_start", "index": i, "content_block": start})

		switch block["type"] {
		case "thinking":
			delta(i, map[string]any{"type": "thinking_delta", "thinking": block["thinking"]})
			delta(i, map[string]any{"type": "signature_delta", "signature": block["signature"]})
		case "text":
			delta(i, map[string]any{"type": "text_delta", "text": block["text"]})
		case "tool_use":
			input, err := json.Marshal(block["input"])
			require.NoError(t, err)

			delta(i, map[string]any{"type": "input_json_delta", "partial_json": string(input)})
		}

		event("content_block_stop", map[string]any{"type": "content_block_stop", "index": i})
	}

	event(
		"message_delta",
		map[string]any{"type": "message_delta", "delta": map[string]any{"stop_reason": "tool_use"}, "usage": map[string]any{"output_tokens": 1}},
	)
	event("message_stop", map[string]any{"type": "message_stop"})

	return b.String()
}
