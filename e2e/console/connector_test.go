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

package console_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

func TestConnectorProviders(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)

	const query = `
		query {
			connectorProviders {
				provider
				displayName
				documentationUrl
				oauthConfigured
				configuredProtocols
				apiKeySupported
				clientCredentialsSupported
				apiKeyExtraSettings {
					key
					label
					required
				}
				apiKeyFormat {
					pattern
					example
				}
				apiKeyPage {
					url
					baseSetting
				}
				clientCredentialsExtraSettings {
					key
					label
					required
					description
				}
				clientCredentialsPage {
					url
					baseSetting
				}
				workloadIdentitySupported
				workloadIdentityExtraSettings {
					key
					label
					required
				}
			}
		}
	`

	type settingInfo struct {
		Key         string  `json:"key"`
		Label       string  `json:"label"`
		Required    bool    `json:"required"`
		Description *string `json:"description"`
	}

	type keyFormat struct {
		Pattern string `json:"pattern"`
		Example string `json:"example"`
	}

	type credentialPage struct {
		URL         string  `json:"url"`
		BaseSetting *string `json:"baseSetting"`
	}

	var result struct {
		ConnectorProviders []struct {
			Provider                       string          `json:"provider"`
			DisplayName                    string          `json:"displayName"`
			DocumentationURL               *string         `json:"documentationUrl"`
			OAuthConfigured                bool            `json:"oauthConfigured"`
			ConfiguredProtocols            []string        `json:"configuredProtocols"`
			APIKeySupported                bool            `json:"apiKeySupported"`
			ClientCredentialsSupported     bool            `json:"clientCredentialsSupported"`
			APIKeyExtraSettings            []settingInfo   `json:"apiKeyExtraSettings"`
			APIKeyFormat                   *keyFormat      `json:"apiKeyFormat"`
			APIKeyPage                     *credentialPage `json:"apiKeyPage"`
			ClientCredentialsExtraSettings []settingInfo   `json:"clientCredentialsExtraSettings"`
			ClientCredentialsPage          *credentialPage `json:"clientCredentialsPage"`
			WorkloadIdentitySupported      bool            `json:"workloadIdentitySupported"`
			WorkloadIdentityExtraSettings  []settingInfo   `json:"workloadIdentityExtraSettings"`
		} `json:"connectorProviders"`
	}

	err := owner.Execute(query, nil, &result)
	require.NoError(t, err)
	assert.NotEmpty(t, result.ConnectorProviders)

	providerNames := make(map[string]bool)
	docURLByProvider := make(map[string]*string)
	keyFormatByProvider := make(map[string]*keyFormat)
	apiKeyPageByProvider := make(map[string]*credentialPage)
	clientCredentialsPageByProvider := make(map[string]*credentialPage)
	protocolsByProvider := make(map[string][]string)
	apiKeySettingKeys := make(map[string][]string)
	clientCredentialsSettingKeys := make(map[string][]string)
	clientCredentialsSettings := make(map[string][]settingInfo)
	workloadIdentitySettingKeys := make(map[string][]string)
	workloadIdentitySupported := make(map[string]bool)

	for _, info := range result.ConnectorProviders {
		assert.NotEmpty(t, info.Provider)
		assert.NotEmpty(t, info.DisplayName)
		assert.NotNil(t, info.APIKeyExtraSettings)
		assert.NotNil(t, info.ClientCredentialsExtraSettings)
		assert.NotNil(t, info.WorkloadIdentityExtraSettings)
		providerNames[info.Provider] = true
		docURLByProvider[info.Provider] = info.DocumentationURL
		keyFormatByProvider[info.Provider] = info.APIKeyFormat
		apiKeyPageByProvider[info.Provider] = info.APIKeyPage
		clientCredentialsPageByProvider[info.Provider] = info.ClientCredentialsPage
		protocolsByProvider[info.Provider] = info.ConfiguredProtocols
		workloadIdentitySupported[info.Provider] = info.WorkloadIdentitySupported
		assert.Equal(t, slices.Contains(info.ConfiguredProtocols, "OAUTH2"), info.OAuthConfigured)

		for _, s := range info.APIKeyExtraSettings {
			apiKeySettingKeys[info.Provider] = append(apiKeySettingKeys[info.Provider], s.Key)
		}

		for _, s := range info.ClientCredentialsExtraSettings {
			clientCredentialsSettingKeys[info.Provider] = append(clientCredentialsSettingKeys[info.Provider], s.Key)
		}

		clientCredentialsSettings[info.Provider] = info.ClientCredentialsExtraSettings

		for _, s := range info.WorkloadIdentityExtraSettings {
			workloadIdentitySettingKeys[info.Provider] = append(workloadIdentitySettingKeys[info.Provider], s.Key)
		}
	}

	assert.True(t, providerNames["BREX"], "expected BREX provider to be present")
	assert.True(t, providerNames["HUBSPOT"], "expected HUBSPOT provider to be present")
	assert.True(t, providerNames["AWS"], "expected AWS provider to be present when identity federation is enabled")
	assert.True(t, providerNames["GCP"], "expected GCP provider to be present when identity federation is enabled")
	assert.True(t, providerNames["AZURE"], "expected AZURE provider to be present when identity federation is enabled")
	assert.Equal(t, []string{"OAUTH2"}, protocolsByProvider["GITHUB"])
	assert.True(t, workloadIdentitySupported["AWS"])
	assert.Equal(t, []string{"roleArn"}, workloadIdentitySettingKeys["AWS"])
	assert.True(t, workloadIdentitySupported["GCP"])
	assert.Equal(
		t,
		[]string{"workloadIdentityProvider", "serviceAccountEmail"},
		workloadIdentitySettingKeys["GCP"],
	)
	assert.True(t, workloadIdentitySupported["AZURE"])
	assert.Equal(
		t,
		[]string{"tenantId", "clientId", "subscriptionId", "environment"},
		workloadIdentitySettingKeys["AZURE"],
	)
	assert.False(t, workloadIdentitySupported["BREX"])
	assert.Empty(t, workloadIdentitySettingKeys["BREX"])

	// 1Password is the only provider offering both connect paths, and each path
	// needs different settings: the SCIM-bridge driver behind the API key, the
	// Users API driver behind client credentials. A client rendering one path's
	// settings on the other would collect fields the create resolver rejects.
	assert.Equal(t, []string{"scimBridgeUrl"}, apiKeySettingKeys["ONE_PASSWORD"])
	assert.Equal(t, []string{"accountId", "region"}, clientCredentialsSettingKeys["ONE_PASSWORD"])

	if onePasswordSettings := clientCredentialsSettings["ONE_PASSWORD"]; assert.Len(t, onePasswordSettings, 2) {
		if assert.NotNil(t, onePasswordSettings[0].Description) {
			assert.Contains(t, *onePasswordSettings[0].Description, "/app#/")
		}

		assert.Nil(t, onePasswordSettings[1].Description)
	}

	// A single-path provider declares its settings on that path only.
	assert.Equal(t, []string{"baseUrl"}, apiKeySettingKeys["LANGFUSE"])
	assert.Empty(t, clientCredentialsSettingKeys["LANGFUSE"])

	// A token does not reveal its Datadog site, so the API-key path asks for it.
	assert.Equal(t, []string{"site"}, apiKeySettingKeys["DATADOG"])

	// A documented provider exposes its probo.com docs URL; an undocumented one
	// exposes null. See pkg/connectorprotocol/provider/docs.go.
	require.Contains(t, docURLByProvider, "ANTHROPIC")

	if url := docURLByProvider["ANTHROPIC"]; assert.NotNil(t, url) {
		assert.Equal(t, "https://www.probo.com/docs/product/access-review/anthropic", *url)
	}

	// A slug that is not the lowercased enum is the case worth pinning: Cal.com
	// publishes at /calcom, so deriving the URL from CAL_COM would 404.
	if url := docURLByProvider["CAL_COM"]; assert.NotNil(t, url) {
		assert.Equal(t, "https://www.probo.com/docs/product/access-review/calcom", *url)
	}

	if url := docURLByProvider["AWS"]; assert.NotNil(t, url) {
		assert.Equal(t, "https://www.probo.com/docs/product/access-review/aws", *url)
	}

	// Sentry carries the null case: it is an API-key provider, so the catalog
	// never skips it, and it still has no page. A provider picked here purely
	// for being undocumented today gets documented eventually and breaks this
	// assertion, as BREX and AWS did.
	//
	// Contains first: a bare Nil on a missing key passes whether or not the
	// field is really null, which would let the null path rot unnoticed.
	require.Contains(t, docURLByProvider, "SENTRY")
	assert.Nil(t, docURLByProvider["SENTRY"], "SENTRY has no doc page, documentationUrl must be null")

	// apiKeyFormat is what the connect dialog checks the pasted key against and
	// shows as its placeholder, so it has to reach the client. Langfuse pins
	// that projection; the per-provider shapes belong to the registry's own
	// tests. Sentry carries the null case, on the same Contains-first reasoning
	// as the doc URL above.
	require.Contains(t, keyFormatByProvider, "LANGFUSE")

	if format := keyFormatByProvider["LANGFUSE"]; assert.NotNil(t, format) {
		assert.Equal(t, `^pk-lf-[^:]+:sk-lf-[^:]+$`, format.Pattern)
		assert.Equal(t, "pk-lf-…:sk-lf-…", format.Example)
	}

	require.Contains(t, keyFormatByProvider, "SENTRY")
	assert.Nil(t, keyFormatByProvider["SENTRY"], "SENTRY declares no key shape, apiKeyFormat must be null")

	// Each connect path links the vendor page that creates its credential: an
	// absolute URL for a vendor with one web app, a path relative to the
	// customer's own instance for a self-hosted one. AWS carries the null case,
	// since it has neither path.
	if page := apiKeyPageByProvider["ANTHROPIC"]; assert.NotNil(t, page) {
		assert.Equal(t, "https://platform.claude.com/settings/admin-keys", page.URL)
		assert.Nil(t, page.BaseSetting)
	}

	if page := apiKeyPageByProvider["GRAFANA"]; assert.NotNil(t, page) {
		assert.Equal(t, "org/serviceaccounts", page.URL)

		if assert.NotNil(t, page.BaseSetting) {
			assert.Equal(t, "baseUrl", *page.BaseSetting)
		}
	}

	require.Contains(t, clientCredentialsPageByProvider, "MONGODB_ATLAS")
	assert.NotNil(t, clientCredentialsPageByProvider["MONGODB_ATLAS"])
	assert.Nil(t, apiKeyPageByProvider["MONGODB_ATLAS"], "MONGODB_ATLAS has no API-key path, apiKeyPage must be null")

	require.Contains(t, apiKeyPageByProvider, "AWS")
	assert.Nil(t, apiKeyPageByProvider["AWS"], "AWS has no API-key path, apiKeyPage must be null")
	assert.Nil(t, clientCredentialsPageByProvider["AWS"], "AWS has no client-credentials path, clientCredentialsPage must be null")

	t.Run("viewer can list access review drivers", func(t *testing.T) {
		t.Parallel()
		viewer := testutil.NewClientInOrg(t, testutil.RoleViewer, owner)

		var viewerResult struct {
			ConnectorProviders []struct {
				Provider    string `json:"provider"`
				DisplayName string `json:"displayName"`
			} `json:"connectorProviders"`
		}

		err := viewer.Execute(query, nil, &viewerResult)
		require.NoError(t, err)
		assert.NotEmpty(t, viewerResult.ConnectorProviders)
	})
}

