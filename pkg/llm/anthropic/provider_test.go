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
	"bytes"
	"cmp"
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
	"go.gearno.de/kit/log"
	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.probo.inc/probo/pkg/llm"
	"go.probo.inc/probo/pkg/llm/internal/claude"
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

			got, ok := claude.ResolveThinkingBudget(tt.maxTokens, tt.thinking)

			assert.Equal(t, tt.wantOK, ok)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestBuildParams_RequiresMaxTokens(t *testing.T) {
	t.Parallel()

	_, _, err := buildParams(&llm.ChatCompletionRequest{Model: "claude-test"})

	require.ErrorContains(t, err, "MaxTokens is required")

	_, overflow := errors.AsType[*llm.ErrContextLength](err)
	assert.False(t, overflow, "a missing MaxTokens is not an overflow")
}

func TestBuildParamsNormalizesThinkingBudget(t *testing.T) {
	t.Parallel()

	maxTokens := 32768
	params, _, err := buildParams(&llm.ChatCompletionRequest{
		Model: "claude-sonnet-4-5",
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
	params, _, err := buildParams(&llm.ChatCompletionRequest{
		Model: "claude-sonnet-4-5",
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
		false,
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

// callModes sends a request blocking and streamed, the two ways a
// caller reaches the API.
var callModes = []struct {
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

func TestProvider_SendsProviderOptions(t *testing.T) {
	t.Parallel()

	for _, tt := range callModes {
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

	isContextLength := func(want bool) func(t *testing.T, err error) {
		return func(t *testing.T, err error) {
			require.Error(t, err)

			_, ok := errors.AsType[*llm.ErrContextLength](err)
			assert.Equal(t, want, ok, "got %v", err)
		}
	}

	tests := []struct {
		name      string
		status    int
		errorType string
		message   string
		check     func(t *testing.T, err error)
	}{
		{
			name:      "a prompt over the context window",
			status:    http.StatusBadRequest,
			errorType: "invalid_request_error",
			message:   "prompt is too long: 1048577 tokens > 1000000 maximum",
			check:     isContextLength(true),
		},
		{
			name:      "another invalid request",
			status:    http.StatusBadRequest,
			errorType: "invalid_request_error",
			message:   "max_tokens: 2000000 > 128000, which is the maximum allowed number of output tokens",
			check:     isContextLength(false),
		},
		{
			name:      "a body over the byte limit",
			status:    http.StatusRequestEntityTooLarge,
			errorType: "request_too_large",
			message:   "Request exceeds the maximum allowed number of bytes.",
			check:     isContextLength(false),
		},
		{
			name:      "thinking bound to a different conversation",
			status:    http.StatusBadRequest,
			errorType: "invalid_request_error",
			message:   "messages.1.content.0: Invalid `signature` in `thinking` block. The block is bound to a different conversation. Remove the block, or set `thinking.block_binding.prefix_mismatch_behavior` to \"drop_block\". The `system` prompt differs from the one this block was created with.",
			check: func(t *testing.T, err error) {
				_, ok := errors.AsType[*llm.ErrThinkingBinding](err)
				assert.True(t, ok, "got %v", err)

				_, ok = errors.AsType[*anthropic.Error](err)
				assert.True(t, ok, "got %v", err)
			},
		},
		{
			name:      "a corrupted thinking signature",
			status:    http.StatusBadRequest,
			errorType: "invalid_request_error",
			message:   "messages.1.content.0: Invalid `signature` in `thinking` block",
			check: func(t *testing.T, err error) {
				require.Error(t, err)

				_, ok := errors.AsType[*llm.ErrThinkingBinding](err)
				assert.False(t, ok, "got %v", err)
			},
		},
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
		for _, mode := range callModes {
			t.Run(
				tt.name+"/"+mode.name,
				func(t *testing.T) {
					t.Parallel()

					server := httptest.NewServer(
						http.HandlerFunc(
							func(w http.ResponseWriter, _ *http.Request) {
								w.Header().Set("Content-Type", "application/json")
								w.Header().Set("Retry-After", "3")
								w.WriteHeader(tt.status)
								_, err := fmt.Fprintf(w, `{"type": "error", "error": {"type": %q, "message": %q}}`, tt.errorType, cmp.Or(tt.message, "failed"))
								assert.NoError(t, err)
							},
						),
					)
					t.Cleanup(server.Close)

					provider := NewProvider("test-key", WithBaseURL(server.URL), WithMaxRetries(0))

					tt.check(t, mode.call(provider, request()))
				},
			)
		}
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

func TestProvider_StreamsToolCallsByBlock(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		sse  string
		want []string
	}{
		{
			name: "a call without input gets {}, as in the blocking answer",
			sse: sseTurn(t, `[
				{"type": "tool_use", "id": "toolu_1", "name": "get_policy", "input": {}},
				{"type": "tool_use", "id": "toolu_2", "name": "search", "input": {"q": "soc2"}},
				{"type": "tool_use", "id": "toolu_3", "name": "get_policy", "input": {}}
			]`),
			want: []string{"toolu_1 get_policy {}", `toolu_2 search {"q":"soc2"}`, "toolu_3 get_policy {}"},
		},
		{
			// The Messages API may interleave the deltas and stops of
			// open blocks.
			name: "a text block stopping inside a call",
			sse: `event: message_start
data: {"type":"message_start","message":{"id":"msg_1","type":"message","role":"assistant","model":"claude-test","content":[],"usage":{"input_tokens":1,"output_tokens":0}}}

event: content_block_start
data: {"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}

event: content_block_delta
data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Listing."}}

event: content_block_start
data: {"type":"content_block_start","index":1,"content_block":{"type":"tool_use","id":"toolu_1","name":"list","input":{}}}

event: content_block_stop
data: {"type":"content_block_stop","index":0}

event: content_block_delta
data: {"type":"content_block_delta","index":1,"delta":{"type":"input_json_delta","partial_json":"{\"limit\":1}"}}

event: content_block_stop
data: {"type":"content_block_stop","index":1}

event: message_delta
data: {"type":"message_delta","delta":{"stop_reason":"tool_use"},"usage":{"output_tokens":1}}

event: message_stop
data: {"type":"message_stop"}

`,
			want: []string{`toolu_1 list {"limit":1}`},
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
							w.Header().Set("Content-Type", "text/event-stream")
							_, err := fmt.Fprint(w, tt.sse)
							assert.NoError(t, err)
						},
					),
				)
				t.Cleanup(server.Close)

				provider := NewProvider("test-key", WithBaseURL(server.URL), WithMaxRetries(0))
				maxTokens := 1024
				stream, err := provider.ChatCompletionStream(
					context.Background(),
					&llm.ChatCompletionRequest{
						Model:     "claude-test",
						Messages:  []llm.Message{{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: "Check the policy"}}}},
						MaxTokens: &maxTokens,
					},
				)
				require.NoError(t, err)

				acc := llm.NewStreamAccumulator(stream)
				for acc.Next() {
				}

				require.NoError(t, acc.Err())
				require.NoError(t, stream.Close())

				var calls []string
				for _, call := range acc.Response().Message.ToolCalls {
					calls = append(calls, call.ID+" "+call.Function.Name+" "+call.Function.Arguments)
				}

				assert.Equal(t, tt.want, calls)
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
		case "server_tool_use":
			// The start has no input, as in Anthropic's documented stream.
			start["id"], start["name"] = block["id"], block["name"]
		case "tool_search_tool_result":
			// The block arrives whole.
			start = block
		}

		event("content_block_start", map[string]any{"type": "content_block_start", "index": i, "content_block": start})

		switch block["type"] {
		case "thinking":
			delta(i, map[string]any{"type": "thinking_delta", "thinking": block["thinking"]})
			delta(i, map[string]any{"type": "signature_delta", "signature": block["signature"]})
		case "text":
			delta(i, map[string]any{"type": "text_delta", "text": block["text"]})
		case "tool_use", "server_tool_use":
			input, err := json.Marshal(block["input"])
			require.NoError(t, err)

			// A call without input streams one empty delta.
			if string(input) == "{}" {
				input = nil
			}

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

func TestBuildParamsFitsTheModel(t *testing.T) {
	t.Parallel()

	adaptive := map[string]any{"type": "adaptive"}

	tests := []struct {
		name        string
		model       string
		temperature *float64
		topP        *float64
		thinking    *llm.ThinkingConfig
		effort      llm.Effort
		format      *llm.ResponseFormat
		want        map[string]any
		wantChanges []string
	}{
		{
			name:        "a current model thinks adaptively at its default effort",
			model:       "claude-opus-5-5",
			thinking:    &llm.ThinkingConfig{Enabled: true, BudgetTokens: 4000},
			want:        map[string]any{"thinking": adaptive},
			wantChanges: []string{"replaced the thinking budget with adaptive thinking"},
		},
		{
			name:     "the request's effort steers adaptive thinking",
			model:    "claude-opus-5-5",
			thinking: &llm.ThinkingConfig{Enabled: true, BudgetTokens: 40000},
			effort:   llm.EffortLow,
			want: map[string]any{
				"thinking":      adaptive,
				"output_config": map[string]any{"effort": "low"},
			},
			wantChanges: []string{"replaced the thinking budget with adaptive thinking"},
		},
		{
			name:        "a name that is not a Claude model keeps sampling, budget and effort as set",
			model:       "my-proxy-alias",
			temperature: new(0.1),
			effort:      llm.EffortXHigh,
			want: map[string]any{
				"temperature":   0.1,
				"output_config": map[string]any{"effort": "xhigh"},
			},
		},
		{
			name:     "a name that is not a Claude model thinks only with a budget, as before",
			model:    "my-proxy-alias",
			thinking: &llm.ThinkingConfig{Enabled: true},
			want:     map[string]any{},
			wantChanges: []string{
				"dropped thinking, which the model takes only with a budget that fits in max_tokens",
			},
		},
		{
			name:     "an @-dated Claude 4 ID is an older model",
			model:    "claude-sonnet-4@20250514",
			thinking: &llm.ThinkingConfig{Enabled: true, BudgetTokens: 4000},
			effort:   llm.EffortLow,
			want: map[string]any{
				"thinking": map[string]any{"type": "enabled", "budget_tokens": float64(4000)},
			},
			wantChanges: []string{"dropped low effort, which the model does not take"},
		},
		{
			name:     "a bare Claude Opus 4 ID is an older model",
			model:    "claude-opus-4",
			thinking: &llm.ThinkingConfig{Enabled: true, BudgetTokens: 4000},
			want: map[string]any{
				"thinking": map[string]any{"type": "enabled", "budget_tokens": float64(4000)},
			},
		},
		{
			name:     "a provider prefix and dotted version do not hide an older model",
			model:    "anthropic/claude-sonnet-4.5",
			thinking: &llm.ThinkingConfig{Enabled: true, BudgetTokens: 4000, Display: llm.ThinkingDisplayOmitted},
			want: map[string]any{
				"thinking": map[string]any{"type": "enabled", "budget_tokens": float64(4000), "display": "omitted"},
			},
		},
		{
			name:        "a current model drops sampling parameters",
			model:       "claude-sonnet-5-5",
			temperature: new(0.1),
			topP:        new(0.9),
			want:        map[string]any{},
			wantChanges: []string{
				"dropped temperature, which the model rejects",
				"dropped top_p, which the model rejects",
			},
		},
		{
			name:     "an unknown model is taken to be a current one",
			model:    "claude-fable-9",
			thinking: &llm.ThinkingConfig{Enabled: true, Display: llm.ThinkingDisplaySummarized},
			want: map[string]any{
				"thinking": map[string]any{"type": "adaptive", "display": "summarized"},
			},
		},
		{
			name:        "Claude 4.6 keeps the budget and drops sampling with thinking",
			model:       "claude-opus-4-6",
			temperature: new(0.1),
			thinking:    &llm.ThinkingConfig{Enabled: true, BudgetTokens: 4000},
			effort:      llm.EffortXHigh,
			want: map[string]any{
				"thinking":      map[string]any{"type": "enabled", "budget_tokens": float64(4000)},
				"output_config": map[string]any{"effort": "high"},
			},
			wantChanges: []string{
				"dropped temperature, which the model rejects with thinking",
				"lowered xhigh effort to high, the highest the model takes",
			},
		},
		{
			name:        "Claude 4.6 keeps sampling without thinking",
			model:       "claude-sonnet-4-6",
			temperature: new(0.1),
			topP:        new(0.9),
			want:        map[string]any{"temperature": 0.1, "top_p": 0.9},
		},
		{
			name:     "Claude 4.6 thinks adaptively without a budget",
			model:    "claude-sonnet-4-6",
			thinking: &llm.ThinkingConfig{Enabled: true},
			want:     map[string]any{"thinking": adaptive},
		},
		{
			name:     "an older model keeps the budget and drops effort",
			model:    "claude-haiku-4-5-20251001",
			thinking: &llm.ThinkingConfig{Enabled: true, BudgetTokens: 2048},
			effort:   llm.EffortMedium,
			want: map[string]any{
				"thinking": map[string]any{"type": "enabled", "budget_tokens": float64(2048)},
			},
			wantChanges: []string{"dropped medium effort, which the model does not take"},
		},
		{
			name:     "Opus 4.5 keeps the budget and lowers effort to high",
			model:    "claude-opus-4-5-20251101",
			thinking: &llm.ThinkingConfig{Enabled: true, BudgetTokens: 4000},
			effort:   llm.EffortMax,
			want: map[string]any{
				"thinking":      map[string]any{"type": "enabled", "budget_tokens": float64(4000)},
				"output_config": map[string]any{"effort": "high"},
			},
			wantChanges: []string{"lowered max effort to high, the highest the model takes"},
		},
		{
			name:     "a dated Claude 4.1 model keeps the budget and drops effort",
			model:    "claude-opus-4-1-20250805",
			thinking: &llm.ThinkingConfig{Enabled: true, BudgetTokens: 4000},
			effort:   llm.EffortLow,
			want: map[string]any{
				"thinking": map[string]any{"type": "enabled", "budget_tokens": float64(4000)},
			},
			wantChanges: []string{"dropped low effort, which the model does not take"},
		},
		{
			name:        "an older model without a budget does not think",
			model:       "claude-sonnet-4-5",
			thinking:    &llm.ThinkingConfig{Enabled: true},
			want:        map[string]any{},
			wantChanges: []string{"dropped thinking, which the model takes only with a budget that fits in max_tokens"},
		},
		{
			name:   "effort and an output format share the output config",
			model:  "claude-opus-5-5",
			effort: llm.EffortLow,
			format: &llm.ResponseFormat{
				Type:       llm.ResponseFormatJSONSchema,
				JSONSchema: &llm.JSONSchema{Name: "answer", Schema: json.RawMessage(`{"type":"object"}`)},
			},
			want: map[string]any{
				"output_config": map[string]any{
					"effort": "low",
					"format": map[string]any{"type": "json_schema", "schema": map[string]any{"type": "object"}},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			params, changes, err := buildParams(&llm.ChatCompletionRequest{
				Model:          tt.model,
				Messages:       []llm.Message{{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: "Hi"}}}},
				MaxTokens:      new(16000),
				Temperature:    tt.temperature,
				TopP:           tt.topP,
				Thinking:       tt.thinking,
				Effort:         tt.effort,
				ResponseFormat: tt.format,
			})
			require.NoError(t, err)

			data, err := json.Marshal(params)
			require.NoError(t, err)

			var body map[string]any
			require.NoError(t, json.Unmarshal(data, &body))

			for _, key := range []string{"temperature", "top_p", "thinking", "output_config"} {
				assert.Equal(t, tt.want[key], body[key], key)
			}

			assert.Equal(t, tt.wantChanges, changes)
		})
	}
}

func TestProvider_LogsEachChangeOnce(t *testing.T) {
	t.Parallel()

	var bodies []map[string]any

	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				var body map[string]any
				assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))

				bodies = append(bodies, body)

				w.Header().Set("Content-Type", "application/json")
				_, err := fmt.Fprint(w, `{"id": "msg_1", "type": "message", "role": "assistant", "model": "claude-opus-5-5", "content": [{"type": "text", "text": "ok"}], "stop_reason": "end_turn", "usage": {"input_tokens": 1, "output_tokens": 1}}`)
				assert.NoError(t, err)
			},
		),
	)
	t.Cleanup(server.Close)

	var logs bytes.Buffer

	provider := NewProvider(
		"test-key",
		WithBaseURL(server.URL),
		WithMaxRetries(0),
		WithLogger(log.NewLogger(log.WithOutput(&logs))),
	)

	for range 2 {
		_, err := provider.ChatCompletion(
			context.Background(),
			&llm.ChatCompletionRequest{
				Model:       "claude-opus-5-5",
				Messages:    []llm.Message{{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: "Hi"}}}},
				MaxTokens:   new(1024),
				Temperature: new(0.1),
			},
		)
		require.NoError(t, err)
	}

	require.Len(t, bodies, 2)
	assert.NotContains(t, bodies[1], "temperature")
	assert.Equal(t, 1, strings.Count(logs.String(), "dropped temperature"))
}

