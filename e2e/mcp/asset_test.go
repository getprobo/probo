// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

func TestMCP_Asset_CRUD(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	mc := testutil.NewMCPClient(t, owner)
	orgID := owner.GetOrganizationID().String()
	profileID := factory.CreateUser(owner)

	// Create
	var addResult struct {
		Asset struct {
			ID        string `json:"id"`
			Name      string `json:"name"`
			AssetType string `json:"asset_type"`
		} `json:"asset"`
	}
	mc.CallToolInto("addAsset", map[string]any{
		"organization_id":   orgID,
		"name":              factory.SafeName("Asset"),
		"amount":            5,
		"owner_id":          profileID,
		"asset_type":        "VIRTUAL",
		"data_types_stored": "PII",
	}, &addResult)
	require.NotEmpty(t, addResult.Asset.ID)
	createdName := addResult.Asset.Name
	assert.Equal(t, "VIRTUAL", addResult.Asset.AssetType)

	// Get
	var getResult struct {
		Asset struct {
			ID string `json:"id"`
		} `json:"asset"`
	}
	mc.CallToolInto("getAsset", map[string]any{
		"id": addResult.Asset.ID,
	}, &getResult)
	assert.Equal(t, addResult.Asset.ID, getResult.Asset.ID)

	// Update
	var updateResult struct {
		Asset struct {
			ID          string  `json:"id"`
			Name        string  `json:"name"`
			DisplayName *string `json:"display_name"`
		} `json:"asset"`
	}
	mc.CallToolInto("updateAsset", map[string]any{
		"id":   addResult.Asset.ID,
		"name": "Updated Asset",
	}, &updateResult)
	assert.Equal(t, createdName, updateResult.Asset.Name)
	require.NotNil(t, updateResult.Asset.DisplayName)
	assert.Equal(t, "Updated Asset", *updateResult.Asset.DisplayName)

	// List
	var listResult struct {
		Assets []struct {
			ID string `json:"id"`
		} `json:"assets"`
	}
	mc.CallToolInto("listAssets", map[string]any{
		"organization_id": orgID,
	}, &listResult)
	assert.NotEmpty(t, listResult.Assets)

	// Delete
	var deleteResult struct {
		DeletedAssetID string `json:"deleted_asset_id"`
	}
	mc.CallToolInto("deleteAsset", map[string]any{
		"id": addResult.Asset.ID,
	}, &deleteResult)
	assert.Equal(t, addResult.Asset.ID, deleteResult.DeletedAssetID)

	// Deleting deactivates the asset: it stays loadable but leaves the list.
	var deactivatedResult struct {
		Asset struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"asset"`
	}
	mc.CallToolInto("getAsset", map[string]any{
		"id": addResult.Asset.ID,
	}, &deactivatedResult)
	assert.Equal(t, addResult.Asset.ID, deactivatedResult.Asset.ID)
	assert.Equal(t, "DEACTIVATED", deactivatedResult.Asset.Status)

	listResult.Assets = nil
	mc.CallToolInto("listAssets", map[string]any{
		"organization_id": orgID,
	}, &listResult)
	assert.Empty(t, listResult.Assets)
}

func TestMCP_Asset_PermissionDenied(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID().String()
	viewer := testutil.NewClientInOrg(t, testutil.RoleViewer, owner)
	viewerMC := testutil.NewMCPClient(t, viewer)

	msg := viewerMC.CallToolExpectToolError("addAsset", map[string]any{
		"organization_id":   orgID,
		"name":              factory.SafeName("Asset"),
		"amount":            1,
		"owner_id":          factory.CreateUser(owner),
		"asset_type":        "VIRTUAL",
		"data_types_stored": "PII",
	})
	assert.Contains(t, msg, "permission denied")
}
