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
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.probo.inc/probo/pkg/llm"
)

func TestOverflowEstimate(t *testing.T) {
	t.Parallel()

	text := func(role llm.Role, size int) llm.Message {
		return llm.Message{Role: role, Parts: []llm.Part{llm.TextPart{Text: strings.Repeat("a", size)}}}
	}

	call := func(size int) llm.ToolCall {
		return llm.ToolCall{Function: llm.FunctionCall{Arguments: strings.Repeat("a", size)}}
	}

	withCalls := text(llm.RoleAssistant, 20)
	withCalls.ToolCalls = []llm.ToolCall{call(12), call(12)}

	large := strings.Repeat("a", 400)

	tests := []struct {
		name     string
		window   int
		reported int
		appended []llm.Message
		want     int
	}{
		{
			name:     "an unknown window is not checked",
			reported: 90,
			appended: []llm.Message{text(llm.RoleUser, 1000)},
		},
		{
			name:     "no reported size is not checked",
			window:   100,
			appended: []llm.Message{text(llm.RoleUser, 1000)},
		},
		{
			name:     "a reported size over the window is not checked",
			window:   100,
			reported: 101,
		},
		{
			name:     "a request that fills the window exactly is not over",
			window:   100,
			reported: 90,
			appended: []llm.Message{text(llm.RoleUser, 40)},
		},
		{
			name:     "a request one token over is over",
			window:   100,
			reported: 90,
			appended: []llm.Message{text(llm.RoleTool, 20), text(llm.RoleUser, 24)},
			want:     101,
		},
		{
			name:     "any growth from a full window is over",
			window:   100,
			reported: 100,
			appended: []llm.Message{text(llm.RoleUser, 4)},
			want:     101,
		},
		{
			name:     "tool-call arguments count",
			window:   100,
			reported: 90,
			appended: []llm.Message{withCalls},
			want:     101,
		},
		{
			name:     "images, files and thinking count for nothing",
			window:   100,
			reported: 99,
			appended: []llm.Message{
				{
					Role: llm.RoleUser,
					Parts: []llm.Part{
						llm.ImagePart{URL: large},
						llm.FilePart{Data: large},
						llm.ThinkingPart{Text: large, Signature: large},
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, overflowEstimate(tt.window, tt.reported, tt.appended))
		})
	}
}
