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
	"go.probo.inc/probo/pkg/gid"
)

func TestAsset_PublishAssetList(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)

	t.Run(
		"publish without approvers publishes immediately",
		func(t *testing.T) {
			t.Parallel()

			owner := testutil.NewClient(t, testutil.RoleOwner)
			profileID := factory.CreateUser(owner)

			createAssetForPublish(t, owner, profileID, "Test Asset")

			const query = `
				mutation($input: PublishAssetListInput!) {
					publishAssetList(input: $input) {
						documentEdge {
							node {
								id
								writeMode
								status
							}
						}
						documentVersionEdge {
							node {
								id
								title
								documentType
								status
								major
								minor
								content {
									prosemirror
								}
							}
						}
					}
				}
			`

			var result struct {
				PublishAssetList struct {
					DocumentEdge struct {
						Node struct {
							ID        string `json:"id"`
							WriteMode string `json:"writeMode"`
							Status    string `json:"status"`
						} `json:"node"`
					} `json:"documentEdge"`
					DocumentVersionEdge struct {
						Node struct {
							ID           string `json:"id"`
							Title        string `json:"title"`
							DocumentType string `json:"documentType"`
							Status       string `json:"status"`
							Major        int    `json:"major"`
							Minor        int    `json:"minor"`
							Content      struct {
								Prosemirror string `json:"prosemirror"`
							} `json:"content"`
						} `json:"node"`
					} `json:"documentVersionEdge"`
				} `json:"publishAssetList"`
			}

			err := owner.Execute(
				query,
				map[string]any{
					"input": map[string]any{
						"minor":          false,
						"organizationId": owner.GetOrganizationID(),
					},
				},
				&result,
			)

			require.NoError(t, err)

			doc := result.PublishAssetList.DocumentEdge.Node
			assert.NotEmpty(t, doc.ID)
			assert.Equal(t, "GENERATED", doc.WriteMode)
			assert.Equal(t, "ACTIVE", doc.Status)

			ver := result.PublishAssetList.DocumentVersionEdge.Node
			assert.NotEmpty(t, ver.ID)
			assert.Equal(t, "REGISTER", ver.DocumentType)
			assert.Equal(t, "PUBLISHED", ver.Status)
			assert.Equal(t, 1, ver.Major)
			assert.Equal(t, 0, ver.Minor)
			assert.Contains(t, ver.Content.Prosemirror, "Purpose")
			assert.Contains(t, ver.Content.Prosemirror, "Test Asset")
		},
	)

	t.Run(
		"publish with approvers creates draft with quorum",
		func(t *testing.T) {
			t.Parallel()

			const query = `
				mutation($input: PublishAssetListInput!) {
					publishAssetList(input: $input) {
						documentEdge {
							node {
								id
								writeMode
							}
						}
						documentVersionEdge {
							node {
								id
								status
								major
							}
						}
					}
				}
			`

			var result struct {
				PublishAssetList struct {
					DocumentEdge struct {
						Node struct {
							ID        string `json:"id"`
							WriteMode string `json:"writeMode"`
						} `json:"node"`
					} `json:"documentEdge"`
					DocumentVersionEdge struct {
						Node struct {
							ID     string `json:"id"`
							Status string `json:"status"`
							Major  int    `json:"major"`
						} `json:"node"`
					} `json:"documentVersionEdge"`
				} `json:"publishAssetList"`
			}

			err := owner.Execute(
				query,
				map[string]any{
					"input": map[string]any{
						"minor":          false,
						"organizationId": owner.GetOrganizationID(),
						"approverIds":    []string{owner.GetProfileID().String()},
					},
				},
				&result,
			)

			require.NoError(t, err)

			doc := result.PublishAssetList.DocumentEdge.Node
			assert.NotEmpty(t, doc.ID)
			assert.Equal(t, "GENERATED", doc.WriteMode)

			ver := result.PublishAssetList.DocumentVersionEdge.Node
			assert.NotEmpty(t, ver.ID)
			assert.Equal(t, "PENDING_APPROVAL", ver.Status)
		},
	)

	t.Run(
		"creating second document reuses existing document",
		func(t *testing.T) {
			t.Parallel()

			secondOwner := testutil.NewClient(t, testutil.RoleOwner)
			profileID := factory.CreateUser(secondOwner)

			createAssetForPublish(t, secondOwner, profileID, "Reuse Test Asset")

			const query = `
				mutation($input: PublishAssetListInput!) {
					publishAssetList(input: $input) {
						documentEdge {
							node { id }
						}
						documentVersionEdge {
							node { id major }
						}
					}
				}
			`

			var result1, result2 struct {
				PublishAssetList struct {
					DocumentEdge struct {
						Node struct {
							ID string `json:"id"`
						} `json:"node"`
					} `json:"documentEdge"`
					DocumentVersionEdge struct {
						Node struct {
							ID    string `json:"id"`
							Major int    `json:"major"`
						} `json:"node"`
					} `json:"documentVersionEdge"`
				} `json:"publishAssetList"`
			}

			input := map[string]any{
				"input": map[string]any{
					"minor":          false,
					"organizationId": secondOwner.GetOrganizationID(),
				},
			}

			err := secondOwner.Execute(query, input, &result1)
			require.NoError(t, err)

			err = secondOwner.Execute(query, input, &result2)
			require.NoError(t, err)

			doc1 := result1.PublishAssetList.DocumentEdge.Node.ID
			doc2 := result2.PublishAssetList.DocumentEdge.Node.ID
			assert.Equal(t, doc1, doc2, "should reuse same document")

			ver1Major := result1.PublishAssetList.DocumentVersionEdge.Node.Major
			ver2Major := result2.PublishAssetList.DocumentVersionEdge.Node.Major

			assert.Equal(t, 1, ver1Major)
			assert.Equal(t, 2, ver2Major)
		},
	)

	t.Run(
		"document linked back to organization",
		func(t *testing.T) {
			t.Parallel()

			thirdOwner := testutil.NewClient(t, testutil.RoleOwner)
			profileID := factory.CreateUser(thirdOwner)

			createAssetForPublish(t, thirdOwner, profileID, "Link Test Asset")

			const publishQuery = `
				mutation($input: PublishAssetListInput!) {
					publishAssetList(input: $input) {
						documentEdge {
							node { id }
						}
						documentVersionEdge {
							node { id }
						}
					}
				}
			`

			var publishResult struct {
				PublishAssetList struct {
					DocumentEdge struct {
						Node struct {
							ID string `json:"id"`
						} `json:"node"`
					} `json:"documentEdge"`
					DocumentVersionEdge struct {
						Node struct {
							ID string `json:"id"`
						} `json:"node"`
					} `json:"documentVersionEdge"`
				} `json:"publishAssetList"`
			}

			err := thirdOwner.Execute(
				publishQuery,
				map[string]any{
					"input": map[string]any{
						"minor":          false,
						"organizationId": thirdOwner.GetOrganizationID(),
					},
				},
				&publishResult,
			)
			require.NoError(t, err)

			docID := publishResult.PublishAssetList.DocumentEdge.Node.ID

			const orgQuery = `
				query($id: ID!) {
					node(id: $id) {
						... on Organization {
							id
							assetListDocument { id }
						}
					}
				}
			`

			var orgResult struct {
				Node struct {
					ID                string `json:"id"`
					AssetListDocument *struct {
						ID string `json:"id"`
					} `json:"assetListDocument"`
				} `json:"node"`
			}

			err = thirdOwner.Execute(
				orgQuery,
				map[string]any{"id": thirdOwner.GetOrganizationID()},
				&orgResult,
			)
			require.NoError(t, err)
			require.NotNil(t, orgResult.Node.AssetListDocument)
			assert.Equal(t, docID, orgResult.Node.AssetListDocument.ID)
		},
	)
}

