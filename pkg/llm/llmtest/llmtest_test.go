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

package llmtest_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/llm"
	"go.probo.inc/probo/pkg/llm/llmtest"
)

func TestProvider_Script(t *testing.T) {
	t.Parallel()

	t.Run(
		"serves responses in order then fails",
		func(t *testing.T) {
			t.Parallel()

			first := &llm.ChatCompletionResponse{Model: "first"}
			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{first},
			}
			firstReq := &llm.ChatCompletionRequest{Model: "a"}
			secondReq := &llm.ChatCompletionRequest{Model: "b"}

			resp, err := provider.ChatCompletion(context.Background(), firstReq)
			require.NoError(t, err)
			assert.Same(t, first, resp)

			_, err = provider.ChatCompletion(context.Background(), secondReq)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "call 2 has no scripted response")
			assert.Equal(t, 2, provider.Calls())
			assert.Equal(t, []*llm.ChatCompletionRequest{firstReq, secondReq}, provider.Requests())
		},
	)

	t.Run(
		"fails the scripted calls without using up responses",
		func(t *testing.T) {
			t.Parallel()

			failure := errors.New("overloaded")
			answer := llmtest.StopResponse("done")
			provider := &llmtest.Provider{
				Errors:    []error{failure, nil},
				Responses: []*llm.ChatCompletionResponse{answer},
			}

			_, err := provider.ChatCompletion(context.Background(), &llm.ChatCompletionRequest{})
			assert.Same(t, failure, err)

			resp, err := provider.ChatCompletion(context.Background(), &llm.ChatCompletionRequest{})
			require.NoError(t, err)
			assert.Same(t, answer, resp)
		},
	)

	t.Run(
		"serves each response once under concurrent calls",
		func(t *testing.T) {
			t.Parallel()

			const n = 8

			responses := make([]*llm.ChatCompletionResponse, n)
			for i := range responses {
				responses[i] = llmtest.StopResponse(fmt.Sprintf("answer %d", i))
			}

			provider := &llmtest.Provider{Responses: responses}
			served := make([]*llm.ChatCompletionResponse, n)

			var wg sync.WaitGroup
			for i := range n {
				wg.Go(
					func() {
						resp, err := provider.ChatCompletion(context.Background(), &llm.ChatCompletionRequest{})
						assert.NoError(t, err)

						served[i] = resp
					},
				)
			}

			wg.Wait()

			assert.ElementsMatch(t, responses, served)
			assert.Equal(t, n, provider.Calls())
		},
	)

	t.Run(
		"streams events in order",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Streams: [][]llm.ChatCompletionStreamEvent{
					{
						{Delta: llm.MessageDelta{Content: "a"}},
						{Delta: llm.MessageDelta{Content: "b"}},
					},
				},
			}

			stream, err := provider.ChatCompletionStream(context.Background(), &llm.ChatCompletionRequest{})
			require.NoError(t, err)

			var text string

			for stream.Next() {
				event := stream.Event()
				assert.Equal(t, event, stream.Event(), "Event must not advance the stream")
				text += event.Delta.Content
			}

			assert.Equal(t, "ab", text)
			assert.NoError(t, stream.Err())
			assert.NoError(t, stream.Close())

			_, err = provider.ChatCompletionStream(context.Background(), &llm.ChatCompletionRequest{})
			require.Error(t, err)
			assert.Equal(t, 2, provider.Calls())
		},
	)
}

