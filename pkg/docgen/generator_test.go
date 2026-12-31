// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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

package docgen

import (
	"encoding/json"
	"html/template"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/coredata"
)

func TestRenderHTML(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name            string
		data            DocumentData
		wantContains    []string
		wantNotContains []string
	}{
		{
			name: "basic document with all fields",
			data: DocumentData{
				Title: "Test Document",
				Content: json.RawMessage(
					[]byte(`{"type":"doc","content":[{"type":"heading","attrs":{"level":1},"content":[{"type":"text","text":"Main Title"}]},{"type":"paragraph","content":[{"type":"text","text":"This is "},{"type":"text","marks":[{"type":"bold"}],"text":"bold"},{"type":"text","text":" text with "},{"type":"text","marks":[{"type":"italic"}],"text":"italic"},{"type":"text","text":" formatting."}]}]}`),
				),
				Major:          1,
				Classification: ClassificationPublic,
				Approvers:      []string{"John Doe"},
				PublishedAt:    &now,
				Signatures: []SignatureData{
					{
						SignedBy:    "Alice Smith",
						SignedAt:    &now,
						State:       coredata.DocumentVersionSignatureStateSigned,
						RequestedAt: now,
					},
				},
			},
			wantContains: []string{
				"Test Document",
				"<h1>Main Title</h1>",
				"<strong>bold</strong>",
				"<em>italic</em>",
				"<td>1.0</td>",
				"PUBLIC",
				"John Doe",
				"Alice Smith",
			},
		},
		{
			name: "document with HTML characters that need escaping",
			data: DocumentData{
				Title:     "Test & <Script> Title",
				Content:   json.RawMessage([]byte("Normal markdown content")),
				Approvers: []string{"John <script>alert('xss')</script> Doe"},
				Signatures: []SignatureData{
					{
						SignedBy: "Alice & <Bob>",
						State:    coredata.DocumentVersionSignatureStateRequested,
					},
				},
			},
			wantContains: []string{
				"Test &amp; &lt;Script&gt; Title",
				"John &lt;script&gt;alert(&#39;xss&#39;)&lt;/script&gt; Doe",
				"Alice &amp; &lt;Bob&gt;",
			},
			wantNotContains: []string{
				"<script>alert('xss')</script>",
				"Test & <Script> Title",
			},
		},
		{
			name: "document with prosemirror content",
			data: DocumentData{
				Title: "ProseMirror Test",
				Content: json.RawMessage([]byte(
					`{"type":"doc","content":[` +
						`{"type":"heading","attrs":{"level":2},"content":[{"type":"text","text":"Section 1"}]},` +
						`{"type":"bulletList","content":[` +
						`{"type":"listItem","content":[{"type":"paragraph","content":[{"type":"text","text":"Item 1"}]}]},` +
						`{"type":"listItem","content":[{"type":"paragraph","content":[{"type":"text","text":"Item 2"}]}]}` +
						`]},` +
						`{"type":"paragraph","content":[` +
						`{"type":"text","marks":[{"type":"bold"}],"text":"Bold text"},` +
						`{"type":"text","text":" and "},` +
						`{"type":"text","marks":[{"type":"italic"}],"text":"italic text"}` +
						`]},` +
						`{"type":"codeBlock","content":[{"type":"text","text":"code block"}]}` +
						`]}`,
				)),
			},
			wantContains: []string{
				"<h2>Section 1</h2>",
				"<ul>",
				"<li><p>Item 1</p></li>",
				"<li><p>Item 2</p></li>",
				"</ul>",
				"<strong>Bold text</strong>",
				"<em>italic text</em>",
				"<pre><code>code block</code></pre>",
			},
		},
		{
			name: "document with all classification types",
			data: DocumentData{
				Title:          "Classification Test",
				Classification: ClassificationConfidential,
			},
			wantContains: []string{"CONFIDENTIAL"},
		},
		{
			name: "empty document",
			data: DocumentData{},
			wantContains: []string{
				"<!DOCTYPE html>",
				"<html",
				"</html>",
			},
		},
		{
			name: "document with multiple signatures in different states",
			data: DocumentData{
				Title: "Signatures Test",
				Signatures: []SignatureData{
					{
						SignedBy:    "Signer 1",
						SignedAt:    &now,
						State:       coredata.DocumentVersionSignatureStateSigned,
						RequestedAt: now,
					},
					{
						SignedBy:    "Signer 2",
						State:       coredata.DocumentVersionSignatureStateRequested,
						RequestedAt: now,
					},
				},
			},
			wantContains: []string{
				"Signer 1",
				"Signer 2",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := RenderHTML(tt.data)
			require.NoError(t, err)
			require.NotEmpty(t, result)

			resultStr := string(result)

			// Check that all expected content is present
			for _, want := range tt.wantContains {
				assert.Contains(t, resultStr, want, "Expected content not found: %s", want)
			}

			// Check that unwanted content is not present
			for _, wantNot := range tt.wantNotContains {
				assert.NotContains(t, resultStr, wantNot, "Unwanted content found: %s", wantNot)
			}

			// Basic HTML structure validation
			assert.Contains(t, resultStr, "<!DOCTYPE html>")
			assert.Contains(t, resultStr, "<html")
			assert.Contains(t, resultStr, "</html>")
			assert.Contains(t, resultStr, "<head>")
			assert.Contains(t, resultStr, "</head>")
			assert.Contains(t, resultStr, "<body>")
			assert.Contains(t, resultStr, "</body>")
		})
	}
}

