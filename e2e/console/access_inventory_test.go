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
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

func TestAccessInventory_ListGrantsAfterCSVSync(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID().String()

	sourceID := factory.NewAccessReviewSource(owner, orgID).
		WithName("Inventory CSV").
		WithCsvData(testCsvData).
		Create()

	waitForAccessInventoryGrants(t, owner, orgID, 1)

	const query = `
		query($id: ID!) {
			node(id: $id) {
				... on Organization {
					accessInventoryGrants(first: 10) {
						totalCount
						edges {
							node {
								id
								principalKey
								entitlementKey
								presence
								principal {
									email
									fullName
								}
								resource {
									displayName
								}
								source {
									id
								}
							}
						}
					}
					accessInventoryPrincipals(first: 10) {
						totalCount
					}
					accessInventoryResources(first: 10) {
						totalCount
					}
				}
			}
		}
	`

	var result struct {
		Node struct {
			AccessInventoryGrants struct {
				TotalCount int `json:"totalCount"`
				Edges      []struct {
					Node struct {
						ID             string `json:"id"`
						PrincipalKey   string `json:"principalKey"`
						EntitlementKey string `json:"entitlementKey"`
						Presence       string `json:"presence"`
						Principal      struct {
							Email    string `json:"email"`
							FullName string `json:"fullName"`
						} `json:"principal"`
						Resource struct {
							DisplayName string `json:"displayName"`
						} `json:"resource"`
						Source struct {
							ID string `json:"id"`
						} `json:"source"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"accessInventoryGrants"`
			AccessInventoryPrincipals struct {
				TotalCount int `json:"totalCount"`
			} `json:"accessInventoryPrincipals"`
			AccessInventoryResources struct {
				TotalCount int `json:"totalCount"`
			} `json:"accessInventoryResources"`
		} `json:"node"`
	}

	err := owner.Execute(query, map[string]any{"id": orgID}, &result)
	require.NoError(t, err)
	require.GreaterOrEqual(t, result.Node.AccessInventoryGrants.TotalCount, 1)
	require.NotEmpty(t, result.Node.AccessInventoryGrants.Edges)

	grant := result.Node.AccessInventoryGrants.Edges[0].Node
	assert.Equal(t, "PRESENT", grant.Presence)
	assert.Equal(t, "admin", grant.EntitlementKey)
	assert.Equal(t, sourceID, grant.Source.ID)
	assert.Equal(t, "jane@example.com", grant.Principal.Email)
	assert.NotEmpty(t, grant.Resource.DisplayName)
	assert.GreaterOrEqual(t, result.Node.AccessInventoryPrincipals.TotalCount, 1)
	assert.GreaterOrEqual(t, result.Node.AccessInventoryResources.TotalCount, 1)

	const nodeQuery = `
		query($id: ID!) {
			node(id: $id) {
				... on AccessInventoryGrant {
					id
					entitlementKey
					presence
				}
			}
		}
	`

	var nodeResult struct {
		Node struct {
			ID             string `json:"id"`
			EntitlementKey string `json:"entitlementKey"`
			Presence       string `json:"presence"`
		} `json:"node"`
	}

	err = owner.Execute(nodeQuery, map[string]any{"id": grant.ID}, &nodeResult)
	require.NoError(t, err)
	assert.Equal(t, grant.ID, nodeResult.Node.ID)
	assert.Equal(t, "admin", nodeResult.Node.EntitlementKey)
	assert.Equal(t, "PRESENT", nodeResult.Node.Presence)
}

func TestAccessInventory_ViewerCanReadInventory(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	viewer := testutil.NewClientInOrg(t, testutil.RoleViewer, owner)
	orgID := owner.GetOrganizationID().String()

	_ = factory.NewAccessReviewSource(owner, orgID).
		WithName("Inventory Viewer Read").
		WithCsvData(testCsvData).
		Create()

	waitForAccessInventoryGrants(t, owner, orgID, 1)

	const query = `
		query($id: ID!) {
			node(id: $id) {
				... on Organization {
					accessInventoryGrants(first: 10) {
						totalCount
						edges {
							node {
								id
								presence
							}
						}
					}
					accessInventoryPrincipals(first: 10) {
						totalCount
					}
					accessInventoryResources(first: 10) {
						totalCount
					}
				}
			}
		}
	`

	var result struct {
		Node struct {
			AccessInventoryGrants struct {
				TotalCount int `json:"totalCount"`
				Edges      []struct {
					Node struct {
						ID       string `json:"id"`
						Presence string `json:"presence"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"accessInventoryGrants"`
			AccessInventoryPrincipals struct {
				TotalCount int `json:"totalCount"`
			} `json:"accessInventoryPrincipals"`
			AccessInventoryResources struct {
				TotalCount int `json:"totalCount"`
			} `json:"accessInventoryResources"`
		} `json:"node"`
	}

	err := viewer.Execute(query, map[string]any{"id": orgID}, &result)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, result.Node.AccessInventoryGrants.TotalCount, 1)
	require.NotEmpty(t, result.Node.AccessInventoryGrants.Edges)
	assert.Equal(t, "PRESENT", result.Node.AccessInventoryGrants.Edges[0].Node.Presence)
	assert.GreaterOrEqual(t, result.Node.AccessInventoryPrincipals.TotalCount, 1)
	assert.GreaterOrEqual(t, result.Node.AccessInventoryResources.TotalCount, 1)

	grantID := result.Node.AccessInventoryGrants.Edges[0].Node.ID

	const nodeQuery = `
		query($id: ID!) {
			node(id: $id) {
				... on AccessInventoryGrant {
					id
					presence
				}
			}
		}
	`

	var nodeResult struct {
		Node *struct {
			ID       string `json:"id"`
			Presence string `json:"presence"`
		} `json:"node"`
	}

	err = viewer.Execute(nodeQuery, map[string]any{"id": grantID}, &nodeResult)
	require.NoError(t, err)
	require.NotNil(t, nodeResult.Node)
	assert.Equal(t, grantID, nodeResult.Node.ID)
}

func TestAccessInventory_OtherOrganizationCannotReadByID(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID().String()

	_ = factory.NewAccessReviewSource(owner, orgID).
		WithName("Inventory Tenant Isolation").
		WithCsvData(testCsvData).
		Create()

	waitForAccessInventoryGrants(t, owner, orgID, 1)

	const listQuery = `
		query($id: ID!) {
			node(id: $id) {
				... on Organization {
					accessInventoryGrants(first: 1) {
						edges {
							node {
								id
								principal { id }
								resource { id }
							}
						}
					}
				}
			}
		}
	`

	var listed struct {
		Node struct {
			AccessInventoryGrants struct {
				Edges []struct {
					Node struct {
						ID        string `json:"id"`
						Principal struct {
							ID string `json:"id"`
						} `json:"principal"`
						Resource struct {
							ID string `json:"id"`
						} `json:"resource"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"accessInventoryGrants"`
		} `json:"node"`
	}

	err := owner.Execute(listQuery, map[string]any{"id": orgID}, &listed)
	require.NoError(t, err)
	require.NotEmpty(t, listed.Node.AccessInventoryGrants.Edges)

	grant := listed.Node.AccessInventoryGrants.Edges[0].Node
	stranger := testutil.NewClient(t, testutil.RoleOwner)

	assertInventoryNodeHidden(t, stranger, grant.ID, "AccessInventoryGrant")
	assertInventoryNodeHidden(t, stranger, grant.Principal.ID, "AccessInventoryPrincipal")
	assertInventoryNodeHidden(t, stranger, grant.Resource.ID, "AccessInventoryResource")
}

func TestAccessInventory_OtherOrganizationCannotReadChangeEvent(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID().String()

	sourceID := factory.NewAccessReviewSource(owner, orgID).
		WithName("Inventory Change Event Isolation").
		WithCsvData(testCsvData).
		Create()

	waitForAccessInventoryGrants(t, owner, orgID, 1)

	const listQuery = `
		query($id: ID!, $sourceId: ID!) {
			node(id: $id) {
				... on Organization {
					accessInventoryChangeEvents(
						first: 1
						filter: { accessReviewSourceId: $sourceId }
					) {
						edges {
							node { id }
						}
					}
				}
			}
		}
	`

	var listed struct {
		Node struct {
			AccessInventoryChangeEvents struct {
				Edges []struct {
					Node struct {
						ID string `json:"id"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"accessInventoryChangeEvents"`
		} `json:"node"`
	}

	err := owner.Execute(
		listQuery,
		map[string]any{"id": orgID, "sourceId": sourceID},
		&listed,
	)
	require.NoError(t, err)
	require.NotEmpty(t, listed.Node.AccessInventoryChangeEvents.Edges)

	stranger := testutil.NewClient(t, testutil.RoleOwner)
	assertInventoryNodeHidden(
		t,
		stranger,
		listed.Node.AccessInventoryChangeEvents.Edges[0].Node.ID,
		"AccessInventoryChangeEvent",
	)
}

func assertInventoryNodeHidden(t *testing.T, client *testutil.Client, id string, typeName string) {
	t.Helper()

	query := `
		query($id: ID!) {
			node(id: $id) {
				__typename
				... on ` + typeName + ` {
					id
				}
			}
		}
	`

	var result struct {
		Node *struct {
			Typename string `json:"__typename"`
			ID       string `json:"id"`
		} `json:"node"`
	}

	err := client.Execute(query, map[string]any{"id": id}, &result)
	nodeIsNil := result.Node == nil || result.Node.ID == ""
	testutil.AssertNodeNotAccessible(t, err, nodeIsNil, typeName)
}

func TestAccessInventory_SettingsAndCadenceOverrides(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	viewer := testutil.NewClientInOrg(t, testutil.RoleViewer, owner)
	orgID := owner.GetOrganizationID().String()

	const updateSettings = `
		mutation($input: UpdateAccessInventorySettingsInput!) {
			updateAccessInventorySettings(input: $input) {
				accessInventorySettings {
					id
					hideAfterMissingSyncs
				}
			}
		}
	`

	var settingsResult struct {
		UpdateAccessInventorySettings struct {
			AccessInventorySettings *struct {
				ID                    string `json:"id"`
				HideAfterMissingSyncs int    `json:"hideAfterMissingSyncs"`
			} `json:"accessInventorySettings"`
		} `json:"updateAccessInventorySettings"`
	}

	err := owner.Execute(
		updateSettings,
		map[string]any{
			"input": map[string]any{
				"organizationId":        orgID,
				"hideAfterMissingSyncs": 5,
			},
		},
		&settingsResult,
	)
	require.NoError(t, err)
	require.NotNil(t, settingsResult.UpdateAccessInventorySettings.AccessInventorySettings)
	assert.Equal(t, 5, settingsResult.UpdateAccessInventorySettings.AccessInventorySettings.HideAfterMissingSyncs)

	const readSettings = `
		query($id: ID!) {
			node(id: $id) {
				... on Organization {
					accessInventorySettings {
						hideAfterMissingSyncs
					}
				}
			}
		}
	`

	var readResult struct {
		Node struct {
			AccessInventorySettings *struct {
				HideAfterMissingSyncs int `json:"hideAfterMissingSyncs"`
			} `json:"accessInventorySettings"`
		} `json:"node"`
	}

	err = viewer.Execute(readSettings, map[string]any{"id": orgID}, &readResult)
	require.NoError(t, err)
	require.NotNil(t, readResult.Node.AccessInventorySettings)
	assert.Equal(t, 5, readResult.Node.AccessInventorySettings.HideAfterMissingSyncs)

	err = viewer.ExecuteShouldFail(
		updateSettings,
		map[string]any{
			"input": map[string]any{
				"organizationId":        orgID,
				"hideAfterMissingSyncs": 4,
			},
		},
	)
	require.Error(t, err)

	const updateCadence = `
		mutation($input: UpdateAccessInventoryProviderSyncConfigInput!) {
			updateAccessInventoryProviderSyncConfig(input: $input) {
				accessInventoryProviderSyncConfig {
					id
					providerKey
					syncCadence
				}
			}
		}
	`

	var cadenceResult struct {
		UpdateAccessInventoryProviderSyncConfig struct {
			AccessInventoryProviderSyncConfig *struct {
				ID          string `json:"id"`
				ProviderKey string `json:"providerKey"`
				SyncCadence string `json:"syncCadence"`
			} `json:"accessInventoryProviderSyncConfig"`
		} `json:"updateAccessInventoryProviderSyncConfig"`
	}

	err = owner.Execute(
		updateCadence,
		map[string]any{
			"input": map[string]any{
				"organizationId": orgID,
				"providerKey":    "CSV",
				"syncCadence":    "PT2H",
			},
		},
		&cadenceResult,
	)
	require.NoError(t, err)
	require.NotNil(t, cadenceResult.UpdateAccessInventoryProviderSyncConfig.AccessInventoryProviderSyncConfig)
	assert.Equal(t, "CSV", cadenceResult.UpdateAccessInventoryProviderSyncConfig.AccessInventoryProviderSyncConfig.ProviderKey)

	const listCadence = `
		query($id: ID!) {
			node(id: $id) {
				... on Organization {
					accessInventoryProviderSyncConfigs(first: 10) {
						totalCount
						edges {
							node {
								providerKey
							}
						}
					}
				}
			}
		}
	`

	var listResult struct {
		Node struct {
			AccessInventoryProviderSyncConfigs struct {
				TotalCount int `json:"totalCount"`
				Edges      []struct {
					Node struct {
						ProviderKey string `json:"providerKey"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"accessInventoryProviderSyncConfigs"`
		} `json:"node"`
	}

	err = owner.Execute(listCadence, map[string]any{"id": orgID}, &listResult)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, listResult.Node.AccessInventoryProviderSyncConfigs.TotalCount, 1)
}

func TestAccessInventory_ViewerCannotSyncAndOtherOrgCannotReadRun(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	viewer := testutil.NewClientInOrg(t, testutil.RoleViewer, owner)
	orgID := owner.GetOrganizationID().String()

	sourceID := factory.NewAccessReviewSource(owner, orgID).
		WithName("Inventory Sync RBAC").
		WithCsvData(testCsvData).
		Create()

	waitForAccessInventoryGrants(t, owner, orgID, 1)

	const syncMutation = `
		mutation($input: SyncAccessInventoryInput!) {
			syncAccessInventory(input: $input) {
				accessSourceSyncRun {
					id
					status
				}
			}
		}
	`

	err := viewer.ExecuteShouldFail(
		syncMutation,
		map[string]any{
			"input": map[string]any{
				"accessReviewSourceId": sourceID,
			},
		},
	)
	require.Error(t, err)

	var syncResult struct {
		SyncAccessInventory struct {
			AccessSourceSyncRun struct {
				ID string `json:"id"`
			} `json:"accessSourceSyncRun"`
		} `json:"syncAccessInventory"`
	}

	err = owner.Execute(
		syncMutation,
		map[string]any{
			"input": map[string]any{
				"accessReviewSourceId": sourceID,
			},
		},
		&syncResult,
	)
	require.NoError(t, err)
	require.NotEmpty(t, syncResult.SyncAccessInventory.AccessSourceSyncRun.ID)

	stranger := testutil.NewClient(t, testutil.RoleOwner)
	assertInventoryNodeHidden(
		t,
		stranger,
		syncResult.SyncAccessInventory.AccessSourceSyncRun.ID,
		"AccessSourceSyncRun",
	)
}

func TestAccessInventory_SyncNowAndStatus(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID().String()

	sourceID := factory.NewAccessReviewSource(owner, orgID).
		WithName("Inventory Sync Status").
		WithCsvData(testCsvData).
		Create()

	waitForAccessInventoryGrants(t, owner, orgID, 1)

	const syncMutation = `
		mutation($input: SyncAccessInventoryInput!) {
			syncAccessInventory(input: $input) {
				accessReviewSource {
					id
					syncConsecutiveFailures
					latestSyncRun {
						id
						status
					}
				}
				accessSourceSyncRun {
					id
					status
					source {
						id
					}
				}
			}
		}
	`

	var syncResult struct {
		SyncAccessInventory struct {
			AccessReviewSource struct {
				ID                      string `json:"id"`
				SyncConsecutiveFailures int    `json:"syncConsecutiveFailures"`
				LatestSyncRun           *struct {
					ID     string `json:"id"`
					Status string `json:"status"`
				} `json:"latestSyncRun"`
			} `json:"accessReviewSource"`
			AccessSourceSyncRun struct {
				ID     string `json:"id"`
				Status string `json:"status"`
				Source struct {
					ID string `json:"id"`
				} `json:"source"`
			} `json:"accessSourceSyncRun"`
		} `json:"syncAccessInventory"`
	}

	err := owner.Execute(
		syncMutation,
		map[string]any{
			"input": map[string]any{
				"accessReviewSourceId": sourceID,
			},
		},
		&syncResult,
	)
	require.NoError(t, err)

	payload := syncResult.SyncAccessInventory
	assert.Equal(t, sourceID, payload.AccessReviewSource.ID)
	assert.Equal(t, sourceID, payload.AccessSourceSyncRun.Source.ID)
	require.NotEmpty(t, payload.AccessSourceSyncRun.ID)
	require.NotNil(t, payload.AccessReviewSource.LatestSyncRun)
	assert.Equal(t, payload.AccessSourceSyncRun.ID, payload.AccessReviewSource.LatestSyncRun.ID)

	runID := payload.AccessSourceSyncRun.ID
	waitForAccessSourceSyncRunSuccess(t, owner, runID)

	const statusQuery = `
		query($id: ID!) {
			node(id: $id) {
				... on AccessReviewSource {
					id
					lastSuccessfulSyncAt
					nextSyncAt
					syncConsecutiveFailures
					latestSyncRun {
						id
						status
					}
				}
			}
		}
	`

	var statusResult struct {
		Node struct {
			ID                      string  `json:"id"`
			LastSuccessfulSyncAt    *string `json:"lastSuccessfulSyncAt"`
			NextSyncAt              *string `json:"nextSyncAt"`
			SyncConsecutiveFailures int     `json:"syncConsecutiveFailures"`
			LatestSyncRun           *struct {
				ID     string `json:"id"`
				Status string `json:"status"`
			} `json:"latestSyncRun"`
		} `json:"node"`
	}

	err = owner.Execute(statusQuery, map[string]any{"id": sourceID}, &statusResult)
	require.NoError(t, err)
	assert.Equal(t, sourceID, statusResult.Node.ID)
	require.NotNil(t, statusResult.Node.LatestSyncRun)
	assert.Equal(t, runID, statusResult.Node.LatestSyncRun.ID)
	assert.Equal(t, "SUCCESS", statusResult.Node.LatestSyncRun.Status)
	require.NotNil(t, statusResult.Node.LastSuccessfulSyncAt)

	const nodeQuery = `
		query($id: ID!) {
			node(id: $id) {
				... on AccessSourceSyncRun {
					id
					status
				}
			}
		}
	`

	var nodeResult struct {
		Node struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"node"`
	}

	err = owner.Execute(nodeQuery, map[string]any{"id": runID}, &nodeResult)
	require.NoError(t, err)
	assert.Equal(t, runID, nodeResult.Node.ID)
	assert.Equal(t, "SUCCESS", nodeResult.Node.Status)
}

func waitForAccessSourceSyncRunSuccess(
	t *testing.T,
	client *testutil.Client,
	runID string,
) {
	t.Helper()

	const query = `
		query($id: ID!) {
			node(id: $id) {
				... on AccessSourceSyncRun {
					id
					status
				}
			}
		}
	`

	require.Eventually(t, func() bool {
		var result struct {
			Node struct {
				ID     string `json:"id"`
				Status string `json:"status"`
			} `json:"node"`
		}

		err := client.Execute(query, map[string]any{"id": runID}, &result)
		if err != nil {
			t.Logf("access source sync run poll: %v", err)
			return false
		}

		switch result.Node.Status {
		case "SUCCESS":
			return true
		case "FAILED":
			t.Fatalf("access source sync run %s failed", runID)
			return false
		default:
			return false
		}
	}, 60*time.Second, 500*time.Millisecond)
}

func TestAccessInventory_ChangeEventsChangelogAndFeed(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID().String()

	sourceID := factory.NewAccessReviewSource(owner, orgID).
		WithName("Inventory Change Events").
		WithCsvData(testCsvData).
		Create()

	waitForAccessInventoryGrants(t, owner, orgID, 1)

	const listQuery = `
		query($id: ID!, $sourceId: ID!) {
			node(id: $id) {
				... on Organization {
					accessInventoryGrants(first: 10, filter: { accessReviewSourceId: $sourceId }) {
						edges {
							node {
								id
								changeEvents(first: 10) {
									totalCount
									edges {
										node {
											id
											changeType
											effectiveAt
											after {
												presence
												entitlementDisplayName
											}
										}
									}
								}
							}
						}
					}
					accessInventoryChangeEvents(
						first: 10
						filter: {
							accessReviewSourceId: $sourceId
							changeTypes: [APPEARED]
						}
					) {
						totalCount
						edges {
							node {
								id
								changeType
								principalKey
								source {
									id
								}
							}
						}
					}
				}
			}
		}
	`

	var result struct {
		Node struct {
			AccessInventoryGrants struct {
				Edges []struct {
					Node struct {
						ID           string `json:"id"`
						ChangeEvents struct {
							TotalCount int `json:"totalCount"`
							Edges      []struct {
								Node struct {
									ID          string `json:"id"`
									ChangeType  string `json:"changeType"`
									EffectiveAt string `json:"effectiveAt"`
									After       *struct {
										Presence               string `json:"presence"`
										EntitlementDisplayName string `json:"entitlementDisplayName"`
									} `json:"after"`
								} `json:"node"`
							} `json:"edges"`
						} `json:"changeEvents"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"accessInventoryGrants"`
			AccessInventoryChangeEvents struct {
				TotalCount int `json:"totalCount"`
				Edges      []struct {
					Node struct {
						ID           string `json:"id"`
						ChangeType   string `json:"changeType"`
						PrincipalKey string `json:"principalKey"`
						Source       struct {
							ID string `json:"id"`
						} `json:"source"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"accessInventoryChangeEvents"`
		} `json:"node"`
	}

	err := owner.Execute(
		listQuery,
		map[string]any{
			"id":       orgID,
			"sourceId": sourceID,
		},
		&result,
	)
	require.NoError(t, err)
	require.NotEmpty(t, result.Node.AccessInventoryGrants.Edges)

	grant := result.Node.AccessInventoryGrants.Edges[0].Node
	require.GreaterOrEqual(t, grant.ChangeEvents.TotalCount, 1)
	require.NotEmpty(t, grant.ChangeEvents.Edges)
	assert.Equal(t, "APPEARED", grant.ChangeEvents.Edges[0].Node.ChangeType)
	require.NotNil(t, grant.ChangeEvents.Edges[0].Node.After)
	assert.Equal(t, "PRESENT", grant.ChangeEvents.Edges[0].Node.After.Presence)
	assert.NotEmpty(t, grant.ChangeEvents.Edges[0].Node.EffectiveAt)

	require.GreaterOrEqual(t, result.Node.AccessInventoryChangeEvents.TotalCount, 1)
	require.NotEmpty(t, result.Node.AccessInventoryChangeEvents.Edges)
	event := result.Node.AccessInventoryChangeEvents.Edges[0].Node
	assert.Equal(t, "APPEARED", event.ChangeType)
	assert.Equal(t, sourceID, event.Source.ID)
	assert.NotEmpty(t, event.PrincipalKey)

	const nodeQuery = `
		query($id: ID!) {
			node(id: $id) {
				... on AccessInventoryChangeEvent {
					id
					changeType
					effectiveAt
				}
			}
		}
	`

	var nodeResult struct {
		Node struct {
			ID          string `json:"id"`
			ChangeType  string `json:"changeType"`
			EffectiveAt string `json:"effectiveAt"`
		} `json:"node"`
	}

	err = owner.Execute(nodeQuery, map[string]any{"id": event.ID}, &nodeResult)
	require.NoError(t, err)
	assert.Equal(t, event.ID, nodeResult.Node.ID)
	assert.Equal(t, "APPEARED", nodeResult.Node.ChangeType)
	assert.NotEmpty(t, nodeResult.Node.EffectiveAt)
}

func waitForAccessInventoryGrants(
	t *testing.T,
	client *testutil.Client,
	organizationID string,
	minCount int,
) {
	t.Helper()

	const query = `
		query($id: ID!) {
			node(id: $id) {
				... on Organization {
					accessInventoryGrants(first: 1) {
						totalCount
					}
				}
			}
		}
	`

	require.Eventually(t, func() bool {
		var result struct {
			Node struct {
				AccessInventoryGrants struct {
					TotalCount int `json:"totalCount"`
				} `json:"accessInventoryGrants"`
			} `json:"node"`
		}

		err := client.Execute(query, map[string]any{"id": organizationID}, &result)
		if err != nil {
			t.Logf("access inventory poll: %v", err)
			return false
		}

		return result.Node.AccessInventoryGrants.TotalCount >= minCount
	}, 60*time.Second, 500*time.Millisecond)
}
