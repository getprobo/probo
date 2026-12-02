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

func neonRegistration() *Registration {
	return &Registration{
		Provider: coredata.ConnectorProviderNeon,
		InitialAccountFunc: initialAccount(
			func(s coredata.NeonConnectorSettings) string {
				return s.OrganizationID
			},
		),
		DisplayName:      "Neon",
		DocumentationURL: accessReviewDocsURL("neon"),
		// FTR: Neon's API authenticates with an API key (napi_...) presented
		// as Authorization: Bearer, the default APIKeyConnection scheme.
		// Neon's OAuth is partner-gated (manual application), so the
		// connector is API-key only. A personal or organization API key
		// can belong to several organizations; the operator supplies the
		// org ID (org-...) of the one to review.
		//
		APIKey: &APIKeyConfig{
			ExtraSettings: []ExtraSetting{
				{Key: "organizationId", Label: "Organization ID", Required: true},
			},
		},
		BuildProbeURL: buildNeonProbeURL,
		Endpoints: Endpoints{
			// FTR: Every endpoint the driver calls lives under the same /api/v2
			// prefix, so the version segment stays in APIBase.
			APIBase: "https://console.neon.tech/api/v2",
		},
		NewDriver: func(_ context.Context, c *http.Client, conn *coredata.Connector, _ *log.Logger, ep Endpoints) (drivers.Driver, error) {
			s, err := coredata.ConnectorSettings[coredata.NeonConnectorSettings](conn)
			if err != nil {
				return nil, fmt.Errorf("cannot read neon connector settings: %w", err)
			}

			if s.OrganizationID == "" {
				return nil, fmt.Errorf("cannot create neon driver: organization_id is required")
			}

			return drivers.NewNeonDriver(c, s.OrganizationID, ep.APIBase), nil
		},
		NewNameResolver: func(ctx context.Context, c *http.Client, conn *coredata.Connector, logger *log.Logger, ep Endpoints) drivers.NameResolver {
			s, err := coredata.ConnectorSettings[coredata.NeonConnectorSettings](conn)
			if err != nil {
				logger.ErrorCtx(ctx, "cannot read neon connector settings", log.Error(err))
				return nil
			}

			return drivers.NewNeonNameResolver(c, s.OrganizationID, ep.APIBase)
		},
	}
}
