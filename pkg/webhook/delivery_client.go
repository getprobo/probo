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

package webhook

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"runtime"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"go.gearno.de/kit/httpclient"
	"go.gearno.de/kit/log"
	"go.opentelemetry.io/otel"
	"go.probo.inc/probo/pkg/netcheck"
)

const maxRedirects = 10

var errCrossOriginRedirect = errors.New("webhook: cross-origin redirect refused")

// newDeliveryClient returns the client that posts webhook deliveries. Without
// allowed networks it is the SSRF-protected kit client. kit cannot take an
// allowlist, so with allowed networks the transport is built here with the
// same settings, and every dialed address is checked against the list.
func newDeliveryClient(logger *log.Logger, allowedNetworks netcheck.AllowedNetworks) *http.Client {
	if len(allowedNetworks) == 0 {
		return httpclient.DefaultPooledClient(
			httpclient.WithLogger(logger),
			httpclient.WithSSRFProtection(),
		)
	}

	return &http.Client{
		Transport: httpclient.NewTelemetryRoundTripper(
			newAllowedNetworksTransport(allowedNetworks),
			logger.Named("http.client"),
			otel.GetTracerProvider(),
			prometheus.DefaultRegisterer,
		),
		CheckRedirect: refuseCrossOriginRedirects,
	}
}

// newAllowedNetworksTransport dials delivery addresses directly and ignores
// the environment proxy: through a proxy, the dial check would see the proxy
// address instead of the delivery address and could not enforce the list.
func newAllowedNetworksTransport(allowedNetworks netcheck.AllowedNetworks) *http.Transport {
	dialer := &net.Dialer{
		Timeout:   30 * time.Second,
		KeepAlive: 30 * time.Second,
		Control:   allowedNetworks.DialControl,
	}

	return &http.Transport{
		DialContext:           dialer.DialContext,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		ForceAttemptHTTP2:     true,
		MaxIdleConnsPerHost:   runtime.GOMAXPROCS(0) + 1,
	}
}

// refuseCrossOriginRedirects matches the kit SSRF client: a redirect may not
// change the scheme, host, or port of the delivery URL.
func refuseCrossOriginRedirects(req *http.Request, via []*http.Request) error {
	if len(via) == 0 {
		return nil
	}

	if len(via) >= maxRedirects {
		return fmt.Errorf("stopped after %d redirects", maxRedirects)
	}

	original := via[0].URL
	if !strings.EqualFold(original.Scheme, req.URL.Scheme) ||
		!strings.EqualFold(original.Hostname(), req.URL.Hostname()) ||
		defaultedPort(original.Scheme, original.Port()) != defaultedPort(req.URL.Scheme, req.URL.Port()) {
		return fmt.Errorf("%w: %s to %s", errCrossOriginRedirect, original.Host, req.URL.Host)
	}

	return nil
}

func defaultedPort(scheme, port string) string {
	if port != "" {
		return port
	}

	switch strings.ToLower(scheme) {
	case "https":
		return "443"
	case "http":
		return "80"
	default:
		return ""
	}
}
