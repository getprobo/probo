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

package view

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vektah/gqlparser/v2"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/validator/rules"
)

func TestViewQuery_MatchesConsoleSchema(t *testing.T) {
	t.Parallel()

	matches, err := filepath.Glob("../../../server/api/console/v1/graphql/*.graphql")
	require.NoError(t, err)
	require.NotEmpty(t, matches)

	sources := make([]*ast.Source, 0, len(matches))
	for _, match := range matches {
		input, err := os.ReadFile(match)
		require.NoError(t, err)

		sources = append(
			sources,
			&ast.Source{
				Name:  filepath.Base(match),
				Input: string(input),
			},
		)
	}

	schema, err := gqlparser.LoadSchema(sources...)
	require.NoError(t, err)
	assert.NotNil(t, schema.Directives["goField"])
	assert.NotNil(t, schema.Directives["goModel"])

	_, errs := gqlparser.LoadQueryWithRules(schema, viewQuery, rules.NewDefaultRules())
	require.Empty(t, errs)
}

func TestViewResponse_DecodesFileFields(t *testing.T) {
	t.Parallel()

	const payload = `{
		"node": {
			"__typename": "Evidence",
			"id": "evidence-id",
			"state": "FULFILLED",
			"type": "FILE",
			"file": {
				"id": "file-id",
				"fileName": "review.pdf",
				"mimeType": "application/pdf"
			},
			"internalControl": {"id": "control-id"},
			"createdAt": "2026-10-20T00:00:00Z",
			"updatedAt": "2026-10-20T00:00:00Z"
		}
	}`

	var resp viewResponse
	require.NoError(t, json.Unmarshal([]byte(payload), &resp))
	require.NotNil(t, resp.Node)
	require.NotNil(t, resp.Node.File)
	assert.Equal(t, "review.pdf", resp.Node.File.FileName)
	assert.Equal(t, "application/pdf", resp.Node.File.MimeType)
}

func TestFormatPeriod(t *testing.T) {
	t.Parallel()

	var (
		start = new("2026-01-01T00:00:00Z")
		end   = new("2026-06-30T00:00:00Z")
	)

	tests := []struct {
		name  string
		start *string
		end   *string
		want  string
	}{
		{name: "both bounds", start: start, end: end, want: "2026-01-01 to 2026-06-30"},
		{name: "start only", start: start, want: "from 2026-01-01"},
		{name: "end only", end: end, want: "until 2026-06-30"},
		{name: "no bounds", want: "-"},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				assert.Equal(t, tt.want, formatPeriod(tt.start, tt.end))
			},
		)
	}
}
