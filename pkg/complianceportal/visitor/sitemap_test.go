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

package visitor

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	portal "go.probo.inc/probo/pkg/complianceportal"
)

func TestSitemapTemplate_LocalePrefixedPaths(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	err := sitemapTmpl.Execute(
		&buf,
		sitemapData{
			BaseURL: "https://acme.example.com",
			Locale:  portal.DefaultLocale,
			Documents: []string{
				"privacy-policy",
				"eyJhbGciOiJIUzI1NiJ9",
			},
		},
	)
	require.NoError(t, err)

	body := buf.String()
	assert.Contains(t, body, "<loc>https://acme.example.com/en</loc>")
	assert.Contains(t, body, "<loc>https://acme.example.com/en/documents</loc>")
	assert.Contains(t, body, "<loc>https://acme.example.com/en/subprocessors</loc>")
	assert.Contains(t, body, "<loc>https://acme.example.com/en/updates</loc>")
	assert.Contains(t, body, "<loc>https://acme.example.com/en/documents/privacy-policy</loc>")
	assert.Contains(t, body, "<loc>https://acme.example.com/en/documents/eyJhbGciOiJIUzI1NiJ9</loc>")
	assert.NotContains(t, body, "/overview")
	assert.NotContains(t, body, "https://acme.example.com/documents</loc>")
}
