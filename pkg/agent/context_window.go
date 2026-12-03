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
	"go.probo.inc/probo/pkg/llm"
)

// overflowEstimate returns the estimated input tokens of the next request
// when they exceed the window, and 0 otherwise. The estimate is the prompt
// size the provider reported for the previous request plus a quarter
// token per byte of text and tool-call arguments appended since. Images,
// files and thinking count for nothing, and some text, such as prose on
// OpenAI or whitespace-padded output, has more bytes per token, so it can
// be off either way. There is none without a reported size, or with one
// over the window, which means the registry understates the window or does
// not know it (0).
func overflowEstimate(window, reported int, appended []llm.Message) int {
	if reported == 0 || reported > window {
		return 0
	}

	var size int
	for _, m := range appended {
		size += len(m.Text())

		for _, tc := range m.ToolCalls {
			size += len(tc.Function.Arguments)
		}
	}

	if estimate := reported + size/4; estimate > window {
		return estimate
	}

	return 0
}
