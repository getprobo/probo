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
	"encoding/json"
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

func TestAsset_InventoryPageLists(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID()
	manualID := createManualAsset(t, owner, "Manual laptop")
	retiredID := createManualAsset(t, owner, "Retired laptop")
	deactivateManualAsset(t, owner, retiredID)

	connectorID := factory.CreateConnector(owner)
	connectorGID := gid.MustParseGID(connectorID)
	discoveredID := insertInventoryAsset(t, orgID, connectorGID, "Discovered instance", coredata.AssetStatusActive)
	retiredDiscoveredID := insertInventoryAsset(t, orgID, connectorGID, "Retired instance", coredata.AssetStatusDeactivated)

	lists := loadInventoryLists(t, owner)
	assert.False(t, lists.Node.AssetInventoryEnabled)
	assert.ElementsMatch(t, []string{manualID}, idsOf(lists.Node.Assets.Edges))
	assert.ElementsMatch(t, []string{manualID}, idsOf(lists.Node.InventoryAssets.Edges))
	assert.ElementsMatch(t, []string{retiredID}, idsOf(lists.Node.DeactivatedAssets.Edges))
	assert.Equal(t, 1, lists.Node.Assets.TotalCount)
	assert.Equal(t, 1, lists.Node.InventoryAssets.TotalCount)
	assert.Equal(t, 1, lists.Node.DeactivatedAssets.TotalCount)

	setAssetInventoryEnabled(t, orgID, true)

	lists = loadInventoryLists(t, owner)
	assert.True(t, lists.Node.AssetInventoryEnabled)
	assert.ElementsMatch(t, []string{manualID}, idsOf(lists.Node.Assets.Edges))
	assert.ElementsMatch(t, []string{manualID, discoveredID}, idsOf(lists.Node.InventoryAssets.Edges))
	assert.ElementsMatch(t, []string{retiredID, retiredDiscoveredID}, idsOf(lists.Node.DeactivatedAssets.Edges))
	assert.Equal(t, 1, lists.Node.Assets.TotalCount)
	assert.Equal(t, 2, lists.Node.InventoryAssets.TotalCount)
	assert.Equal(t, 2, lists.Node.DeactivatedAssets.TotalCount)

	asset := loadInventoryAsset(t, owner, discoveredID)
	assert.Equal(t, "aws.ec2.instance", asset.Node.Kind)
	assert.Equal(t, "i-"+discoveredID, asset.Node.ExternalID)
	assert.JSONEq(t, `{"instanceType":"t3.micro"}`, asset.Node.Configuration)
	require.NotNil(t, asset.Node.Connector)
	assert.Equal(t, connectorID, asset.Node.Connector.ID)
	assert.NotEmpty(t, asset.Node.Connector.Name)
	assert.NotEmpty(t, asset.Node.Connector.DisplayName)

	restoreAsset(t, owner, retiredDiscoveredID)

	lists = loadInventoryLists(t, owner)
	assert.ElementsMatch(t, []string{manualID, discoveredID, retiredDiscoveredID}, idsOf(lists.Node.InventoryAssets.Edges))
	assert.ElementsMatch(t, []string{retiredID}, idsOf(lists.Node.DeactivatedAssets.Edges))

	viewer := testutil.NewClientInOrg(t, testutil.RoleViewer, owner)
	viewed := loadInventoryAsset(t, viewer, discoveredID)
	require.NotNil(t, viewed.Node.Connector)
	assert.Equal(t, connectorID, viewed.Node.Connector.ID)
}

