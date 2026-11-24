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

package clientip

import (
	"net"
	"net/http"
	"strings"
)

// Extract returns the client IP from the rightmost X-Forwarded-For hop,
// or the connection's remote address when that header is missing or not
// an IP. The Forwarded header is ignored. The trusted-proxy middleware
// reduces X-Forwarded-For to the hop appended by the nearest trusted
// proxy before Extract runs.
func Extract(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		if ip := parseXForwardedFor(xff); net.ParseIP(ip) != nil {
			return ip
		}
	}

	return extractRemoteAddr(r.RemoteAddr)
}

func parseXForwardedFor(xff string) string {
	if i := strings.LastIndexByte(xff, ','); i != -1 {
		xff = xff[i+1:]
	}

	xff = strings.TrimSpace(xff)

	if ip, _, err := net.SplitHostPort(xff); err == nil {
		return ip
	}

	return xff
}

func extractRemoteAddr(remoteAddr string) string {
	ip, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		return remoteAddr
	}

	return ip
}
