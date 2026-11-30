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
	"net"
	"net/url"
	"strconv"
	"strings"
)

// CanonicalOriginPath splits an http(s) URL into the origin and path that
// tracker resources and initiator URLs are stored and matched with. The
// origin is "scheme://host[:port]": the host is lowercased with no
// trailing dot, and the default port of the scheme is dropped. The path
// is the escaped path with uppercase percent-encoding, "/" when empty.
// Userinfo, query and fragment are discarded. "www." is kept, since it
// can serve different content.
//
// It returns false when raw does not parse, is not http or https, or has
// no host.
func CanonicalOriginPath(raw string) (string, string, bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return "", "", false
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return "", "", false
	}

	host, port := CanonicalHost(u)
	if host == "" {
		return "", "", false
	}

	path := upperPercentHex(u.EscapedPath())
	if path == "" {
		path = "/"
	}

	return FormatOrigin(u.Scheme, host, port), path, true
}

// CanonicalHost returns the host of u lowercased with no trailing dot,
// and its port without leading zeros, empty when it is the default port
// of the scheme. An IPv6 host is returned without brackets.
func CanonicalHost(u *url.URL) (string, string) {
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")

	return host, canonicalPort(u)
}

// CanonicalSiteHost is CanonicalHost with a leading "www." removed, so the
// apex and www hosts name one site. "www." is removed before the trailing
// dot, so a bare "www." host is empty.
func CanonicalSiteHost(u *url.URL) (string, string) {
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	host = strings.TrimSuffix(host, ".")

	return host, canonicalPort(u)
}

func canonicalPort(u *url.URL) string {
	port := u.Port()
	if n, err := strconv.Atoi(port); err == nil {
		port = strconv.Itoa(n)
	}

	if (u.Scheme == "https" && port == "443") || (u.Scheme == "http" && port == "80") {
		return ""
	}

	return port
}

// upperPercentHex uppercases the hex digits of every percent-encoded byte,
// the normal form of RFC 3986 section 6.2.2.1.
func upperPercentHex(path string) string {
	if !strings.Contains(path, "%") {
		return path
	}

	b := []byte(path)
	for i := 0; i+2 < len(b); i++ {
		if b[i] == '%' && isHex(b[i+1]) && isHex(b[i+2]) {
			b[i+1] = toUpperHex(b[i+1])
			b[i+2] = toUpperHex(b[i+2])
			i += 2
		}
	}

	return string(b)
}

func isHex(c byte) bool {
	return ('0' <= c && c <= '9') || ('a' <= c && c <= 'f') || ('A' <= c && c <= 'F')
}

func toUpperHex(c byte) byte {
	if 'a' <= c && c <= 'f' {
		return c - 'a' + 'A'
	}

	return c
}

// FormatOrigin joins a scheme, host and optional port into an origin
// such as "https://example.com:8443". An IPv6 host is bracketed.
func FormatOrigin(scheme, host, port string) string {
	switch {
	case port != "":
		host = net.JoinHostPort(host, port)
	case strings.Contains(host, ":"):
		host = "[" + host + "]"
	}

	return scheme + "://" + host
}

// CanonicalURL returns the canonical origin followed by the canonical
// path of raw, as defined by CanonicalOriginPath.
func CanonicalURL(raw string) (string, bool) {
	origin, path, ok := CanonicalOriginPath(raw)
	if !ok {
		return "", false
	}

	return origin + path, true
}