func TestAsset_PublishAssetListOmitsDiscoveredUntilInventory(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID()
	profileID := factory.CreateUser(owner)
	createAssetForPublish(t, owner, profileID, "Manual register asset")

	connectorID := factory.CreateConnector(owner)
	insertInventoryAsset(
		t,
		orgID,
		gid.MustParseGID(connectorID),
		"Discovered register asset",
		coredata.AssetStatusActive,
	)

	manualOnly := publishAssetListContent(t, owner)
	assert.Contains(t, manualOnly, "Manual register asset")
	assert.NotContains(t, manualOnly, "Discovered register asset")

	setAssetInventoryEnabled(t, orgID, true)

	withInventory := publishAssetListContent(t, owner)
	assert.Contains(t, withInventory, "Manual register asset")
	assert.Contains(t, withInventory, "Discovered register asset")
}

func TestAsset_PublishAssetListRejectsIneligibleSelection(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	profileID := factory.CreateUser(owner)
	activeID := createAssetForPublish(t, owner, profileID, "Selected active asset")
	inactiveID := createAssetForPublish(t, owner, profileID, "Selected inactive asset")
	deactivateManualAsset(t, owner, inactiveID)

	const query = `
		mutation($input: PublishAssetListInput!) {
			publishAssetList(input: $input) {
				documentVersionEdge {
					node { id }
				}
			}
		}
	`

	err := owner.Execute(
		query,
		map[string]any{
			"input": map[string]any{
				"minor":          false,
				"organizationId": owner.GetOrganizationID(),
				"assetIds":       []string{activeID, inactiveID},
			},
		},
		&struct{}{},
	)
	testutil.RequireErrorCode(t, err, "NOT_FOUND", "an inactive asset must reject the selection")

	otherOrgID := insertOrganizationInTenant(t, owner.GetOrganizationID().TenantID())
	foreignID := insertActiveAssetForOrganization(t, otherOrgID, "Foreign organization asset")

	err = owner.Execute(
		query,
		map[string]any{
			"input": map[string]any{
				"minor":          false,
				"organizationId": owner.GetOrganizationID(),
				"assetIds":       []string{activeID, foreignID},
			},
		},
		&struct{}{},
	)
	testutil.RequireErrorCode(t, err, "NOT_FOUND", "another organization's asset must reject the selection")

	const selectedQuery = `
		mutation($input: PublishAssetListInput!) {
			publishAssetList(input: $input) {
				documentVersionEdge {
					node {
						content {
							prosemirror
						}
					}
				}
			}
		}
	`

	var published struct {
		PublishAssetList struct {
			DocumentVersionEdge struct {
				Node struct {
					Content struct {
						Prosemirror string `json:"prosemirror"`
					} `json:"content"`
				} `json:"node"`
			} `json:"documentVersionEdge"`
		} `json:"publishAssetList"`
	}

	err = owner.Execute(
		selectedQuery,
		map[string]any{
			"input": map[string]any{
				"minor":          false,
				"organizationId": owner.GetOrganizationID(),
				"assetIds":       []string{activeID},
			},
		},
		&published,
	)
	require.NoError(t, err)
	assert.Contains(t, published.PublishAssetList.DocumentVersionEdge.Node.Content.Prosemirror, "Selected active asset")
	assert.NotContains(t, published.PublishAssetList.DocumentVersionEdge.Node.Content.Prosemirror, "Selected inactive asset")
}

