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

package markdown

import (
	"regexp"
	"strings"

	"github.com/yuin/goldmark/util"
)

var (
	characterReferencePattern = regexp.MustCompile(`&(#?[0-9A-Za-z]+;)`)
	destinationEscaper        = strings.NewReplacer(`(`, `\(`, `)`, `\)`)
	titleEscaper              = strings.NewReplacer(
		`\`, `\\`,
		`"`, `\"`,
		`|`, `\|`,
		"\t", "&#9;",
		"\n", "&#10;",
		"\r", "&#13;",
	)
)

// WriteLinkTarget appends the "(destination "title")" part of a link or an
// image. The destination must come from prosemirror.SafeLinkHref or
// prosemirror.SafeImageSrc, which encode everything but parentheses.
func (w *Writer) WriteLinkTarget(destination string, title *string) {
	w.buf.WriteByte('(')
	w.buf.WriteString(destinationEscaper.Replace(escapeCharacterReferences(destination)))

	if title != nil {
		// A raw line break could end the paragraph, and the link with it, so
		// the escaper writes line breaks as character references.
		w.buf.WriteString(` "`)
		w.buf.WriteString(titleEscaper.Replace(escapeCharacterReferences(*title)))
		w.buf.WriteByte('"')
	}

	w.buf.WriteByte(')')
}

// escapeCharacterReferences keeps text such as "&colon;" literal. A Markdown
// parser would otherwise decode it and could turn "javascript&colon;" into a
// scheme after the URL was checked.
func escapeCharacterReferences(s string) string {
	// Most links have no reference, and the pattern allocates even then.
	if !strings.Contains(s, "&") {
		return s
	}

	return characterReferencePattern.ReplaceAllString(s, "&amp;$1")
}

// unescapeLinkText decodes the backslash escapes and character references of a
// link destination or title, which goldmark leaves as written in the source.
func unescapeLinkText(raw []byte) string {
	return string(util.ResolveEntityNames(util.ResolveNumericReferences(util.UnescapePunctuations(raw))))
}
