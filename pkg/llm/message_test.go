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

package llm

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMessageJSONRoundTrip(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		msg  Message
	}{
		{
			name: "text only",
			msg: Message{
				Role:  RoleUser,
				Parts: []Part{TextPart{Text: "hello"}},
			},
		},
		{
			name: "image part",
			msg: Message{
				Role:  RoleUser,
				Parts: []Part{ImagePart{URL: "https://example.com/img.png"}},
			},
		},
		{
			name: "file part",
			msg: Message{
				Role: RoleUser,
				Parts: []Part{FilePart{
					Data: "aGVsbG8=", MimeType: "text/plain", Filename: "hello.txt",
				}},
			},
		},
		{
			name: "mixed parts",
			msg: Message{
				Role: RoleUser,
				Parts: []Part{
					TextPart{Text: "see attached"},
					FilePart{Data: "aGVsbG8=", MimeType: "text/plain", Filename: "hello.txt"},
				},
			},
		},
		{
			name: "assistant with tool calls",
			msg: Message{
				Role:  RoleAssistant,
				Parts: []Part{TextPart{Text: "calling tool"}},
				ToolCalls: []ToolCall{{
					ID:       "call_1",
					Function: FunctionCall{Name: "search", Arguments: `{"q":"test"}`},
				}},
			},
		},
		{
			name: "tool response",
			msg: Message{
				Role:       RoleTool,
				ToolCallID: "call_1",
				Parts:      []Part{TextPart{Text: "result"}},
			},
		},
		{
			name: "failed tool response",
			msg: Message{
				Role:       RoleTool,
				ToolCallID: "call_1",
				Parts:      []Part{TextPart{Text: "Error: not found"}},
				IsError:    true,
			},
		},
		{
			name: "thinking with signature",
			msg: Message{
				Role:  RoleAssistant,
				Parts: []Part{ThinkingPart{Text: "reasoning", Signature: "sig", Provider: "anthropic"}},
			},
		},
		{
			name: "signature-only thinking",
			msg: Message{
				Role:  RoleAssistant,
				Parts: []Part{ThinkingPart{Signature: `[{"id":"rs_1","encrypted_content":"enc"}]`, Provider: "openai"}},
			},
		},
		{
			name: "legacy thinking without provider",
			msg: Message{
				Role:  RoleAssistant,
				Parts: []Part{ThinkingPart{Text: "reasoning", Signature: "sig"}},
			},
		},
		{
			name: "empty parts",
			msg:  Message{Role: RoleAssistant},
		},
		{
			name: "blocks in order",
			msg: Message{
				Role: RoleAssistant,
				Parts: []Part{
					ToolCallPart{ID: "call_0"},
					ThinkingPart{Text: "first", Signature: "sig-1", Provider: "anthropic"},
					ToolCallPart{ID: "call_1"},
					ThinkingPart{Signature: "encrypted", Provider: "anthropic", Redacted: true},
					TextPart{Text: "answer"},
					ToolCallPart{ID: "call_2"},
				},
				ToolCalls: []ToolCall{
					{ID: "call_0", Function: FunctionCall{Name: "search", Arguments: `{}`}},
					{ID: "call_1", Function: FunctionCall{Name: "fetch", Arguments: `{}`}},
					{ID: "call_2", Function: FunctionCall{Name: "read", Arguments: `{}`}},
				},
			},
		},
		{
			name: "only tool call markers",
			msg: Message{
				Role:      RoleAssistant,
				Parts:     []Part{ToolCallPart{ID: "call_1"}},
				ToolCalls: []ToolCall{{ID: "call_1", Function: FunctionCall{Name: "search", Arguments: `{}`}}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			data, err := json.Marshal(tt.msg)
			require.NoError(t, err)

			var got Message

			err = json.Unmarshal(data, &got)
			require.NoError(t, err)
			assert.Equal(t, tt.msg, got)
		})
	}
}