func TestAsset_InventoryAccountName(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID()
	connectorID := factory.CreateConnector(owner)
	accountID := factory.NewConnectorAccount(owner, connectorID).
		WithExternalAccountID("111111111111").
		WithName("Production").
		Create()
	rawAccountID := factory.NewConnectorAccount(owner, connectorID).
		WithExternalAccountID("222222222222").
		WithName("222222222222").
		Create()
	// An unreachable AWS account is renamed to its 12-digit id. Retire
	// the name sync so the stored display name is what the list reads.
	retireConnectorAccountNameSync(t, accountID)
	retireConnectorAccountNameSync(t, rawAccountID)
	manualID := createManualAsset(t, owner, "Manual laptop")
	namedID := insertInventoryAssetWithKind(
		t,
		orgID,
		gid.MustParseGID(connectorID),
		"Named account instance",
		coredata.AssetStatusActive,
		new("aws.ec2.instance"),
		new(gid.MustParseGID(accountID)),
	)
	rawID := insertInventoryAssetWithKind(
		t,
		orgID,
		gid.MustParseGID(connectorID),
		"Raw account instance",
		coredata.AssetStatusActive,
		new("aws.ec2.instance"),
		new(gid.MustParseGID(rawAccountID)),
	)

	named := loadInventoryAccount(t, owner, namedID)
	require.NotNil(t, named.Node.ConnectorAccount)
	assert.Equal(t, accountID, named.Node.ConnectorAccount.ID)
	assert.Equal(t, "Production", named.Node.ConnectorAccount.Name)
	assert.Equal(t, "111111111111", named.Node.ConnectorAccount.ExternalAccountID)

	raw := loadInventoryAccount(t, owner, rawID)
	require.NotNil(t, raw.Node.ConnectorAccount)
	assert.Equal(t, "222222222222", raw.Node.ConnectorAccount.Name)
	assert.Equal(t, "222222222222", raw.Node.ConnectorAccount.ExternalAccountID)

	manual := loadInventoryAccount(t, owner, manualID)
	assert.Nil(t, manual.Node.ConnectorAccount)

	viewer := testutil.NewClientInOrg(t, testutil.RoleViewer, owner)
	viewed := loadInventoryAccount(t, viewer, namedID)
	require.NotNil(t, viewed.Node.ConnectorAccount)
	assert.Equal(t, "Production", viewed.Node.ConnectorAccount.Name)
}

func TestAsset_InventoryProvidersMatchVisibleRows(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID()
	connectorID := factory.CreateConnector(owner)
	connectorGID := gid.MustParseGID(connectorID)
	kindlessID := insertInventoryAssetWithKind(
		t,
		orgID,
		connectorGID,
		"Kindless instance",
		coredata.AssetStatusActive,
		nil,
		nil,
	)

	lists := loadInventoryLists(t, owner)

	assert.False(t, lists.Node.AssetInventoryEnabled)
	assert.Contains(t, idsOf(lists.Node.InventoryAssets.Edges), kindlessID)
	assert.Contains(t, providerValues(lists.Node.InventoryAssetProviders), "AWS")
}

