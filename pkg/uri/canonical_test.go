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

package uri

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCanonicalOriginPath(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		input      string
		wantOrigin string
		wantPath   string
		wantOK     bool
	}{
		{
			name:       "plain https url",
			input:      "https://cdn.example.com/gtm.js",
			wantOrigin: "https://cdn.example.com",
			wantPath:   "/gtm.js",
			wantOK:     true,
		},
		{
			name:       "lowercases scheme and host",
			input:      "HTTPS://CDN.Example.COM/Path/Gtm.js",
			wantOrigin: "https://cdn.example.com",
			wantPath:   "/Path/Gtm.js",
			wantOK:     true,
		},
		{
			name:       "drops default https port",
			input:      "https://cdn.example.com:443/gtm.js",
			wantOrigin: "https://cdn.example.com",
			wantPath:   "/gtm.js",
			wantOK:     true,
		},
		{
			name:       "drops default http port",
			input:      "http://cdn.example.com:80/gtm.js",
			wantOrigin: "http://cdn.example.com",
			wantPath:   "/gtm.js",
			wantOK:     true,
		},
		{
			name:       "keeps non default port",
			input:      "https://cdn.example.com:8443/gtm.js",
			wantOrigin: "https://cdn.example.com:8443",
			wantPath:   "/gtm.js",
			wantOK:     true,
		},
		{
			name:       "keeps port 80 on https",
			input:      "https://cdn.example.com:80/gtm.js",
			wantOrigin: "https://cdn.example.com:80",
			wantPath:   "/gtm.js",
			wantOK:     true,
		},
		{
			name:       "drops default https port with leading zeros",
			input:      "https://cdn.example.com:0443/gtm.js",
			wantOrigin: "https://cdn.example.com",
			wantPath:   "/gtm.js",
			wantOK:     true,
		},
		{
			name:       "drops default http port with leading zeros",
			input:      "http://cdn.example.com:080/gtm.js",
			wantOrigin: "http://cdn.example.com",
			wantPath:   "/gtm.js",
			wantOK:     true,
		},
		{
			name:       "strips leading zeros from other port",
			input:      "https://cdn.example.com:08443/gtm.js",
			wantOrigin: "https://cdn.example.com:8443",
			wantPath:   "/gtm.js",
			wantOK:     true,
		},
		{
			name:       "uppercases percent encoding",
			input:      "https://cdn.example.com/a%2fb/%c3%a9.js",
			wantOrigin: "https://cdn.example.com",
			wantPath:   "/a%2Fb/%C3%A9.js",
			wantOK:     true,
		},
		{
			name:       "strips query fragment and userinfo",
			input:      "https://user:secret@cdn.example.com/gtag/js?id=G-123#top",
			wantOrigin: "https://cdn.example.com",
			wantPath:   "/gtag/js",
			wantOK:     true,
		},
		{
			name:       "empty path becomes slash",
			input:      "https://cdn.example.com",
			wantOrigin: "https://cdn.example.com",
			wantPath:   "/",
			wantOK:     true,
		},
		{
			name:       "empty path with query becomes slash",
			input:      "https://cdn.example.com?x=1",
			wantOrigin: "https://cdn.example.com",
			wantPath:   "/",
			wantOK:     true,
		},
		{
			name:       "escapes decoded characters",
			input:      "https://cdn.example.com/a b/é.js",
			wantOrigin: "https://cdn.example.com",
			wantPath:   "/a%20b/%C3%A9.js",
			wantOK:     true,
		},
		{
			name:       "keeps percent encoded path",
			input:      "https://cdn.example.com/a%20b/%C3%A9.js",
			wantOrigin: "https://cdn.example.com",
			wantPath:   "/a%20b/%C3%A9.js",
			wantOK:     true,
		},
		{
			name:       "keeps www",
			input:      "https://www.example.com/x.js",
			wantOrigin: "https://www.example.com",
			wantPath:   "/x.js",
			wantOK:     true,
		},
		{
			name:       "trims trailing dot on host",
			input:      "https://cdn.example.com./x.js",
			wantOrigin: "https://cdn.example.com",
			wantPath:   "/x.js",
			wantOK:     true,
		},
		{
			name:       "ipv6 host without port",
			input:      "https://[2001:DB8::1]/x.js",
			wantOrigin: "https://[2001:db8::1]",
			wantPath:   "/x.js",
			wantOK:     true,
		},
		{
			name:       "ipv6 host with port",
			input:      "https://[2001:db8::1]:8443/x.js",
			wantOrigin: "https://[2001:db8::1]:8443",
			wantPath:   "/x.js",
			wantOK:     true,
		},
		{
			name:       "ipv6 host with default port",
			input:      "https://[2001:db8::1]:443/x.js",
			wantOrigin: "https://[2001:db8::1]",
			wantPath:   "/x.js",
			wantOK:     true,
		},
		{
			name:   "rejects non http scheme",
			input:  "chrome-extension://abcdef/content.js",
			wantOK: false,
		},
		{
			name:   "rejects missing host",
			input:  "https:///x.js",
			wantOK: false,
		},
		{
			name:   "rejects relative url",
			input:  "/x.js",
			wantOK: false,
		},
		{
			name:   "rejects empty string",
			input:  "",
			wantOK: false,
		},
		{
			name:   "rejects unparseable url",
			input:  "https://cdn.example.com/%zz",
			wantOK: false,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				origin, path, ok := CanonicalOriginPath(tt.input)

				assert.Equal(t, tt.wantOK, ok)
				assert.Equal(t, tt.wantOrigin, origin)
				assert.Equal(t, tt.wantPath, path)
			},
		)
	}
}