func TestBuildParams_SetsAutoCache(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		autoCache *llm.CacheHint
		want      any
	}{
		{name: "no hint leaves caching off", autoCache: nil, want: nil},
		{name: "an empty hint keeps the default TTL", autoCache: &llm.CacheHint{}, want: map[string]any{"type": "ephemeral"}},
		{
			name:      "a TTL is sent",
			autoCache: &llm.CacheHint{TTL: llm.CacheTTL1h},
			want:      map[string]any{"type": "ephemeral", "ttl": "1h"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			params, _, err := buildParams(&llm.ChatCompletionRequest{
				Model:     "claude-opus-5-5",
				Messages:  []llm.Message{{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: "Hi"}}}},
				MaxTokens: new(1024),
				AutoCache: tt.autoCache,
			})
			require.NoError(t, err)

			data, err := json.Marshal(params)
			require.NoError(t, err)

			var body map[string]any
			require.NoError(t, json.Unmarshal(data, &body))

			assert.Equal(t, tt.want, body["cache_control"])
		})
	}
}

func TestBuildTools_EncodesASchemaTheSameWayEachTime(t *testing.T) {
	t.Parallel()

	tools := []llm.Tool{{
		Name: "search",
		Parameters: json.RawMessage(`{
			"title": "Search",
			"description": "Search input",
			"additionalProperties": false,
			"$schema": "https://json-schema.org/draft/2020-12/schema",
			"$defs": {"filter": {"type": "string"}},
			"properties": {"query": {"type": "string"}},
			"required": ["query"]
		}`),
	}}

	want := `[{"input_schema":{"$defs":{"filter":{"type":"string"}},` +
		`"$schema":"https://json-schema.org/draft/2020-12/schema","additionalProperties":false,` +
		`"description":"Search input","properties":{"query":{"type":"string"}},"required":["query"],` +
		`"title":"Search","type":"object"},"name":"search","description":""}]`

	for range 20 {
		data, err := json.Marshal(buildTools(tools))
		require.NoError(t, err)
		assert.Equal(t, want, string(data))
	}
}

