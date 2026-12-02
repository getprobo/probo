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
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
	"go.probo.inc/probo/internal/test"
)

const (
	aiFeaturesAvailableQuery = `
		query($id: ID!) {
			node(id: $id) {
				... on Organization {
					aiFeaturesAvailable
				}
			}
		}
	`

	aiFeaturesVetThirdPartyMutation = `
		mutation($input: VetThirdPartyInput!) {
			vetThirdParty(input: $input) {
				thirdParty { id }
			}
		}
	`

	aiFeaturesVettingStatusQuery = `
		query($id: ID!) {
			node(id: $id) {
				... on ThirdParty {
					vettingStatus
				}
			}
		}
	`
)

func queryAIFeaturesAvailable(t *testing.T, client *testutil.Client) bool {
	t.Helper()

	var result struct {
		Node struct {
			AIFeaturesAvailable bool `json:"aiFeaturesAvailable"`
		} `json:"node"`
	}

	err := client.Execute(
		aiFeaturesAvailableQuery,
		map[string]any{"id": client.GetOrganizationID().String()},
		&result,
	)
	require.NoError(t, err)

	return result.Node.AIFeaturesAvailable
}

func TestAIFeatures_AvailableWithLLMProvider(t *testing.T) {
	t.Parallel()

	// The shared e2e server is configured with an OpenAI key.
	owner := testutil.NewClient(t, testutil.RoleOwner)

	assert.True(t, queryAIFeaturesAvailable(t, owner))
}

// TestAIFeatures_OffWithoutLLMProvider runs its own probod with no LLM
// provider key. It must start, report AI features as off, accept evidence
// and refuse to queue a vetting job.
func TestAIFeatures_OffWithoutLLMProvider(t *testing.T) {
	t.Parallel()

	env := testutil.StartIsolatedEnv(
		t,
		testutil.IsolatedEnvOptions{WithoutLLMProvider: true},
	)

	// Organizations are created on the shared server. Both servers use the
	// same database, so the owner can then sign in on the one without a
	// provider.
	t.Run(
		"reports AI features as unavailable",
		func(t *testing.T) {
			t.Parallel()

			sharedOwner := testutil.NewClient(t, testutil.RoleOwner)
			owner := testutil.NewClientForEnv(t, sharedOwner, env.BaseURL)

			assert.False(t, queryAIFeaturesAvailable(t, owner))
		},
	)

	t.Run(
		"accepts evidence uploads without queuing a description",
		func(t *testing.T) {
			t.Parallel()

			sharedOwner := testutil.NewClient(t, testutil.RoleOwner)
			owner := testutil.NewClientForEnv(t, sharedOwner, env.BaseURL)
			internalControlID := factory.NewInternalControl(owner).
				WithName(factory.SafeName("Evidence without a provider")).
				WithCategory("EVIDENCE").
				Create()

			uploaded := uploadInternalControlEvidence(t, owner, internalControlID, "no-llm-evidence.pdf")
			require.NotEmpty(t, uploaded.ID)
			assert.Nil(t, uploaded.Description)

			// The API does not expose the description status, so read it
			// from the database: the description worker only picks PENDING.
			var descriptionStatus string

			err := test.PGClient(t).WithConn(
				context.Background(),
				func(ctx context.Context, conn pg.Querier) error {
					return conn.QueryRow(
						ctx,
						`SELECT description_status FROM evidences WHERE id = $1`,
						uploaded.ID,
					).Scan(&descriptionStatus)
				},
			)
			require.NoError(t, err)
			assert.Equal(t, "SKIPPED", descriptionStatus)
		},
	)

	t.Run(
		"refuses to vet a third party and queues nothing",
		func(t *testing.T) {
			t.Parallel()

			sharedOwner := testutil.NewClient(t, testutil.RoleOwner)
			owner := testutil.NewClientForEnv(t, sharedOwner, env.BaseURL)
			thirdPartyID := factory.NewThirdParty(owner).WithName("Vetting without a provider").Create()

			err := owner.Execute(
				aiFeaturesVetThirdPartyMutation,
				map[string]any{
					"input": map[string]any{
						"id":         thirdPartyID,
						"websiteUrl": "https://vendor.example.com",
					},
				},
				nil,
			)
			testutil.RequireErrorCode(t, err, "UNAVAILABLE")

			var result struct {
				Node struct {
					VettingStatus *string `json:"vettingStatus"`
				} `json:"node"`
			}

			err = owner.Execute(
				aiFeaturesVettingStatusQuery,
				map[string]any{"id": thirdPartyID},
				&result,
			)
			require.NoError(t, err)
			assert.Nil(t, result.Node.VettingStatus)
		},
	)
}
