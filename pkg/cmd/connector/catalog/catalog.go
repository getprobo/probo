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

package catalog

import (
	"encoding/json"
	"fmt"
	"slices"

	"go.probo.inc/probo/pkg/cli/api"
	"go.probo.inc/probo/pkg/coredata"
)

const providersQuery = `
query ConnectorCatalogProviders {
  connectorProviders {
    provider
    displayName
    apiKeySupported
    apiKeyManaged
    installSupported
    apiKeyExtraSettings { key required }
    clientCredentialsSupported
    clientCredentialsTokenUrl
    clientCredentialsExtraSettings { key required }
  }
}
`

type (
	Setting struct {
		Key      string `json:"key"`
		Required bool   `json:"required"`
	}

	Provider struct {
		Provider                       string    `json:"provider"`
		DisplayName                    string    `json:"displayName"`
		APIKeySupported                bool      `json:"apiKeySupported"`
		APIKeyManaged                  bool      `json:"apiKeyManaged"`
		InstallSupported               bool      `json:"installSupported"`
		APIKeyExtraSettings            []Setting `json:"apiKeyExtraSettings"`
		ClientCredentialsSupported     bool      `json:"clientCredentialsSupported"`
		ClientCredentialsTokenURL      *string   `json:"clientCredentialsTokenUrl"`
		ClientCredentialsExtraSettings []Setting `json:"clientCredentialsExtraSettings"`
	}
)

func List(client *api.Client) ([]Provider, error) {
	data, err := client.Do(providersQuery, nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		ConnectorProviders []Provider `json:"connectorProviders"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("cannot parse response: %w", err)
	}

	return resp.ConnectorProviders, nil
}

func APIKeyCreatable(provider Provider) bool {
	return provider.APIKeySupported &&
		!provider.APIKeyManaged &&
		!provider.InstallSupported &&
		!NeedsSetting(provider.Provider, provider.APIKeyExtraSettings)
}

func ClientCredentialsCreatable(provider Provider) bool {
	return provider.ClientCredentialsSupported && !NeedsSetting(provider.Provider, provider.ClientCredentialsExtraSettings)
}

// NeedsSetting reports whether a connector cannot be created without one of
// these settings. The CLI has no flag for them, so an optional one is left
// out and the server applies its default.
func NeedsSetting(provider string, settings []Setting) bool {
	// shortcut: PostHog needs one of its two optional settings, which the
	// catalog cannot express; drop this once it can.
	return provider == string(coredata.ConnectorProviderPostHog) || slices.ContainsFunc(settings, func(s Setting) bool { return s.Required })
}

func Find(providers []Provider, name string) (Provider, bool) {
	for _, provider := range providers {
		if provider.Provider == name {
			return provider, true
		}
	}

	return Provider{}, false
}
