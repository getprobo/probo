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

package trustedproxy_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/server/api/clientip"
	"go.probo.inc/probo/pkg/server/trustedproxy"
)

func runMiddleware(t *testing.T, trusted []string, remoteAddr string, headers map[string]string) *http.Request {
	t.Helper()

	middleware, err := trustedproxy.NewMiddleware(trusted)
	require.NoError(t, err)

	var captured *http.Request

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured = r
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)

	req.RemoteAddr = remoteAddr
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	handler.ServeHTTP(httptest.NewRecorder(), req)

	require.NotNil(t, captured)

	return captured
}

func TestNewMiddleware_HeaderHandling(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		trusted       []string
		remoteAddr    string
		keepClientHop bool
	}{
		{
			name:          "untrusted proxy strips forwarded headers",
			trusted:       []string{"10.0.0.1"},
			remoteAddr:    "192.168.1.1:1234",
			keepClientHop: false,
		},
		{
			name:          "trusted proxy keeps the client hop",
			trusted:       []string{"10.0.0.1"},
			remoteAddr:    "10.0.0.1:1234",
			keepClientHop: true,
		},
		{
			name:          "empty trusted list strips all forwarded headers",
			trusted:       nil,
			remoteAddr:    "10.0.0.1:1234",
			keepClientHop: false,
		},
		{
			name:          "multiple trusted IPs",
			trusted:       []string{"10.0.0.1", "10.0.0.2"},
			remoteAddr:    "10.0.0.2:5678",
			keepClientHop: true,
		},
		{
			name:          "CIDR range trusts addresses within the range",
			trusted:       []string{"10.0.0.0/24"},
			remoteAddr:    "10.0.0.50:1234",
			keepClientHop: true,
		},
		{
			name:          "CIDR range strips addresses outside the range",
			trusted:       []string{"10.0.0.0/24"},
			remoteAddr:    "10.0.1.50:1234",
			keepClientHop: false,
		},
		{
			name:          "mixed IP and CIDR list trusts plain IP",
			trusted:       []string{"192.168.1.1", "10.0.0.0/24"},
			remoteAddr:    "192.168.1.1:1234",
			keepClientHop: true,
		},
		{
			name:          "mixed IP and CIDR list trusts address in CIDR",
			trusted:       []string{"192.168.1.1", "10.0.0.0/24"},
			remoteAddr:    "10.0.0.99:1234",
			keepClientHop: true,
		},
		{
			name:          "IPv6 CIDR range trusts addresses within the range",
			trusted:       []string{"fd00::/8"},
			remoteAddr:    "[fd12:3456::1]:1234",
			keepClientHop: true,
		},
		{
			name:          "IPv6 CIDR range strips addresses outside the range",
			trusted:       []string{"fd00::/8"},
			remoteAddr:    "[2001:db8::1]:1234",
			keepClientHop: false,
		},
	}

	const (
		xff = "203.0.113.50"
		fwd = "for=198.51.100.17"
	)

	for _, tc := range tests {
		t.Run(
			tc.name,
			func(t *testing.T) {
				t.Parallel()

				captured := runMiddleware(
					t,
					tc.trusted,
					tc.remoteAddr,
					map[string]string{
						"X-Forwarded-For": xff,
						"Forwarded":       fwd,
					},
				)

				assert.Empty(t, captured.Header.Get("Forwarded"))

				if tc.keepClientHop {
					assert.Equal(t, xff, captured.Header.Get("X-Forwarded-For"))
				} else {
					assert.Empty(t, captured.Header.Get("X-Forwarded-For"))
				}
			},
		)
	}
}