func TestCreateAPIKeyConnector(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID().String()

	// displayName and documentationUrl read the provider registration.
	const query = `
		mutation($input: CreateAPIKeyConnectorInput!) {
			createAPIKeyConnector(input: $input) {
				connector {
					id
					provider
					displayName
					documentationUrl
				}
			}
		}
	`

	var result struct {
		CreateAPIKeyConnector struct {
			Connector struct {
				ID               string  `json:"id"`
				Provider         string  `json:"provider"`
				DisplayName      string  `json:"displayName"`
				DocumentationURL *string `json:"documentationUrl"`
			} `json:"connector"`
		} `json:"createAPIKeyConnector"`
	}

	err := owner.Execute(query, map[string]any{
		"input": map[string]any{
			"organizationId": orgID,
			"name":           "Test",
			"provider":       "BREX",
			"apiKey":         "bxt_test-key-123",
		},
	}, &result)
	require.NoError(t, err)

	connector := result.CreateAPIKeyConnector.Connector
	assert.NotEmpty(t, connector.ID)
	assert.Equal(t, "BREX", connector.Provider)
	// The name a user reads, which is the registration's and not the enum.
	assert.Equal(t, "Brex", connector.DisplayName)
	require.NotNil(t, connector.DocumentationURL)
	assert.Equal(
		t,
		"https://www.probo.com/docs/product/access-review/brex",
		*connector.DocumentationURL,
	)
}

