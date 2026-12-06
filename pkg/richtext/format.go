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

package richtext

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Format is the encoding an API client sends rich text in. Content is always
// stored as ProseMirror JSON.
type Format string

const (
	FormatProseMirrorJSON Format = "PROSEMIRROR_JSON"
	FormatMarkdown        Format = "MARKDOWN"
	FormatPlainText       Format = "PLAIN_TEXT"
)

// ToProseMirrorJSON converts content sent in format into ProseMirror document
// JSON. ProseMirror JSON and whitespace-only content are returned unchanged,
// so the caller's validation and empty-content defaults still apply.
func ToProseMirrorJSON(content string, format Format) (string, error) {
	if strings.TrimSpace(content) == "" {
		return content, nil
	}

	switch format {
	case FormatProseMirrorJSON:
		return content, nil
	case FormatMarkdown:
		return FromMarkdown(content)
	case FormatPlainText:
		return FromPlainText(content)
	default:
		return "", fmt.Errorf("unsupported rich text format %q", format)
	}
}

// FromMarkdown converts markdown into ProseMirror document JSON checked
// against DocumentSchema. See ParseMarkdown.
func FromMarkdown(src string) (string, error) {
	node, err := ParseMarkdown(src)
	if err != nil {
		return "", fmt.Errorf("cannot parse markdown: %w", err)
	}

	encoded, err := json.Marshal(node)
	if err != nil {
		return "", fmt.Errorf("cannot marshal markdown document: %w", err)
	}

	return string(encoded), nil
}
