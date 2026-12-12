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

	"github.com/stretchr/testify/assert"
	"go.probo.inc/probo/e2e/internal/testutil"
)

func TestAsset_InventoryTagSearch(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	laptopID := createManualAsset(t, owner, "Office laptop")
	serverID := createManualAsset(t, owner, "Cloud server")
	printerID := createManualAsset(t, owner, "Floor printer")
	bucketID := createManualAsset(t, owner, "Log bucket")
	namedTypeID := createManualAsset(t, owner, "type:document")

	productionID := createTag(t, owner, "InventoryProduction")
	complianceID := createTag(t, owner, "InventoryCompliance")
	euID := createTag(t, owner, "Inventory EU")
	awsID := createTag(t, owner, "aws/Environment:prod")

	attachTag(t, owner, laptopID, productionID)
	attachTag(t, owner, laptopID, complianceID)
	attachTag(t, owner, serverID, productionID)
	attachTag(t, owner, printerID, euID)
	attachTag(t, owner, bucketID, awsID)

	production := loadFilteredInventoryLists(t, owner, "tag:InventoryProduction")
	assert.ElementsMatch(t, []string{laptopID, serverID}, idsOf(production.Node.InventoryAssets.Edges))
	assert.Empty(t, production.Node.DeactivatedAssets.Edges)
	assert.Equal(t, 2, production.Node.InventoryAssets.TotalCount)

	both := loadFilteredInventoryLists(t, owner, "tag:InventoryProduction tag:InventoryCompliance")
	assert.ElementsMatch(t, []string{laptopID}, idsOf(both.Node.InventoryAssets.Edges))

	repeated := loadFilteredInventoryLists(t, owner, "tag:InventoryProduction tag:InventoryProduction")
	assert.ElementsMatch(t, []string{laptopID, serverID}, idsOf(repeated.Node.InventoryAssets.Edges))

	named := loadFilteredInventoryLists(t, owner, "Office tag:InventoryProduction")
	assert.ElementsMatch(t, []string{laptopID}, idsOf(named.Node.InventoryAssets.Edges))

	wrongCase := loadFilteredInventoryLists(t, owner, "tag:inventoryproduction")
	assert.Empty(t, wrongCase.Node.InventoryAssets.Edges)

	eu := loadFilteredInventoryLists(t, owner, `tag:"Inventory EU"`)
	assert.ElementsMatch(t, []string{printerID}, idsOf(eu.Node.InventoryAssets.Edges))

	aws := loadFilteredInventoryLists(t, owner, `tag:"aws/Environment:prod"`)
	assert.ElementsMatch(t, []string{bucketID}, idsOf(aws.Node.InventoryAssets.Edges))

	awsUnquoted := loadFilteredInventoryLists(t, owner, "tag:aws/Environment:prod")
	assert.ElementsMatch(t, []string{bucketID}, idsOf(awsUnquoted.Node.InventoryAssets.Edges))

	assetsOnly := loadFilteredInventoryLists(t, owner, "tag:InventoryProduction type:asset")
	assert.ElementsMatch(t, []string{laptopID, serverID}, idsOf(assetsOnly.Node.InventoryAssets.Edges))

	assetsOrDocuments := loadFilteredInventoryLists(t, owner, "tag:InventoryProduction type:asset type:document")
	assert.ElementsMatch(t, []string{laptopID, serverID}, idsOf(assetsOrDocuments.Node.InventoryAssets.Edges))

	documentsOnly := loadFilteredInventoryLists(t, owner, "tag:InventoryProduction type:document")
	assert.Empty(t, documentsOnly.Node.InventoryAssets.Edges)

	literalType := loadFilteredInventoryLists(t, owner, "type:document")
	assert.ElementsMatch(t, []string{namedTypeID}, idsOf(literalType.Node.InventoryAssets.Edges))

	missing := loadFilteredInventoryLists(t, owner, "tag:MissingInventory")
	assert.Empty(t, missing.Node.InventoryAssets.Edges)

	rejected := loadFilteredInventoryLists(t, owner, "tag:")
	assert.Empty(t, rejected.Node.InventoryAssets.Edges)
	assert.Equal(t, 0, rejected.Node.InventoryAssets.TotalCount)

	unknownQualifier := loadFilteredInventoryLists(t, owner, "tag:InventoryProduction status:open")
	assert.Empty(t, unknownQualifier.Node.InventoryAssets.Edges)

	other := testutil.NewClient(t, testutil.RoleOwner)
	createTag(t, other, "InventoryProduction")
	otherLists := loadFilteredInventoryLists(t, other, "tag:InventoryProduction")
	assert.Empty(t, otherLists.Node.InventoryAssets.Edges)

	deactivateManualAsset(t, owner, serverID)

	afterDeactivate := loadFilteredInventoryLists(t, owner, "tag:InventoryProduction")
	assert.ElementsMatch(t, []string{laptopID}, idsOf(afterDeactivate.Node.InventoryAssets.Edges))
	assert.ElementsMatch(t, []string{serverID}, idsOf(afterDeactivate.Node.DeactivatedAssets.Edges))

	byName := loadFilteredInventoryLists(t, owner, "server")
	assert.Empty(t, byName.Node.InventoryAssets.Edges)
	assert.ElementsMatch(t, []string{serverID}, idsOf(byName.Node.DeactivatedAssets.Edges))
}
