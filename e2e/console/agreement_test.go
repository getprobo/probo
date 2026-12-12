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
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/testutil"
)

func TestAgreement_CreateListAndRotateSecret(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	documentID := createTestDocument(t, owner)

	var created struct {
		CreateDocumentSigningConfig struct {
			DocumentSigningConfig struct {
				ID             string `json:"id"`
				Name           string `json:"name"`
				Mode           string `json:"mode"`
				PublishableKey string `json:"publishableKey"`
				State          string `json:"state"`
			} `json:"documentSigningConfig"`
		} `json:"createDocumentSigningConfig"`
	}

	err := owner.Execute(
		`
		mutation CreateAgreement($input: CreateDocumentSigningConfigInput!) {
			createDocumentSigningConfig(input: $input) {
				documentSigningConfig {
					id
					name
					mode
					publishableKey
					state
				}
			}
		}
		`,
		map[string]any{
			"input": map[string]any{
				"documentId":         documentID,
				"name":               "Customer Terms",
				"kind":               "TERMS_OF_SERVICE",
				"reacceptancePolicy": "ON_MAJOR",
				"mode":               "TEST",
			},
		},
		&created,
	)
	require.NoError(t, err)

	agreement := created.CreateDocumentSigningConfig.DocumentSigningConfig
	assert.Equal(t, "Customer Terms", agreement.Name)
	assert.Equal(t, "LIVE", agreement.Mode)
	assert.Equal(t, "DRAFT", agreement.State)
	assert.True(t, strings.HasPrefix(agreement.PublishableKey, "pk_live_"))

	var listed struct {
		Node struct {
			DocumentSigningConfigs struct {
				TotalCount int `json:"totalCount"`
				Edges      []struct {
					Node struct {
						ID   string `json:"id"`
						Mode string `json:"mode"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"documentSigningConfigs"`
		} `json:"node"`
	}

	err = owner.Execute(
		`
		query ListAgreements($organizationId: ID!) {
			node(id: $organizationId) {
				... on Organization {
					documentSigningConfigs(first: 10) {
						totalCount
						edges {
							node {
								id
								mode
							}
						}
					}
				}
			}
		}
		`,
		map[string]any{
			"organizationId": owner.GetOrganizationID().String(),
		},
		&listed,
	)
	require.NoError(t, err)
	require.GreaterOrEqual(t, listed.Node.DocumentSigningConfigs.TotalCount, 1)
	require.NotEmpty(t, listed.Node.DocumentSigningConfigs.Edges)
	assert.Equal(t, agreement.ID, listed.Node.DocumentSigningConfigs.Edges[0].Node.ID)
	assert.Equal(t, "LIVE", listed.Node.DocumentSigningConfigs.Edges[0].Node.Mode)

	var rotated struct {
		RotateOrganizationSigningSecret struct {
			SecretKeyPlaintext string `json:"secretKeyPlaintext"`
		} `json:"rotateOrganizationSigningSecret"`
	}

	err = owner.Execute(
		`
		mutation RotateSigningSecret($organizationId: ID!) {
			rotateOrganizationSigningSecret(organizationId: $organizationId, mode: TEST) {
				secretKeyPlaintext
			}
		}
		`,
		map[string]any{
			"organizationId": owner.GetOrganizationID().String(),
		},
		&rotated,
	)
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(rotated.RotateOrganizationSigningSecret.SecretKeyPlaintext, "sk_live_"))
}
