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

// Package commentlint finds code comments and checks that every comment
// which is not exempt carries a FTR: (decision record) or FIX: (known
// shortcut) tag.
//
// Go files are read with go/ast. SQL, YAML, shell, Makefile, CSS,
// GraphQL, Terraform, templates and similar files are read with a
// line-based scanner. TypeScript and JavaScript are checked by the
// @probo/eslint-config comment-tag rule instead.
package commentlint

import (
	"path"
	"regexp"
	"strings"
)

type (
	// Comment is one comment group: adjacent whole-line comments merge
	// into one group, while trailing and block comments stand alone.
	Comment struct {
		File        string `json:"file"`
		Lang        string `json:"lang"`
		Start       int    `json:"start"`
		End         int    `json:"end"`
		StartOffset int    `json:"start_offset"`
		EndOffset   int    `json:"end_offset"`
		Style       string `json:"style"`
		Trailing    bool   `json:"trailing"`
		Kind        string `json:"kind"`
		Owner       string `json:"owner,omitempty"`
		Text        string `json:"text"`
		Next        string `json:"next"`
		Exempt      string `json:"exempt,omitempty"`
		Tag         string `json:"tag,omitempty"`
	}
)

const (
	TagFTR = "FTR"
	TagFIX = "FIX"

	ExemptLicense     = "license"
	ExemptDirective   = "directive"
	ExemptCodegen     = "codegen"
	ExemptMigration   = "migration"
	ExemptPlaceholder = "placeholder"
	ExemptExportedDoc = "exported_doc"
	ExemptDeprecated  = "deprecated"
	ExemptConfigDoc   = "config_doc"
	ExemptMakeHelp    = "make_help"
	ExemptTestOutput  = "example_output"
)

var (
	markerRe     = regexp.MustCompile(`^(\{\{-?\s*/\*|/\*\*?|<!--|<#|//+|--|#+|\*/|\*)`)
	closeRe      = regexp.MustCompile(`(\*/\s*-?\}\}|\*/|-->|#>)\s*$`)
	tagRe        = regexp.MustCompile(`^(FTR|FIX):`)
	deprecatedRe = regexp.MustCompile(`(?m)^(//|\*|/\*\*?)?\s*(Deprecated:|@deprecated\b)`)
	licenseRe    = regexp.MustCompile(`Copyright \(c\)|Permission is hereby granted`)
	excludeRe    = regexp.MustCompile(
		`(^|/)(node_modules|vendor|__generated__|testdata|dist)/` +
			`|^pkg/automerge/internal/testsupport/reference/` +
			`|\.min\.`,
	)
)

// Untagged reports whether c must carry a tag but does not.
func (c Comment) Untagged() bool {
	return c.Exempt == "" && c.Tag == ""
}

// ContentLines returns the comment text with comment markers removed and
// leading and trailing blank lines dropped.
func ContentLines(text string) []string {
	var out []string

	for line := range strings.SplitSeq(text, "\n") {
		s := strings.TrimSpace(line)
		s = markerRe.ReplaceAllString(s, "")
		s = closeRe.ReplaceAllString(s, "")
		s = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(s), "*"))
		out = append(out, s)
	}

	for len(out) > 0 && out[0] == "" {
		out = out[1:]
	}

	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}

	return out
}

// TagOf returns the tag of a comment text, or the empty string.
func TagOf(text string) string {
	lines := ContentLines(text)
	if len(lines) == 0 {
		return ""
	}

	m := tagRe.FindStringSubmatch(lines[0])
	if m == nil {
		return ""
	}

	return m[1]
}

// Area returns the ratchet bucket of a repository-relative path: the
// first two path elements under the main source trees, the top-level
// directory elsewhere, and "(root)" for files at the repository root.
func Area(file string) string {
	parts := strings.Split(file, "/")
	if len(parts) == 1 {
		return "(root)"
	}

	switch parts[0] {
	case "pkg", "apps", "packages", "cmd", "e2e", "internal", "contrib":
		if len(parts) > 2 {
			return parts[0] + "/" + parts[1]
		}
	}

	return parts[0]
}

// Excluded reports whether a repository-relative path is vendored,
// generated or test data and is never scanned.
func Excluded(file string) bool {
	return excludeRe.MatchString(file)
}

// Scan returns the comments of one file. It returns nil for files whose
// language is not handled here.
func Scan(file string, src []byte) ([]Comment, error) {
	if Excluded(file) {
		return nil, nil
	}

	if path.Ext(file) == ".go" {
		return ScanGo(file, src)
	}

	lang := otherLang(file)
	if lang == "" {
		return nil, nil
	}

	return scanOther(file, lang, src), nil
}

func finish(c *Comment) {
	c.Tag = TagOf(c.Text)

	if c.Exempt == "" && licenseRe.MatchString(c.Text) {
		c.Exempt = ExemptLicense
	}

	if c.Exempt == "" && deprecatedRe.MatchString(c.Text) {
		c.Exempt = ExemptDeprecated
	}
}

func nextCode(lines []string, end int, linePrefix string) string {
	var out []string

	for i := end; i < len(lines) && len(out) < 3; i++ {
		t := strings.TrimSpace(lines[i])
		if t == "" || (linePrefix != "" && strings.HasPrefix(t, linePrefix)) {
			continue
		}

		out = append(out, t)
	}

	return strings.Join(out, "\n")
}
