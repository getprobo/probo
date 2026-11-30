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
	"strings"
)

// CanonicalOriginPath splits an http(s) URL into the origin and path that
// tracker resources and initiator URLs are stored and matched with. The
// origin is "scheme://host[:port]": the host is lowercased with no
// trailing dot, and the default port of the scheme is dropped. The path
// is the escaped path, "/" when empty. Userinfo, query and fragment are
// discarded. "www." is kept, since it can serve different content.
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

	path := u.EscapedPath()
	if path == "" {
		path = "/"
	}

	return FormatOrigin(u.Scheme, host, port), path, true
}

// CanonicalHost returns the host of u lowercased with no trailing dot,
// and its port, empty when it is the default port of the scheme. An IPv6
// host is returned without brackets.
func CanonicalHost(u *url.URL) (string, string) {
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")

	port := u.Port()
	if (u.Scheme == "https" && port == "443") || (u.Scheme == "http" && port == "80") {
		port = ""
	}

	return host, port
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