func TestRenderHTML_FileLink(t *testing.T) {
	t.Parallel()

	result, err := RenderHTML(DocumentData{
		Title:   "Files",
		BaseURL: "http://localhost:8080",
		Content: json.RawMessage([]byte(
			`{"type":"doc","content":[{"type":"file","attrs":{"fileId":"file-1","fileName":"policy.pdf","mimeType":"application/pdf","size":12}}]}`,
		)),
	})
	require.NoError(t, err)

	html := string(result)
	assert.Contains(t, html, `<base href="http://localhost:8080">`)
	assert.Contains(t, html, `<a href="http://localhost:8080/api/files/v1/file-1" class="document-file">policy.pdf</a>`)

	escaped, err := RenderHTML(DocumentData{
		Title:   "Files",
		BaseURL: "http://localhost:8080",
		Content: json.RawMessage([]byte(
			`{"type":"doc","content":[{"type":"file","attrs":{"fileId":"file-1","fileName":"<script>alert(1).pdf","mimeType":"application/pdf","size":12}}]}`,
		)),
	})
	require.NoError(t, err)

	escapedHTML := string(escaped)
	assert.Contains(t, escapedHTML, `<a href="http://localhost:8080/api/files/v1/file-1" class="document-file">&lt;script&gt;alert(1).pdf</a>`)
	assert.NotContains(t, escapedHTML, "<script>alert(1).pdf")
}

func TestRenderHTML_ErrorHandling(t *testing.T) {
	data := DocumentData{
		Title: "Valid Document",
		Content: json.RawMessage(
			[]byte(`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Valid content"}]}]}`),
		),
	}

	result, err := RenderHTML(data)
	assert.NoError(t, err)
	assert.NotEmpty(t, result)
}

func TestTemplateFunctions(t *testing.T) {
	t.Run("now function", func(t *testing.T) {
		nowFunc := templateFuncs["now"].(func() time.Time)
		result := nowFunc()
		assert.True(t, time.Since(result) < time.Second)
	})

	t.Run("eq function", func(t *testing.T) {
		eqFunc := templateFuncs["eq"].(func(any, any) bool)
		assert.True(t, eqFunc("test", "test"))
		assert.False(t, eqFunc("test", "other"))
		assert.True(t, eqFunc(0, 0))
		assert.False(t, eqFunc(0, 1))
	})

	t.Run("lower function", func(t *testing.T) {
		lowerFunc := templateFuncs["lower"].(func(string) string)
		assert.Equal(t, "hello world", lowerFunc("HELLO WORLD"))
		assert.Equal(t, "test", lowerFunc("Test"))
	})

	t.Run("classificationString function", func(t *testing.T) {
		classFunc := templateFuncs["classificationString"].(func(Classification) string)
		assert.Equal(t, "PUBLIC", classFunc(ClassificationPublic))
		assert.Equal(t, "CONFIDENTIAL", classFunc(ClassificationConfidential))
	})

	t.Run("ProseMirrorJSONToHTML", func(t *testing.T) {
		result := ProseMirrorJSONToHTML(json.RawMessage(
			[]byte(`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"plain "},{"type":"text","marks":[{"type":"bold"}],"text":"bold"}]}]}`),
		), "")
		assert.Contains(t, string(result), "<strong>bold</strong>")

		result = ProseMirrorJSONToHTML(json.RawMessage(
			[]byte(`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"simple text"}]}]}`),
		), "")
		assert.Contains(t, string(result), "<p>simple text</p>")

		result = ProseMirrorJSONToHTML(json.RawMessage([]byte("**not** json")), "")
		assert.Contains(t, string(result), "<p>**not** json</p>")

		result = ProseMirrorJSONToHTML(nil, "")
		assert.Equal(t, template.HTML(""), result)
	})
}

