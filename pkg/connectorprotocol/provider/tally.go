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

func tallyRegistration() *Registration {
	return &Registration{
		Provider: coredata.ConnectorProviderTally,
		InitialAccountFunc: initialAccount(
			func(s coredata.TallyConnectorSettings) string {
				return s.OrganizationID
			},
		),
		DisplayName:      "Tally",
		DocumentationURL: accessReviewDocsURL("tally"),
		Endpoints: Endpoints{
			// FTR: /users/me is the only identity endpoint that accepts API-key
			// auth; /me is session-only and 401s every API key, valid or not.
			Probe:   "https://api.tally.so/users/me",
			APIBase: "https://api.tally.so",
		},
		APIKey: &APIKeyConfig{
			KeyFormat:      apiKeyPrefix("tly-", "tly-…"),
			CredentialPage: &CredentialPage{URL: "https://tally.so/settings/api-keys"},
		},
		NewDriver: func(_ context.Context, c *http.Client, conn *coredata.Connector, _ *log.Logger, ep Endpoints) (drivers.Driver, error) {
			s, err := coredata.ConnectorSettings[coredata.TallyConnectorSettings](conn)
			if err != nil {
				return nil, fmt.Errorf("cannot read tally connector settings: %w", err)
			}

			if s.OrganizationID == "" {
				return nil, fmt.Errorf("cannot create tally driver: organization_id is required")
			}

			return drivers.NewTallyDriver(c, s.OrganizationID, ep.APIBase), nil
		},
		NewNameResolver: func(_ context.Context, c *http.Client, _ *coredata.Connector, _ *log.Logger, ep Endpoints) drivers.NameResolver {
			return drivers.NewTallyNameResolver(c, ep.APIBase)
		},
	}
}