func publishAssetListContent(t *testing.T, owner *testutil.Client) string {
	t.Helper()

	const query = `
		mutation($input: PublishAssetListInput!) {
			publishAssetList(input: $input) {
				documentVersionEdge {
					node {
						content {
							prosemirror
						}
					}
				}
			}
		}
	`

	var result struct {
		PublishAssetList struct {
			DocumentVersionEdge struct {
				Node struct {
					Content struct {
						Prosemirror string `json:"prosemirror"`
					} `json:"content"`
				} `json:"node"`
			} `json:"documentVersionEdge"`
		} `json:"publishAssetList"`
	}

	err := owner.Execute(
		query,
		map[string]any{
			"input": map[string]any{
				"minor":          false,
				"organizationId": owner.GetOrganizationID(),
			},
		},
		&result,
	)
	require.NoError(t, err)

	return result.PublishAssetList.DocumentVersionEdge.Node.Content.Prosemirror
}

func insertOrganizationInTenant(t *testing.T, tenantID gid.TenantID) gid.GID {
	t.Helper()

	now := time.Now().UTC()
	organization := &coredata.Organization{
		ID:        gid.New(tenantID, coredata.OrganizationEntityType),
		TenantID:  tenantID,
		Name:      "Foreign organization",
		CreatedAt: now,
		UpdatedAt: now,
	}

	err := test.PGClient(t).WithTx(
		t.Context(),
		func(ctx context.Context, tx pg.Tx) error {
			return organization.Insert(ctx, tx)
		},
	)
	require.NoError(t, err)

	return organization.ID
}

func insertActiveAssetForOrganization(t *testing.T, organizationID gid.GID, name string) string {
	t.Helper()

	now := time.Now().UTC()
	asset := &coredata.Asset{
		ID:             gid.New(organizationID.TenantID(), coredata.AssetEntityType),
		Name:           name,
		Amount:         1,
		OrganizationID: organizationID,
		AssetType:      coredata.AssetTypeVirtual,
		Status:         coredata.AssetStatusActive,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	scope := coredata.NewScope(organizationID.TenantID(), gid.Nil)

	err := test.PGClient(t).WithTx(
		t.Context(),
		func(ctx context.Context, tx pg.Tx) error {
			return asset.Insert(ctx, tx, scope)
		},
	)
	require.NoError(t, err)

	return asset.ID.String()
}

func createAssetForPublish(t *testing.T, client *testutil.Client, ownerProfileID string, name string) string {
	t.Helper()

	const query = `
		mutation($input: CreateAssetInput!) {
			createAsset(input: $input) {
				assetEdge {
					node {
						id
					}
				}
			}
		}
	`

	var result struct {
		CreateAsset struct {
			AssetEdge struct {
				Node struct {
					ID string `json:"id"`
				} `json:"node"`
			} `json:"assetEdge"`
		} `json:"createAsset"`
	}

	err := client.Execute(query, map[string]any{
		"input": map[string]any{
			"organizationId":  client.GetOrganizationID().String(),
			"name":            name,
			"amount":          1,
			"ownerId":         ownerProfileID,
			"assetType":       "VIRTUAL",
			"dataTypesStored": "Test data types",
		},
	}, &result)
	require.NoError(t, err)

	return result.CreateAsset.AssetEdge.Node.ID
}
