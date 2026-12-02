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

package scanner

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/chromedp/chromedp"
	"go.gearno.de/kit/httpclient"
	"go.gearno.de/kit/log"
)

type stopCause int

const (
	causeFinished stopCause = iota
	causePaused
	causeYield
	causeTruncated
	causeBrowser
	causeEvents
)

type scan struct {
	mu             sync.Mutex
	in             Input
	site           origin
	api            origin
	startURL       string
	policy         *requestPolicy
	rec            *recorder
	front          frontier
	http           *http.Client
	parent         context.Context
	scanCtx        context.Context
	runCtx         context.Context
	tabCtx         context.Context
	cancelTab      context.CancelFunc
	target         *chromedp.Target
	binding        string
	browserContext string
	started        time.Time
	elapsedBase    time.Duration
	pages          int
	freshSiblings  []string
	firstErr       error
	fatal          error
}

// Run crawls in.Origin in an isolated browser context of allocCtx. A
// cancelled ctx pauses the scan after the last page that finished, and so
// does a spent PagesPerRun or RunTimeout. RunTimeout covers sitemap and
// probe discovery as well as page visits. The scan budget is
// Limits.ScanTimeout minus checkpoint elapsed time.
func Run(ctx context.Context, allocCtx context.Context, in Input) (*Result, error) {
	in.Limits = in.Limits.withDefaults()

	if in.Origin == "" || in.BannerID == "" {
		return nil, fmt.Errorf("cannot start scan: origin and banner id are required")
	}

	site, ok := parseOrigin(in.Origin)
	if !ok {
		return nil, fmt.Errorf("cannot start scan: origin is invalid")
	}

	api, ok := parseOrigin(in.APIBaseURL)
	if !ok {
		return nil, fmt.Errorf("cannot start scan: API base URL is required")
	}

	policy := newRequestPolicy(site, api, in.skipPublicURLCheck)

	start := startingCheckpoint(in.Checkpoint)
	elapsed := time.Duration(start.ElapsedMS) * time.Millisecond
	remaining := in.Limits.ScanTimeout - elapsed
	pageCapped := start.PagesScanned >= in.Limits.MaxPages && len(start.Queue) > 0
	exhausted := remaining <= 0 || start.Truncated || pageCapped

	if ctx.Err() != nil && !exhausted {
		start.ElapsedMS = elapsed.Milliseconds()

		return &Result{
			PagesScanned: start.PagesScanned,
			Paused:       true,
			Checkpoint:   start,
		}, nil
	}

	if exhausted {
		start.Truncated = true
		start.ElapsedMS = elapsed.Milliseconds()

		result := &Result{
			PagesScanned: start.PagesScanned,
			Truncated:    true,
			Checkpoint:   start,
		}
		if start.PagesScanned == 0 {
			return result, ErrNoPageLoaded
		}

		return result, nil
	}

	startURL, err := policy.resolveStart(ctx, site)
	if err != nil {
		return nil, err
	}

	scanCtx, cancelScan := context.WithTimeout(ctx, remaining)
	defer cancelScan()

	tabCtx, cancelTab := chromedp.NewContext(allocCtx, chromedp.WithNewBrowserContext())
	defer cancelTab()

	go func() {
		select {
		case <-scanCtx.Done():
			cancelTab()
		case <-tabCtx.Done():
		}
	}()

	binding := "b" + randomHex(16)
	s := &scan{
		in:          in,
		site:        site,
		api:         api,
		startURL:    startURL,
		policy:      policy,
		rec:         newRecorder(site, api, in.BannerID, binding, in.Limits.MaxObservations),
		front:       newFrontier(start, in.Limits.MaxQueue),
		http:        sameSiteClient(in.client()),
		parent:      ctx,
		scanCtx:     scanCtx,
		tabCtx:      tabCtx,
		cancelTab:   cancelTab,
		binding:     binding,
		started:     time.Now(),
		elapsedBase: elapsed,
		pages:       start.PagesScanned,
	}

	if err := chromedp.Do(tabCtx, chromedp.Func(func(actionCtx context.Context, tab *chromedp.Target) error {
		return s.prepareTab(actionCtx, tab)
	})); err != nil {
		if cause, stop := s.stopping(); stop && cause != causeBrowser {
			return s.finish(cause)
		}

		if s.tabCtx.Err() != nil && s.parent.Err() == nil && s.scanCtx.Err() == nil {
			return nil, fmt.Errorf("cannot reach browser: %w", err)
		}

		return nil, fmt.Errorf("cannot prepare browser: %w", err)
	}

	runCtx, cancelRun := context.WithTimeout(scanCtx, in.Limits.RunTimeout)
	defer cancelRun()

	s.runCtx = runCtx

	if len(start.VisitedTemplates) == 0 && len(start.Queue) == 0 {
		s.front.push(QueueItem{URL: startURL, Depth: 0})

		sitemapURLs := s.sitemapURLs(runCtx)
		for _, raw := range sitemapURLs {
			s.front.push(QueueItem{URL: raw, FromSitemap: true})
		}

		confirmed, err := s.probeEmbeds(runCtx, sitemapURLs)
		if errors.Is(err, ErrBannerNotInstalled) {
			confirmed, err = s.confirmRenderedBanner()
		}

		if err != nil {
			return nil, err
		}

		if !confirmed {
			s.front = newFrontier(Checkpoint{}, in.Limits.MaxQueue)
			if cause, stop := s.stopping(); stop {
				return s.finish(cause)
			}

			return s.finish(causeYield)
		}
	}

	cause, err := s.loop()
	if err != nil {
		return nil, err
	}

	return s.finish(cause)
}