// TestCreateAPIKeyConnector_RecordsHealthVerdict asserts that create runs
// the health probe before it returns. Grafana's probe URL is the instance
// the customer names. A .invalid host does not resolve, and that refusal
// is stored as disconnected.
func TestCreateAPIKeyConnector_RecordsHealthVerdict(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)

	const query = `
		mutation($input: CreateAPIKeyConnectorInput!) {
			createAPIKeyConnector(input: $input) {
				connector {
					id
					connectionStatus
					healthEvents(first: 1) {
						totalCount
						edges { node { status } }
					}
				}
			}
		}
	`

	var result struct {
		CreateAPIKeyConnector struct {
			Connector struct {
				ID               string  `json:"id"`
				ConnectionStatus *string `json:"connectionStatus"`
				HealthEvents     struct {
					TotalCount int `json:"totalCount"`
					Edges      []struct {
						Node struct {
							Status *string `json:"status"`
						} `json:"node"`
					} `json:"edges"`
				} `json:"healthEvents"`
			} `json:"connector"`
		} `json:"createAPIKeyConnector"`
	}

	err := owner.Execute(query, map[string]any{
		"input": map[string]any{
			"organizationId": owner.GetOrganizationID().String(),
			"name":           "Test",
			"provider":       "GRAFANA",
			"apiKey":         "glsa_test",
			"grafanaBaseUrl": "https://probo-connector-health.invalid",
		},
	}, &result)
	require.NoError(t, err)

	connector := result.CreateAPIKeyConnector.Connector
	require.NotEmpty(t, connector.ID)
	require.NotNil(t, connector.ConnectionStatus)
	assert.Equal(t, "DISCONNECTED", *connector.ConnectionStatus)
	assert.Equal(t, 1, connector.HealthEvents.TotalCount)
	require.Len(t, connector.HealthEvents.Edges, 1)
	require.NotNil(t, connector.HealthEvents.Edges[0].Node.Status)
	assert.Equal(t, "DISCONNECTED", *connector.HealthEvents.Edges[0].Node.Status)
}

// TestCreateAPIKeyConnectorSentryMissingSlug asserts that creating a
// Sentry API-key connector without sentryOrganizationSlug returns a
// validation error, not a 500. This is the e2e gate on the
// MarshalSettings validation path introduced by the connector-provider
// consolidation.
func TestCreateAPIKeyConnectorSentryMissingSlug(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID().String()

	const query = `
		mutation($input: CreateAPIKeyConnectorInput!) {
			createAPIKeyConnector(input: $input) {
				connector { id }
			}
		}
	`

	_, err := owner.Do(query, map[string]any{
		"input": map[string]any{
			"organizationId": orgID,
			"name":           "Test",
			"provider":       "SENTRY",
			"apiKey":         "test-key",
		},
	})
	testutil.RequireErrorCode(t, err, "INVALID", "missing sentryOrganizationSlug must return INVALID not INTERNAL")
}

// TestCreateAPIKeyConnectorPlainRegion asserts that a Plain API-key connector
// without a region it can resolve a host from returns a validation error, not
// a 500. The region picks which of Plain's endpoints the key is sent to.
func TestCreateAPIKeyConnectorPlainRegion(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID().String()

	const query = `
		mutation($input: CreateAPIKeyConnectorInput!) {
			createAPIKeyConnector(input: $input) {
				connector { id }
			}
		}
	`

	t.Run("a missing region is refused", func(t *testing.T) {
		t.Parallel()

		_, err := owner.Do(query, map[string]any{
			"input": map[string]any{
				"organizationId": orgID,
				"name":           "Plain",
				"provider":       "PLAIN",
				"apiKey":         "test-key",
			},
		})
		testutil.RequireErrorCode(t, err, "INVALID", "missing plainRegion must return INVALID not INTERNAL")
	})

	t.Run("an unknown region is refused", func(t *testing.T) {
		t.Parallel()

		_, err := owner.Do(query, map[string]any{
			"input": map[string]any{
				"organizationId": orgID,
				"name":           "Plain",
				"provider":       "PLAIN",
				"apiKey":         "test-key",
				"plainRegion":    "eu",
			},
		})
		testutil.RequireErrorCode(t, err, "INVALID", "an unknown plainRegion must return INVALID not INTERNAL")
	})
}

