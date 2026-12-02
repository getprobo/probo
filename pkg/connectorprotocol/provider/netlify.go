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

package provider

import (
	"context"
	"fmt"
	"net/http"

	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/accessreview/drivers"
	"go.probo.inc/probo/pkg/coredata"
)

func netlifyRegistration() *Registration {
	// FTR: Netlify OAuth flow has no scope granularity, so OAuth2Scopes is empty.
	return &Registration{
		Provider: coredata.ConnectorProviderNetlify,
		InitialAccountFunc: initialAccount(
			func(s coredata.NetlifyConnectorSettings) string {
				return s.AccountSlug
			},
		),
		DisplayName: "Netlify",
		Endpoints: Endpoints{
			Auth:  "https://app.netlify.com/authorize",
			Token: "https://api.netlify.com/oauth/token",
			Probe: "https://api.netlify.com/api/v1/user",
			// FTR: Every data endpoint the driver calls shares the /api/v1
			// prefix, so the version segment stays in APIBase.
			APIBase: "https://api.netlify.com/api/v1",
		},
		OAuth2: &OAuth2Config{},
		NewDriver: func(_ context.Context, c *http.Client, conn *coredata.Connector, _ *log.Logger, ep Endpoints) (drivers.Driver, error) {
			s, err := coredata.ConnectorSettings[coredata.NetlifyConnectorSettings](conn)
			if err != nil {
				return nil, fmt.Errorf("cannot read netlify connector settings: %w", err)
			}

			if s.AccountSlug == "" {
				return nil, fmt.Errorf("cannot create netlify driver: account_slug is required")
			}

			return drivers.NewNetlifyDriver(c, s.AccountSlug, ep.APIBase), nil
		},
		NewNameResolver: func(ctx context.Context, c *http.Client, conn *coredata.Connector, logger *log.Logger, ep Endpoints) drivers.NameResolver {
			s, err := coredata.ConnectorSettings[coredata.NetlifyConnectorSettings](conn)
			if err != nil {
				logger.ErrorCtx(ctx, "cannot read netlify connector settings", log.Error(err))
				return nil
			}

			return drivers.NewNetlifyNameResolver(c, s.AccountSlug, ep.APIBase)
		},
		SetOrganizationSettings: func(c *coredata.Connector, accountSlug string) error {
			return c.SetSettings(&coredata.NetlifyConnectorSettings{AccountSlug: accountSlug})
		},
	}
}