func TestBuildTools_SendsAnObjectSchemaForAToolWithoutOne(t *testing.T) {
	t.Parallel()

	for _, params := range []json.RawMessage{nil, json.RawMessage(`null`)} {
		data, err := json.Marshal(buildTools([]llm.Tool{{Name: "ping", Parameters: params}}))
		require.NoError(t, err)
		assert.JSONEq(t, `[{"input_schema":{"type":"object"},"name":"ping","description":""}]`, string(data), string(params))
	}
}

func TestMapResponse_CountsCachedInput(t *testing.T) {
	t.Parallel()

	var msg anthropic.Message
	require.NoError(
		t,
		json.Unmarshal(
			[]byte(`{
				"id": "msg_1",
				"type": "message",
				"role": "assistant",
				"model": "claude-opus-5-5",
				"content": [{"type": "text", "text": "answer"}],
				"stop_reason": "end_turn",
				"usage": {"input_tokens": 5, "cache_creation_input_tokens": 100, "cache_read_input_tokens": 200, "output_tokens": 7}
			}`),
			&msg,
		),
	)

	assert.Equal(
		t,
		llm.Usage{InputTokens: 305, OutputTokens: 7, CacheReadInputTokens: 200, CacheWriteInputTokens: 100},
		mapResponse(&msg).Usage,
	)
}

