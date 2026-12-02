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

package browser

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/remote"
	"go.probo.inc/probo/pkg/agent"
	"go.probo.inc/probo/pkg/netcheck"
)

const (
	defaultToolTimeout = 60 * time.Second
)

type Browser struct {
	addr           string
	allocCtx       context.Context
	cancel         context.CancelFunc
	allowedDomains []string
}

func NewBrowser(ctx context.Context, addr string) *Browser {
	if !strings.HasPrefix(addr, "ws://") && !strings.HasPrefix(addr, "wss://") {
		addr = "ws://" + addr
	}

	allocCtx, cancel := remote.NewAllocator(ctx, addr)

	return &Browser{
		addr:     addr,
		allocCtx: allocCtx,
		cancel:   cancel,
	}
}

// SetAllowedDomain restricts navigation to URLs under the given domain and
// its subdomains. For example, setting "probo.com" allows navigation to
// probo.com, www.probo.com, and docs.probo.com.
// This replaces any previously set domains.
func (b *Browser) SetAllowedDomain(domain string) {
	domain = strings.ToLower(strings.TrimSpace(domain))

	// FTR: Strip "www." prefix so that setting either "www.example.com" or
	// "example.com" allows navigation to *.example.com.
	domain = strings.TrimPrefix(domain, "www.")

	b.allowedDomains = []string{domain}
}

// FTR: checkURL validates that the URL is allowed. It returns an error tool result
// if the URL uses a disallowed scheme, resolves to a non-public IP, or is
// outside the allowed domains.
func (b *Browser) checkURL(rawURL string) *agent.ToolResult {
	u, err := url.Parse(rawURL)
	if err != nil {
		return &agent.ToolResult{
			Content: fmt.Sprintf("invalid URL: %s", err),
			IsError: true,
		}
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return &agent.ToolResult{
			Content: fmt.Sprintf("cannot navigate to URL with scheme %q: only http and https are allowed", u.Scheme),
			IsError: true,
		}
	}

	// FTR: Always reject URLs that resolve to non-public IPs, even when no
	// allowed-domain list is set. This closes the SSRF path on browsers
	// used for open-ended external research (e.g. the research browser
	// in vendor assessments).
	if err := netcheck.ValidatePublicURL(rawURL); err != nil {
		return &agent.ToolResult{
			Content: fmt.Sprintf("navigation blocked: %s", err),
			IsError: true,
		}
	}

	if len(b.allowedDomains) == 0 {
		return nil
	}

	host := strings.ToLower(u.Hostname())
	for _, allowed := range b.allowedDomains {
		if host == allowed || strings.HasSuffix(host, "."+allowed) {
			return nil
		}
	}

	return &agent.ToolResult{
		Content: fmt.Sprintf("navigation blocked: %s is outside the allowed domains", host),
		IsError: true,
	}
}

// FTR: checkAlive returns a tool error result if the browser connection has been
// lost. Call this at the start of every tool to fail fast with a clear
// message instead of waiting for the tool timeout.
func (b *Browser) checkAlive() *agent.ToolResult {
	if err := b.allocCtx.Err(); err != nil {
		return &agent.ToolResult{
			Content: "browser connection lost: the remote Chrome instance is no longer reachable",
			IsError: true,
		}
	}

	return nil
}

// FTR: classifyError inspects the caller's timeout context and the browser's
// allocator context to produce a human-readable error message. Without this,
// both a tool timeout and a dropped Chrome connection appear as the opaque
// "context canceled".
func (b *Browser) classifyError(timeoutCtx context.Context, rawURL string, err error) string {
	if b.allocCtx.Err() != nil {
		return fmt.Sprintf(
			"browser connection lost while loading %s: the remote Chrome instance is no longer reachable",
			rawURL,
		)
	}

	if errors.Is(timeoutCtx.Err(), context.DeadlineExceeded) {
		return fmt.Sprintf(
			"page load timed out after %s for %s: the page may be too slow or unresponsive",
			defaultToolTimeout,
			rawURL,
		)
	}

	return fmt.Sprintf("cannot load %s: %s", rawURL, err)
}

func (b *Browser) NewTab(ctx context.Context) (context.Context, context.CancelFunc) {
	tabCtx, tabCancel := chromedp.NewContext(b.allocCtx)

	// FTR: Propagate the caller's cancellation to the Chrome tab so that
	// tool-level timeouts and context deadlines actually stop the browser.
	go func() {
		select {
		case <-ctx.Done():
			tabCancel()
		case <-tabCtx.Done():
		}
	}()

	return tabCtx, tabCancel
}

func (b *Browser) Close() {
	b.cancel()
}
