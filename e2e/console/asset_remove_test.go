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
	"go.probo.inc/probo/pkg/gid"
)

const removeAssetMutation = `
	mutation($input: RemoveAssetInput!) {
		removeAsset(input: $input) {
			removedAssetId
		}
	}
`

const assetNodeQuery = `
	query($id: ID!) {
		node(id: $id) {
			__typename
			... on Asset { id name status }
		}
	}
`

func TestAsset_RemoveManual(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	assetID := createNamedAsset(t, owner, "Asset to remove")

	var removed struct {
		RemoveAsset struct {
			RemovedAssetID string `json:"removedAssetId"`
		} `json:"removeAsset"`
	}

	err := owner.Execute(removeAssetMutation, map[string]any{
		"input": map[string]any{"assetId": assetID},
	}, &removed)
	require.NoError(t, err)
	assert.Equal(t, assetID, removed.RemoveAsset.RemovedAssetID)

	err = owner.Execute(assetNodeQuery, map[string]any{"id": assetID}, &struct{}{})
	testutil.RequireErrorCode(t, err, "NOT_FOUND")

	err = owner.Execute(removeAssetMutation, map[string]any{
		"input": map[string]any{"assetId": assetID},
	}, &removed)
	require.NoError(t, err)
	assert.Equal(t, assetID, removed.RemoveAsset.RemovedAssetID)
}

func TestAsset_RemoveDiscovered(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	assetID := createNamedAsset(t, owner, "Discovered asset")
	markAssetDiscovered(t, assetID)

	err := owner.Execute(removeAssetMutation, map[string]any{
		"input": map[string]any{"assetId": assetID},
	}, &struct{}{})
	testutil.RequireErrorCode(t, err, "INVALID")

	var node struct {
		Node struct {
			Typename string `json:"__typename"`
			ID       string `json:"id"`
			Name     string `json:"name"`
			Status   string `json:"status"`
		} `json:"node"`
	}

	err = owner.Execute(assetNodeQuery, map[string]any{"id": assetID}, &node)
	require.NoError(t, err)
	assert.Equal(t, "Asset", node.Node.Typename)
	assert.Equal(t, assetID, node.Node.ID)
	assert.Equal(t, "ACTIVE", node.Node.Status)

	const deactivateQuery = `
		mutation($input: DeleteAssetInput!) {
			deleteAsset(input: $input) { deletedAssetId }
		}
	`

	var deactivated struct {
		DeleteAsset struct {
			DeletedAssetID string `json:"deletedAssetId"`
		} `json:"deleteAsset"`
	}

	err = owner.Execute(deactivateQuery, map[string]any{
		"input": map[string]any{"assetId": assetID},
	}, &deactivated)
	require.NoError(t, err)
	assert.Equal(t, assetID, deactivated.DeleteAsset.DeletedAssetID)

	err = owner.Execute(assetNodeQuery, map[string]any{"id": assetID}, &node)
	require.NoError(t, err)
	assert.Equal(t, "DEACTIVATED", node.Node.Status)
}

func TestAsset_RemoveRequiresDeletePermission(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	viewer := testutil.NewClientInOrg(t, testutil.RoleViewer, owner)
	assetID := createNamedAsset(t, owner, "Asset a viewer cannot remove")

	err := viewer.Execute(removeAssetMutation, map[string]any{
		"input": map[string]any{"assetId": assetID},
	}, &struct{}{})
	testutil.RequireErrorCode(t, err, "FORBIDDEN")

	var node struct {
		Node struct {
			ID string `json:"id"`
		} `json:"node"`
	}

	err = owner.Execute(assetNodeQuery, map[string]any{"id": assetID}, &node)
	require.NoError(t, err)
	assert.Equal(t, assetID, node.Node.ID)
}

func createNamedAsset(t *testing.T, owner *testutil.Client, name string) string {
	t.Helper()

	profileID := factory.CreateUser(owner)

	const createQuery = `
		mutation($input: CreateAssetInput!) {
			createAsset(input: $input) {
				assetEdge { node { id } }
			}
		}
	`

	var created struct {
		CreateAsset struct {
			AssetEdge struct {
				Node struct {
					ID string `json:"id"`
				} `json:"node"`
			} `json:"assetEdge"`
		} `json:"createAsset"`
	}

	err := owner.Execute(createQuery, map[string]any{
		"input": map[string]any{
			"organizationId":  owner.GetOrganizationID().String(),
			"name":            name,
			"amount":          1,
			"ownerId":         profileID,
			"assetType":       "VIRTUAL",
			"dataTypesStored": "None",
		},
	}, &created)
	require.NoError(t, err)

	return created.CreateAsset.AssetEdge.Node.ID
}

func markAssetDiscovered(t *testing.T, assetID string) {
	t.Helper()

	id, err := gid.ParseGID(assetID)
	require.NoError(t, err)

	err = test.PGClient(t).WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		_, err := conn.Exec(
			ctx,
			`UPDATE assets SET kind = 'ec2', external_id = 'i-discovered' WHERE id = $1`,
			id,
		)

		return err
	})
	require.NoError(t, err)
}