// TestCreateAPIKeyConnectorMalformedKey asserts that a key whose shape its
// provider could never have minted is refused before anything is written.
// Langfuse pastes two keys as one colon-joined string and the transport
// base64s it verbatim, so half a credential is otherwise stored and then
// authenticates as nothing.
func TestCreateAPIKeyConnectorMalformedKey(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID().String()

	const query = `
		mutation($input: CreateAPIKeyConnectorInput!) {
			createAPIKeyConnector(input: $input) {
				connector { id }
			}
		}
	`

	_, err := owner.Do(query, map[string]any{
		"input": map[string]any{
			"organizationId": orgID,
			"name":           "Test",
			"provider":       "LANGFUSE",
			// The public half alone: the colon and the secret key are missing.
			"apiKey":          "pk-lf-11111111-2222-3333-4444-555555555555",
			"langfuseBaseUrl": "https://cloud.langfuse.com",
		},
	})
	testutil.RequireErrorCode(t, err, "INVALID", "a half-pasted key must return INVALID, not create a connector")
}

// TestCreateAPIKeyConnectorLangfuseKeyPair asserts the counterpart: a
// well-formed pair is accepted. It says nothing about the key working —
// only Langfuse can judge that, and it is not called here.
func TestCreateAPIKeyConnectorLangfuseKeyPair(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID().String()

	const query = `
		mutation($input: CreateAPIKeyConnectorInput!) {
			createAPIKeyConnector(input: $input) {
				connector { id provider }
			}
		}
	`

	var result struct {
		CreateAPIKeyConnector struct {
			Connector struct {
				ID       string `json:"id"`
				Provider string `json:"provider"`
			} `json:"connector"`
		} `json:"createAPIKeyConnector"`
	}

	err := owner.Execute(query, map[string]any{
		"input": map[string]any{
			"organizationId":  orgID,
			"name":            "Test",
			"provider":        "LANGFUSE",
			"apiKey":          "pk-lf-11111111-2222-3333-4444-555555555555:sk-lf-66666666-7777-8888-9999-000000000000",
			"langfuseBaseUrl": "https://cloud.langfuse.com",
		},
	}, &result)
	require.NoError(t, err)
	assert.NotEmpty(t, result.CreateAPIKeyConnector.Connector.ID)
	assert.Equal(t, "LANGFUSE", result.CreateAPIKeyConnector.Connector.Provider)
}

// TestCreateAPIKeyConnectorSentryRoundTrip asserts that supplying
// sentryOrganizationSlug succeeds and that the connector is created
// with the slug persisted in RawSettings.
func TestCreateAPIKeyConnectorSentryRoundTrip(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID().String()

	const query = `
		mutation($input: CreateAPIKeyConnectorInput!) {
			createAPIKeyConnector(input: $input) {
				connector { id provider }
			}
		}
	`

	var result struct {
		CreateAPIKeyConnector struct {
			Connector struct {
				ID       string `json:"id"`
				Provider string `json:"provider"`
			} `json:"connector"`
		} `json:"createAPIKeyConnector"`
	}

	err := owner.Execute(query, map[string]any{
		"input": map[string]any{
			"organizationId":         orgID,
			"name":                   "Test",
			"provider":               "SENTRY",
			"apiKey":                 "test-key",
			"sentryOrganizationSlug": "my-org",
		},
	}, &result)
	require.NoError(t, err)
	assert.NotEmpty(t, result.CreateAPIKeyConnector.Connector.ID)
	assert.Equal(t, "SENTRY", result.CreateAPIKeyConnector.Connector.Provider)
}