func (in Input) client() *http.Client {
	if in.httpClient != nil {
		return in.httpClient
	}

	return httpclient.DefaultClient(httpclient.WithSSRFProtection())
}

func (s *scan) loop() (stopCause, error) {
	var (
		limits = s.in.Limits
		visits int
		grace  bool
		used   bool
	)

	for {
		if cause, stop := s.stopping(); stop {
			return cause, nil
		}

		if s.front.len() == 0 {
			return causeFinished, nil
		}

		if s.pages >= limits.MaxPages {
			return causeTruncated, nil
		}

		// FTR: A scan that has not loaded a page keeps going, so a site that
		// never loads fails in one run instead of pausing forever. After
		// the run budget, that is a single full navigation.
		if s.pages > 0 && (visits >= limits.PagesPerRun || s.runExpired()) {
			return causeYield, nil
		}

		if s.runExpired() && !grace {
			if used {
				return causeFinished, nil
			}

			grace = true
		}

		item, _ := s.front.pop()

		if !s.site.contains(item.URL) || s.policy.block(s.scanCtx, http.MethodGet, item.URL, "", "") {
			s.front.markVisited(item.URL)

			continue
		}

		page, links, err := s.visit(item, grace)
		if grace {
			grace = false
			used = true
		}

		visits++

		if err != nil {
			if cause, stop := s.stopping(); stop {
				if cause == causePaused || cause == causeTruncated {
					s.front.requeue(item)
				}

				return cause, nil
			}

			if s.runExpired() {
				s.front.requeue(item)

				if s.pages > 0 {
					return causeYield, nil
				}

				if used {
					return causeFinished, nil
				}

				grace = true

				continue
			}

			s.front.markVisited(item.URL)

			if s.firstErr == nil {
				s.firstErr = err
			}

			s.warn(s.scanCtx, "cannot scan page", err)

			continue
		}

		s.front.markVisited(item.URL)
		s.front.cover(item.EmbedHosts)
		s.front.cover(resourceHosts(page.Resources))

		if !item.FromSitemap && item.Depth < limits.MaxDepth {
			for _, href := range links {
				link, linkOK := resolveLink(item.URL, href)
				if !linkOK {
					continue
				}

				if _, sibling := siblingOrigin(s.site, s.api, link); sibling {
					s.noteSibling(link)

					continue
				}

				if !s.site.contains(link) || s.policy.block(s.scanCtx, http.MethodGet, link, "", "") {
					continue
				}

				s.front.push(QueueItem{URL: link, Depth: item.Depth + 1})
			}
		}

		s.pages++
		page.URL = item.URL
		page.SiblingOrigins = s.drainSiblings()

		checkpoint := s.front.checkpoint(s.pages, s.elapsed(), s.rec.capped())
		if s.in.OnPage != nil {
			if err := s.in.OnPage(context.WithoutCancel(s.parent), page, checkpoint); err != nil {
				return 0, fmt.Errorf("cannot accept scanned page: %w", err)
			}
		}
	}
}