func TestMapStreamEvent_KeepsUsageAcrossEvents(t *testing.T) {
	t.Parallel()

	const start = `{"type":"message_start","message":{"id":"msg_1","type":"message","role":"assistant",` +
		`"model":"claude-opus-5-5","content":[],` +
		`"usage":{"input_tokens":5,"cache_creation_input_tokens":100,"cache_read_input_tokens":200,"output_tokens":1}}}`

	tests := []struct {
		name  string
		delta string
		want  llm.Usage
	}{
		{
			name:  "a delta with only the output keeps the start's input",
			delta: `{"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":7}}`,
			want:  llm.Usage{InputTokens: 305, OutputTokens: 7, CacheReadInputTokens: 200, CacheWriteInputTokens: 100},
		},
		{
			name: "a delta repeating the totals does not add them again",
			delta: `{"type":"message_delta","delta":{"stop_reason":"end_turn"},` +
				`"usage":{"input_tokens":5,"cache_creation_input_tokens":100,"cache_read_input_tokens":200,"output_tokens":7}}`,
			want: llm.Usage{InputTokens: 305, OutputTokens: 7, CacheReadInputTokens: 200, CacheWriteInputTokens: 100},
		},
		{
			name: "a count the delta sets replaces the start's",
			delta: `{"type":"message_delta","delta":{"stop_reason":"end_turn"},` +
				`"usage":{"cache_read_input_tokens":0,"output_tokens":7}}`,
			want: llm.Usage{InputTokens: 105, OutputTokens: 7, CacheWriteInputTokens: 100},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			stream := &anthropicStream{}

			var event anthropic.MessageStreamEventUnion
			require.NoError(t, json.Unmarshal([]byte(start), &event))

			got, ok := stream.mapStreamEvent(&event)
			require.True(t, ok)
			assert.Equal(
				t,
				&llm.Usage{InputTokens: 305, OutputTokens: 1, CacheReadInputTokens: 200, CacheWriteInputTokens: 100},
				got.Usage,
			)

			event = anthropic.MessageStreamEventUnion{}
			require.NoError(t, json.Unmarshal([]byte(tt.delta), &event))

			got, ok = stream.mapStreamEvent(&event)
			require.True(t, ok)
			assert.Equal(t, &tt.want, got.Usage)
		})
	}
}