func TestCreateClientCredentialsConnector(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID().String()

	const query = `
		mutation($input: CreateClientCredentialsConnectorInput!) {
			createClientCredentialsConnector(input: $input) {
				connector {
					id
					provider
				}
			}
		}
	`

	var result struct {
		CreateClientCredentialsConnector struct {
			Connector struct {
				ID       string `json:"id"`
				Provider string `json:"provider"`
			} `json:"connector"`
		} `json:"createClientCredentialsConnector"`
	}

	err := owner.Execute(query, map[string]any{
		"input": map[string]any{
			"organizationId":       orgID,
			"name":                 "Test",
			"provider":             "ONE_PASSWORD",
			"clientId":             "test-client",
			"clientSecret":         "test-secret",
			"onePasswordAccountId": "WX52YXL2MVEPBK43P3R4XMWKXI",
			"onePasswordRegion":    "ENT",
		},
	}, &result)
	require.NoError(t, err)

	connector := result.CreateClientCredentialsConnector.Connector
	assert.NotEmpty(t, connector.ID)
	assert.Equal(t, "ONE_PASSWORD", connector.Provider)

	t.Run("a deprecated tokenUrl is still accepted", func(t *testing.T) {
		t.Parallel()

		var ignored struct{}

		err := owner.Execute(query, map[string]any{
			"input": map[string]any{
				"organizationId":       orgID,
				"name":                 "Legacy client",
				"provider":             "ONE_PASSWORD",
				"clientId":             "test-client",
				"clientSecret":         "test-secret",
				"tokenUrl":             "https://api.1password.com/v1beta1/users/oauth2/token",
				"onePasswordAccountId": "WX52YXL2MVEPBK43P3R4XMWKXI",
				"onePasswordRegion":    "US",
			},
		}, &ignored)
		require.NoError(t, err)
	})

	t.Run("an account name is not an account ID", func(t *testing.T) {
		t.Parallel()

		_, err := owner.Do(query, map[string]any{
			"input": map[string]any{
				"organizationId":       orgID,
				"name":                 "Wrong ID",
				"provider":             "ONE_PASSWORD",
				"clientId":             "test-client",
				"clientSecret":         "test-secret",
				"onePasswordAccountId": "acme",
				"onePasswordRegion":    "US",
			},
		})
		testutil.RequireErrorCode(t, err, "INVALID", "an account name must return INVALID not INTERNAL")
	})

	t.Run("bitwarden takes an organization key and a region", func(t *testing.T) {
		t.Parallel()

		var created struct {
			CreateClientCredentialsConnector struct {
				Connector struct {
					Provider string `json:"provider"`
				} `json:"connector"`
			} `json:"createClientCredentialsConnector"`
		}

		err := owner.Execute(query, map[string]any{
			"input": map[string]any{
				"organizationId":  orgID,
				"name":            "Bitwarden",
				"provider":        "BITWARDEN",
				"clientId":        "organization.00000000-0000-0000-0000-000000000001",
				"clientSecret":    "test-secret",
				"bitwardenRegion": "eu",
			},
		}, &created)
		require.NoError(t, err)
		assert.Equal(t, "BITWARDEN", created.CreateClientCredentialsConnector.Connector.Provider)
	})

	t.Run("a personal bitwarden key is refused", func(t *testing.T) {
		t.Parallel()

		_, err := owner.Do(query, map[string]any{
			"input": map[string]any{
				"organizationId":  orgID,
				"name":            "Personal key",
				"provider":        "BITWARDEN",
				"clientId":        "user.00000000-0000-0000-0000-000000000002",
				"clientSecret":    "test-secret",
				"bitwardenRegion": "eu",
			},
		})
		testutil.RequireErrorCode(t, err, "INVALID", "a personal key must return INVALID not INTERNAL")
	})
}

func TestDeleteConnector(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID().String()

	// First, create a connector to delete.
	const createQuery = `
		mutation($input: CreateAPIKeyConnectorInput!) {
			createAPIKeyConnector(input: $input) {
				connector {
					id
					provider
				}
			}
		}
	`

	var createResult struct {
		CreateAPIKeyConnector struct {
			Connector struct {
				ID       string `json:"id"`
				Provider string `json:"provider"`
			} `json:"connector"`
		} `json:"createAPIKeyConnector"`
	}

	err := owner.Execute(createQuery, map[string]any{
		"input": map[string]any{
			"organizationId": orgID,
			"name":           "Test",
			"provider":       "BREX",
			"apiKey":         "bxt_key-to-delete",
		},
	}, &createResult)
	require.NoError(t, err)

	connectorID := createResult.CreateAPIKeyConnector.Connector.ID
	require.NotEmpty(t, connectorID)

	// Now delete the connector.
	const deleteQuery = `
		mutation($input: DeleteConnectorInput!) {
			deleteConnector(input: $input) {
				deletedConnectorId
			}
		}
	`

	var deleteResult struct {
		DeleteConnector struct {
			DeletedConnectorID string `json:"deletedConnectorId"`
		} `json:"deleteConnector"`
	}

	err = owner.Execute(deleteQuery, map[string]any{
		"input": map[string]any{
			"connectorId": connectorID,
		},
	}, &deleteResult)
	require.NoError(t, err)
	assert.Equal(t, connectorID, deleteResult.DeleteConnector.DeletedConnectorID)
}

func TestDeleteConnectorCascadesToAccessReviewSources(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID().String()

	connectorID := factory.NewConnector(owner).
		WithAWSRoleARN(connectorAccountAWSRoleARN).
		Create()

	sourceID := factory.NewAccessReviewSource(owner, orgID).
		WithName("Production").
		WithConnectorID(connectorID).
		Create()
	require.NotEmpty(t, sourceID)

	const deleteQuery = `
		mutation($input: DeleteConnectorInput!) {
			deleteConnector(input: $input) { deletedConnectorId }
		}
	`

	var deleteResult struct {
		DeleteConnector struct {
			DeletedConnectorID string `json:"deletedConnectorId"`
		} `json:"deleteConnector"`
	}

	err := owner.Execute(deleteQuery, map[string]any{
		"input": map[string]any{"connectorId": connectorID},
	}, &deleteResult)
	require.NoError(t, err)
	assert.Equal(t, connectorID, deleteResult.DeleteConnector.DeletedConnectorID)

	var connectorNode struct {
		Node *struct {
			ID string `json:"id"`
		} `json:"node"`
	}

	err = owner.Execute(
		`query($id: ID!) { node(id: $id) { ... on Connector { id } } }`,
		map[string]any{"id": connectorID},
		&connectorNode,
	)
	testutil.RequireErrorCode(t, err, "NOT_FOUND")

	var sourceNode struct {
		Node *struct {
			ID string `json:"id"`
		} `json:"node"`
	}

	err = owner.Execute(
		`query($id: ID!) { node(id: $id) { ... on AccessReviewSource { id } } }`,
		map[string]any{"id": sourceID},
		&sourceNode,
	)
	testutil.RequireErrorCode(t, err, "NOT_FOUND")
}

