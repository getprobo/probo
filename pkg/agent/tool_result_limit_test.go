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
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClampToolResult(t *testing.T) {
	t.Parallel()

	t.Run(
		"a result within the cap is kept whole",
		func(t *testing.T) {
			t.Parallel()

			content := strings.Repeat("a", 300)

			assert.Equal(t, content, clampToolResult(content, 300))
			assert.Equal(t, content, clampToolResult(content, 0))
		},
	)

	t.Run(
		"a longer result keeps its start and its end under a notice",
		func(t *testing.T) {
			t.Parallel()

			content := "{" + strings.Repeat("a", 1000) + strings.Repeat("z", 1000) + "}"

			got := clampToolResult(content, 400)

			notice, rest, ok := strings.Cut(got, "\n")
			require.True(t, ok)
			assert.Equal(t, "[Result truncated, its middle left out (characters: 2002, lines: 1). Ask for less with a smaller page size, a cursor or a filter.]", notice)
			assert.True(t, strings.HasPrefix(rest, "{aaa"))
			assert.True(t, strings.HasSuffix(rest, "zzz}"))
			assert.Contains(t, rest, "a\n[...]\nz")
			assert.Equal(t, 400, utf8.RuneCountInString(got))
		},
	)

	t.Run(
		"the cut falls between characters",
		func(t *testing.T) {
			t.Parallel()

			content := strings.Repeat("é😀", 500)

			got := clampToolResult(content, 301)

			assert.True(t, utf8.ValidString(got))
			assert.Equal(t, 301, utf8.RuneCountInString(got))
			assert.Contains(t, got, "characters: 1000,")
		},
	)

	t.Run(
		"a final newline ends the last line",
		func(t *testing.T) {
			t.Parallel()

			content := strings.Repeat("line\n", 100)

			assert.Contains(t, clampToolResult(content, 200), "characters: 500, lines: 100")
			assert.Contains(t, clampToolResult(strings.TrimSuffix(content, "\n"), 200), "characters: 499, lines: 100")
		},
	)

	t.Run(
		"a cap under the notice never makes a result longer",
		func(t *testing.T) {
			t.Parallel()

			short := strings.Repeat("😀", 50)
			assert.Equal(t, short, clampToolResult(short, 10))

			notice, _, _ := strings.Cut(clampToolResult(strings.Repeat("a", 5000), 400), "\n")
			notice += "\n"

			for _, limit := range []int{10, len(notice), len(notice) + len(cutMark)} {
				got := clampToolResult(strings.Repeat("a", 5000), limit)
				assert.Equal(t, notice, got)
			}

			assert.Equal(t, len(notice)+len(cutMark)+1, utf8.RuneCountInString(clampToolResult(strings.Repeat("a", 5000), len(notice)+len(cutMark)+1)))
		},
	)

	t.Run(
		"a cut result is not cut again",
		func(t *testing.T) {
			t.Parallel()

			once := clampToolResult(strings.Repeat("a", 5000), 400)

			assert.Equal(t, once, clampToolResult(once, 400))
		},
	)
}
