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
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
	"go.probo.inc/probo/internal/test"
	"go.probo.inc/probo/pkg/coredata"
)

const aiFeatureSettingsQuery = `
	query($id: ID!) {
		node(id: $id) {
			... on Organization {
				aiFeatureSettings {
					feature
					availableOnServer
					model
					configurable
					enabled
					updatedAt
					updatedBy {
						id
					}
				}
			}
		}
	}
`

const updateAiFeatureSettingMutation = `
	mutation($input: UpdateAiFeatureSettingInput!) {
		updateAiFeatureSetting(input: $input) {
			aiFeatureSetting {
				feature
				configurable
				enabled
				updatedAt
				updatedBy {
					id
				}
			}
			organization {
				id
			}
		}
	}
`

type (
	aiFeatureSettingResult struct {
		Feature           string     `json:"feature"`
		AvailableOnServer bool       `json:"availableOnServer"`
		Model             *string    `json:"model"`
		Configurable      bool       `json:"configurable"`
		Enabled           bool       `json:"enabled"`
		UpdatedAt         *time.Time `json:"updatedAt"`
		UpdatedBy         *struct {
			ID string `json:"id"`
		} `json:"updatedBy"`
	}

	aiFeatureSettingsResult struct {
		Node *struct {
			AiFeatureSettings []aiFeatureSettingResult `json:"aiFeatureSettings"`
		} `json:"node"`
	}
)

func listAiFeatureSettings(t *testing.T, client *testutil.Client) map[string]aiFeatureSettingResult {
	t.Helper()

	var result aiFeatureSettingsResult

	err := client.Execute(
		aiFeatureSettingsQuery,
		map[string]any{"id": client.GetOrganizationID().String()},
		&result,
	)
	require.NoError(t, err)
	require.NotNil(t, result.Node)

	settings := make(map[string]aiFeatureSettingResult, len(result.Node.AiFeatureSettings))
	for _, setting := range result.Node.AiFeatureSettings {
		settings[setting.Feature] = setting
	}

	return settings
}

func updateAiFeatureSetting(client *testutil.Client, feature string, enabled bool) (aiFeatureSettingResult, error) {
	var result struct {
		UpdateAiFeatureSetting struct {
			AiFeatureSetting aiFeatureSettingResult `json:"aiFeatureSetting"`
		} `json:"updateAiFeatureSetting"`
	}

	err := client.Execute(
		updateAiFeatureSettingMutation,
		map[string]any{
			"input": map[string]any{
				"organizationId": client.GetOrganizationID().String(),
				"feature":        feature,
				"enabled":        enabled,
			},
		},
		&result,
	)

	return result.UpdateAiFeatureSetting.AiFeatureSetting, err
}

func evidenceDescriptionStatus(t *testing.T, evidenceID string) string {
	t.Helper()

	var status string

	err := test.PGClient(t).WithConn(
		context.Background(),
		func(ctx context.Context, conn pg.Querier) error {
			return conn.QueryRow(
				ctx,
				`SELECT description_status FROM evidences WHERE id = $1`,
				evidenceID,
			).Scan(&status)
		},
	)
	require.NoError(t, err, "cannot load evidence description status")

	return status
}

func TestAiFeatureSettings_ListsEveryFeature(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	settings := listAiFeatureSettings(t, owner)

	require.Len(t, settings, 4)

	for _, feature := range []string{"THIRD_PARTY_VETTING", "EVIDENCE_DESCRIPTION"} {
		setting := settings[feature]
		assert.True(t, setting.Configurable, "%s is configurable", feature)
		assert.True(t, setting.Enabled, "%s starts on", feature)
		assert.Nil(t, setting.UpdatedAt, "%s was never changed", feature)
		assert.Nil(t, setting.UpdatedBy, "%s was never changed", feature)
		// The e2e server has a model key, so it provides both features.
		assert.True(t, setting.AvailableOnServer, "%s is available on the e2e server", feature)
		require.NotNil(t, setting.Model, "%s names its model", feature)
		assert.NotEmpty(t, *setting.Model)
	}

	for _, feature := range []string{"SLACK_ASSISTANT", "COOKIE_TRACKER_MAPPING"} {
		setting, ok := settings[feature]
		require.True(t, ok, "%s is listed", feature)
		assert.False(t, setting.Configurable, "%s is configured for the whole server", feature)
		assert.True(t, setting.Enabled, "%s is not turned off by the organization", feature)
	}
}

