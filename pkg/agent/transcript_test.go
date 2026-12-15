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

package agent

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.probo.inc/probo/pkg/llm"
)

func TestRepairTranscript(t *testing.T) {
	t.Parallel()

	var (
		user   = llm.Message{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: "hi"}}}
		system = llm.Message{Role: llm.RoleSystem, Parts: []llm.Part{llm.TextPart{Text: "be brief"}}}
		call   = func(ids ...string) llm.Message {
			msg := llm.Message{Role: llm.RoleAssistant}
			for _, id := range ids {
				msg.ToolCalls = append(msg.ToolCalls, llm.ToolCall{ID: id, Function: llm.FunctionCall{Name: "search", Arguments: "{}"}})
			}

			return msg
		}
		result = func(id string) llm.Message {
			return llm.Message{Role: llm.RoleTool, ToolCallID: id, Parts: []llm.Part{llm.TextPart{Text: "found"}}}
		}
		interrupted = func(id string) llm.Message {
			return llm.Message{Role: llm.RoleTool, ToolCallID: id, Parts: []llm.Part{llm.TextPart{Text: interruptedResult}}}
		}
	)

	tests := []struct {
		name        string
		messages    []llm.Message
		want        []llm.Message
		interrupted []string
		moved       []string
		dropped     []string
	}{
		{
			name:     "leaves a valid history alone",
			messages: []llm.Message{user, call("a", "b"), result("b"), result("a"), user},
		},
		{
			name:        "answers a call left without a result at the end",
			messages:    []llm.Message{user, call("a")},
			want:        []llm.Message{user, call("a"), interrupted("a")},
			interrupted: []string{"a"},
		},
		{
			name:        "answers a call before the next message",
			messages:    []llm.Message{user, call("a"), user},
			want:        []llm.Message{user, call("a"), interrupted("a"), user},
			interrupted: []string{"a"},
		},
		{
			name:        "answers the missing call of a batch after the others",
			messages:    []llm.Message{user, call("a", "b", "c"), result("a"), result("c"), user},
			want:        []llm.Message{user, call("a", "b", "c"), result("a"), result("c"), interrupted("b"), user},
			interrupted: []string{"b"},
		},
		{
			name:     "drops a result without a call",
			messages: []llm.Message{user, result("x"), call("a"), result("a")},
			want:     []llm.Message{user, call("a"), result("a")},
			dropped:  []string{"x"},
		},
		{
			name:     "drops a second result for the same call",
			messages: []llm.Message{user, call("a"), result("a"), result("a")},
			want:     []llm.Message{user, call("a"), result("a")},
			dropped:  []string{"a"},
		},
		{
			name:     "keeps a result that follows a system message",
			messages: []llm.Message{user, call("a"), system, result("a")},
		},
		{
			name:     "moves a result that came after a later message back to its turn",
			messages: []llm.Message{user, call("a", "b"), result("a"), user, result("b")},
			want:     []llm.Message{user, call("a", "b"), result("a"), result("b"), user},
			moved:    []string{"b"},
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				got, repair := repairTranscript(tt.messages)

				if tt.want == nil {
					assert.Nil(t, repair)
					assert.Equal(t, tt.messages, got)

					return
				}

				assert.Equal(t, tt.want, got)

				var interruptedIDs []string
				for _, tc := range repair.Interrupted {
					interruptedIDs = append(interruptedIDs, tc.ID)
				}

				assert.Equal(t, tt.interrupted, interruptedIDs)
				assert.Equal(t, tt.moved, repair.MovedResults)
				assert.Equal(t, tt.dropped, repair.DroppedResults)

				// The repaired history needs no further repair.
				again, second := repairTranscript(got)
				assert.Nil(t, second)
				assert.Equal(t, got, again)
			},
		)
	}
}

func TestWithoutThinking(t *testing.T) {
	t.Parallel()

	var (
		user     = llm.Message{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: "hi"}}}
		search   = llm.ToolCall{ID: "a", Function: llm.FunctionCall{Name: "search", Arguments: "{}"}}
		result   = llm.Message{Role: llm.RoleTool, ToolCallID: "a", Parts: []llm.Part{llm.TextPart{Text: "found"}}}
		opaque   = llm.OpaquePart{Provider: "anthropic", Raw: json.RawMessage(`{"type":"server_tool_use"}`)}
		thought  = llm.ThinkingPart{Text: "plan", Signature: "sig", Provider: "anthropic"}
		redacted = llm.ThinkingPart{Signature: "data", Provider: "anthropic", Redacted: true}
		other    = llm.ThinkingPart{Text: "summary", Provider: "openai"}
	)

	t.Run(
		"removes every thinking part and keeps every message",
		func(t *testing.T) {
			t.Parallel()

			history := func() []llm.Message {
				return []llm.Message{
					user,
					{Role: llm.RoleAssistant, Parts: []llm.Part{thought, llm.TextPart{Text: "Searching."}, llm.ToolCallPart{ID: "a"}, opaque}, ToolCalls: []llm.ToolCall{search}},
					result,
					{Role: llm.RoleAssistant, Parts: []llm.Part{redacted, other}},
				}
			}
			messages := history()

			got, n := withoutThinking(messages)

			assert.Equal(t, 3, n)
			assert.Equal(
				t,
				[]llm.Message{
					user,
					{Role: llm.RoleAssistant, Parts: []llm.Part{llm.TextPart{Text: "Searching."}, llm.ToolCallPart{ID: "a"}, opaque}, ToolCalls: []llm.ToolCall{search}},
					result,
					{Role: llm.RoleAssistant, Parts: []llm.Part{}},
				},
				got,
			)
			assert.Equal(t, history(), messages, "the input is left as it was")
		},
	)
}
