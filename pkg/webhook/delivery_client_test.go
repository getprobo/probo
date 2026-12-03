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
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/netcheck"
)

// deliverToLoopback posts one webhook to a loopback test server through the
// delivery client built for allowedNetworks, and reports whether the server
// received it.
func deliverToLoopback(t *testing.T, allowedNetworks ...string) (*webhookDeliveryError, bool) {
	t.Helper()

	var received atomic.Bool

	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, _ *http.Request) {
				received.Store(true)
				w.WriteHeader(http.StatusNoContent)
			},
		),
	)
	t.Cleanup(server.Close)

	networks, err := netcheck.ParseAllowedNetworks(allowedNetworks)
	require.NoError(t, err)

	tenantID := gid.NewTenantID()
	h := webhookHandler{
		httpClient: newDeliveryClient(log.NewLogger(log.WithOutput(io.Discard)), networks),
		timeout:    5 * time.Second,
		now:        time.Now,
	}

	_, deliveryErr := h.doHTTPCall(
		context.Background(),
		&coredata.WebhookEvent{
			ID:                    gid.New(tenantID, coredata.WebhookEventEntityType),
			WebhookSubscriptionID: gid.New(tenantID, coredata.WebhookSubscriptionEntityType),
		},
		&coredata.WebhookData{
			OrganizationID: gid.New(tenantID, coredata.OrganizationEntityType),
			EventType:      coredata.WebhookEventTypeUserCreated,
			Data:           []byte(`{}`),
			CreatedAt:      time.Now(),
		},
		server.URL,
		"whsec_test",
	)

	return deliveryErr, received.Load()
}

func TestDoHTTPCall_PrivateAddressRefusal(t *testing.T) {
	t.Parallel()

	t.Run(
		"refuses a private endpoint without allowed networks and does not retry",
		func(t *testing.T) {
			t.Parallel()

			deliveryErr, received := deliverToLoopback(t)
			require.NotNil(t, deliveryErr)
			assert.False(t, deliveryErr.transient)
			assert.Equal(t, blockedAddressMessage, deliveryErr.Error())
			assert.False(t, received)
		},
	)

	t.Run(
		"refuses a private endpoint outside the allowed networks",
		func(t *testing.T) {
			t.Parallel()

			deliveryErr, received := deliverToLoopback(t, "10.20.0.0/16")
			require.NotNil(t, deliveryErr)
			assert.False(t, deliveryErr.transient)
			assert.Equal(t, blockedAddressMessage, deliveryErr.Error())
			assert.False(t, received)
		},
	)

	t.Run(
		"delivers to an allowed network",
		func(t *testing.T) {
			t.Parallel()

			deliveryErr, received := deliverToLoopback(t, "127.0.0.0/8")
			require.Nil(t, deliveryErr)
			assert.True(t, received)
		},
	)
}

func TestNewAllowedNetworksTransport_IgnoresProxy(t *testing.T) {
	t.Parallel()

	networks, err := netcheck.ParseAllowedNetworks([]string{"10.20.0.0/16"})
	require.NoError(t, err)

	transport := newAllowedNetworksTransport(networks)

	assert.Nil(t, transport.Proxy, "a proxy would hide the delivery address from the dial check")
}

func TestRefuseCrossOriginRedirects(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		original string
		next     string
		refused  bool
	}{
		{name: "same origin", original: "https://siem.internal/hook", next: "https://siem.internal/v2/hook"},
		{name: "explicit default port", original: "https://siem.internal/hook", next: "https://siem.internal:443/hook"},
		{name: "other host", original: "https://siem.internal/hook", next: "https://other.internal/hook", refused: true},
		{name: "other port", original: "https://siem.internal/hook", next: "https://siem.internal:8443/hook", refused: true},
		{name: "other scheme", original: "https://siem.internal/hook", next: "http://siem.internal/hook", refused: true},
	}

	for _, c := range cases {
		t.Run(
			c.name,
			func(t *testing.T) {
				t.Parallel()

				original, err := url.Parse(c.original)
				require.NoError(t, err)

				next, err := url.Parse(c.next)
				require.NoError(t, err)

				err = refuseCrossOriginRedirects(&http.Request{URL: next}, []*http.Request{{URL: original}})
				if c.refused {
					require.ErrorIs(t, err, errCrossOriginRedirect)
				} else {
					require.NoError(t, err)
				}
			},
		)
	}
}