func TestClassificationConstants(t *testing.T) {
	tests := []struct {
		name           string
		classification Classification
		expected       string
	}{
		{"public", ClassificationPublic, "PUBLIC"},
		{"internal", ClassificationInternal, "INTERNAL"},
		{"confidential", ClassificationConfidential, "CONFIDENTIAL"},
		{"secret", ClassificationSecret, "SECRET"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, string(tt.classification))
		})
	}
}

func TestHTMLEscaping(t *testing.T) {
	dangerousData := DocumentData{
		Title:     "<script>alert('xss')</script>",
		Approvers: []string{"User & <Company>"},
		Signatures: []SignatureData{
			{
				SignedBy: "<malicious>tag",
				State:    coredata.DocumentVersionSignatureStateRequested,
			},
		},
	}

	result, err := RenderHTML(dangerousData)
	require.NoError(t, err)

	resultStr := string(result)

	// Verify dangerous content is escaped
	assert.NotContains(t, resultStr, "<script>alert('xss')</script>")
	assert.NotContains(t, resultStr, "<malicious>tag")
	assert.Contains(t, resultStr, "&lt;script&gt;")
	assert.Contains(t, resultStr, "&amp;")
	assert.Contains(t, resultStr, "&#39;")
}

func TestProseMirrorContentRendering(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    []string
	}{
		{
			name: "headers",
			content: `{"type":"doc","content":[` +
				`{"type":"heading","attrs":{"level":1},"content":[{"type":"text","text":"H1"}]},` +
				`{"type":"heading","attrs":{"level":2},"content":[{"type":"text","text":"H2"}]},` +
				`{"type":"heading","attrs":{"level":3},"content":[{"type":"text","text":"H3"}]}` +
				`]}`,
			want: []string{"<h1>H1</h1>", "<h2>H2</h2>", "<h3>H3</h3>"},
		},
		{
			name: "emphasis",
			content: `{"type":"doc","content":[{"type":"paragraph","content":[` +
				`{"type":"text","marks":[{"type":"bold"}],"text":"bold"},` +
				`{"type":"text","text":" and "},` +
				`{"type":"text","marks":[{"type":"italic"}],"text":"italic"}` +
				`]}]}`,
			want: []string{"<strong>bold</strong>", "<em>italic</em>"},
		},
		{
			name: "lists",
			content: `{"type":"doc","content":[{"type":"bulletList","content":[` +
				`{"type":"listItem","content":[{"type":"paragraph","content":[{"type":"text","text":"Item 1"}]}]},` +
				`{"type":"listItem","content":[{"type":"paragraph","content":[{"type":"text","text":"Item 2"}]}]}` +
				`]}]}`,
			want: []string{"<ul>", "<li><p>Item 1</p></li>", "<li><p>Item 2</p></li>", "</ul>"},
		},
		{
			name: "paragraphs",
			content: `{"type":"doc","content":[` +
				`{"type":"paragraph","content":[{"type":"text","text":"Paragraph 1"}]},` +
				`{"type":"paragraph","content":[{"type":"text","text":"Paragraph 2"}]}` +
				`]}`,
			want: []string{"<p>Paragraph 1</p>", "<p>Paragraph 2</p>"},
		},
		{
			name: "code",
			content: `{"type":"doc","content":[` +
				`{"type":"paragraph","content":[{"type":"text","marks":[{"type":"code"}],"text":"inline code"}]},` +
				`{"type":"paragraph","content":[{"type":"text","text":" and "}]},` +
				`{"type":"codeBlock","content":[{"type":"text","text":"code block"}]}` +
				`]}`,
			want: []string{"<code>inline code</code>", "<pre><code>code block</code></pre>"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := DocumentData{
				Title:   "ProseMirror Test",
				Content: json.RawMessage([]byte(tt.content)),
			}

			result, err := RenderHTML(data)
			require.NoError(t, err)

			resultStr := string(result)
			for _, want := range tt.want {
				assert.Contains(t, resultStr, want)
			}
		})
	}
}

func TestDocumentVersionSignatureStates(t *testing.T) {
	now := time.Now()

	states := []coredata.DocumentVersionSignatureState{
		coredata.DocumentVersionSignatureStateRequested,
		coredata.DocumentVersionSignatureStateSigned,
		// Add other states if they exist
	}

	for _, state := range states {
		t.Run(string(state), func(t *testing.T) {
			data := DocumentData{
				Title: "State Test",
				Signatures: []SignatureData{
					{
						SignedBy:    "Test User",
						State:       state,
						RequestedAt: now,
					},
				},
			}

			result, err := RenderHTML(data)
			assert.NoError(t, err)
			assert.NotEmpty(t, result)
		})
	}
}