func TestConnectorPermission(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	viewer := testutil.NewClientInOrg(t, testutil.RoleViewer, owner)
	orgID := owner.GetOrganizationID().String()

	connectorID := factory.NewConnector(owner).
		WithAWSRoleARN(connectorAccountAWSRoleARN).
		Create()

	const query = `
		query($id: ID!) {
			node(id: $id) {
				... on Organization {
					connectors {
						id
						canDelete: permission(action: "core:connector:delete")
					}
				}
			}
		}
	`

	type permissionResult struct {
		Node struct {
			Connectors []struct {
				ID        string `json:"id"`
				CanDelete bool   `json:"canDelete"`
			} `json:"connectors"`
		} `json:"node"`
	}

	canDelete := func(t *testing.T, client *testutil.Client) bool {
		t.Helper()

		var result permissionResult

		require.NoError(t, client.Execute(query, map[string]any{"id": orgID}, &result))

		for _, connector := range result.Node.Connectors {
			if connector.ID == connectorID {
				return connector.CanDelete
			}
		}

		t.Fatal("connector missing from organization list")

		return false
	}

	assert.True(t, canDelete(t, owner))
	assert.False(t, canDelete(t, viewer))
}

func TestConnector_TenantIsolation(t *testing.T) {
	t.Parallel()

	org1 := testutil.NewClient(t, testutil.RoleOwner)
	org2 := testutil.NewClient(t, testutil.RoleOwner)

	connectorID := factory.NewConnector(org1).
		WithAWSRoleARN(connectorAccountAWSRoleARN).
		Create()

	t.Run("cannot read a connector from another organization", func(t *testing.T) {
		t.Parallel()

		var result struct {
			Node *struct {
				ID string `json:"id"`
			} `json:"node"`
		}

		err := org2.Execute(`
			query($id: ID!) {
				node(id: $id) {
					... on Connector { id }
				}
			}
		`, map[string]any{"id": connectorID}, &result)
		testutil.AssertNodeNotAccessible(t, err, result.Node == nil, "connector")
	})

	t.Run("cannot delete a connector from another organization", func(t *testing.T) {
		t.Parallel()

		err := org2.Execute(`
			mutation($input: DeleteConnectorInput!) {
				deleteConnector(input: $input) { deletedConnectorId }
			}
		`, map[string]any{
			"input": map[string]any{"connectorId": connectorID},
		}, &struct{}{})
		testutil.RequireForbiddenError(t, err, "must not delete connector from another organization")
	})
}

// TestCrispConnectsByAppInstall pins the connect path Crisp actually offers,
// through the live schema. The provider is a managed API key AND an app
// install, and those two must not both surface: the redirect is the only way in
// (its API-key dialog would have no fields and would create a connector with no
// website id), so installSupported is true exactly where apiKeyManaged and
// apiKeySupported are false.
//
// It is in the catalog at all only because the e2e probod configures the plugin
// token and plugin id; without both, Crisp ships deactivated and is absent.
func TestCrispConnectsByAppInstall(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)

	const query = `
		query {
			connectorProviders {
				provider
				apiKeySupported
				apiKeyManaged
				installSupported
				apiKeyExtraSettings {
					key
				}
			}
		}
	`

	var result struct {
		ConnectorProviders []struct {
			Provider            string `json:"provider"`
			APIKeySupported     bool   `json:"apiKeySupported"`
			APIKeyManaged       bool   `json:"apiKeyManaged"`
			InstallSupported    bool   `json:"installSupported"`
			APIKeyExtraSettings []struct {
				Key string `json:"key"`
			} `json:"apiKeyExtraSettings"`
		} `json:"connectorProviders"`
	}

	require.NoError(t, owner.Execute(query, nil, &result))

	crispFound := false

	for _, driver := range result.ConnectorProviders {
		if driver.Provider != "CRISP" {
			assert.Falsef(
				t,
				driver.InstallSupported,
				"provider %q reports an install path; crisp is the only one",
				driver.Provider,
			)

			continue
		}

		crispFound = true

		assert.True(t, driver.InstallSupported, "crisp connects by app install")
		assert.False(t, driver.APIKeyManaged, "an install provider must not also offer the API-key dialog")
		assert.False(t, driver.APIKeySupported, "the customer pastes no crisp key")
		assert.Empty(t, driver.APIKeyExtraSettings, "the ceremony supplies the website id, not a form")
	}

	assert.True(t, crispFound, "crisp is configured in the e2e probod and must be in the catalog")
}