func TestNewMiddleware_LastUntrustedHop(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		trusted    []string
		remoteAddr string
		headers    map[string]string
		wantXFF    string
		wantIP     string
	}{
		{
			name:       "drops client forwarded and keeps the rightmost untrusted hop",
			trusted:    []string{"10.0.0.1"},
			remoteAddr: "10.0.0.1:1234",
			headers: map[string]string{
				"Forwarded":       "for=198.51.100.17",
				"X-Forwarded-For": "198.51.100.17, 203.0.113.50",
			},
			wantXFF: "203.0.113.50",
			wantIP:  "203.0.113.50",
		},
		{
			name:       "ignores forwarded when x-forwarded-for is absent",
			trusted:    []string{"10.0.0.1"},
			remoteAddr: "10.0.0.1:1234",
			headers: map[string]string{
				"Forwarded": "for=198.51.100.17",
			},
			wantIP: "10.0.0.1",
		},
		{
			name:       "skips trusted proxies appended after the client",
			trusted:    []string{"10.0.0.1", "10.0.0.2"},
			remoteAddr: "10.0.0.2:1234",
			headers: map[string]string{
				"X-Forwarded-For": "203.0.113.50, 10.0.0.1",
			},
			wantXFF: "203.0.113.50",
			wantIP:  "203.0.113.50",
		},
		{
			name:       "skips a trusted CIDR hop",
			trusted:    []string{"10.0.0.0/24"},
			remoteAddr: "10.0.0.1:1234",
			headers: map[string]string{
				"X-Forwarded-For": "203.0.113.50, 10.0.0.50",
			},
			wantXFF: "203.0.113.50",
			wantIP:  "203.0.113.50",
		},
		{
			name:       "drops the chain when every hop is trusted",
			trusted:    []string{"10.0.0.0/24"},
			remoteAddr: "10.0.0.1:1234",
			headers: map[string]string{
				"Forwarded":       "for=198.51.100.17",
				"X-Forwarded-For": "10.0.0.2, 10.0.0.3",
			},
			wantIP: "10.0.0.1",
		},
		{
			name:       "stops at an unparseable rightmost hop",
			trusted:    []string{"10.0.0.1"},
			remoteAddr: "10.0.0.1:1234",
			headers: map[string]string{
				"X-Forwarded-For": "203.0.113.50, not-an-ip",
			},
			wantIP: "10.0.0.1",
		},
		{
			name:       "strips a port from the client hop",
			trusted:    []string{"10.0.0.1"},
			remoteAddr: "10.0.0.1:1234",
			headers: map[string]string{
				"X-Forwarded-For": "198.51.100.17, 203.0.113.50:8080",
			},
			wantXFF: "203.0.113.50",
			wantIP:  "203.0.113.50",
		},
		{
			name:       "untrusted peer strips a spoofed chain",
			trusted:    []string{"10.0.0.1"},
			remoteAddr: "192.168.1.1:1234",
			headers: map[string]string{
				"Forwarded":       "for=198.51.100.17",
				"X-Forwarded-For": "198.51.100.17, 203.0.113.50",
			},
			wantIP: "192.168.1.1",
		},
	}

	for _, tc := range tests {
		t.Run(
			tc.name,
			func(t *testing.T) {
				t.Parallel()

				captured := runMiddleware(t, tc.trusted, tc.remoteAddr, tc.headers)

				assert.Empty(t, captured.Header.Get("Forwarded"))
				assert.Equal(t, tc.wantXFF, captured.Header.Get("X-Forwarded-For"))
				assert.Equal(t, tc.wantIP, clientip.Extract(captured))
			},
		)
	}

	t.Run(
		"uses the last x-forwarded-for header value",
		func(t *testing.T) {
			t.Parallel()

			middleware, err := trustedproxy.NewMiddleware([]string{"10.0.0.1"})
			require.NoError(t, err)

			var captured *http.Request

			handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				captured = r
			}))

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.RemoteAddr = "10.0.0.1:1234"
			req.Header.Add("X-Forwarded-For", "198.51.100.17")
			req.Header.Add("Forwarded", "for=198.51.100.17")
			req.Header.Add("X-Forwarded-For", "203.0.113.50")

			handler.ServeHTTP(httptest.NewRecorder(), req)

			require.NotNil(t, captured)
			assert.Empty(t, captured.Header.Get("Forwarded"))
			assert.Equal(t, "203.0.113.50", captured.Header.Get("X-Forwarded-For"))
			assert.Equal(t, "203.0.113.50", clientip.Extract(captured))
		},
	)
}

func TestNewMiddleware_InvalidInput(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		trusted []string
	}{
		{
			name:    "invalid IP",
			trusted: []string{"not-an-ip"},
		},
		{
			name:    "invalid CIDR mask",
			trusted: []string{"10.0.0.0/99"},
		},
	}

	for _, tc := range tests {
		t.Run(
			tc.name,
			func(t *testing.T) {
				t.Parallel()

				_, err := trustedproxy.NewMiddleware(tc.trusted)
				require.Error(t, err)
			},
		)
	}
}