func TestBuildParams_PlacesSystemMessages(t *testing.T) {
	t.Parallel()

	system := func(text string) llm.Message {
		return llm.Message{Role: llm.RoleSystem, Parts: []llm.Part{llm.TextPart{Text: text}}}
	}
	user := func(text string) llm.Message {
		return llm.Message{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: text}}}
	}
	assistant := func(text string) llm.Message {
		return llm.Message{Role: llm.RoleAssistant, Parts: []llm.Part{llm.TextPart{Text: text}}}
	}
	call := llm.Message{
		Role:      llm.RoleAssistant,
		ToolCalls: []llm.ToolCall{{ID: "toolu_1", Function: llm.FunctionCall{Name: "search", Arguments: "{}"}}},
	}
	result := llm.Message{Role: llm.RoleTool, ToolCallID: "toolu_1", Parts: []llm.Part{llm.TextPart{Text: "found"}}}
	reminder := func(text string) string { return "user: " + llm.SystemReminder(text) }

	tests := []struct {
		name       string
		model      string
		messages   []llm.Message
		wantSystem []string
		wantTurns  []string
	}{
		{
			name:       "the system messages before any other make the prompt",
			messages:   []llm.Message{system("Be brief."), system(" "), system("Today is Monday."), user("Hi")},
			wantSystem: []string{"Be brief.", "Today is Monday."},
			wantTurns:  []string{"user: Hi"},
		},
		{
			name:       "a later one is a system turn at the end",
			messages:   []llm.Message{system("Be brief."), user("Hi"), system("Alice is speaking.")},
			wantSystem: []string{"Be brief."},
			wantTurns:  []string{"user: Hi", "system: Alice is speaking."},
		},
		{
			name:      "a later one is a system turn before an assistant turn",
			messages:  []llm.Message{user("Hi"), system("Alice is speaking."), assistant("Hello"), user("Bye")},
			wantTurns: []string{"user: Hi", "system: Alice is speaking.", "assistant: Hello", "user: Bye"},
		},
		{
			name:      "consecutive ones make one turn",
			messages:  []llm.Message{user("Hi"), system("Alice is speaking."), system("Skill loaded.")},
			wantTurns: []string{"user: Hi", "system: Alice is speaking. | Skill loaded."},
		},
		{
			name:      "one after an assistant turn is user text",
			messages:  []llm.Message{user("Hi"), assistant("Hello"), system("Bob is speaking."), user("Yo")},
			wantTurns: []string{"user: Hi", "assistant: Hello", reminder("Bob is speaking."), "user: Yo"},
		},
		{
			name:      "one before a user turn is user text",
			messages:  []llm.Message{user("Hi"), system("Bob is speaking."), user("Yo")},
			wantTurns: []string{"user: Hi", reminder("Bob is speaking."), "user: Yo"},
		},
		{
			name:      "one between a tool call and its result goes after the result",
			messages:  []llm.Message{user("Hi"), call, system("Skill loaded."), result, assistant("Done")},
			wantTurns: []string{"user: Hi", "assistant: tool_use toolu_1", "user: tool_result toolu_1", "system: Skill loaded.", "assistant: Done"},
		},
		{
			name:      "an empty one is left out",
			messages:  []llm.Message{user("Hi"), system("")},
			wantTurns: []string{"user: Hi"},
		},
		{
			name:      "a blank one is left out",
			messages:  []llm.Message{user("Hi"), system("  \n")},
			wantTurns: []string{"user: Hi"},
		},
		{
			name:      "a model without system turns gets user text",
			model:     "claude-sonnet-5",
			messages:  []llm.Message{user("Hi"), system("Alice is speaking.")},
			wantTurns: []string{"user: Hi", reminder("Alice is speaking.")},
		},
		{
			name:      "a name that is not a Claude model gets user text",
			model:     "my-proxy-alias",
			messages:  []llm.Message{user("Hi"), system("Alice is speaking.")},
			wantTurns: []string{"user: Hi", reminder("Alice is speaking.")},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			model := tt.model
			if model == "" {
				model = "claude-opus-5-5"
			}

			params, _, err := buildParams(&llm.ChatCompletionRequest{Model: model, Messages: tt.messages, MaxTokens: new(1024)})
			require.NoError(t, err)

			data, err := json.Marshal(params)
			require.NoError(t, err)

			var body struct {
				System []struct {
					Text string `json:"text"`
				} `json:"system"`
				Messages []struct {
					Role    string `json:"role"`
					Content []struct {
						Type      string `json:"type"`
						Text      string `json:"text"`
						ID        string `json:"id"`
						ToolUseID string `json:"tool_use_id"`
					} `json:"content"`
				} `json:"messages"`
			}
			require.NoError(t, json.Unmarshal(data, &body))

			var gotSystem []string
			for _, b := range body.System {
				gotSystem = append(gotSystem, b.Text)
			}

			var gotTurns []string

			for _, m := range body.Messages {
				var blocks []string

				for _, c := range m.Content {
					switch c.Type {
					case "tool_use":
						blocks = append(blocks, "tool_use "+c.ID)
					case "tool_result":
						blocks = append(blocks, "tool_result "+c.ToolUseID)
					default:
						blocks = append(blocks, c.Text)
					}
				}

				gotTurns = append(gotTurns, m.Role+": "+strings.Join(blocks, " | "))
			}

			assert.Equal(t, tt.wantSystem, gotSystem)
			assert.Equal(t, tt.wantTurns, gotTurns)
		})
	}
}

