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

package coredata_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/internal/test"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/crypto/cipher"
	"go.probo.inc/probo/pkg/gid"
)

func TestAssetRegionCounts_LoadByOrganizationID(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	client := test.PGClient(t)
	scope, organizationID := seedConnectorOrg(t, ctx, client)

	var key cipher.EncryptionKey

	connectorID, err := insertConnector(
		ctx,
		client,
		scope,
		organizationID,
		coredata.ConnectorProviderAWS,
		key,
	)
	require.NoError(t, err)

	accountA, err := insertConnectorAccount(
		ctx,
		client,
		scope,
		organizationID,
		connectorID,
		"111111111111",
		"Account A",
	)
	require.NoError(t, err)

	accountB, err := insertConnectorAccount(
		ctx,
		client,
		scope,
		organizationID,
		connectorID,
		"222222222222",
		"Account B",
	)
	require.NoError(t, err)

	region := "eu-west-3"
	blank := "  "
	vpc := "aws.ec2.vpc"
	subnet := "aws.ec2.subnet"
	instance := "aws.ec2.instance"

	insertCountedAsset(t, client, scope, organizationID, &connectorID, &accountA.ID, &region, &vpc, coredata.AssetStatusActive, "vpc")
	insertCountedAsset(t, client, scope, organizationID, &connectorID, &accountA.ID, &region, &subnet, coredata.AssetStatusDeactivated, "subnet")
	insertCountedAsset(t, client, scope, organizationID, &connectorID, &accountB.ID, &region, &instance, coredata.AssetStatusActive, "other account")
	insertCountedAsset(t, client, scope, organizationID, nil, nil, &region, nil, coredata.AssetStatusActive, "manual")
	insertCountedAsset(t, client, scope, organizationID, &connectorID, &accountA.ID, &blank, &instance, coredata.AssetStatusActive, "blank region")
	insertCountedAsset(t, client, scope, organizationID, &connectorID, &accountA.ID, nil, &instance, coredata.AssetStatusActive, "nil region")

	var counts coredata.AssetRegionCounts

	require.NoError(t, client.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		return counts.LoadByOrganizationID(ctx, conn, scope, organizationID)
	}))

	type row struct {
		account gid.GID
		region  string
		status  coredata.AssetStatus
		kind    string
		count   int
	}

	got := make([]row, 0, len(counts))
	for _, count := range counts {
		got = append(got, row{
			account: count.ConnectorAccountID,
			region:  count.Region,
			status:  count.Status,
			kind:    count.Kind,
			count:   count.Count,
		})
	}

	assert.ElementsMatch(t, []row{
		{account: accountA.ID, region: region, status: coredata.AssetStatusActive, kind: vpc, count: 1},
		{account: accountA.ID, region: region, status: coredata.AssetStatusDeactivated, kind: subnet, count: 1},
		{account: accountB.ID, region: region, status: coredata.AssetStatusActive, kind: instance, count: 1},
	}, got)
}

func insertCountedAsset(
	t *testing.T,
	client *pg.Client,
	scope coredata.Scoper,
	organizationID gid.GID,
	connectorID *gid.GID,
	accountID *gid.GID,
	region *string,
	kind *string,
	status coredata.AssetStatus,
	name string,
) {
	t.Helper()

	now := time.Now().UTC()
	assetID := gid.New(scope.GetTenantID(), coredata.AssetEntityType)
	asset := &coredata.Asset{
		ID:                 assetID,
		Name:               name,
		Amount:             1,
		OrganizationID:     organizationID,
		AssetType:          coredata.AssetTypeVirtual,
		Kind:               kind,
		Region:             region,
		Configuration:      json.RawMessage(`{}`),
		Status:             status,
		ConnectorID:        connectorID,
		ConnectorAccountID: accountID,
		CreatedAt:          now,
		UpdatedAt:          now,
	}

	if connectorID != nil {
		externalID := "ext-" + assetID.String()
		asset.ExternalID = &externalID
	}

	require.NoError(t, client.WithTx(t.Context(), func(ctx context.Context, tx pg.Tx) error {
		return asset.Insert(ctx, tx, scope)
	}))
}