func TestConnectorSearch(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID().String()

	const (
		createAWS = `
		mutation($input: CreateWorkloadIdentityConnectorInput!) {
			createWorkloadIdentityConnector(input: $input) {
				connector { id provider }
			}
		}
	`
		createBrex = `
		mutation($input: CreateAPIKeyConnectorInput!) {
			createAPIKeyConnector(input: $input) {
				connector { id provider }
			}
		}
	`
	)

	require.NoError(t, owner.Execute(createAWS, map[string]any{
		"input": map[string]any{
			"organizationId": orgID,
			"name":           "production",
			"provider":       "AWS",
			"awsRoleArn":     awsFixtureRoleARN,
		},
	}, &struct {
		CreateWorkloadIdentityConnector struct {
			Connector struct {
				ID string `json:"id"`
			} `json:"connector"`
		} `json:"createWorkloadIdentityConnector"`
	}{}))
	require.NoError(t, owner.Execute(createBrex, map[string]any{
		"input": map[string]any{
			"organizationId": orgID,
			"name":           "ledger",
			"provider":       "BREX",
			"apiKey":         "bxt_test-key-123",
		},
	}, &struct {
		CreateAPIKeyConnector struct {
			Connector struct {
				ID string `json:"id"`
			} `json:"connector"`
		} `json:"createAPIKeyConnector"`
	}{}))

	const listQuery = `
		query($organizationId: ID!, $filter: ConnectorFilter) {
			node(id: $organizationId) {
				... on Organization {
					connectors(filter: $filter) {
						name
						provider
					}
				}
			}
		}
	`

	type listedConnector struct {
		Name     string `json:"name"`
		Provider string `json:"provider"`
	}

	type listResult struct {
		Node struct {
			Connectors []listedConnector `json:"connectors"`
		} `json:"node"`
	}

	list := func(t *testing.T, filter map[string]any) []listedConnector {
		t.Helper()

		var result listResult
		require.NoError(t, owner.Execute(listQuery, map[string]any{
			"organizationId": orgID,
			"filter":         filter,
		}, &result))

		return result.Node.Connectors
	}

	providersOf := func(connectors []listedConnector) []string {
		providers := make([]string, len(connectors))
		for i, connector := range connectors {
			providers[i] = connector.Provider
		}

		return providers
	}

	t.Run("matches a display name that is not the enum", func(t *testing.T) {
		t.Parallel()

		connectors := list(t, map[string]any{"query": "Amazon"})

		assert.Equal(t, []string{"AWS"}, providersOf(connectors))
	})

	t.Run("matches a credential name", func(t *testing.T) {
		t.Parallel()

		connectors := list(t, map[string]any{"query": "ledger"})

		require.Len(t, connectors, 1)
		assert.Equal(t, "BREX", connectors[0].Provider)
		assert.Equal(t, "ledger", connectors[0].Name)
	})

	t.Run("misses connectors that match neither name nor display name", func(t *testing.T) {
		t.Parallel()

		assert.Empty(t, list(t, map[string]any{"query": "no-such-connector"}))
	})

	t.Run("intersects the provider list with the query", func(t *testing.T) {
		t.Parallel()

		assert.Empty(t, list(t, map[string]any{
			"providers": []string{"BREX"},
			"query":     "Amazon",
		}))
		assert.Equal(t, []string{"AWS"}, providersOf(list(t, map[string]any{
			"providers": []string{"AWS"},
			"query":     "Amazon",
		})))
	})
}

func TestConnectorName_RequiredOnCreateAndUpdate(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID().String()

	const createQuery = `
		mutation($input: CreateAPIKeyConnectorInput!) {
			createAPIKeyConnector(input: $input) {
				connector { id name }
			}
		}
	`

	_, err := owner.Do(createQuery, map[string]any{
		"input": map[string]any{
			"organizationId": orgID,
			"name":           "   ",
			"provider":       "BREX",
			"apiKey":         "bxt_test-key-123",
		},
	})
	testutil.RequireErrorCode(t, err, "INVALID", "a blank connector name must be rejected")

	var created struct {
		CreateAPIKeyConnector struct {
			Connector struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"connector"`
		} `json:"createAPIKeyConnector"`
	}
	require.NoError(t, owner.Execute(createQuery, map[string]any{
		"input": map[string]any{
			"organizationId": orgID,
			"name":           "  Access review  ",
			"provider":       "BREX",
			"apiKey":         "bxt_test-key-456",
		},
	}, &created))
	assert.Equal(t, "Access review", created.CreateAPIKeyConnector.Connector.Name)

	const updateQuery = `
		mutation($input: UpdateConnectorInput!) {
			updateConnector(input: $input) {
				connector { id name }
			}
		}
	`

	_, err = owner.Do(updateQuery, map[string]any{
		"input": map[string]any{
			"connectorId": created.CreateAPIKeyConnector.Connector.ID,
			"name":        "",
		},
	})
	testutil.RequireErrorCode(t, err, "INVALID", "clearing a connector name must be rejected")

	var updated struct {
		UpdateConnector struct {
			Connector struct {
				Name string `json:"name"`
			} `json:"connector"`
		} `json:"updateConnector"`
	}
	require.NoError(t, owner.Execute(updateQuery, map[string]any{
		"input": map[string]any{
			"connectorId": created.CreateAPIKeyConnector.Connector.ID,
			"name":        "Production",
		},
	}, &updated))
	assert.Equal(t, "Production", updated.UpdateConnector.Connector.Name)
}

func TestUpdateAPIKeyConnector(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID().String()

	const createQuery = `
		mutation($input: CreateAPIKeyConnectorInput!) {
			createAPIKeyConnector(input: $input) {
				connector { id name }
			}
		}
	`

	var created struct {
		CreateAPIKeyConnector struct {
			Connector struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"connector"`
		} `json:"createAPIKeyConnector"`
	}

	require.NoError(t, owner.Execute(createQuery, map[string]any{
		"input": map[string]any{
			"organizationId": orgID,
			"name":           "Production",
			"provider":       "BREX",
			"apiKey":         "bxt_test-key-123",
		},
	}, &created))

	connectorID := created.CreateAPIKeyConnector.Connector.ID

	const nodeQuery = `
		query($id: ID!) {
			node(id: $id) {
				... on Connector {
					id
					name
					protocol
					canReplaceAPIKey
					apiKeyFormat { pattern example }
				}
			}
		}
	`

	var before struct {
		Node struct {
			ID               string `json:"id"`
			Name             string `json:"name"`
			Protocol         string `json:"protocol"`
			CanReplaceAPIKey bool   `json:"canReplaceAPIKey"`
			APIKeyFormat     *struct {
				Pattern string `json:"pattern"`
				Example string `json:"example"`
			} `json:"apiKeyFormat"`
		} `json:"node"`
	}
	require.NoError(t, owner.Execute(nodeQuery, map[string]any{"id": connectorID}, &before))
	assert.Equal(t, "API_KEY", before.Node.Protocol)
	assert.True(t, before.Node.CanReplaceAPIKey)
	require.NotNil(t, before.Node.APIKeyFormat)
	assert.Equal(t, `^bxt_[\s\S]`, before.Node.APIKeyFormat.Pattern)
	assert.Equal(t, "bxt_…", before.Node.APIKeyFormat.Example)

	const updateQuery = `
		mutation($input: UpdateAPIKeyConnectorInput!) {
			updateAPIKeyConnector(input: $input) {
				connector { id name protocol canReplaceAPIKey }
			}
		}
	`

	_, err := owner.Do(updateQuery, map[string]any{
		"input": map[string]any{
			"connectorId": connectorID,
			"apiKey":      "   ",
		},
	})
	testutil.RequireErrorCode(t, err, "INVALID", "a blank API key must be rejected")

	var updated struct {
		UpdateAPIKeyConnector struct {
			Connector struct {
				ID               string `json:"id"`
				Name             string `json:"name"`
				Protocol         string `json:"protocol"`
				CanReplaceAPIKey bool   `json:"canReplaceAPIKey"`
			} `json:"connector"`
		} `json:"updateAPIKeyConnector"`
	}
	require.NoError(t, owner.Execute(updateQuery, map[string]any{
		"input": map[string]any{
			"connectorId": connectorID,
			"apiKey":      "  bxt_rotated-key  ",
		},
	}, &updated))
	assert.Equal(t, connectorID, updated.UpdateAPIKeyConnector.Connector.ID)
	assert.Equal(t, "Production", updated.UpdateAPIKeyConnector.Connector.Name)
	assert.Equal(t, "API_KEY", updated.UpdateAPIKeyConnector.Connector.Protocol)
	assert.True(t, updated.UpdateAPIKeyConnector.Connector.CanReplaceAPIKey)

	_, err = owner.Do(updateQuery, map[string]any{
		"input": map[string]any{
			"connectorId": gid.New(owner.GetOrganizationID().TenantID(), coredata.ConnectorEntityType).String(),
			"apiKey":      "bxt_missing",
		},
	})
	testutil.RequireErrorCode(t, err, "NOT_FOUND", "an unknown connector must look like not found")
}