func TestMessageJSON_StoresToolCallPositions(t *testing.T) {
	t.Parallel()

	msg := Message{
		Role: RoleAssistant,
		Parts: []Part{
			ThinkingPart{Text: "first", Signature: "sig", Provider: "anthropic"},
			ToolCallPart{ID: "missing"},
			ToolCallPart{ID: "call_1"},
			TextPart{Text: "answer"},
		},
		ToolCalls: []ToolCall{
			{ID: "call_1", Function: FunctionCall{Name: "search", Arguments: `{}`}},
			{ID: "call_2", Function: FunctionCall{Name: "fetch", Arguments: `{}`}},
		},
	}

	data, err := json.Marshal(msg)
	require.NoError(t, err)

	// A reader that predates ToolCallPart ignores "position" and still
	// loads the message: there is no "tool_call" part to reject.
	assert.JSONEq(
		t,
		`{
			"role": "assistant",
			"parts": [
				{"type": "thinking", "text": "first", "signature": "sig", "provider": "anthropic"},
				{"type": "text", "text": "answer"}
			],
			"tool_calls": [
				{"id": "call_1", "function": {"name": "search", "arguments": "{}"}, "position": 1},
				{"id": "call_2", "function": {"name": "fetch", "arguments": "{}"}}
			]
		}`,
		string(data),
	)

	var got Message
	require.NoError(t, json.Unmarshal(data, &got))

	// The marker without a call is gone, and the call without a marker
	// keeps none.
	assert.Equal(
		t,
		[]Part{
			ThinkingPart{Text: "first", Signature: "sig", Provider: "anthropic"},
			ToolCallPart{ID: "call_1"},
			TextPart{Text: "answer"},
		},
		got.Parts,
	)
	assert.Equal(t, msg.ToolCalls, got.ToolCalls)
}

func TestMessageJSON_DropsOutOfRangePositions(t *testing.T) {
	t.Parallel()

	var got Message
	require.NoError(
		t,
		json.Unmarshal(
			[]byte(`{
				"role": "assistant",
				"parts": [{"type": "text", "text": "answer"}],
				"tool_calls": [{"id": "call_1", "function": {"name": "search", "arguments": "{}"}, "position": 5}]
			}`),
			&got,
		),
	)

	assert.Equal(t, []Part{TextPart{Text: "answer"}}, got.Parts)
	require.Len(t, got.ToolCalls, 1)
}

func TestToolAnnotations_IsDestructive(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		annotations ToolAnnotations
		want        bool
	}{
		{name: "a tool that does not say is destructive", want: true},
		{name: "a read-only tool is not", annotations: ToolAnnotations{ReadOnly: true}},
		{name: "a write can say it is not", annotations: ToolAnnotations{Destructive: new(false)}},
		{name: "a write can say it is", annotations: ToolAnnotations{Destructive: new(true)}, want: true},
		{name: "read-only wins over destructive", annotations: ToolAnnotations{ReadOnly: true, Destructive: new(true)}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, tt.annotations.IsDestructive())
		})
	}
}

func TestMessageJSON_KeepsOpaquePartsInPlace(t *testing.T) {
	t.Parallel()

	msg := Message{
		Role: RoleAssistant,
		Parts: []Part{
			ThinkingPart{Text: "first", Signature: "sig", Provider: "anthropic"},
			OpaquePart{Provider: "anthropic", Raw: json.RawMessage(`{"type":"server_tool_use","id":"srvtoolu_1"}`)},
			ToolCallPart{ID: "call_1"},
			TextPart{Text: "answer"},
		},
		ToolCalls: []ToolCall{{ID: "call_1", Function: FunctionCall{Name: "search", Arguments: `{}`}}},
	}

	data, err := json.Marshal(msg)
	require.NoError(t, err)
	assert.JSONEq(
		t,
		`{
			"role": "assistant",
			"parts": [
				{"type": "thinking", "text": "first", "signature": "sig", "provider": "anthropic"},
				{"type": "opaque", "provider": "anthropic", "raw": {"type": "server_tool_use", "id": "srvtoolu_1"}},
				{"type": "text", "text": "answer"}
			],
			"tool_calls": [
				{"id": "call_1", "function": {"name": "search", "arguments": "{}"}, "position": 2}
			]
		}`,
		string(data),
	)

	var got Message
	require.NoError(t, json.Unmarshal(data, &got))
	require.Len(t, got.Parts, 4)
	assert.Equal(t, msg.Parts[0], got.Parts[0])
	assert.Equal(t, msg.Parts[2:], got.Parts[2:])

	opaque, ok := got.Parts[1].(OpaquePart)
	require.True(t, ok)
	assert.Equal(t, "anthropic", opaque.Provider)
	assert.JSONEq(t, `{"type":"server_tool_use","id":"srvtoolu_1"}`, string(opaque.Raw))
}
