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
	"fmt"
	"strings"
	"unicode/utf8"
)

// ToolResultLimit caps the tool results the model sees, in characters
// (Unicode code points): a longer result keeps its start and its end,
// under a first line that says it was cut. A cap under about 150
// characters leaves room for that line only. The history keeps the cut
// text the model saw; the results the tool-use behavior, hooks and stream
// events get stay whole.
type ToolResultLimit struct {
	// MaxChars caps the results of every tool; 0 keeps them whole.
	MaxChars int
	// PerTool caps the results of the named tools instead of MaxChars; 0
	// keeps that tool's results whole.
	PerTool map[string]int
}

// cutMark stands where the middle of a result was left out.
const cutMark = "\n[...]\n"

// toolResultCap returns the cap on the results of the named tool, 0 for
// none.
func (a *Agent) toolResultCap(name string, toolMap map[string]ToolDescriptor) int {
	// A typed sub-agent answers with JSON, which callers read back from
	// the transcript and a cut would break.
	if t, ok := toolMap[name].(Tool); ok {
		if at, ok := unwrapTool(t).(*agentTool); ok && at.agent.outputType != nil {
			return 0
		}
	}

	if n, ok := a.toolResultLimit.PerTool[name]; ok {
		return n
	}

	return a.toolResultLimit.MaxChars
}

// clampToolResult returns content cut to limit characters, its notice
// included. Under a limit too small for any content it returns the notice
// alone, or content when that is shorter. A limit of 0 or less keeps
// content whole.
func clampToolResult(content string, limit int) string {
	// A byte count bounds the character count, so most results skip the count.
	if limit <= 0 || len(content) <= limit {
		return content
	}

	total := utf8.RuneCountInString(content)
	if total <= limit {
		return content
	}

	// Lines as an editor numbers them: a final newline ends the last one.
	lines := strings.Count(content, "\n")
	if !strings.HasSuffix(content, "\n") {
		lines++
	}

	notice := fmt.Sprintf(
		"[Result truncated, its middle left out (characters: %d, lines: %d). Ask for less with a smaller page size, a cursor or a filter.]\n",
		total,
		lines,
	)

	// The notice and the mark are ASCII: their length counts characters.
	keep := limit - len(notice) - len(cutMark)
	if keep <= 0 {
		if len(notice) < total {
			return notice
		}

		return content
	}

	// Cut between characters, never inside one.
	head := 0
	for range keep / 2 {
		_, size := utf8.DecodeRuneInString(content[head:])
		head += size
	}

	tail := len(content)
	for range keep - keep/2 {
		_, size := utf8.DecodeLastRuneInString(content[:tail])
		tail -= size
	}

	return notice + content[:head] + cutMark + content[tail:]
}
