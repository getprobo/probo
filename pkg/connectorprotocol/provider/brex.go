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
	"net/http"

	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/accessreview/drivers"
	"go.probo.inc/probo/pkg/coredata"
)

func brexRegistration() *Registration {
	return &Registration{
		Provider:         coredata.ConnectorProviderBrex,
		DisplayName:      "Brex",
		DocumentationURL: accessReviewDocsURL("brex"),
		Endpoints: Endpoints{
			Auth:  "https://accounts-api.brex.com/oauth2/default/v1/authorize",
			Token: "https://accounts-api.brex.com/oauth2/default/v1/token",
			// FTR: Auth/Token live on accounts-api.brex.com (Brex's separate
			// identity host); the data API below is on platform.brexapis.com.
			APIBase: "https://platform.brexapis.com",
			Probe:   "https://platform.brexapis.com/v2/users/me",
		},
		// FTR: companies.readonly is required by the name resolver's GET /v2/company
		// call; without it Brex 403s that endpoint (users.readonly covers only
		// /v2/users, which the driver uses). Existing Brex connectors must
		// reconnect to re-consent to the added scope.
		OAuth2: &OAuth2Config{
			Scopes: []string{"openid", "offline_access", "users.readonly", "companies.readonly"},
		},
		APIKey: &APIKeyConfig{
			KeyFormat:      apiKeyPrefix("bxt_", "bxt_…"),
			CredentialPage: &CredentialPage{URL: "https://dashboard.brex.com/settings/developer"},
		},
		NewDriver: func(_ context.Context, c *http.Client, _ *coredata.Connector, _ *log.Logger, ep Endpoints) (drivers.Driver, error) {
			return drivers.NewBrexDriver(c, ep.APIBase), nil
		},
		NewNameResolver: func(_ context.Context, c *http.Client, _ *coredata.Connector, _ *log.Logger, ep Endpoints) drivers.NameResolver {
			return drivers.NewBrexNameResolver(c, ep.APIBase)
		},
	}
}