func TestAiFeatureSettings_OwnerTurnsFeatureOffAndOn(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	before := time.Now().Add(-time.Minute)

	updated, err := updateAiFeatureSetting(owner, "EVIDENCE_DESCRIPTION", false)
	require.NoError(t, err)
	assert.Equal(t, "EVIDENCE_DESCRIPTION", updated.Feature)
	assert.False(t, updated.Enabled)
	require.NotNil(t, updated.UpdatedAt)
	assert.True(t, updated.UpdatedAt.After(before))
	require.NotNil(t, updated.UpdatedBy)
	assert.Equal(t, owner.GetProfileID().String(), updated.UpdatedBy.ID)

	settings := listAiFeatureSettings(t, owner)
	assert.False(t, settings["EVIDENCE_DESCRIPTION"].Enabled)
	assert.True(t, settings["THIRD_PARTY_VETTING"].Enabled, "other features keep their setting")

	updated, err = updateAiFeatureSetting(owner, "EVIDENCE_DESCRIPTION", true)
	require.NoError(t, err)
	assert.True(t, updated.Enabled)
	assert.True(t, listAiFeatureSettings(t, owner)["EVIDENCE_DESCRIPTION"].Enabled)
}

func TestAiFeatureSettings_EvidenceUploadedWhileOffIsNotDescribed(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	internalControlID := factory.CreateInternalControl(owner)

	_, err := updateAiFeatureSetting(owner, "EVIDENCE_DESCRIPTION", false)
	require.NoError(t, err)

	skipped := uploadInternalControlEvidence(t, owner, internalControlID, "evidence-while-off.pdf")
	assert.Equal(t, "SKIPPED", evidenceDescriptionStatus(t, skipped.ID))

	_, err = updateAiFeatureSetting(owner, "EVIDENCE_DESCRIPTION", true)
	require.NoError(t, err)

	// Turning descriptions back on does not queue the file uploaded while
	// they were off.
	assert.Equal(t, "SKIPPED", evidenceDescriptionStatus(t, skipped.ID))

	queued := uploadInternalControlEvidence(t, owner, internalControlID, "evidence-while-on.pdf")
	assert.NotEqual(t, "SKIPPED", evidenceDescriptionStatus(t, queued.ID))
}

func TestAiFeatureSettings_VettingRefusedWhileOff(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	thirdPartyID := factory.NewThirdParty(owner).WithName(factory.SafeName("Acme Cloud")).Create()

	_, err := updateAiFeatureSetting(owner, "THIRD_PARTY_VETTING", false)
	require.NoError(t, err)

	const vetMutation = `
		mutation($input: VetThirdPartyInput!) {
			vetThirdParty(input: $input) {
				thirdParty {
					id
				}
			}
		}
	`

	_, err = owner.Do(
		vetMutation,
		map[string]any{
			"input": map[string]any{
				"id":         thirdPartyID,
				"websiteUrl": "https://acme-cloud.example.com",
			},
		},
	)
	testutil.RequireErrorCode(t, err, "UNAVAILABLE", "vetting is turned off for the organization")
	assert.Contains(t, err.Error(), "turned off for this organization")

	var thirdParty struct {
		Node struct {
			VettingStatus *string `json:"vettingStatus"`
		} `json:"node"`
	}

	err = owner.Execute(
		`query($id: ID!) { node(id: $id) { ... on ThirdParty { vettingStatus } } }`,
		map[string]any{"id": thirdPartyID},
		&thirdParty,
	)
	require.NoError(t, err)
	assert.Nil(t, thirdParty.Node.VettingStatus, "no vetting run was queued")

	// With a run in progress the caller still learns that vetting is off,
	// rather than that a run is already running.
	setThirdPartyVettingStatus(t, thirdPartyID, coredata.ThirdPartyVettingStatusProcessing)

	_, err = owner.Do(
		vetMutation,
		map[string]any{
			"input": map[string]any{
				"id":         thirdPartyID,
				"websiteUrl": "https://acme-cloud.example.com",
			},
		},
	)
	testutil.RequireErrorCode(t, err, "UNAVAILABLE", "vetting is turned off while a run is in progress")
}

