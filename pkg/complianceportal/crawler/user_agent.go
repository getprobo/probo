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

// Package crawler detects known search/LLM crawler User-Agents for public
// HTML enrichment. Unknown UAs fail closed (treated as humans).
package crawler

import (
	"net/http"
	"strings"
)

const (
	// PreviewHeader is accepted only when AllowPreviewHeader is enabled
	// (dev/staging). Value must be non-empty and not "0", "false", "no",
	// or "off" (trim + case-insensitive).
	PreviewHeader = "X-Probo-Bot-Preview"
)

// knownCrawlerTokens are substrings matched case-insensitively against the
// User-Agent. Prefer distinctive bot product tokens over generic words like
// "bot" or "crawl" that appear in browser extensions and desktop apps.
var knownCrawlerTokens = []string{
	"Googlebot",
	"Google-InspectionTool",
	"AdsBot-Google",
	"Storebot-Google",
	"GoogleOther",
	"bingbot",
	"BingPreview",
	"DuckDuckBot",
	"Applebot",
	"YandexBot",
	"Baiduspider",
	"Slurp",
	"GPTBot",
	"ChatGPT-User",
	"OAI-SearchBot",
	"ClaudeBot",
	"anthropic-ai",
	"PerplexityBot",
	"Bytespider",
	"CCBot",
	"meta-externalagent",
	"FacebookBot",
	"Amazonbot",
	"PetalBot",
}

type (
	// MatchOptions controls optional overrides for crawler detection.
	MatchOptions struct {
		// AllowPreviewHeader honors PreviewHeader. Enable only in
		// non-production environments.
		AllowPreviewHeader bool
	}
)

// IsKnownCrawler reports whether userAgent matches a maintained crawler
// allowlist. Matching is case-insensitive substring on distinctive tokens.
func IsKnownCrawler(userAgent string) bool {
	if userAgent == "" {
		return false
	}

	lower := strings.ToLower(userAgent)
	for _, token := range knownCrawlerTokens {
		if strings.Contains(lower, strings.ToLower(token)) {
			return true
		}
	}

	return false
}

// MatchesRequest reports whether the request should receive bot-oriented
// public HTML enrichment.
func MatchesRequest(r *http.Request, opts MatchOptions) bool {
	if r == nil {
		return false
	}

	if opts.AllowPreviewHeader && previewHeaderEnabled(r.Header.Get(PreviewHeader)) {
		return true
	}

	return IsKnownCrawler(r.Header.Get("User-Agent"))
}

func previewHeaderEnabled(value string) bool {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return false
	}

	switch strings.ToLower(trimmed) {
	case "0", "false", "no", "off":
		return false
	default:
		return true
	}
}
