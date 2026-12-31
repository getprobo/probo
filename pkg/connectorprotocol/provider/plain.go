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

const plainRegionSetting = "region"

// plainRegistration wires the Plain access-review connector.
//
// Plain authenticates its GraphQL API with a machine user's API key as a
// Bearer token. The key belongs to one workspace, so there is nothing to pick
// — but the workspace lives in one of two data regions, each with its own
// host. The region is not discoverable from the credential, so the customer
// names it and every host is resolved from it; Endpoints therefore carries no
// APIBase.
//
// The key needs four read permissions: user:read, roles:read,
// machineUser:read and apiKey:read. Plain answers a missing one with 403.
func plainRegistration() *Registration {
	return &Registration{
		Provider: coredata.ConnectorProviderPlain,
		InitialAccountFunc: initialAccount(
			func(s coredata.PlainConnectorSettings) string {
				return s.Region
			},
		),
		DisplayName:      "Plain",
		DocumentationURL: accessReviewDocsURL("plain"),
		APIKey: &APIKeyConfig{
			ExtraSettings: []ExtraSetting{
				{
					Key:         plainRegionSetting,
					Label:       "Region (uk or us)",
					Required:    true,
					Description: "The data region chosen when the Plain workspace was created.",
				},
			},
			// A key used in the wrong region is refused like a dead one, so
			// the check runs before the connector is saved and names the
			// region when another one accepts the key.
			CheckSettings: true,
			// No KeyFormat: Plain's examples show a plainApiKey_ prefix, but
			// nothing documents it as holding for every key ever issued.
		},
		Probe: probePlain,
		NewDriver: func(_ context.Context, c *http.Client, conn *coredata.Connector, _ *log.Logger, _ Endpoints) (drivers.Driver, error) {
			endpoint, err := plainEndpoint(conn)
			if err != nil {
				return nil, fmt.Errorf("cannot create plain driver: %w", err)
			}

			return drivers.NewPlainDriver(c, endpoint), nil
		},
		NewNameResolver: func(ctx context.Context, c *http.Client, conn *coredata.Connector, logger *log.Logger, _ Endpoints) drivers.NameResolver {
			endpoint, err := plainEndpoint(conn)
			if err != nil {
				logger.ErrorCtx(ctx, "invalid plain region in connector settings", log.Error(err))
				return nil
			}

			return drivers.NewPlainNameResolver(c, endpoint)
		},
	}
}

// plainEndpoint resolves the GraphQL endpoint a connector's region names.
func plainEndpoint(conn *coredata.Connector) (string, error) {
	settings, err := coredata.ConnectorSettings[coredata.PlainConnectorSettings](conn)
	if err != nil {
		return "", fmt.Errorf("cannot read plain connector settings: %w", err)
	}

	return drivers.PlainEndpoint(settings.Region)
}
