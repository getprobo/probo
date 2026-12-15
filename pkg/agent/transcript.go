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
	"slices"

	"go.probo.inc/probo/pkg/llm"
)

// handoffSkippedResult answers a tool call that a handoff earlier in its
// batch kept from running.
const handoffSkippedResult = "Tool call was not executed because a handoff occurred."

// interruptedResult answers a tool call whose result was never recorded,
// for instance after a crash in its batch. The call may have run, so the
// model is told to check before running it again.
const interruptedResult = "This tool call was interrupted before its result was recorded. " +
	"It may have run in part or in full. Check the current state before running it again."

// TranscriptRepair reports what the engine changed in a history that a
// provider would reject.
type TranscriptRepair struct {
	// Interrupted are the tool calls that had no result and now carry
	// an error result saying their outcome is unknown.
	Interrupted []llm.ToolCall
	// MovedResults are the call IDs of results that came after a later
	// message, such as one appended while the call waited for approval,
	// and were moved back to their turn.
	MovedResults []string
	// DroppedResults are the call IDs of tool results that answered no
	// call of the assistant turn they follow.
	DroppedResults []string
}

// interruptedCalls names each interrupted call by ID and tool, leaving
// out its arguments, which can hold personal data.
func (r *TranscriptRepair) interruptedCalls() []string {
	calls := make([]string, 0, len(r.Interrupted))
	for _, tc := range r.Interrupted {
		calls = append(calls, tc.ID+" "+tc.Function.Name)
	}

	return calls
}

// repairTranscript returns messages with every tool call of an assistant
// turn answered by the tool results that follow it, which providers
// require. A call answered later in the history gets that result moved
// back to its turn; a call without any result gets an "interrupted"
// result after the turn's other results. A result that answers no call
// of its turn is dropped. A system message does not end a turn, since
// providers send it after the turn's tool results. Valid turns are left
// as they are, and the same
// history always gives the same repair. It returns messages unchanged and
// a nil repair when nothing needed repair.
func repairTranscript(messages []llm.Message) ([]llm.Message, *TranscriptRepair) {
	var (
		repaired = make([]llm.Message, 0, len(messages))
		pending  []llm.ToolCall
		moved    = make(map[int]bool)
		repair   TranscriptRepair
	)

	// answerPending answers the calls of the turn that ends at messages[end].
	answerPending := func(end int) {
		for _, tc := range pending {
			if i := lateResult(messages, end, tc.ID); i >= 0 && !moved[i] {
				moved[i] = true

				repaired = append(repaired, messages[i])
				repair.MovedResults = append(repair.MovedResults, tc.ID)

				continue
			}

			repaired = append(
				repaired,
				llm.Message{
					Role:       llm.RoleTool,
					ToolCallID: tc.ID,
					Parts:      []llm.Part{llm.TextPart{Text: interruptedResult}},
				},
			)
			repair.Interrupted = append(repair.Interrupted, tc)
		}

		pending = nil
	}

	for end, msg := range messages {
		if msg.Role == llm.RoleTool {
			if moved[end] {
				continue
			}

			i := slices.IndexFunc(pending, func(tc llm.ToolCall) bool { return tc.ID == msg.ToolCallID })
			if i < 0 {
				repair.DroppedResults = append(repair.DroppedResults, msg.ToolCallID)

				continue
			}

			pending = slices.Delete(pending, i, i+1)

			repaired = append(repaired, msg)

			continue
		}

		if msg.Role == llm.RoleSystem {
			repaired = append(repaired, msg)

			continue
		}

		answerPending(end)

		repaired = append(repaired, msg)
		if msg.Role == llm.RoleAssistant {
			pending = slices.Clone(msg.ToolCalls)
		}
	}

	answerPending(len(messages))

	if len(repair.Interrupted) == 0 && len(repair.MovedResults) == 0 && len(repair.DroppedResults) == 0 {
		return messages, nil
	}

	return repaired, &repair
}

// lateResult returns the index of the first result for id at or after
// from, or -1.
func lateResult(messages []llm.Message, from int, id string) int {
	for i := from; i < len(messages); i++ {
		if messages[i].Role == llm.RoleTool && messages[i].ToolCallID == id {
			return i
		}
	}

	return -1
}

// withoutThinking returns a copy of messages without their thinking
// parts, redacted ones and any provider's included, and how many it
// removed. Every message keeps its place, even one left empty, since a
// handoff slices the history by length.
func withoutThinking(messages []llm.Message) ([]llm.Message, int) {
	isThinking := func(p llm.Part) bool {
		_, ok := p.(llm.ThinkingPart)
		return ok
	}

	out := slices.Clone(messages)
	n := 0

	for i, m := range messages {
		if slices.ContainsFunc(m.Parts, isThinking) {
			out[i].Parts = slices.DeleteFunc(slices.Clone(m.Parts), isThinking)
			n += len(m.Parts) - len(out[i].Parts)
		}
	}

	return out, n
}
