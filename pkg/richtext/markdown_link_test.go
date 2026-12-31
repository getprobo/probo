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

package richtext_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/prosemirror"
	"go.probo.inc/probo/pkg/richtext"
)

func linkDocument(t *testing.T, attrs prosemirror.LinkAttrs) string {
	t.Helper()

	rawAttrs, err := json.Marshal(attrs)
	require.NoError(t, err)

	content, err := json.Marshal(prosemirror.Node{
		Type: prosemirror.NodeDoc,
		Content: []prosemirror.Node{{
			Type: prosemirror.NodeParagraph,
			Content: []prosemirror.Node{{
				Type:  prosemirror.NodeText,
				Text:  "click",
				Marks: []prosemirror.Mark{{Type: prosemirror.MarkLink, Attrs: rawAttrs}},
			}},
		}},
	})
	require.NoError(t, err)

	return string(content)
}

// roundTripLinks renders content to markdown, parses the output with a real
// markdown parser, and returns the text and the links a reader would see.
func roundTripLinks(t *testing.T, content string) (string, []prosemirror.LinkAttrs) {
	t.Helper()

	node, err := prosemirror.Parse(content)
	require.NoError(t, err)

	markdown, err := richtext.DocumentMarkdown.Render(node)
	require.NoError(t, err)

	parsed, err := richtext.ParseMarkdown(markdown)
	require.NoError(t, err)

	var (
		text  string
		links []prosemirror.LinkAttrs
	)

	prosemirror.Walk(&parsed, func(n *prosemirror.Node) bool {
		text += n.Text

		for _, mark := range n.Marks {
			if mark.Type != prosemirror.MarkLink {
				continue
			}

			attrs, err := mark.LinkAttrs()
			require.NoError(t, err)

			links = append(links, attrs)
		}

		return true
	})

	return text, links
}

func TestDocumentMarkdown_LinkCannotBreakOut(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		href string
		want string
	}{
		{"nested link", "https://ok.test/)[x](https://evil.test)", "https://ok.test/)%5Bx%5D(https://evil.test)"},
		{"nested javascript link", "https://ok.test/)[x](javascript:alert(1))", "https://ok.test/)%5Bx%5D(javascript:alert(1))"},
		{"fragment", "#)[x](javascript:alert(1))", "#)%5Bx%5D(javascript:alert(1))"},
		{"rooted path", "/a)[x](javascript:alert(1))", "/a)%5Bx%5D(javascript:alert(1))"},
		{"relative path", "a)[x](/evil)", "a)%5Bx%5D(/evil)"},
		{"line breaks", "#a)\n\n[x](https://evil.test)", "#a)%0A%0A%5Bx%5D(https://evil.test)"},
		{"unicode space", "#a\u2028b", "#a%E2%80%A8b"},
		{"autolink", "#)<https://evil.test>", "#)%3Chttps://evil.test%3E"},
		{"trailing backslash", `#a\`, "#a%5C"},
		{"percent sign", "/files/100%", "/files/100%25"},
		{"percent sign in a query", "https://ok.test/?q=5%&r=%zz", "https://ok.test/?q=5%25&r=%25zz"},
		{"percent escape", "/a%20b%2f", "/a%20b%2f"},
		{"unicode path", "https://ok.test/é/日本", "https://ok.test/é/日本"},
		{"title injection", `#a "title"`, "#a%20%22title%22"},
		{"entity encoded parenthesis", "https://ok.test/&rpar;", "https://ok.test/&rpar;"},
		{"entity encoded scheme", "javascript&colon;alert(1)", "javascript&colon;alert(1)"},
		{"numeric entity encoded scheme", "javascript&#58;alert(1)", "javascript&#58;alert(1)"},
		{"balanced parentheses", "https://ok.test/Foo_(bar)", "https://ok.test/Foo_(bar)"},
		{"query string", "https://ok.test/?a=1&copy=2#c", "https://ok.test/?a=1&copy=2#c"},
		{"ipv6 host", "http://[2001:db8::1]:8080/a", "http://[2001:db8::1]:8080/a"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			text, links := roundTripLinks(t, linkDocument(t, prosemirror.LinkAttrs{Href: tt.href}))

			assert.Equal(t, "click", text)
			require.Len(t, links, 1)
			assert.Equal(t, tt.want, links[0].Href)
		})
	}
}

func TestDocumentMarkdown_LinkTitleCannotBreakOut(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		title string
		want  string
	}{
		{"quotes", `a "b" c`, `a "b" c`},
		{"backslash before quote", `a\")[x](https://evil.test)`, `a\")[x](https://evil.test)`},
		{"trailing backslash", `a\`, `a\`},
		{"blank line", "a\n\n[x](https://evil.test)", "a\n\n[x](https://evil.test)"},
		{"line that starts a block", "a\n# b\n- c\n```\n> d", "a\n# b\n- c\n```\n> d"},
		{"whitespace", " a  b\nc\td\r\ne ", " a  b\nc\td\r\ne "},
		{"character reference", "a&#10;b", "a&#10;b"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			text, links := roundTripLinks(
				t,
				linkDocument(t, prosemirror.LinkAttrs{Href: "https://ok.test", Title: &tt.title}),
			)

			assert.Equal(t, "click", text)
			require.Len(t, links, 1)
			assert.Equal(t, "https://ok.test", links[0].Href)
			require.NotNil(t, links[0].Title)
			assert.Equal(t, tt.want, *links[0].Title)
		})
	}
}

func TestDocumentSchema_SanitizeEncodesLinkHref(t *testing.T) {
	t.Parallel()

	sanitized, err := richtext.DocumentSchema.Sanitize(
		linkDocument(t, prosemirror.LinkAttrs{Href: "https://ok.test/)[x](https://evil.test)"}),
	)
	require.NoError(t, err)
	assert.Contains(t, sanitized, `"https://ok.test/)%5Bx%5D(https://evil.test)"`)

	again, err := richtext.DocumentSchema.Sanitize(sanitized)
	require.NoError(t, err)
	assert.Equal(t, sanitized, again)
}

func TestDocumentMarkdown_ImageCannotBreakOut(t *testing.T) {
	t.Parallel()

	src := "https://ok.test/a.png)[x](https://evil.test)"
	title := `a\")[x](https://evil.test)`

	attrs, err := json.Marshal(prosemirror.ImageAttrs{Src: src, Title: &title})
	require.NoError(t, err)

	markdown, err := richtext.DocumentMarkdown.Render(prosemirror.Node{
		Type:    prosemirror.NodeDoc,
		Content: []prosemirror.Node{{Type: prosemirror.NodeImage, Attrs: attrs}},
	})
	require.NoError(t, err)

	parsed, err := richtext.ParseMarkdown(markdown)
	require.NoError(t, err)
	require.Len(t, parsed.Content, 1)
	require.Equal(t, prosemirror.NodeImage, parsed.Content[0].Type)

	image, err := parsed.Content[0].ImageAttrs()
	require.NoError(t, err)
	assert.Equal(t, "https://ok.test/a.png)%5Bx%5D(https://evil.test)", image.Src)
	require.NotNil(t, image.Title)
	assert.Equal(t, title, *image.Title)
}