func TestAsset_InventoryPageFilters(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID()
	physicalID := createManualAsset(t, owner, "Office laptop")
	virtualID := createManualAssetWithType(t, owner, "Cloud server", "VIRTUAL")
	retiredPhysicalID := createManualAsset(t, owner, "Old laptop")
	deactivateManualAsset(t, owner, retiredPhysicalID)

	connectorID := factory.CreateConnector(owner)
	connectorGID := gid.MustParseGID(connectorID)
	discoveredID := insertInventoryAsset(t, orgID, connectorGID, "Discovered server", coredata.AssetStatusActive)
	retiredDiscoveredID := insertInventoryAsset(t, orgID, connectorGID, "Old instance", coredata.AssetStatusDeactivated)
	setAssetInventoryEnabled(t, orgID, true)

	byLaptop := loadFilteredInventoryLists(t, owner, "laptop")
	assert.ElementsMatch(t, []string{physicalID}, idsOf(byLaptop.Node.InventoryAssets.Edges))
	assert.ElementsMatch(t, []string{retiredPhysicalID}, idsOf(byLaptop.Node.DeactivatedAssets.Edges))

	byServer := loadFilteredInventoryLists(t, owner, "server")
	assert.ElementsMatch(t, []string{virtualID, discoveredID}, idsOf(byServer.Node.InventoryAssets.Edges))
	assert.Empty(t, byServer.Node.DeactivatedAssets.Edges)

	aws := loadInventoryListsWithFilter(t, owner, inventoryListFilter{Providers: []string{"AWS"}})
	assert.ElementsMatch(t, []string{discoveredID}, idsOf(aws.Node.InventoryAssets.Edges))
	assert.ElementsMatch(t, []string{retiredDiscoveredID}, idsOf(aws.Node.DeactivatedAssets.Edges))
	assert.Contains(t, providerValues(aws.Node.InventoryAssetProviders), "AWS")

	slack := loadInventoryListsWithFilter(t, owner, inventoryListFilter{Providers: []string{"SLACK"}})
	assert.Empty(t, slack.Node.InventoryAssets.Edges)
	assert.Empty(t, slack.Node.DeactivatedAssets.Edges)

	missing := loadFilteredInventoryLists(t, owner, "missing-asset")
	assert.Empty(t, missing.Node.InventoryAssets.Edges)
	assert.Empty(t, missing.Node.DeactivatedAssets.Edges)

	byKind := loadInventoryListsWithFilter(t, owner, inventoryListFilter{Kinds: []string{"aws.ec2.instance"}})
	assert.ElementsMatch(t, []string{discoveredID}, idsOf(byKind.Node.InventoryAssets.Edges))
	assert.ElementsMatch(t, []string{retiredDiscoveredID}, idsOf(byKind.Node.DeactivatedAssets.Edges))
	assert.Contains(t, byKind.Node.InventoryAssetKinds, "aws.ec2.instance")

	unknownKind := loadInventoryListsWithFilter(t, owner, inventoryListFilter{Kinds: []string{"missing.kind"}})
	assert.Empty(t, unknownKind.Node.InventoryAssets.Edges)
	assert.Empty(t, unknownKind.Node.DeactivatedAssets.Edges)

	assignAssetOwner(t, owner, physicalID, owner.GetProfileID().String())
	byOwner := loadInventoryListsWithFilter(t, owner, inventoryListFilter{OwnerID: owner.GetProfileID().String()})
	assert.ElementsMatch(t, []string{physicalID}, idsOf(byOwner.Node.InventoryAssets.Edges))
	assert.Empty(t, byOwner.Node.DeactivatedAssets.Edges)
}

func createManualAsset(t *testing.T, owner *testutil.Client, name string) string {
	t.Helper()

	return createManualAssetWithType(t, owner, name, "PHYSICAL")
}

