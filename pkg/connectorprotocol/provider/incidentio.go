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

func incidentioRegistration() *Registration {
	return &Registration{
		Provider:         coredata.ConnectorProviderIncidentIO,
		DisplayName:      "incident.io",
		DocumentationURL: accessReviewDocsURL("incident-io"),
		APIKey: &APIKeyConfig{
			CredentialPage: &CredentialPage{URL: "https://app.incident.io/~/settings/api-keys"},
		},
		Endpoints: Endpoints{
			APIBase: "https://api.incident.io/v2",
			// FTR: incident.io publishes an OAuth2 flow, but it is outbound-only (for
			// incident.io to call other apps), so access review authenticates
			// with an API key presented as Authorization: Bearer, the default
			// APIKeyConnection scheme. The key is bound to one organization, so
			// there is nothing to pick (Pattern 3): no settings struct, no
			// picker.
			//
			// ProbeURL lets the connection-status check confirm the key with a
			// lightweight GET; the transport attaches the Bearer token and a dead
			// key returns 401/403.
			Probe: "https://api.incident.io/v2/users?page_size=1",
		},
		// FTR: No NewNameResolver: GET /v2/users carries no organization name, so
		// the source keeps its generic name.
		NewDriver: func(_ context.Context, c *http.Client, _ *coredata.Connector, _ *log.Logger, ep Endpoints) (drivers.Driver, error) {
			return drivers.NewIncidentIODriver(c, ep.APIBase), nil
		},
	}
}