func TestProfileFor_SystemTurns(t *testing.T) {
	t.Parallel()

	for model, want := range map[string]bool{
		"claude-opus-5-5":            true,
		"claude-opus-4-8":            true,
		"claude-fable-5-2":           true,
		"claude-sonnet-5-5":          true,
		"claude-haiku-5-5":           true,
		"us.anthropic.claude-opus-5": true,
		"claude-sonnet-5":            false,
		"claude-sonnet-5-20260415":   false,
		"claude-sonnet-5@20260415":   false,
		"claude-opus-4-7":            false,
		"claude-mythos-preview":      false,
		"claude-mythos-5":            true,
		"claude-opus-4-6":            false,
		"claude-sonnet-4-5":          false,
		"claude-haiku-4-5":           false,
		"my-proxy-alias":             false,
	} {
		assert.Equal(t, want, claude.ProfileFor(model).SystemTurns, model)
	}
}

func TestMapStopReason(t *testing.T) {
	t.Parallel()

	for reason, want := range map[anthropic.StopReason]llm.FinishReason{
		"end_turn":                      llm.FinishReasonStop,
		"stop_sequence":                 llm.FinishReasonStop,
		"":                              "",
		"max_tokens":                    llm.FinishReasonLength,
		"tool_use":                      llm.FinishReasonToolCalls,
		"refusal":                       llm.FinishReasonRefusal,
		"pause_turn":                    llm.FinishReasonPaused,
		"model_context_window_exceeded": llm.FinishReasonContextExceeded,
		"a_new_reason":                  "a_new_reason",
	} {
		assert.Equal(t, want, mapStopReason(reason), reason)
	}
}

