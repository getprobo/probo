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

// elevenLabsRegistration wires the ElevenLabs access-review connector.
//
// ElevenLabs authenticates with a workspace API key in its own xi-api-key
// header — it does not read Authorization — and the key is bound to one
// workspace, so there is nothing to pick (Pattern 3): no picker, no
// SetOrganizationSettings. There is no third-party OAuth2 flow for the
// workspace member list. The only setting is the data residency region, which
// selects the API host because a residency workspace is a separate
// environment with its own keys.
//
// No NewNameResolver: nothing ElevenLabs exposes to an API key carries the
// workspace name (GET /v1/user answers with the caller's own profile and
// subscription), so the source keeps its generic name.
func elevenLabsRegistration() *Registration {
	return &Registration{
		Provider:         coredata.ConnectorProviderElevenLabs,
		DisplayName:      "ElevenLabs",
		DocumentationURL: accessReviewDocsURL("elevenlabs"),
		APIKey: &APIKeyConfig{
			Auth:           APIKeyAuth{Mode: APIKeyAuthHeader, Name: "xi-api-key"},
			CredentialPage: &CredentialPage{URL: "https://elevenlabs.io/app/developers/api-keys"},
			ExtraSettings: []ExtraSetting{
				{
					Key:         "region",
					Label:       "Data residency (eu, in or sg)",
					Description: "Leave empty for elevenlabs.io. For a data residency workspace, enter eu, in or sg, and create the API key in that environment, not on elevenlabs.io.",
				},
			},
			// No KeyFormat: ElevenLabs documents no prefix for its keys, and a
			// shape inferred from a sample would reject valid keys the day it
			// mints a different one. probeElevenLabs names a bad key instead,
			// off the provider's own answer.
		},
		// No Endpoints: the host follows the connector's region. No static
		// Probe either: ElevenLabs rejects a key with 400 rather than 401,
		// which a plain GET would read as connected.
		Probe: probeElevenLabs,
		NewDriver: func(_ context.Context, c *http.Client, conn *coredata.Connector, _ *log.Logger, _ Endpoints) (drivers.Driver, error) {
			baseURL, err := elevenLabsBaseURL(conn)
			if err != nil {
				return nil, fmt.Errorf("cannot create elevenlabs driver: %w", err)
			}

			return drivers.NewElevenLabsDriver(c, baseURL), nil
		},
	}
}

// elevenLabsBaseURL resolves the API base of the region a connector names.
func elevenLabsBaseURL(conn *coredata.Connector) (string, error) {
	settings, err := coredata.ConnectorSettings[coredata.ElevenLabsConnectorSettings](conn)
	if err != nil {
		return "", fmt.Errorf("cannot read elevenlabs connector settings: %w", err)
	}

	return drivers.ElevenLabsBaseURL(settings.Region)
}