// FTR: confirmRenderedBanner reads a banner id the script-tag and npm installs
// add only after JavaScript runs. The static probe cannot see it.
func (s *scan) confirmRenderedBanner() (bool, error) {
	deadline := time.Now().Add(s.in.Limits.NavigationTimeout + s.in.Limits.HomepageDwell)

	// FTR: Events from this load can arrive after the check returns. Hold them
	// until visit opens the page.
	s.rec.beginPage()

	s.rec.holdObservations()
	defer s.rec.discardPage()

	if s.cancelled() != nil || s.runExpired() {
		return false, nil
	}

	navLimit := s.navigationBudget(false)
	if remain := time.Until(deadline); remain < navLimit {
		navLimit = max(remain, 0)
	}

	navCtx, cancel := context.WithTimeout(s.tabCtx, navLimit)
	err := chromedp.Do(navCtx, chromedp.Navigate(s.startURL))

	cancel()

	if err != nil {
		if s.cancelled() != nil || s.runExpired() {
			return false, nil
		}

		return false, classifyNavigation(err)
	}

	if err := s.blockedDocument(); err != nil {
		return false, err
	}

	var (
		sawRead bool
		readErr error
		id      string
	)

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		if s.cancelled() != nil || s.runExpired() {
			return false, nil
		}

		if !time.Now().Before(deadline) {
			break
		}

		id, readErr = s.renderedBannerID(deadline)
		if readErr == nil {
			sawRead = true

			if id != "" {
				if id != s.in.BannerID {
					return false, ErrDifferentBanner
				}

				return true, nil
			}
		}

		select {
		case <-s.scanCtx.Done():
			return false, nil
		case <-s.runDone():
			return false, nil
		case <-ticker.C:
		}
	}

	if s.cancelled() != nil || s.runExpired() {
		return false, nil
	}

	if err := s.blockedDocument(); err != nil {
		return false, err
	}

	if !sawRead {
		if readErr != nil {
			s.warn(s.scanCtx, "cannot read banner", readErr)
		}

		return false, nil
	}

	return false, fmt.Errorf("%w: homepage has no probo banner", ErrBannerNotInstalled)
}

func (s *scan) renderedBannerID(deadline time.Time) (string, error) {
	timeout := s.renderedReadTimeout(deadline)
	if timeout <= 0 {
		return "", context.DeadlineExceeded
	}

	// FTR: Stay under the tab context so chromedp can find the target, and
	// cancel when the run deadline passes.
	ctx, cancel := context.WithCancel(s.tabCtx)
	defer cancel()

	if s.runCtx != nil {
		defer context.AfterFunc(s.runCtx, cancel)()
	}

	ctx, cancelTimeout := context.WithTimeout(ctx, timeout)
	defer cancelTimeout()

	id, err := chromedp.Run(ctx, chromedp.Evaluate[string](bannerIDJS))
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(id), nil
}

func (s *scan) renderedReadTimeout(deadline time.Time) time.Duration {
	timeout := readTimeout

	if remain := time.Until(deadline); remain < timeout {
		timeout = remain
	}

	if s.runCtx != nil {
		if until, ok := s.runCtx.Deadline(); ok {
			if remain := time.Until(until); remain < timeout {
				timeout = remain
			}
		}
	}

	if timeout < 0 {
		return 0
	}

	return timeout
}

