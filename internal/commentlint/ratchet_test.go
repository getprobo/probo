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

package commentlint_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.probo.inc/probo/internal/commentlint"
)

func TestCount(t *testing.T) {
	t.Parallel()

	comments := []commentlint.Comment{
		{File: "pkg/iam/a.go", Text: "// TODO: drop this"},
		{File: "pkg/iam/b.go", Text: "// Create user", Next: "createUser(ctx)"},
		{File: "pkg/iam/c.go", Text: "// FTR: kept for the v1 API", Tag: commentlint.TagFTR},
		{File: "pkg/iam/d.go", Text: "// TODO: exempt", Exempt: commentlint.ExemptLicense},
		{File: "pkg/iam/e.go", Text: "// Retries share one deadline.", Next: "for {"},
		{File: "README.md", Text: "# ftr: lower case"},
	}

	assert.Equal(
		t,
		commentlint.Baseline{"pkg/iam": 2, "(root)": 1},
		commentlint.Count(comments),
	)
}

func TestCompare(t *testing.T) {
	t.Parallel()

	baseline := commentlint.Baseline{"pkg/a": 3, "pkg/b": 2, "pkg/c": 1}
	current := commentlint.Baseline{"pkg/a": 4, "pkg/b": 1, "pkg/d": 1}

	increased, decreased := commentlint.Compare(current, baseline)

	assert.Equal(
		t,
		[]commentlint.AreaDelta{
			{Area: "pkg/a", Baseline: 3, Current: 4},
			{Area: "pkg/d", Baseline: 0, Current: 1},
		},
		increased,
	)
	assert.Equal(
		t,
		[]commentlint.AreaDelta{
			{Area: "pkg/b", Baseline: 2, Current: 1},
			{Area: "pkg/c", Baseline: 1, Current: 0},
		},
		decreased,
	)
}

func TestBaseline_SaveLoad(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "baseline.json")
	b := commentlint.Baseline{"pkg/b": 2, "pkg/a": 1, "pkg/zero": 0}

	require.NoError(t, b.Save(path))

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "{\n  \"pkg/a\": 1,\n  \"pkg/b\": 2\n}\n", string(data))

	loaded, err := commentlint.LoadBaseline(path)
	require.NoError(t, err)
	assert.Equal(t, commentlint.Baseline{"pkg/a": 1, "pkg/b": 2}, loaded)
	assert.Equal(t, 3, loaded.Total())
}

func TestComment_Touches(t *testing.T) {
	t.Parallel()

	c := commentlint.Comment{Start: 10, End: 12}

	assert.True(t, c.Touches([]commentlint.LineRange{{Start: 12, End: 15}}))
	assert.True(t, c.Touches([]commentlint.LineRange{{Start: 1, End: 10}}))
	assert.False(t, c.Touches([]commentlint.LineRange{{Start: 13, End: 20}}))
	assert.False(t, c.Touches(nil))
}