func createManualAssetWithType(
	t *testing.T,
	owner *testutil.Client,
	name string,
	assetType string,
) string {
	t.Helper()

	const query = `
		mutation($input: CreateAssetInput!) {
			createAsset(input: $input) {
				assetEdge { node { id } }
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

	err := owner.Execute(query, map[string]any{
		"input": map[string]any{
			"organizationId": owner.GetOrganizationID().String(),
			"name":           name,
			"amount":         1,
			"assetType":      assetType,
		},
	}, &result)
	require.NoError(t, err)

	return result.CreateAsset.AssetEdge.Node.ID
}

func deactivateManualAsset(t *testing.T, owner *testutil.Client, assetID string) {
	t.Helper()

	const query = `
		mutation($input: DeleteAssetInput!) {
			deleteAsset(input: $input) { deletedAssetId }
		}
	`

	var result struct {
		DeleteAsset struct {
			DeletedAssetID string `json:"deletedAssetId"`
		} `json:"deleteAsset"`
	}

	err := owner.Execute(query, map[string]any{
		"input": map[string]any{"assetId": assetID},
	}, &result)
	require.NoError(t, err)
	assert.Equal(t, assetID, result.DeleteAsset.DeletedAssetID)
}

func assignAssetOwner(t *testing.T, owner *testutil.Client, assetID string, ownerID string) {
	t.Helper()

	const query = `
		mutation($input: UpdateAssetInput!) {
			updateAsset(input: $input) {
				asset { id }
			}
		}
	`

	var result struct {
		UpdateAsset struct {
			Asset struct {
				ID string `json:"id"`
			} `json:"asset"`
		} `json:"updateAsset"`
	}

	err := owner.Execute(query, map[string]any{
		"input": map[string]any{
			"id":      assetID,
			"ownerId": ownerID,
		},
	}, &result)
	require.NoError(t, err)
	assert.Equal(t, assetID, result.UpdateAsset.Asset.ID)
}

func restoreAsset(t *testing.T, owner *testutil.Client, assetID string) {
	t.Helper()

	const query = `
		mutation($input: UpdateAssetInput!) {
			updateAsset(input: $input) {
				asset { id status }
			}
		}
	`

	var result struct {
		UpdateAsset struct {
			Asset struct {
				ID     string `json:"id"`
				Status string `json:"status"`
			} `json:"asset"`
		} `json:"updateAsset"`
	}

	err := owner.Execute(query, map[string]any{
		"input": map[string]any{
			"id":     assetID,
			"status": "ACTIVE",
		},
	}, &result)
	require.NoError(t, err)
	assert.Equal(t, "ACTIVE", result.UpdateAsset.Asset.Status)
}

func insertInventoryAsset(
	t *testing.T,
	orgID gid.GID,
	connectorID gid.GID,
	name string,
	status coredata.AssetStatus,
) string {
	t.Helper()

	kind := "aws.ec2.instance"

	return insertInventoryAssetWithKind(t, orgID, connectorID, name, status, &kind, nil)
}

func insertInventoryAssetWithKind(
	t *testing.T,
	orgID gid.GID,
	connectorID gid.GID,
	name string,
	status coredata.AssetStatus,
	kind *string,
	accountID *gid.GID,
) string {
	t.Helper()

	now := time.Now().UTC()
	assetID := gid.New(orgID.TenantID(), coredata.AssetEntityType)
	externalID := "i-" + assetID.String()
	region := "eu-west-1"
	schemaVersion := 1
	asset := &coredata.Asset{
		ID:                 assetID,
		Name:               name,
		Amount:             1,
		OrganizationID:     orgID,
		AssetType:          coredata.AssetTypeVirtual,
		Kind:               kind,
		ExternalID:         &externalID,
		Region:             &region,
		Configuration:      json.RawMessage(`{"instanceType":"t3.micro"}`),
		SchemaVersion:      &schemaVersion,
		LastSeenAt:         &now,
		Status:             status,
		ConnectorID:        &connectorID,
		ConnectorAccountID: accountID,
		CreatedAt:          now,
		UpdatedAt:          now,
	}
	scope := coredata.NewScope(orgID.TenantID(), gid.Nil)

	err := test.PGClient(t).WithTx(
		t.Context(),
		func(ctx context.Context, tx pg.Tx) error {
			return asset.Insert(ctx, tx, scope)
		},
	)
	require.NoError(t, err)

	return assetID.String()
}

func retireConnectorAccountNameSync(t *testing.T, accountID string) {
	t.Helper()

	err := test.PGClient(t).WithConn(
		t.Context(),
		func(ctx context.Context, conn pg.Querier) error {
			_, err := conn.Exec(
				ctx,
				`
UPDATE connector_accounts
SET
    name_synced_at = now()
WHERE
    id = $1
`,
				accountID,
			)

			return err
		},
	)
	require.NoError(t, err)
}

func setAssetInventoryEnabled(t *testing.T, orgID gid.GID, enabled bool) {
	t.Helper()

	err := test.PGClient(t).WithTx(
		t.Context(),
		func(ctx context.Context, tx pg.Tx) error {
			_, err := tx.Exec(
				ctx,
				`UPDATE organizations SET asset_inventory_enabled = $1 WHERE id = $2`,
				enabled,
				orgID,
			)

			return err
		},
	)
	require.NoError(t, err)
}

type inventoryListsResult struct {
	Node struct {
		AssetInventoryEnabled bool `json:"assetInventoryEnabled"`
		Assets                struct {
			Edges      []inventoryEdge `json:"edges"`
			TotalCount int             `json:"totalCount"`
		} `json:"assets"`
		InventoryAssets struct {
			Edges      []inventoryEdge `json:"edges"`
			TotalCount int             `json:"totalCount"`
		} `json:"inventoryAssets"`
		DeactivatedAssets struct {
			Edges      []inventoryEdge `json:"edges"`
			TotalCount int             `json:"totalCount"`
		} `json:"deactivatedAssets"`
		InventoryAssetKinds     []string `json:"inventoryAssetKinds"`
		InventoryAssetProviders []struct {
			Provider string `json:"provider"`
		} `json:"inventoryAssetProviders"`
	} `json:"node"`
}

type inventoryListFilter struct {
	Query              string
	Providers          []string
	Kinds              []string
	OwnerID            string
	RecentlyDiscovered bool
}

type inventoryEdge struct {
	Node struct {
		ID string `json:"id"`
	} `json:"node"`
}

func loadInventoryLists(t *testing.T, client *testutil.Client) inventoryListsResult {
	t.Helper()

	return loadInventoryListsWithFilter(t, client, inventoryListFilter{})
}

func loadFilteredInventoryLists(
	t *testing.T,
	client *testutil.Client,
	query string,
) inventoryListsResult {
	t.Helper()

	return loadInventoryListsWithFilter(t, client, inventoryListFilter{
		Query: query,
	})
}

func loadInventoryListsWithFilter(
	t *testing.T,
	client *testutil.Client,
	listFilter inventoryListFilter,
) inventoryListsResult {
	t.Helper()

	const operation = `
		query($id: ID!, $filter: InventoryAssetFilter) {
			node(id: $id) {
				... on Organization {
					assetInventoryEnabled
					inventoryAssetKinds
					inventoryAssetProviders { provider }
					assets(first: 20) {
						totalCount
						edges { node { id } }
					}
					inventoryAssets(first: 20, filter: $filter) {
						totalCount
						edges { node { id } }
					}
					deactivatedAssets(first: 20, filter: $filter) {
						totalCount
						edges { node { id } }
					}
				}
			}
		}
	`

	filter := map[string]any{}
	if listFilter.Query != "" {
		filter["query"] = listFilter.Query
	}

	if len(listFilter.Providers) > 0 {
		filter["providers"] = listFilter.Providers
	}

	if len(listFilter.Kinds) > 0 {
		filter["kinds"] = listFilter.Kinds
	}

	if listFilter.OwnerID != "" {
		filter["ownerId"] = listFilter.OwnerID
	}

	if listFilter.RecentlyDiscovered {
		filter["recentlyDiscovered"] = true
	}

	var result inventoryListsResult

	err := client.Execute(operation, map[string]any{
		"id":     client.GetOrganizationID().String(),
		"filter": filter,
	}, &result)
	require.NoError(t, err)

	return result
}

func providerValues(providers []struct {
	Provider string `json:"provider"`
}) []string {
	values := make([]string, len(providers))
	for i, provider := range providers {
		values[i] = provider.Provider
	}

	return values
}

func idsOf(edges []inventoryEdge) []string {
	ids := make([]string, 0, len(edges))
	for _, edge := range edges {
		ids = append(ids, edge.Node.ID)
	}

	return ids
}

func loadInventoryAccount(t *testing.T, client *testutil.Client, assetID string) struct {
	Node struct {
		ConnectorAccount *struct {
			ID                string `json:"id"`
			Name              string `json:"name"`
			ExternalAccountID string `json:"externalAccountId"`
		} `json:"connectorAccount"`
	} `json:"node"`
} {
	t.Helper()

	const query = `
		query($id: ID!) {
			node(id: $id) {
				... on Asset {
					connectorAccount { id name externalAccountId }
				}
			}
		}
	`

	var result struct {
		Node struct {
			ConnectorAccount *struct {
				ID                string `json:"id"`
				Name              string `json:"name"`
				ExternalAccountID string `json:"externalAccountId"`
			} `json:"connectorAccount"`
		} `json:"node"`
	}

	err := client.Execute(query, map[string]any{"id": assetID}, &result)
	require.NoError(t, err)

	return result
}

func loadInventoryAsset(t *testing.T, client *testutil.Client, assetID string) struct {
	Node struct {
		Kind          string `json:"kind"`
		ExternalID    string `json:"externalId"`
		Configuration string `json:"configuration"`
		Connector     *struct {
			ID          string `json:"id"`
			Name        string `json:"name"`
			DisplayName string `json:"displayName"`
		} `json:"connector"`
	} `json:"node"`
} {
	t.Helper()

	const query = `
		query($id: ID!) {
			node(id: $id) {
				... on Asset {
					kind
					externalId
					configuration
					connector { id name displayName }
				}
			}
		}
	`

	var result struct {
		Node struct {
			Kind          string `json:"kind"`
			ExternalID    string `json:"externalId"`
			Configuration string `json:"configuration"`
			Connector     *struct {
				ID          string `json:"id"`
				Name        string `json:"name"`
				DisplayName string `json:"displayName"`
			} `json:"connector"`
		} `json:"node"`
	}

	err := client.Execute(query, map[string]any{"id": assetID}, &result)
	require.NoError(t, err)

	return result
}

func TestAsset_DeactivateAndRestoreRegion(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID()
	setAssetInventoryEnabled(t, orgID, true)

	connectorID := factory.CreateConnector(owner)
	accountID := factory.NewConnectorAccount(owner, connectorID).
		WithExternalAccountID("111111111111").
		WithName("Acme production").
		Create()
	otherAccountID := factory.NewConnectorAccount(owner, connectorID).
		WithExternalAccountID("222222222222").
		WithName("Other account").
		Create()

	retireConnectorAccountNameSync(t, accountID)
	retireConnectorAccountNameSync(t, otherAccountID)

	connectorGID := gid.MustParseGID(connectorID)
	accountGID := gid.MustParseGID(accountID)
	otherAccountGID := gid.MustParseGID(otherAccountID)
	kind := "aws.ec2.instance"
	west := "eu-west-3"
	east := "us-east-1"
	first := insertInventoryAssetInRegion(t, orgID, connectorGID, "web", coredata.AssetStatusActive, &kind, &accountGID, &west)
	second := insertInventoryAssetInRegion(t, orgID, connectorGID, "db", coredata.AssetStatusActive, &kind, &accountGID, &west)
	other := insertInventoryAssetInRegion(t, orgID, connectorGID, "edge", coredata.AssetStatusActive, &kind, &accountGID, &east)
	otherAccount := insertInventoryAssetInRegion(t, orgID, connectorGID, "other", coredata.AssetStatusActive, &kind, &otherAccountGID, &west)
	manual := createManualAsset(t, owner, "Laptop")
	setAssetRegion(t, manual, west)

	regions := loadAssetRegions(t, owner)
	assert.Equal(t, 2, regionCount(regions, accountID, west, "active"))
	assert.Equal(t, 1, regionCount(regions, accountID, east, "active"))
	assert.Equal(t, 1, regionCount(regions, otherAccountID, west, "active"))

	assert.Equal(t, 2, setAssetRegionStatus(t, owner, "deactivateAssetRegion", accountID, west))
	assert.Equal(t, "DEACTIVATED", assetStatus(t, owner, first))
	assert.Equal(t, "DEACTIVATED", assetStatus(t, owner, second))
	assert.Equal(t, "ACTIVE", assetStatus(t, owner, other))
	assert.Equal(t, "ACTIVE", assetStatus(t, owner, otherAccount))
	assert.Equal(t, "ACTIVE", assetStatus(t, owner, manual))

	regions = loadAssetRegions(t, owner)
	assert.Equal(t, 0, regionCount(regions, accountID, west, "active"))
	assert.Equal(t, 2, regionCount(regions, accountID, west, "deactivated"))

	assert.Equal(t, 2, setAssetRegionStatus(t, owner, "restoreAssetRegion", accountID, west))
	assert.Equal(t, "ACTIVE", assetStatus(t, owner, first))
	assert.Equal(t, "ACTIVE", assetStatus(t, owner, second))
	assert.Equal(t, "ACTIVE", assetStatus(t, owner, other))
	assert.Equal(t, "ACTIVE", assetStatus(t, owner, otherAccount))
	assert.Equal(t, "ACTIVE", assetStatus(t, owner, manual))
}

func insertInventoryAssetInRegion(
	t *testing.T,
	orgID gid.GID,
	connectorID gid.GID,
	name string,
	status coredata.AssetStatus,
	kind *string,
	accountID *gid.GID,
	region *string,
) string {
	t.Helper()

	now := time.Now().UTC()
	assetID := gid.New(orgID.TenantID(), coredata.AssetEntityType)
	externalID := "i-" + assetID.String()
	schemaVersion := 1
	asset := &coredata.Asset{
		ID:                 assetID,
		Name:               name,
		Amount:             1,
		OrganizationID:     orgID,
		AssetType:          coredata.AssetTypeVirtual,
		Kind:               kind,
		ExternalID:         &externalID,
		Region:             region,
		Configuration:      json.RawMessage(`{"instanceType":"t3.micro"}`),
		SchemaVersion:      &schemaVersion,
		LastSeenAt:         &now,
		Status:             status,
		ConnectorID:        &connectorID,
		ConnectorAccountID: accountID,
		CreatedAt:          now,
		UpdatedAt:          now,
	}
	scope := coredata.NewScope(orgID.TenantID(), gid.Nil)

	err := test.PGClient(t).WithTx(t.Context(), func(ctx context.Context, tx pg.Tx) error {
		return asset.Insert(ctx, tx, scope)
	})
	require.NoError(t, err)

	return assetID.String()
}

func setAssetRegion(t *testing.T, assetID string, region string) {
	t.Helper()

	err := test.PGClient(t).WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		_, err := conn.Exec(ctx, `UPDATE assets SET region = $2 WHERE id = $1`, assetID, region)

		return err
	})
	require.NoError(t, err)
}

type assetRegionRow struct {
	Region           string `json:"region"`
	ActiveCount      int    `json:"activeCount"`
	DeactivatedCount int    `json:"deactivatedCount"`
	ConnectorAccount struct {
		ID string `json:"id"`
	} `json:"connectorAccount"`
}

func loadAssetRegions(t *testing.T, client *testutil.Client) []assetRegionRow {
	t.Helper()

	const query = `
		query($id: ID!) {
			node(id: $id) {
				... on Organization {
					assetRegions {
						region
						activeCount
						deactivatedCount
						connectorAccount { id }
					}
				}
			}
		}
	`

	var result struct {
		Node struct {
			AssetRegions []assetRegionRow `json:"assetRegions"`
		} `json:"node"`
	}

	err := client.Execute(query, map[string]any{
		"id": client.GetOrganizationID().String(),
	}, &result)
	require.NoError(t, err)

	return result.Node.AssetRegions
}

func regionCount(regions []assetRegionRow, accountID string, region string, which string) int {
	for _, row := range regions {
		if row.ConnectorAccount.ID != accountID || row.Region != region {
			continue
		}

		if which == "deactivated" {
			return row.DeactivatedCount
		}

		return row.ActiveCount
	}

	return -1
}

func setAssetRegionStatus(
	t *testing.T,
	client *testutil.Client,
	mutation string,
	accountID string,
	region string,
) int {
	t.Helper()

	query := `
		mutation($input: SetAssetRegionStatusInput!) {
			` + mutation + `(input: $input) {
				updatedCount
			}
		}
	`

	var result map[string]struct {
		UpdatedCount int `json:"updatedCount"`
	}

	err := client.Execute(query, map[string]any{
		"input": map[string]any{
			"organizationId":     client.GetOrganizationID().String(),
			"connectorAccountId": accountID,
			"region":             region,
		},
	}, &result)
	require.NoError(t, err)

	return result[mutation].UpdatedCount
}

func assetStatus(t *testing.T, client *testutil.Client, assetID string) string {
	t.Helper()

	const query = `
		query($id: ID!) {
			node(id: $id) {
				... on Asset {
					status
				}
			}
		}
	`

	var result struct {
		Node struct {
			Status string `json:"status"`
		} `json:"node"`
	}

	err := client.Execute(query, map[string]any{"id": assetID}, &result)
	require.NoError(t, err)

	return result.Node.Status
}