func TestCanonicalHost(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		wantHost string
		wantPort string
	}{
		{name: "lowercases and trims trailing dot", input: "https://WWW.Example.com./x", wantHost: "www.example.com"},
		{name: "drops default https port", input: "https://example.com:443", wantHost: "example.com"},
		{name: "drops default http port", input: "http://example.com:80", wantHost: "example.com"},
		{name: "keeps other port", input: "http://example.com:443", wantHost: "example.com", wantPort: "443"},
		{name: "ipv6 without brackets", input: "https://[2001:DB8::1]:8443", wantHost: "2001:db8::1", wantPort: "8443"},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				u, err := url.Parse(tt.input)
				require.NoError(t, err)

				host, port := CanonicalHost(u)

				assert.Equal(t, tt.wantHost, host)
				assert.Equal(t, tt.wantPort, port)
			},
		)
	}
}

func TestCanonicalSiteHost(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		wantHost string
		wantPort string
	}{
		{name: "folds www and trims trailing dot", input: "https://WWW.Example.com./x", wantHost: "example.com"},
		{name: "bare www with trailing dot is empty", input: "https://www./x", wantHost: ""},
		{name: "drops default port with leading zeros", input: "https://www.example.com:0443", wantHost: "example.com"},
		{name: "keeps other port", input: "https://example.com:8443", wantHost: "example.com", wantPort: "8443"},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				u, err := url.Parse(tt.input)
				require.NoError(t, err)

				host, port := CanonicalSiteHost(u)

				assert.Equal(t, tt.wantHost, host)
				assert.Equal(t, tt.wantPort, port)
			},
		)
	}
}

func TestFormatOrigin(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "https://example.com", FormatOrigin("https", "example.com", ""))
	assert.Equal(t, "https://example.com:8443", FormatOrigin("https", "example.com", "8443"))
	assert.Equal(t, "https://[2001:db8::1]", FormatOrigin("https", "2001:db8::1", ""))
	assert.Equal(t, "https://[2001:db8::1]:8443", FormatOrigin("https", "2001:db8::1", "8443"))
}

func TestCanonicalURL(t *testing.T) {
	t.Parallel()

	t.Run(
		"joins origin and path",
		func(t *testing.T) {
			t.Parallel()

			got, ok := CanonicalURL("https://Tags.Example.com:443/loader.js?v=2")

			assert.True(t, ok)
			assert.Equal(t, "https://tags.example.com/loader.js", got)
		},
	)

	t.Run(
		"rejects non http url",
		func(t *testing.T) {
			t.Parallel()

			got, ok := CanonicalURL("data:text/javascript,alert(1)")

			assert.False(t, ok)
			assert.Empty(t, got)
		},
	)
}
