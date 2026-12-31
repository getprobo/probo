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

package urlsafe_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.probo.inc/probo/pkg/prosemirror/internal/urlsafe"
)

func TestLinkHref_EncodesIllegalCharacters(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		href string
		want string
	}{
		{"invalid utf-8", "/a\xff\xc3b", "/a%FF%C3b"},
		{"replacement character", "/a\uFFFDb", "/a\uFFFDb"},
		{"trailing percent sign", "/files/100%", "/files/100%25"},
		{"truncated escape", "#a%2", "#a%252"},
		{"malformed escape", "/a%zz", "/a%25zz"},
		{"existing escape", "/a%20b", "/a%20b"},
		{"unicode", "/é", "/é"},
		{"ipv6 host", "http://[2001:db8::1]:80/[a]", "http://[2001:db8::1]:80/%5Ba%5D"},
		{"ipv6 zone", "http://[fe80::1%25eth0]/", "http://[fe80::1%25eth0]/"},
		{"invalid utf-8 in an ipv6 zone", "http://[fe80::1%25a\xff]/", "#"},
		{"bracket in an ipv6 zone", "http://[::1%25a%5Db]/", "#"},
		{"illegal characters in a host", "http://a\"<b/", "#"},
		{"unicode host", "http://é.test/", "http://é.test/"},
		{"illegal characters in an ipv6 zone", "http://[fe80::1%25a\"<b\xff]/", "#"},
		{"unicode space", "/a\u2028b", "/a%E2%80%A8b"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := urlsafe.LinkHref(tt.href)

			assert.Equal(t, tt.want, got)
			assert.Equal(t, got, urlsafe.LinkHref(got), "encoding again must not change the URL")
		})
	}
}

func TestImageSrc_RejectsIllegalHost(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "", urlsafe.ImageSrc("http://a\"<b/c.png"))
	assert.Equal(t, "", urlsafe.ImageSrc("http://[fe80::1%25a\"<b]/c.png"))
	assert.Equal(t, "http://[2001:db8::1]:80/c.png", urlsafe.ImageSrc("http://[2001:db8::1]:80/c.png"))
}
