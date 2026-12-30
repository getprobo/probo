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

// Package probohref encodes Probo GIDs as probo:// markdown URLs.
package probohref

import (
	"net/url"
	"strings"

	"go.probo.inc/probo/pkg/gid"
)

const scheme = "probo"

// URL returns the markdown href for id.
func URL(id gid.GID) string {
	return (&url.URL{Scheme: scheme, Host: id.String()}).String()
}

// Parse returns the GID encoded in a probo://<id> href. The href must have
// no user, query, fragment, or extra path.
func Parse(raw string) (gid.GID, bool) {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || !strings.EqualFold(parsed.Scheme, scheme) {
		return gid.Nil, false
	}

	if parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return gid.Nil, false
	}

	if parsed.Path != "" && parsed.Path != "/" {
		return gid.Nil, false
	}

	if parsed.Host == "" {
		return gid.Nil, false
	}

	id, err := gid.ParseGID(parsed.Host)
	if err != nil {
		return gid.Nil, false
	}

	return id, true
}
