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

package commentlint

import (
	"regexp"
	"strings"
	"unicode"
)

const (
	FindingInvalidTag = "invalid_tag"
	FindingExcuse     = "excuse"
	FindingTautology  = "tautology"

	maxTautologyWords = 6
)

var (
	looseTagRe  = regexp.MustCompile(`^(?i:ftr|fix)\s*:|^FTR\b`)
	strictTagRe = regexp.MustCompile(`^(FTR|FIX): \S`)
	excuseRe    = regexp.MustCompile(`^(TODO|FIXME|XXX|HACK)\b`)
	wordRe      = regexp.MustCompile(`[A-Za-z]+|[0-9]+`)
	identRe     = regexp.MustCompile(`[A-Za-z0-9]+`)

	stopWords = map[string]bool{
		"a": true, "an": true, "the": true, "of": true, "to": true,
		"for": true, "and": true, "or": true, "in": true, "on": true,
		"at": true, "by": true, "with": true, "from": true, "into": true,
		"is": true, "are": true, "be": true, "this": true, "that": true,
		"it": true, "its": true, "as": true, "all": true, "each": true,
	}
)

// Finding returns what is wrong with a comment, or the empty string when
// nothing is: exempt comments, tagged comments and plain documentation are
// all fine.
func (c Comment) Finding() string {
	if c.Exempt != "" {
		return ""
	}

	lines := ContentLines(c.Text)
	if len(lines) == 0 {
		return ""
	}

	if looseTagRe.MatchString(lines[0]) && !strictTagRe.MatchString(lines[0]) {
		return FindingInvalidTag
	}

	if c.Tag != "" {
		return ""
	}

	if excuseRe.MatchString(lines[0]) {
		return FindingExcuse
	}

	if len(lines) == 1 && Tautology(lines[0], c.Next) {
		return FindingTautology
	}

	return ""
}

// Tautology reports whether a one-line comment only names things that the
// first line of the code it annotates already spells out, such as
// "// Create user" above createUser(...) or "// 30 seconds" next to
// 30 * time.Second. It is deliberately narrow: at most six significant
// words, all of which must appear in the code.
func Tautology(comment, code string) bool {
	code, _, _ = strings.Cut(code, "\n")
	if strings.TrimSpace(code) == "" {
		return false
	}

	var words []string

	for _, w := range wordRe.FindAllString(comment, -1) {
		w = strings.ToLower(w)
		if !stopWords[w] {
			words = append(words, w)
		}
	}

	if len(words) == 0 || len(words) > maxTautologyWords {
		return false
	}

	codeWords := CodeWords(code)

	for _, w := range words {
		found := false

		for _, cw := range codeWords {
			if sameWord(w, cw) {
				found = true

				break
			}
		}

		if !found {
			return false
		}
	}

	return true
}

// CodeWords splits the identifiers and numbers of a line of code into
// lower-case words: HTTPServer, http_server and http-server all give
// "http" and "server".
func CodeWords(code string) []string {
	var out []string

	for _, ident := range identRe.FindAllString(code, -1) {
		runes := []rune(ident)
		start := 0

		for i := 1; i < len(runes); i++ {
			prev, cur := runes[i-1], runes[i]
			lowerToUpper := unicode.IsLower(prev) && unicode.IsUpper(cur)
			acronymEnd := unicode.IsUpper(prev) && unicode.IsUpper(cur) &&
				i+1 < len(runes) && unicode.IsLower(runes[i+1])
			digitEdge := unicode.IsDigit(prev) != unicode.IsDigit(cur)

			if lowerToUpper || acronymEnd || digitEdge {
				out = append(out, strings.ToLower(string(runes[start:i])))
				start = i
			}
		}

		out = append(out, strings.ToLower(string(runes[start:])))
	}

	return out
}

func sameWord(a, b string) bool {
	if a == b {
		return true
	}

	if len(a) > len(b) {
		a, b = b, a
	}

	return len(a) >= 3 && strings.HasPrefix(b, a) && len(b)-len(a) <= 3
}