func (s *scan) blockedDocument() error {
	status := s.rec.mainStatus()
	if !blockedStatus(status) {
		return nil
	}

	return fmt.Errorf("%w: HTTP %d", ErrBlocked, status)
}

func (s *scan) visit(item QueueItem, grace bool) (Page, []string, error) {
	s.rec.beginPage()

	navCtx, cancel := context.WithTimeout(s.tabCtx, s.navigationBudget(grace))
	err := chromedp.Do(navCtx, chromedp.Navigate(item.URL))

	cancel()

	if err != nil {
		if cancelled := s.cancelled(); cancelled != nil {
			return Page{}, nil, cancelled
		}

		return Page{}, nil, classifyNavigation(err)
	}

	s.waitNetworkIdle(s.in.Limits.IdleWindow, s.in.Limits.LoadIdleTimeout)

	if item.isStart() {
		s.sleep(s.in.Limits.HomepageDwell)
	}

	s.scrollToBottom()
	s.waitNetworkIdle(s.in.Limits.IdleWindow, s.in.Limits.ScrollIdleTimeout)

	if cancelled := s.cancelled(); cancelled != nil {
		return Page{}, nil, cancelled
	}

	if status := s.rec.mainStatus(); blockedStatus(status) {
		return Page{}, nil, fmt.Errorf("%w: HTTP %d", ErrBlocked, status)
	}

	readCtx, cancelRead := context.WithTimeout(s.tabCtx, readTimeout)

	links, err := chromedp.Run(readCtx, chromedp.Evaluate[[]string](linkJS))
	if err != nil {
		s.warn(s.scanCtx, "cannot read links", err)

		links = nil
	}

	stored, err := chromedp.Run(readCtx, chromedp.Evaluate[storageRead](storageJS))

	cancelRead()

	if err != nil {
		s.warn(s.scanCtx, "cannot read storage", err)

		stored = storageRead{}
	}

	jar, err := s.readCookieJar()
	if err != nil {
		s.warn(s.scanCtx, "cannot read cookie jar", err)

		jar = nil
	}

	if cancelled := s.cancelled(); cancelled != nil {
		return Page{}, nil, cancelled
	}

	return s.rec.endPage(jar, stored.items()), links, nil
}

func (s *scan) waitNetworkIdle(window, cap time.Duration) {
	deadline := time.Now().Add(cap)

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		if s.rec.idleFor(window) || time.Now().After(deadline) || s.cancelled() != nil || s.runExpired() {
			return
		}

		select {
		case <-s.scanCtx.Done():
			return
		case <-s.runDone():
			return
		case <-ticker.C:
		}
	}
}

func (s *scan) sleep(minimum time.Duration) {
	timer := time.NewTimer(minimum)
	defer timer.Stop()

	select {
	case <-s.scanCtx.Done():
	case <-s.runDone():
	case <-timer.C:
	}
}

func (s *scan) scrollToBottom() {
	for range 12 {
		if s.cancelled() != nil || s.runExpired() {
			return
		}

		stepCtx, cancel := context.WithTimeout(s.tabCtx, time.Second)
		done, err := chromedp.Run(stepCtx, chromedp.Evaluate[bool](scrollJS))

		cancel()

		if err != nil || done {
			return
		}
	}
}

func (s *scan) navigationBudget(grace bool) time.Duration {
	limit := s.in.Limits.NavigationTimeout
	if grace || s.runCtx == nil {
		return limit
	}

	if s.runCtx.Err() != nil {
		return 0
	}

	deadline, ok := s.runCtx.Deadline()
	if !ok {
		return limit
	}

	remain := time.Until(deadline)
	if remain >= limit {
		return limit
	}

	if remain <= 0 {
		return 0
	}

	return remain
}

func (s *scan) runExpired() bool {
	return s.runCtx != nil && s.runCtx.Err() != nil
}

func (s *scan) runDone() <-chan struct{} {
	if s.runCtx == nil {
		return nil
	}

	return s.runCtx.Done()
}