func TestCheckAppendOnly(t *testing.T) {
	t.Parallel()

	var (
		system  = llm.Message{Role: llm.RoleSystem, Parts: []llm.Part{llm.TextPart{Text: "Be brief."}}}
		user    = llm.Message{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: "Find it."}}}
		edited  = llm.Message{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: "Find them."}}}
		next    = llm.Message{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: "And then?"}}}
		thought = llm.ThinkingPart{Text: "search", Signature: "sig", Provider: "anthropic"}
		search  = llm.ToolCall{ID: "a", Function: llm.FunctionCall{Name: "read", Arguments: "{}"}}
		// paused is a turn the provider paused, and resumed its
		// continuation.
		paused  = llm.Message{Role: llm.RoleAssistant, Parts: []llm.Part{thought, llm.TextPart{Text: "Looking."}}}
		resumed = llm.Message{Role: llm.RoleAssistant, Parts: []llm.Part{thought, llm.TextPart{Text: "Looking."}, llm.TextPart{Text: "Found."}}, ToolCalls: []llm.ToolCall{search}}
		read    = llm.Tool{Name: "read", Description: "Reads a file.", Parameters: json.RawMessage(`{"type":"object"}`)}
		write   = llm.Tool{Name: "write", Description: "Writes a file.", Parameters: json.RawMessage(`{"type":"object"}`)}
		vendor  = llm.Tool{Name: "vendor", Description: "Looks up a vendor.", DeferLoading: true}
		risk    = llm.Tool{Name: "risk", Description: "Looks up a risk.", DeferLoading: true}
	)

	request := func(tools []llm.Tool, messages ...llm.Message) *llm.ChatCompletionRequest {
		return &llm.ChatCompletionRequest{Model: "test-model", Tools: tools, Messages: messages}
	}

	with := func(tool llm.Tool, change func(*llm.Tool)) llm.Tool {
		change(&tool)

		return tool
	}

	first := request([]llm.Tool{read, write}, system, user, paused)

	tests := []struct {
		name string
		prev *llm.ChatCompletionRequest
		next *llm.ChatCompletionRequest
		want string
	}{
		{
			name: "the same request again",
			next: request([]llm.Tool{read, write}, system, user, paused),
		},
		{
			name: "appended messages",
			next: request([]llm.Tool{read, write}, system, user, paused, next, system),
		},
		{
			name: "the tools in another order",
			next: request([]llm.Tool{write, read}, system, user, paused),
		},
		{
			name: "other tool annotations",
			next: request([]llm.Tool{with(read, func(t *llm.Tool) { t.Annotations.ReadOnly = true }), write}, system, user, paused),
		},
		{
			name: "the last turn grown by its continuation",
			next: request([]llm.Tool{read, write}, system, user, resumed, next),
		},
		{
			name: "other system messages",
			next: request([]llm.Tool{read, write}, llm.Message{Role: llm.RoleSystem, Parts: []llm.Part{llm.TextPart{Text: "Be long."}}}, user, paused),
			want: "request 1 does not extend request 0: system messages changed",
		},
		{
			name: "another tool description",
			next: request([]llm.Tool{with(read, func(t *llm.Tool) { t.Description = "Reads." }), write}, system, user, paused),
			want: `request 1 does not extend request 0: tool "read" changed or removed`,
		},
		{
			name: "a tool added",
			next: request([]llm.Tool{read, write, {Name: "delete"}}, system, user, paused),
			want: `request 1 does not extend request 0: tool "delete" added`,
		},
		{
			name: "a tool removed",
			next: request([]llm.Tool{read}, system, user, paused),
			want: `request 1 does not extend request 0: tool "write" changed or removed`,
		},
		{
			name: "an earlier message edited",
			next: request([]llm.Tool{read, write}, system, edited, paused, next),
			want: "request 1 does not extend request 0: message 1 changed",
		},
		{
			name: "the last turn edited",
			next: request([]llm.Tool{read, write}, system, user, llm.Message{Role: llm.RoleAssistant, Parts: []llm.Part{thought, llm.TextPart{Text: "Seeking."}, llm.TextPart{Text: "Found."}}}),
			want: "request 1 does not extend request 0: message 2 changed",
		},
		{
			name: "the history shortened",
			next: request([]llm.Tool{read, write}, system, user),
			want: "request 1 does not extend request 0: history shortened",
		},
		{
			name: "a user turn grown",
			prev: request([]llm.Tool{read, write}, system, user),
			next: request([]llm.Tool{read, write}, system, llm.Message{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: "Find it."}, llm.TextPart{Text: "Quickly."}}}, paused),
			want: "request 1 does not extend request 0: message 1 changed",
		},
		{
			name: "a deferred tool added beside deferred tools",
			prev: request([]llm.Tool{read, vendor}, system, user, paused),
			next: request([]llm.Tool{read, vendor, risk}, system, user, paused),
		},
		{
			name: "the first deferred tool added",
			next: request([]llm.Tool{read, write, risk}, system, user, paused),
			want: `request 1 does not extend request 0: tool "risk" added`,
		},
		{
			name: "a deferred tool changed",
			prev: request([]llm.Tool{read, vendor}, system, user, paused),
			next: request([]llm.Tool{read, with(vendor, func(t *llm.Tool) { t.Description = "Looks up a supplier." })}, system, user, paused),
			want: `request 1 does not extend request 0: tool "vendor" changed or removed`,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				prev := first
				if tt.prev != nil {
					prev = tt.prev
				}

				err := llmtest.CheckAppendOnly([]*llm.ChatCompletionRequest{prev, tt.next})
				if tt.want == "" {
					assert.NoError(t, err)

					return
				}

				assert.EqualError(t, err, tt.want)
			},
		)
	}
}

func TestCheckAppendOnly_EditInPlace(t *testing.T) {
	t.Parallel()

	provider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("One."), llmtest.StopResponse("Two.")}}
	history := []llm.Message{{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: "Find it."}}}}

	_, err := provider.ChatCompletion(t.Context(), &llm.ChatCompletionRequest{Messages: history})
	require.NoError(t, err)

	// An edit of the history the first request was sent from.
	history[0].Parts[0] = llm.TextPart{Text: "Find them."}

	_, err = provider.ChatCompletion(t.Context(), &llm.ChatCompletionRequest{Messages: append(history, llm.Message{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: "And then?"}}})})
	require.NoError(t, err)

	assert.EqualError(t, llmtest.CheckAppendOnly(provider.Requests()), "request 1 does not extend request 0: message 0 changed")
}

func TestCheckAppendOnly_EditBytesInPlace(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		edit func(tools []llm.Tool, history []llm.Message)
		want string
	}{
		{
			name: "a tool schema",
			edit: func(tools []llm.Tool, _ []llm.Message) { copy(tools[0].Parameters[9:], "string") },
			want: `request 1 does not extend request 0: tool "read" changed or removed`,
		},
		{
			name: "an opaque block",
			edit: func(_ []llm.Tool, history []llm.Message) { copy(history[0].Parts[0].(llm.OpaquePart).Raw[9:], "b") },
			want: "request 1 does not extend request 0: message 0 changed",
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				provider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("One."), llmtest.StopResponse("Two.")}}
				tools := []llm.Tool{{Name: "read", Parameters: json.RawMessage(`{"type":"object"}`)}}
				history := []llm.Message{{Role: llm.RoleAssistant, Parts: []llm.Part{llm.OpaquePart{Provider: "anthropic", Raw: json.RawMessage(`{"type":"a"}`)}}}}

				_, err := provider.ChatCompletion(t.Context(), &llm.ChatCompletionRequest{Tools: tools, Messages: history})
				require.NoError(t, err)

				// An edit of the bytes the first request was sent with.
				tt.edit(tools, history)

				_, err = provider.ChatCompletion(t.Context(), &llm.ChatCompletionRequest{Tools: tools, Messages: history})
				require.NoError(t, err)

				assert.EqualError(t, llmtest.CheckAppendOnly(provider.Requests()), tt.want)
			},
		)
	}
}
