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

package mcp_test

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

func TestMCP_Asset_DeactivateAndRestoreRegion(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	mc := testutil.NewMCPClient(t, owner)
	orgID := owner.GetOrganizationID()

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
	first := insertDiscoveredAsset(t, orgID, connectorGID, accountGID, "web", &kind, &west)
	second := insertDiscoveredAsset(t, orgID, connectorGID, accountGID, "db", &kind, &west)
	otherRegion := insertDiscoveredAsset(t, orgID, connectorGID, accountGID, "edge", &kind, &east)
	otherAccount := insertDiscoveredAsset(t, orgID, connectorGID, otherAccountGID, "other", &kind, &west)
	manual := addManualAsset(t, mc, orgID.String())
	setAssetRegion(t, manual, west)

	assert.Equal(t, 2, setRegionStatus(t, mc, "deactivateAssetRegion", orgID.String(), accountID, west))
	assert.Equal(t, "DEACTIVATED", assetStatus(t, mc, first))
	assert.Equal(t, "DEACTIVATED", assetStatus(t, mc, second))
	assert.Equal(t, "ACTIVE", assetStatus(t, mc, otherRegion))
	assert.Equal(t, "ACTIVE", assetStatus(t, mc, otherAccount))
	assert.Equal(t, "ACTIVE", assetStatus(t, mc, manual))

	assert.Equal(t, 0, setRegionStatus(t, mc, "deactivateAssetRegion", orgID.String(), accountID, west))

	assert.Equal(t, 2, setRegionStatus(t, mc, "restoreAssetRegion", orgID.String(), accountID, west))
	assert.Equal(t, "ACTIVE", assetStatus(t, mc, first))
	assert.Equal(t, "ACTIVE", assetStatus(t, mc, second))
	assert.Equal(t, "ACTIVE", assetStatus(t, mc, otherRegion))
	assert.Equal(t, "ACTIVE", assetStatus(t, mc, otherAccount))
	assert.Equal(t, "ACTIVE", assetStatus(t, mc, manual))
}

func addManualAsset(t *testing.T, mc *testutil.MCPClient, organizationID string) string {
	t.Helper()

	var result struct {
		Asset struct {
			ID string `json:"id"`
		} `json:"asset"`
	}
	mc.CallToolInto("addAsset", map[string]any{
		"organization_id": organizationID,
		"name":            factory.SafeName("Laptop"),
		"amount":          1,
		"asset_type":      "PHYSICAL",
	}, &result)
	require.NotEmpty(t, result.Asset.ID)

	return result.Asset.ID
}

func setRegionStatus(
	t *testing.T,
	mc *testutil.MCPClient,
	tool string,
	organizationID string,
	accountID string,
	region string,
) int {
	t.Helper()

	var result struct {
		UpdatedCount int `json:"updated_count"`
	}
	mc.CallToolInto(tool, map[string]any{
		"organization_id":      organizationID,
		"connector_account_id": accountID,
		"region":               region,
	}, &result)

	return result.UpdatedCount
}

func assetStatus(t *testing.T, mc *testutil.MCPClient, assetID string) string {
	t.Helper()

	var result struct {
		Asset struct {
			Status string `json:"status"`
		} `json:"asset"`
	}
	mc.CallToolInto("getAsset", map[string]any{"id": assetID}, &result)

	return result.Asset.Status
}

func insertDiscoveredAsset(
	t *testing.T,
	orgID gid.GID,
	connectorID gid.GID,
	accountID gid.GID,
	name string,
	kind *string,
	region *string,
) string {
	t.Helper()

	now := time.Now().UTC()
	assetID := gid.New(orgID.TenantID(), coredata.AssetEntityType)
	externalID := "i-" + assetID.String()
	schemaVersion := 1
	row := &coredata.Asset{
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
		Status:             coredata.AssetStatusActive,
		ConnectorID:        &connectorID,
		ConnectorAccountID: &accountID,
		CreatedAt:          now,
		UpdatedAt:          now,
	}
	scope := coredata.NewScope(orgID.TenantID(), gid.Nil)

	err := test.PGClient(t).WithTx(t.Context(), func(ctx context.Context, tx pg.Tx) error {
		return row.Insert(ctx, tx, scope)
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

func retireConnectorAccountNameSync(t *testing.T, accountID string) {
	t.Helper()

	err := test.PGClient(t).WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		_, err := conn.Exec(
			ctx,
			`UPDATE connector_accounts SET name_synced_at = now() WHERE id = $1`,
			accountID,
		)

		return err
	})
	require.NoError(t, err)
}