func TestMapResponse_KeepsRefusalDetails(t *testing.T) {
	t.Parallel()

	var msg anthropic.Message
	require.NoError(
		t,
		json.Unmarshal(
			[]byte(`{
				"id": "msg_1",
				"type": "message",
				"role": "assistant",
				"model": "claude-opus-5-5",
				"content": [{"type": "text", "text": "Here is how to"}],
				"stop_reason": "refusal",
				"stop_details": {"type": "refusal", "category": "cyber", "explanation": "This could enable cyber harm."},
				"usage": {"input_tokens": 5, "output_tokens": 4}
			}`),
			&msg,
		),
	)

	resp := mapResponse(&msg)
	assert.Equal(t, llm.FinishReasonRefusal, resp.FinishReason)
	assert.Equal(t, &llm.StopDetails{Category: "cyber", Explanation: "This could enable cyber harm."}, resp.StopDetails)
}

func TestMapStreamEvent_KeepsRefusalDetails(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		delta string
		want  *llm.StopDetails
	}{
		{
			name: "a refusal carries its details",
			delta: `{"type":"message_delta","delta":{"stop_reason":"refusal",` +
				`"stop_details":{"type":"refusal","category":"bio","explanation":null}},"usage":{"output_tokens":0}}`,
			want: &llm.StopDetails{Category: "bio"},
		},
		{
			name:  "a refusal without details still has them",
			delta: `{"type":"message_delta","delta":{"stop_reason":"refusal","stop_details":null},"usage":{"output_tokens":0}}`,
			want:  &llm.StopDetails{},
		},
		{
			name:  "an answer has none",
			delta: `{"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":7}}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var event anthropic.MessageStreamEventUnion
			require.NoError(t, json.Unmarshal([]byte(tt.delta), &event))

			got, ok := (&anthropicStream{}).mapStreamEvent(&event)
			require.True(t, ok)
			assert.Equal(t, tt.want, got.StopDetails)
		})
	}
}

func TestProvider_ReplaysToolSearchBlocksUnchanged(t *testing.T) {
	t.Parallel()

	const turn = `[
		{"type": "thinking", "thinking": "I need a vendor tool.", "signature": "sig-1"},
		{"type": "server_tool_use", "id": "srvtoolu_1", "name": "tool_search_tool_regex", "input": {"pattern": "third.?party", "limit": 3}},
		{"type": "tool_search_tool_result", "tool_use_id": "srvtoolu_1", "content": {"type": "tool_search_tool_search_result", "tool_references": [{"type": "tool_reference", "tool_name": "listThirdParties"}]}},
		{"type": "text", "text": "Found it."},
		{"type": "tool_use", "id": "toolu_1", "name": "listThirdParties", "input": {"first": 5}}
	]`

	for _, streaming := range []bool{false, true} {
		t.Run(
			fmt.Sprintf("streaming=%t", streaming),
			func(t *testing.T) {
				t.Parallel()

				var bodies []map[string]json.RawMessage

				server := httptest.NewServer(
					http.HandlerFunc(
						func(w http.ResponseWriter, r *http.Request) {
							var body map[string]json.RawMessage
							assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
							bodies = append(bodies, body)

							if string(body["stream"]) == "true" {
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
				user := llm.Message{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: "List our vendors"}}}
				req := &llm.ChatCompletionRequest{
					Model:     "claude-test",
					Messages:  []llm.Message{user},
					MaxTokens: &maxTokens,
					Tools: []llm.Tool{
						{Name: "search", Parameters: json.RawMessage(`{"type":"object"}`)},
						{Name: "listThirdParties", Parameters: json.RawMessage(`{"type":"object"}`), DeferLoading: true},
					},
				}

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

				// The search is not a call of ours.
				require.Len(t, answer.ToolCalls, 1)
				assert.Equal(t, "toolu_1", answer.ToolCalls[0].ID)
				assert.JSONEq(t, `{"first": 5}`, answer.ToolCalls[0].Function.Arguments)

				data, err := json.Marshal(answer)
				require.NoError(t, err)

				var restored llm.Message
				require.NoError(t, json.Unmarshal(data, &restored))

				req.Messages = []llm.Message{
					user,
					restored,
					{Role: llm.RoleTool, ToolCallID: "toolu_1", Parts: []llm.Part{llm.TextPart{Text: "[]"}}},
				}

				_, err = provider.ChatCompletion(context.Background(), req)
				require.NoError(t, err)
				require.Len(t, bodies, 2)

				var messages []struct {
					Content json.RawMessage `json:"content"`
				}
				require.NoError(t, json.Unmarshal(bodies[1]["messages"], &messages))
				assert.JSONEq(t, turn, string(messages[1].Content))
				assert.JSONEq(t, string(bodies[0]["tools"]), string(bodies[1]["tools"]))
				assert.JSONEq(
					t,
					`[{"name":"search","description":"","input_schema":{"type":"object"}},
					  {"name":"listThirdParties","description":"","input_schema":{"type":"object"},"defer_loading":true},
					  {"type":"tool_search_tool_regex_20251119","name":"tool_search_tool_regex"}]`,
					string(bodies[1]["tools"]),
				)
			},
		)
	}
}

func TestBuildTools_DeclaresToolSearchOnlyWithADeferredTool(t *testing.T) {
	t.Parallel()

	data, err := json.Marshal(buildTools([]llm.Tool{{Name: "a"}}))
	require.NoError(t, err)
	assert.NotContains(t, string(data), "tool_search")
	assert.NotContains(t, string(data), "defer_loading")
}

func TestBuildMessages_SkipsAnotherProvidersOpaquePart(t *testing.T) {
	t.Parallel()

	params := buildMessages(
		[]llm.Message{
			{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: "hi"}}},
			{Role: llm.RoleAssistant, Parts: []llm.Part{llm.OpaquePart{Provider: "openai", Raw: json.RawMessage(`{"type":"x"}`)}, llm.TextPart{Text: "ok"}}},
		},
		false,
	)

	data, err := json.Marshal(params[1].Content)
	require.NoError(t, err)
	assert.JSONEq(t, `[{"type":"text","text":"ok"}]`, string(data))
}

func TestBuildMessages_MarksFailedToolResults(t *testing.T) {
	t.Parallel()

	messages := []llm.Message{
		{
			Role: llm.RoleAssistant,
			ToolCalls: []llm.ToolCall{
				{ID: "t1", Function: llm.FunctionCall{Name: "search", Arguments: "{}"}},
				{ID: "t2", Function: llm.FunctionCall{Name: "search", Arguments: "{}"}},
			},
		},
		{Role: llm.RoleTool, ToolCallID: "t1", Parts: []llm.Part{llm.TextPart{Text: "found"}}},
		{Role: llm.RoleTool, ToolCallID: "t2", Parts: []llm.Part{llm.TextPart{Text: "Error: timeout"}}, IsError: true},
	}

	data, err := json.Marshal(buildMessages(messages, true)[1:])
	require.NoError(t, err)
	assert.JSONEq(
		t,
		`[
			{"role":"user","content":[{"type":"tool_result","tool_use_id":"t1","is_error":false,"content":[{"type":"text","text":"found"}]}]},
			{"role":"user","content":[{"type":"tool_result","tool_use_id":"t2","is_error":true,"content":[{"type":"text","text":"Error: timeout"}]}]}
		]`,
		string(data),
	)
}

// Not parallel: it sets an environment variable and the global tracer
// provider, which the SDK traces its calls to.
func TestProvider_WithoutContentLoggingKeepsSDKSpansFree(t *testing.T) {
	const secret = "Acme's unreleased audit finding"

	t.Setenv("ANTHROPIC_OPEN_TELEMETRY_TRACES_CONTENT_MODE", "content")

	recorder := tracetest.NewSpanRecorder()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder)))

	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				var body struct{ Stream bool }
				assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))

				if body.Stream {
					w.Header().Set("Content-Type", "text/event-stream")
					_, _ = fmt.Fprint(
						w,
						"event: message_start\n"+
							`data: {"type": "message_start", "message": {"id": "msg_1", "type": "message", "role": "assistant", "model": "claude-test", "content": [], "stop_reason": null, "usage": {"input_tokens": 1, "output_tokens": 0}}}`+"\n\n"+
							"event: message_delta\n"+
							`data: {"type": "message_delta", "delta": {"stop_reason": "end_turn"}, "usage": {"output_tokens": 1}}`+"\n\n"+
							"event: message_stop\n"+
							`data: {"type": "message_stop"}`+"\n\n",
					)

					return
				}

				w.Header().Set("Content-Type", "application/json")
				_, _ = fmt.Fprint(w, `{"id":"msg_1","type":"message","role":"assistant","model":"claude-test","content":[{"type":"text","text":"Hello"}],"stop_reason":"end_turn","usage":{"input_tokens":1,"output_tokens":1}}`)
			},
		),
	)
	t.Cleanup(server.Close)

	provider := NewProvider("test-key", WithBaseURL(server.URL), WithMaxRetries(0))
	maxTokens := 64
	request := &llm.ChatCompletionRequest{
		Model:     "claude-test",
		Messages:  []llm.Message{{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: secret}}}},
		MaxTokens: &maxTokens,
	}

	calls := map[string]func(context.Context) error{
		"blocking": func(ctx context.Context) error {
			_, err := provider.ChatCompletion(ctx, request)

			return err
		},
		"streaming": func(ctx context.Context) error {
			stream, err := provider.ChatCompletionStream(ctx, request)
			if err != nil {
				return err
			}

			for stream.Next() {
			}

			return errors.Join(stream.Err(), stream.Close())
		},
	}

	for name, call := range calls {
		for _, content := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s, content %t", name, content), func(t *testing.T) {
				ctx, root := sdktrace.NewTracerProvider().Tracer("test").Start(context.Background(), "test")
				defer root.End()

				if !content {
					ctx = llm.WithoutContentLogging(ctx)
				}

				require.NoError(t, call(ctx))

				var attrs strings.Builder

				for _, s := range recorder.Ended() {
					if s.SpanContext().TraceID() == root.SpanContext().TraceID() {
						fmt.Fprintln(&attrs, s.Attributes())
					}
				}

				require.NotEmpty(t, attrs.String(), "the SDK traced the call")

				if content {
					assert.Contains(t, attrs.String(), secret)

					return
				}

				assert.NotContains(t, attrs.String(), secret)
			})
		}
	}
}
