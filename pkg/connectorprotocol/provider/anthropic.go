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

func anthropicRegistration() *Registration {
	return &Registration{
		Provider:         coredata.ConnectorProviderAnthropic,
		DisplayName:      "Anthropic",
		DocumentationURL: accessReviewDocsURL("anthropic"),
		APIKey: &APIKeyConfig{
			Auth:           APIKeyAuth{Mode: APIKeyAuthHeader, Name: "x-api-key"},
			KeyFormat:      apiKeyPrefix("sk-ant-", "sk-ant-…"),
			CredentialPage: &CredentialPage{URL: "https://platform.claude.com/settings/admin-keys"},
		},
		Endpoints: Endpoints{
			// FTR: Every Admin API endpoint the driver calls shares the /v1
			// prefix, so the version segment stays in APIBase.
			APIBase: "https://api.anthropic.com/v1",
		},
		// FTR: Anthropic's Admin API authenticates with the admin key in the
		// x-api-key header; it rejects Authorization: Bearer and returns
		// 400 when both headers are present. APIKeyHeader makes the
		// APIKeyConnection send x-api-key instead of Bearer. There is no
		// third-party OAuth2 flow for the Admin API, so this is API-key
		// only and takes a single key per org: an Admin API key
		// (sk-ant-admin...), or a personal or service account key scoped to
		// no workspace, both of which Anthropic documents as reaching the
		// member endpoints.
		Probe: probeAnthropic,
		NewDriver: func(_ context.Context, c *http.Client, _ *coredata.Connector, _ *log.Logger, ep Endpoints) (drivers.Driver, error) {
			return drivers.NewAnthropicDriver(c, ep.APIBase), nil
		},
		NewNameResolver: func(_ context.Context, c *http.Client, _ *coredata.Connector, _ *log.Logger, ep Endpoints) drivers.NameResolver {
			return drivers.NewAnthropicNameResolver(c, ep.APIBase)
		},
	}
}