func TestUpdateAPIKeyConnector_RefusesNonAPIKey(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID().String()

	const createQuery = `
		mutation($input: CreateClientCredentialsConnectorInput!) {
			createClientCredentialsConnector(input: $input) {
				connector { id protocol canReplaceAPIKey }
			}
		}
	`

	var created struct {
		CreateClientCredentialsConnector struct {
			Connector struct {
				ID               string `json:"id"`
				Protocol         string `json:"protocol"`
				CanReplaceAPIKey bool   `json:"canReplaceAPIKey"`
			} `json:"connector"`
		} `json:"createClientCredentialsConnector"`
	}

	require.NoError(t, owner.Execute(createQuery, map[string]any{
		"input": map[string]any{
			"organizationId":       orgID,
			"name":                 "Test",
			"provider":             "ONE_PASSWORD",
			"clientId":             "test-client",
			"clientSecret":         "test-secret",
			"onePasswordAccountId": "WX52YXL2MVEPBK43P3R4XMWKXI",
			"onePasswordRegion":    "US",
		},
	}, &created))
	assert.False(t, created.CreateClientCredentialsConnector.Connector.CanReplaceAPIKey)

	_, err := owner.Do(`
		mutation($input: UpdateAPIKeyConnectorInput!) {
			updateAPIKeyConnector(input: $input) {
				connector { id }
			}
		}
	`, map[string]any{
		"input": map[string]any{
			"connectorId": created.CreateClientCredentialsConnector.Connector.ID,
			"apiKey":      "should-not-replace-the-secret",
		},
	})
	testutil.RequireErrorCode(t, err, "INVALID", "a client-credentials connector must not take an API key")
}

func TestUpdateAPIKeyConnector_MalformedKey(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID().String()

	const createQuery = `
		mutation($input: CreateAPIKeyConnectorInput!) {
			createAPIKeyConnector(input: $input) {
				connector {
					id
					apiKeyFormat { pattern example }
				}
			}
		}
	`

	var created struct {
		CreateAPIKeyConnector struct {
			Connector struct {
				ID           string `json:"id"`
				APIKeyFormat *struct {
					Pattern string `json:"pattern"`
					Example string `json:"example"`
				} `json:"apiKeyFormat"`
			} `json:"connector"`
		} `json:"createAPIKeyConnector"`
	}

	require.NoError(t, owner.Execute(createQuery, map[string]any{
		"input": map[string]any{
			"organizationId":  orgID,
			"name":            "Test",
			"provider":        "LANGFUSE",
			"apiKey":          "pk-lf-11111111-2222-3333-4444-555555555555:sk-lf-66666666-7777-8888-9999-000000000000",
			"langfuseBaseUrl": "https://cloud.langfuse.com",
		},
	}, &created))
	require.NotNil(t, created.CreateAPIKeyConnector.Connector.APIKeyFormat)
	assert.Equal(t, `^pk-lf-[^:]+:sk-lf-[^:]+$`, created.CreateAPIKeyConnector.Connector.APIKeyFormat.Pattern)
	assert.Equal(t, "pk-lf-…:sk-lf-…", created.CreateAPIKeyConnector.Connector.APIKeyFormat.Example)

	_, err := owner.Do(`
		mutation($input: UpdateAPIKeyConnectorInput!) {
			updateAPIKeyConnector(input: $input) {
				connector { id }
			}
		}
	`, map[string]any{
		"input": map[string]any{
			"connectorId": created.CreateAPIKeyConnector.Connector.ID,
			"apiKey":      "pk-lf-11111111-2222-3333-4444-555555555555",
		},
	})
	testutil.RequireErrorCode(t, err, "INVALID", "a half-pasted replacement key must return INVALID")
}
