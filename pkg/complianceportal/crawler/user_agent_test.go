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

package crawler_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.probo.inc/probo/pkg/complianceportal/crawler"
)

func TestIsKnownCrawler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		userAgent string
		want      bool
	}{
		{
			name:      "empty user agent",
			userAgent: "",
			want:      false,
		},
		{
			name:      "chrome desktop",
			userAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
			want:      false,
		},
		{
			name:      "safari desktop",
			userAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 14_0) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15",
			want:      false,
		},
		{
			name:      "curl",
			userAgent: "curl/8.4.0",
			want:      false,
		},
		{
			name:      "generic bot token alone is not enough",
			userAgent: "SomeRandomBot/1.0",
			want:      false,
		},
		{
			name:      "googlebot",
			userAgent: "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)",
			want:      true,
		},
		{
			name:      "googlebot case insensitive",
			userAgent: "mozilla/5.0 (compatible; googlebot/2.1)",
			want:      true,
		},
		{
			name:      "bingbot",
			userAgent: "Mozilla/5.0 (compatible; bingbot/2.0; +http://www.bing.com/bingbot.htm)",
			want:      true,
		},
		{
			name:      "gptbot",
			userAgent: "Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko); compatible; GPTBot/1.2; +https://openai.com/gptbot)",
			want:      true,
		},
		{
			name:      "claudebot",
			userAgent: "Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko; compatible; ClaudeBot/1.0; +claudebot@anthropic.com)",
			want:      true,
		},
		{
			name:      "perplexitybot",
			userAgent: "Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko; compatible; PerplexityBot/1.0; +https://perplexity.ai/perplexitybot)",
			want:      true,
		},
		{
			name:      "applebot",
			userAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_5) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/13.1.1 Safari/605.1.15 (Applebot/0.1)",
			want:      true,
		},
		{
			name:      "duckduckbot",
			userAgent: "Mozilla/5.0 (compatible; DuckDuckBot/1.0; +http://duckduckgo.com/duckduckbot.html)",
			want:      true,
		},
		{
			name:      "chatgpt user",
			userAgent: "Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko); compatible; ChatGPT-User/1.0; +https://openai.com/bot)",
			want:      true,
		},
		{
			name:      "google inspection tool",
			userAgent: "Mozilla/5.0 (compatible; Google-InspectionTool/1.0)",
			want:      true,
		},
		{
			name:      "adsbot google",
			userAgent: "AdsBot-Google (+http://www.google.com/adsbot.html)",
			want:      true,
		},
		{
			name:      "storebot google",
			userAgent: "Mozilla/5.0 (Linux; Android 8.0; Pixel 2 Build/OPD3.170816.012) Storebot-Google/1.0",
			want:      true,
		},
		{
			name:      "google other",
			userAgent: "GoogleOther",
			want:      true,
		},
		{
			name:      "bing preview",
			userAgent: "Mozilla/5.0 (Windows NT 6.1; WOW64) AppleWebKit/534+ (KHTML, like Gecko) BingPreview/1.0b",
			want:      true,
		},
		{
			name:      "yandexbot",
			userAgent: "Mozilla/5.0 (compatible; YandexBot/3.0; +http://yandex.com/bots)",
			want:      true,
		},
		{
			name:      "baiduspider",
			userAgent: "Mozilla/5.0 (compatible; Baiduspider/2.0; +http://www.baidu.com/search/spider.html)",
			want:      true,
		},
		{
			name:      "yahoo slurp",
			userAgent: "Mozilla/5.0 (compatible; Yahoo! Slurp; http://help.yahoo.com/help/us/ysearch/slurp)",
			want:      true,
		},
		{
			name:      "oai searchbot",
			userAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/10.0.2.4 Safari/537.36; compatible; OAI-SearchBot/1.0; +https://openai.com/searchbot)",
			want:      true,
		},
		{
			name:      "anthropic ai",
			userAgent: "anthropic-ai",
			want:      true,
		},
		{
			name:      "bytespider",
			userAgent: "Mozilla/5.0 (Linux; Android 5.0) AppleWebKit/537.36 (KHTML, like Gecko) Mobile Safari/537.36 (compatible; Bytespider; https://zhanzhang.toutiao.com/)",
			want:      true,
		},
		{
			name:      "ccbot",
			userAgent: "CCBot/2.0 (https://commoncrawl.org/faq/)",
			want:      true,
		},
		{
			name:      "meta external agent",
			userAgent: "meta-externalagent/1.1 (+https://developers.facebook.com/docs/sharing/webmasters/crawler)",
			want:      true,
		},
		{
			name:      "facebookbot",
			userAgent: "facebookexternalhit/1.1; FacebookBot/1.0 (+https://developers.facebook.com/docs/sharing/webmasters/crawler)",
			want:      true,
		},
		{
			name:      "amazonbot",
			userAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_10_1) AppleWebKit/600.2.5 (KHTML, like Gecko) Version/8.0.2 Safari/600.2.5 (Amazonbot/0.1; +https://developer.amazon.com/support/amazonbot)",
			want:      true,
		},
		{
			name:      "petalbot",
			userAgent: "Mozilla/5.0 (compatible; PetalBot; +https://webmaster.petalsearch.com/site/petalbot)",
			want:      true,
		},
	}

	for _, tc := range tests {
		t.Run(
			tc.name,
			func(t *testing.T) {
				t.Parallel()

				assert.Equal(t, tc.want, crawler.IsKnownCrawler(tc.userAgent))
			},
		)
	}
}

func TestMatchesRequest_PreviewHeader(t *testing.T) {
	t.Parallel()

	t.Run(
		"preview header ignored when disabled",
		func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set(crawler.PreviewHeader, "1")
			req.Header.Set("User-Agent", "curl/8.4.0")

			assert.False(t, crawler.MatchesRequest(req, crawler.MatchOptions{}))
		},
	)

	t.Run(
		"preview header honored when enabled",
		func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set(crawler.PreviewHeader, "1")
			req.Header.Set("User-Agent", "curl/8.4.0")

			assert.True(
				t,
				crawler.MatchesRequest(
					req,
					crawler.MatchOptions{AllowPreviewHeader: true},
				),
			)
		},
	)

	t.Run(
		"preview header falsey values ignored",
		func(t *testing.T) {
			t.Parallel()

			for _, value := range []string{
				"0",
				"false",
				"FALSE",
				"no",
				"NO",
				"off",
				" off",
				" 0 ",
				" false ",
				"",
			} {
				req := httptest.NewRequest(http.MethodGet, "/", nil)
				req.Header.Set(crawler.PreviewHeader, value)
				req.Header.Set("User-Agent", "curl/8.4.0")

				assert.False(
					t,
					crawler.MatchesRequest(
						req,
						crawler.MatchOptions{AllowPreviewHeader: true},
					),
					"value %q",
					value,
				)
			}
		},
	)

	t.Run(
		"known crawler without preview",
		func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set(
				"User-Agent",
				"Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)",
			)

			assert.True(t, crawler.MatchesRequest(req, crawler.MatchOptions{}))
		},
	)

	t.Run(
		"nil request",
		func(t *testing.T) {
			t.Parallel()

			assert.False(t, crawler.MatchesRequest(nil, crawler.MatchOptions{}))
		},
	)
}
