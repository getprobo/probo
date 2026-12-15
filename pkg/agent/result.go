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

import "go.probo.inc/probo/pkg/llm"

type (
	Result struct {
		Messages   []llm.Message
		Usage      llm.Usage
		Turns      int
		StopReason StopReason
		LastAgent  *Agent `json:"-"`
	}

	// StopReason is why a run ended with a result.
	StopReason string
)

const (
	// StopReasonStop is a whole answer.
	StopReasonStop StopReason = "stop"
	// StopReasonLength is an answer the model's output limit cut off.
	StopReasonLength StopReason = "length"
	// StopReasonContextExceeded is an answer cut off because the
	// conversation filled the model's context window.
	StopReasonContextExceeded StopReason = "context_exceeded"
	// StopReasonToolFinal is a tool result that the agent's tool use
	// behavior made the final output.
	StopReasonToolFinal StopReason = "tool_final"
	// StopReasonMaxTurns is the answer of the extra turn a run gets at its
	// turn limit, with tool calls turned off. Turns counts that turn.
	StopReasonMaxTurns StopReason = "max_turns"
)

func (r *Result) FinalMessage() llm.Message {
	if len(r.Messages) == 0 {
		return llm.Message{}
	}

	return r.Messages[len(r.Messages)-1]
}