func (s *scan) elapsed() time.Duration {
	return s.elapsedBase + time.Since(s.started)
}

func (s *scan) cancelled() error {
	if s.parent.Err() != nil {
		return s.parent.Err()
	}

	if s.scanCtx.Err() != nil {
		return s.scanCtx.Err()
	}

	if s.tabCtx.Err() != nil {
		return s.tabCtx.Err()
	}

	return nil
}

func (s *scan) stopping() (stopCause, bool) {
	if err := s.fatalErr(); err != nil {
		return causeEvents, true
	}

	if s.parent.Err() != nil {
		return causePaused, true
	}

	if s.scanCtx.Err() != nil {
		return causeTruncated, true
	}

	if s.tabCtx.Err() != nil {
		return causeBrowser, true
	}

	if s.rec.capped() {
		return causeTruncated, true
	}

	return 0, false
}

func (s *scan) fatalErr() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.fatal
}

func (s *scan) finish(cause stopCause) (*Result, error) {
	switch cause {
	case causeBrowser:
		err := s.tabCtx.Err()
		if err == nil {
			err = errors.New("browser context ended")
		}

		return nil, fmt.Errorf("cannot reach browser: %w", err)
	case causeEvents:
		return nil, fmt.Errorf("cannot read browser events: %w", s.fatalErr())
	}

	paused := cause == causePaused || cause == causeYield
	capped := cause == causeTruncated || s.rec.capped()

	result := &Result{
		PagesScanned: s.pages,
		Paused:       paused,
		Truncated:    !paused && capped,
		Checkpoint:   s.front.checkpoint(s.pages, s.elapsed(), capped),
	}
	if s.pages == 0 && !paused {
		if s.firstErr != nil {
			return result, fmt.Errorf("%w: %w", ErrNoPageLoaded, s.firstErr)
		}

		return result, ErrNoPageLoaded
	}

	return result, nil
}

func (s *scan) warn(ctx context.Context, msg string, err error) {
	if s.in.Logger == nil || err == nil {
		return
	}

	s.in.Logger.WarnCtx(ctx, msg, log.Error(withoutRequestURL(err)))
}

// FTR: withoutRequestURL drops the URL a *url.Error prints. That URL is the
// request that failed, including a redirect target, and its query can
// carry a token.
func withoutRequestURL(err error) error {
	for {
		urlErr, ok := errors.AsType[*url.Error](err)
		if !ok || urlErr == nil || urlErr.Err == nil {
			return err
		}

		err = urlErr.Err
	}
}

func startingCheckpoint(checkpoint *Checkpoint) Checkpoint {
	if checkpoint == nil {
		return Checkpoint{VisitedTemplates: []string{}, Queue: []QueueItem{}}
	}

	out := *checkpoint
	if out.VisitedTemplates == nil {
		out.VisitedTemplates = []string{}
	}

	if out.Queue == nil {
		out.Queue = []QueueItem{}
	}

	return out
}

func classifyNavigation(err error) error {
	if load, ok := errors.AsType[*chromedp.LoadError](err); ok {
		if blockedNetError(load.ErrorText) {
			return fmt.Errorf("%w: %s", ErrBlocked, load.ErrorText)
		}

		return fmt.Errorf("%w: %s", ErrUnreachable, load.ErrorText)
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%w: navigation timed out", ErrUnreachable)
	}

	return fmt.Errorf("%w: %s", ErrUnreachable, err.Error())
}

func blockedNetError(text string) bool {
	switch {
	case strings.Contains(text, "ERR_BLOCKED_BY_CLIENT"),
		strings.Contains(text, "ERR_BLOCKED_BY_RESPONSE"),
		strings.Contains(text, "ERR_ACCESS_DENIED"),
		strings.Contains(text, "ERR_ABORTED"):
		return true
	default:
		return false
	}
}

func blockedStatus(status int) bool {
	switch status {
	case http.StatusUnauthorized, http.StatusForbidden, http.StatusTooManyRequests, http.StatusServiceUnavailable:
		return true
	default:
		return false
	}
}
