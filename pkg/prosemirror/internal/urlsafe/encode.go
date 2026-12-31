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

package urlsafe

import (
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"
)

// encode percent-encodes the characters that RFC 3986 does not allow in a URL
// and that could end the URL early in the text around it: whitespace, control
// characters, brackets, quotes, and backslashes. It also encodes a percent sign
// that does not start an escape, and bytes that are not valid UTF-8.
// Parentheses are legal in a URL, so the Markdown renderer escapes them instead.
func encode(raw string) string {
	if !needsEncoding(raw) {
		return raw
	}

	var b strings.Builder
	b.Grow(len(raw) + 16)

	// The brackets of an IPv6 host are the only ones a URL may contain. The host
	// itself was checked by legalHost, so it is safe to copy.
	rest := raw
	if end := ipv6HostEnd(raw); end > 0 {
		b.WriteString(raw[:end])
		rest = raw[end:]
	}

	for i := 0; i < len(rest); {
		r, size := utf8.DecodeRuneInString(rest[i:])
		char := rest[i : i+size]

		invalid := r == utf8.RuneError && size == 1
		if invalid || mustEncode(r) || (r == '%' && !startsEscape(rest[i:])) {
			writeEncoded(&b, char)
		} else {
			b.WriteString(char)
		}

		i += size
	}

	return b.String()
}

func writeEncoded(b *strings.Builder, s string) {
	const hexDigits = "0123456789ABCDEF"

	for i := range len(s) {
		b.WriteByte('%')
		b.WriteByte(hexDigits[s[i]>>4])
		b.WriteByte(hexDigits[s[i]&0x0F])
	}
}

// startsEscape reports whether s starts with a percent sign and two hexadecimal
// digits.
func startsEscape(s string) bool {
	return len(s) >= 3 && s[0] == '%' && isHexDigit(s[1]) && isHexDigit(s[2])
}

func isHexDigit(c byte) bool {
	return '0' <= c && c <= '9' || 'a' <= c && c <= 'f' || 'A' <= c && c <= 'F'
}

// needsEncoding is on the render hot path, so it reads plain ASCII URLs byte by
// byte. The rare URL that has other characters always goes through encode.
func needsEncoding(raw string) bool {
	for i := range len(raw) {
		c := raw[i]
		if c >= utf8.RuneSelf {
			return true
		}

		if asciiMustEncode[c] || (c == '%' && !startsEscape(raw[i:])) {
			return true
		}
	}

	return false
}

var asciiMustEncode = func() (table [utf8.RuneSelf]bool) {
	for r := range table {
		table[r] = mustEncode(rune(r))
	}

	return table
}()

func mustEncode(r rune) bool {
	switch r {
	case '[', ']', '<', '>', '{', '}', '"', '`', '\\', '^', '|':
		return true
	}

	return unicode.IsSpace(r) || unicode.IsControl(r)
}

// legalHost reports whether a parsed host has no character that encode would
// change. url.Parse accepts some of them, such as quotes, but a host cannot be
// percent-encoded, so there is no safe way to write it.
func legalHost(host string) bool {
	if strings.HasPrefix(host, "[") {
		end := strings.LastIndexByte(host, ']')
		host = host[1:end] + host[end+1:]
	}

	return utf8.ValidString(host) && strings.IndexFunc(host, mustEncode) == -1
}

// ipv6HostEnd returns the index after the closing bracket of an IPv6 host, or
// zero when raw has none.
func ipv6HostEnd(raw string) int {
	u, err := url.Parse(raw)
	if err != nil || !strings.HasPrefix(u.Host, "[") {
		return 0
	}

	return strings.IndexByte(raw, ']') + 1
}