// setThirdPartyVettingStatus stands in for a vetting run in progress. The
// status is cleared when the test ends so no worker picks the row up.
func setThirdPartyVettingStatus(t *testing.T, thirdPartyID string, status coredata.ThirdPartyVettingStatus) {
	t.Helper()

	client := test.PGClient(t)

	update := func(value *coredata.ThirdPartyVettingStatus) error {
		return client.WithConn(
			context.Background(),
			func(ctx context.Context, conn pg.Querier) error {
				_, err := conn.Exec(
					ctx,
					`UPDATE third_parties SET vetting_status = $1 WHERE id = $2`,
					value,
					thirdPartyID,
				)

				return err
			},
		)
	}

	require.NoError(t, update(&status), "test setup: cannot set the vetting status")

	t.Cleanup(func() {
		_ = update(nil)
	})
}

func TestAiFeatureSettings_RejectsServerManagedFeature(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)

	_, err := updateAiFeatureSetting(owner, "SLACK_ASSISTANT", false)
	testutil.RequireErrorCode(t, err, "INVALID", "the Slack assistant is configured for the whole server")
}

func TestAiFeatureSettings_ChangeIsAuditLogged(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)

	_, err := updateAiFeatureSetting(owner, "THIRD_PARTY_VETTING", false)
	require.NoError(t, err)

	var result struct {
		Node struct {
			AuditLogEntries struct {
				TotalCount int `json:"totalCount"`
				Edges      []struct {
					Node struct {
						Action     string `json:"action"`
						ResourceID string `json:"resourceId"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"auditLogEntries"`
		} `json:"node"`
	}

	err = owner.Execute(
		`query($id: ID!, $filter: AuditLogEntryFilter) {
			node(id: $id) {
				... on Organization {
					auditLogEntries(first: 10, filter: $filter) {
						totalCount
						edges { node { action resourceId } }
					}
				}
			}
		}`,
		map[string]any{
			"id":     owner.GetOrganizationID().String(),
			"filter": map[string]any{"action": "core:ai-feature-setting:update"},
		},
		&result,
	)
	require.NoError(t, err)
	require.Equal(t, 1, result.Node.AuditLogEntries.TotalCount)
	assert.Equal(t, owner.GetOrganizationID().String(), result.Node.AuditLogEntries.Edges[0].Node.ResourceID)
}

func TestAiFeatureSettings_Permissions(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)

	t.Run(
		"admin can list but not change",
		func(t *testing.T) {
			t.Parallel()

			admin := testutil.NewClientInOrg(t, testutil.RoleAdmin, owner)

			assert.Len(t, listAiFeatureSettings(t, admin), 4)

			_, err := updateAiFeatureSetting(admin, "EVIDENCE_DESCRIPTION", false)
			testutil.RequireForbiddenError(t, err, "only owners change AI features")
		},
	)

	t.Run(
		"viewer can list but not change",
		func(t *testing.T) {
			t.Parallel()

			viewer := testutil.NewClientInOrg(t, testutil.RoleViewer, owner)

			assert.Len(t, listAiFeatureSettings(t, viewer), 4)

			_, err := updateAiFeatureSetting(viewer, "THIRD_PARTY_VETTING", false)
			testutil.RequireForbiddenError(t, err, "viewers cannot change AI features")
		},
	)

	t.Run(
		"employee cannot list",
		func(t *testing.T) {
			t.Parallel()

			employee := testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)

			_, err := employee.Do(
				aiFeatureSettingsQuery,
				map[string]any{"id": owner.GetOrganizationID().String()},
			)
			testutil.RequireForbiddenError(t, err, "employees cannot list AI features")
		},
	)
}

func TestAiFeatureSettings_OtherOrganizationCannotChange(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	other := testutil.NewClient(t, testutil.RoleOwner)

	_, err := other.Do(
		updateAiFeatureSettingMutation,
		map[string]any{
			"input": map[string]any{
				"organizationId": owner.GetOrganizationID().String(),
				"feature":        "EVIDENCE_DESCRIPTION",
				"enabled":        false,
			},
		},
	)
	require.Error(t, err)

	assert.True(t, listAiFeatureSettings(t, owner)["EVIDENCE_DESCRIPTION"].Enabled)
}
