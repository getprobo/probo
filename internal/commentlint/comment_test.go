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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.probo.inc/probo/internal/commentlint"
)

func byFirstLine(comments []commentlint.Comment) map[string]commentlint.Comment {
	out := make(map[string]commentlint.Comment, len(comments))

	for _, c := range comments {
		lines := commentlint.ContentLines(c.Text)
		if len(lines) > 0 {
			out[lines[0]] = c
		}
	}

	return out
}

func TestTagOf(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		text string
		want string
	}{
		{name: "line ftr", text: "// FTR: keep the order", want: commentlint.TagFTR},
		{name: "line fix", text: "# FIX: remove after migration", want: commentlint.TagFIX},
		{name: "jsdoc", text: "/**\n * FTR: reason\n */", want: commentlint.TagFTR},
		{name: "template", text: "{{/* FIX: hack */}}", want: commentlint.TagFIX},
		{name: "untagged", text: "// keep the order", want: ""},
		{name: "tag on second line", text: "// note\n// FTR: reason", want: ""},
		{name: "lowercase", text: "// ftr: reason", want: ""},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				assert.Equal(t, tt.want, commentlint.TagOf(tt.text))
			},
		)
	}
}

func TestArea(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"README.md":                         "(root)",
		"pkg/iam/policy.go":                 "pkg/iam",
		"pkg/main.go":                       "pkg",
		"apps/console/src/App.tsx":          "apps/console",
		"contrib/helm/charts/probo/a.yaml":  "contrib/helm",
		"docs/guide/intro.md":               "docs",
		".github/workflows/make.yaml":       ".github",
		"e2e/console/document_test.go":      "e2e/console",
		"internal/commentlint/comment.go":   "internal/commentlint",
		"packages/ui/src/Button/Button.tsx": "packages/ui",
	}

	for file, want := range tests {
		assert.Equal(t, want, commentlint.Area(file), file)
	}
}

func TestExcluded(t *testing.T) {
	t.Parallel()

	assert.True(t, commentlint.Excluded("apps/console/node_modules/x/index.js"))
	assert.True(t, commentlint.Excluded("pkg/foo/testdata/in.go"))
	assert.True(t, commentlint.Excluded("apps/console/src/__generated__/q.graphql.ts"))
	assert.True(t, commentlint.Excluded("apps/console/public/app.min.js"))
	assert.False(t, commentlint.Excluded("pkg/foo/foo.go"))
}

func TestScanGo_Exemptions(t *testing.T) {
	t.Parallel()

	src := []byte(`// Copyright (c) 2026 Probo Inc <hello@probo.com>.

// Package demo is a fixture.
package demo

//go:generate echo hi

const (
	// retired entity type, never reuse
	_ uint16 = 1
)

// Exported is documented.
type Exported struct {
	// Field is documented.
	Field string
	hidden string // hidden holds a value
}

// unexported explains a choice.
func unexported() {
	// FTR: tagged decision
	_ = 1
	// FIX: tagged shortcut
	_ = 2 //nolint:all
	// plain inline comment
	_ = 3
}

// Deprecated: use Exported.
var Old = 1
`)

	comments, err := commentlint.ScanGo("pkg/demo/demo.go", src)
	require.NoError(t, err)

	got := byFirstLine(comments)

	tests := []struct {
		first  string
		exempt string
		tag    string
	}{
		{first: "Copyright (c) 2026 Probo Inc <hello@probo.com>.", exempt: commentlint.ExemptLicense},
		{first: "Package demo is a fixture.", exempt: commentlint.ExemptExportedDoc},
		{first: "go:generate echo hi", exempt: commentlint.ExemptDirective},
		{first: "retired entity type, never reuse", exempt: commentlint.ExemptPlaceholder},
		{first: "Exported is documented.", exempt: commentlint.ExemptExportedDoc},
		{first: "Field is documented.", exempt: commentlint.ExemptExportedDoc},
		{first: "hidden holds a value"},
		{first: "unexported explains a choice."},
		{first: "FTR: tagged decision", tag: commentlint.TagFTR},
		{first: "FIX: tagged shortcut", tag: commentlint.TagFIX},
		{first: "nolint:all", exempt: commentlint.ExemptDirective},
		{first: "plain inline comment"},
		{first: "Deprecated: use Exported.", exempt: commentlint.ExemptExportedDoc},
	}

	for _, tt := range tests {
		c, ok := got[tt.first]
		if !assert.True(t, ok, "missing comment %q", tt.first) {
			continue
		}

		assert.Equal(t, tt.exempt, c.Exempt, tt.first)
		assert.Equal(t, tt.tag, c.Tag, tt.first)
	}

	assert.Equal(t, "hidden holds a value", commentlint.ContentLines(got["hidden holds a value"].Text)[0])
	assert.True(t, got["hidden holds a value"].Trailing)
	assert.Len(t, comments, len(tests))
}