func TestLargeContent(t *testing.T) {
	var largeContent strings.Builder
	largeContent.WriteString(`{"type":"doc","content":[`)

	for i := range 1000 {
		if i > 0 {
			largeContent.WriteByte(',')
		}

		largeContent.WriteString(`{"type":"heading","attrs":{"level":1},"content":[{"type":"text","text":"Section `)
		largeContent.WriteByte(byte('A' + i%26))
		largeContent.WriteString(`"}]},`)
		largeContent.WriteString(`{"type":"paragraph","content":[` +
			`{"type":"text","text":"This is a paragraph with "},` +
			`{"type":"text","marks":[{"type":"bold"}],"text":"bold"},` +
			`{"type":"text","text":" and "},` +
			`{"type":"text","marks":[{"type":"italic"}],"text":"italic"},` +
			`{"type":"text","text":" text."}` +
			`]},`)
		largeContent.WriteString(`{"type":"bulletList","content":[` +
			`{"type":"listItem","content":[{"type":"paragraph","content":[{"type":"text","text":"List item 1"}]}]},` +
			`{"type":"listItem","content":[{"type":"paragraph","content":[{"type":"text","text":"List item 2"}]}]},` +
			`{"type":"listItem","content":[{"type":"paragraph","content":[{"type":"text","text":"List item 3"}]}]}` +
			`]}`)
	}

	largeContent.WriteString(`]}`)

	data := DocumentData{
		Title:   "Large Document",
		Content: json.RawMessage([]byte(largeContent.String())),
	}

	result, err := RenderHTML(data)
	assert.NoError(t, err)
	assert.NotEmpty(t, result)
	assert.True(t, len(result) > 10000) // Should be reasonably large
}

func BenchmarkGenerateHTML(b *testing.B) {
	now := time.Now()

	data := DocumentData{
		Title: "Benchmark Document",
		Content: json.RawMessage([]byte(
			`{"type":"doc","content":[` +
				`{"type":"heading","attrs":{"level":1},"content":[{"type":"text","text":"Title"}]},` +
				`{"type":"paragraph","content":[` +
				`{"type":"text","text":"This is "},` +
				`{"type":"text","marks":[{"type":"bold"}],"text":"bold"},` +
				`{"type":"text","text":" text with "},` +
				`{"type":"text","marks":[{"type":"italic"}],"text":"italic"},` +
				`{"type":"text","text":" formatting."}` +
				`]},` +
				`{"type":"bulletList","content":[` +
				`{"type":"listItem","content":[{"type":"paragraph","content":[{"type":"text","text":"Item 1"}]}]},` +
				`{"type":"listItem","content":[{"type":"paragraph","content":[{"type":"text","text":"Item 2"}]}]}` +
				`]}` +
				`]}`,
		)),
		Major:          1,
		Classification: ClassificationPublic,
		Approvers:      []string{"John Doe"},
		PublishedAt:    &now,
		Signatures: []SignatureData{
			{
				SignedBy:    "Alice Smith",
				SignedAt:    &now,
				State:       coredata.DocumentVersionSignatureStateSigned,
				RequestedAt: now,
			},
		},
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, err := RenderHTML(data)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func TestRenderHTML_EffectiveDate(t *testing.T) {
	t.Parallel()

	effectiveDate := time.Date(2026, time.March, 15, 0, 0, 0, 0, time.UTC)

	t.Run(
		"present",
		func(t *testing.T) {
			t.Parallel()

			htmlBytes, err := RenderHTML(
				DocumentData{
					Title:          "Policy",
					Major:          1,
					Minor:          0,
					Classification: ClassificationInternal,
					EffectiveDate:  &effectiveDate,
				},
			)
			require.NoError(t, err)

			htmlStr := string(htmlBytes)
			assert.Contains(t, htmlStr, "<td>Effective Date</td>")
			assert.Contains(t, htmlStr, "<td>March 15, 2026</td>")
		},
	)

	t.Run(
		"absent",
		func(t *testing.T) {
			t.Parallel()

			htmlBytes, err := RenderHTML(
				DocumentData{
					Title:          "Policy",
					Major:          1,
					Minor:          0,
					Classification: ClassificationInternal,
				},
			)
			require.NoError(t, err)

			htmlStr := string(htmlBytes)
			assert.NotContains(t, htmlStr, "Effective Date")
		},
	)
}