func TestScanGo_GroupsAdjacentLines(t *testing.T) {
	t.Parallel()

	src := []byte(`package demo

func f() {
	// first line
	// second line
	_ = 1

	// separate group
	_ = 2
}
`)

	comments, err := commentlint.ScanGo("pkg/demo/demo.go", src)
	require.NoError(t, err)
	require.Len(t, comments, 2)

	assert.Equal(t, 4, comments[0].Start)
	assert.Equal(t, 5, comments[0].End)
	assert.Equal(t, []string{"first line", "second line"}, commentlint.ContentLines(comments[0].Text))
	assert.Equal(t, string(src[comments[0].StartOffset:comments[0].EndOffset]), "// first line\n\t// second line")
}

func TestScanGo_GeneratedFile(t *testing.T) {
	t.Parallel()

	src := []byte("// Code generated by gqlgen. DO NOT EDIT.\n\npackage demo\n\n// note\nvar x = 1\n")

	comments, err := commentlint.ScanGo("pkg/demo/generated.go", src)
	require.NoError(t, err)
	assert.Empty(t, comments)

	comments, err = commentlint.ScanGo("pkg/demo/schema.resolvers.go", src)
	require.NoError(t, err)
	assert.NotEmpty(t, comments)
}

func TestScan_YAML(t *testing.T) {
	t.Parallel()

	src := []byte(`# top comment
key: value # trailing note
script: |
  # not a comment, block scalar content
  echo hi
other: 1
`)

	comments, err := commentlint.Scan(".github/workflows/x.yaml", src)
	require.NoError(t, err)

	got := byFirstLine(comments)
	require.Len(t, comments, 2)
	assert.Contains(t, got, "top comment")
	assert.Contains(t, got, "trailing note")
	assert.True(t, got["trailing note"].Trailing)
}

func TestScan_ConfigDocs(t *testing.T) {
	t.Parallel()

	src := []byte("# port the server listens on\nport: 8080\n")

	comments, err := commentlint.Scan("contrib/helm/charts/probo/values.yaml", src)
	require.NoError(t, err)
	require.Len(t, comments, 1)
	assert.Equal(t, commentlint.ExemptConfigDoc, comments[0].Exempt)

	comments, err = commentlint.Scan(".env.example", []byte("# database URL\nDB=x\n"))
	require.NoError(t, err)
	require.Len(t, comments, 1)
	assert.Equal(t, commentlint.ExemptConfigDoc, comments[0].Exempt)
}

func TestScan_ShellHeredoc(t *testing.T) {
	t.Parallel()

	src := []byte(`#!/bin/sh
# real comment
cat <<EOF
# heredoc body
EOF
echo done # trailing
`)

	comments, err := commentlint.Scan("contrib/x.sh", src)
	require.NoError(t, err)

	got := byFirstLine(comments)
	assert.Contains(t, got, "real comment")
	assert.Contains(t, got, "trailing")
	assert.NotContains(t, got, "heredoc body")
}

func TestScan_SQLMigration(t *testing.T) {
	t.Parallel()

	src := []byte("-- add column\nALTER TABLE t ADD COLUMN c TEXT; -- why\n")

	comments, err := commentlint.Scan("pkg/coredata/migrations/20260101T000000Z.sql", src)
	require.NoError(t, err)
	require.NotEmpty(t, comments)

	for _, c := range comments {
		assert.Equal(t, commentlint.ExemptMigration, c.Exempt)
	}

	comments, err = commentlint.Scan("pkg/coredata/query.sql", src)
	require.NoError(t, err)
	require.NotEmpty(t, comments)
	assert.True(t, comments[0].Untagged())
}

func TestScan_MakeHelp(t *testing.T) {
	t.Parallel()

	src := []byte("build: ## Build everything\n\t@echo hi\n\n# internal note\nfoo:\n")

	comments, err := commentlint.Scan("GNUmakefile", src)
	require.NoError(t, err)

	got := byFirstLine(comments)
	assert.Equal(t, commentlint.ExemptMakeHelp, got["Build everything"].Exempt)
	assert.True(t, got["internal note"].Untagged())
}
