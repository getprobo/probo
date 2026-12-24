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

package types

import (
	"time"

	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
)

type (
	AssetOrderBy OrderBy[coredata.AssetOrderField]

	AssetConnection struct {
		TotalCount int
		Edges      []*AssetEdge
		PageInfo   PageInfo

		Resolver any
		ParentID gid.GID

		// InventoryStatus selects the inventory count. Empty keeps the
		// manual active count used by the existing assets field.
		InventoryStatus   coredata.AssetStatus
		IncludeDiscovered bool
		InventoryFilter   *coredata.InventoryAssetFilter
	}
)

func NewAssetConnection(
	p *page.Page[*coredata.Asset, coredata.AssetOrderField],
	resolver any,
	parentID gid.GID,
) *AssetConnection {
	edges := make([]*AssetEdge, len(p.Data))
	for i, asset := range p.Data {
		edges[i] = NewAssetEdge(asset, p.Cursor.OrderBy.Field)
	}

	return &AssetConnection{
		Edges:    edges,
		PageInfo: *NewPageInfo(p),

		Resolver: resolver,
		ParentID: parentID,
	}
}

func NewInventoryAssetConnection(
	p *page.Page[*coredata.Asset, coredata.AssetOrderField],
	resolver any,
	parentID gid.GID,
	status coredata.AssetStatus,
	includeDiscovered bool,
	filter *coredata.InventoryAssetFilter,
) *AssetConnection {
	connection := NewAssetConnection(p, resolver, parentID)
	connection.InventoryStatus = status
	connection.IncludeDiscovered = includeDiscovered
	connection.InventoryFilter = filter

	return connection
}

type InventoryAssetProvider struct {
	Provider    coredata.ConnectorProvider
	DisplayName string
}

// InventoryAssetSync is the rollup the assets list shows. At is the time
// the tooltip formats: creation time while queued or running, update time
// once the sync has finished.
type InventoryAssetSync struct {
	Status coredata.AssetSyncStatus
	At     time.Time
}

func NewAssetEdge(asset *coredata.Asset, orderField coredata.AssetOrderField) *AssetEdge {
	return &AssetEdge{
		Node:   NewAsset(asset),
		Cursor: asset.CursorKey(orderField),
	}
}

func NewAsset(asset *coredata.Asset) *Asset {
	node := &Asset{
		ID:              asset.ID,
		Name:            asset.Name,
		DisplayName:     asset.DisplayName,
		Amount:          asset.Amount,
		AssetType:       asset.AssetType,
		DataTypesStored: asset.DataTypesStored,
		Kind:            asset.Kind,
		ExternalID:      asset.ExternalID,
		Region:          asset.Region,
		Configuration:   rawJSONText(asset.Configuration),
		SchemaVersion:   asset.SchemaVersion,
		LastSeenAt:      asset.LastSeenAt,
		Status:          asset.Status,
		Organization:    &Organization{ID: asset.OrganizationID},
		CreatedAt:       asset.CreatedAt,
		UpdatedAt:       asset.UpdatedAt,
	}

	if asset.OwnerID != nil {
		node.Owner = &Profile{ID: *asset.OwnerID}
	}

	if asset.ConnectorID != nil {
		node.Connector = &Connector{ID: *asset.ConnectorID}
	}

	if asset.ConnectorAccountID != nil {
		node.ConnectorAccount = &ConnectorAccount{ID: *asset.ConnectorAccountID}
	}

	node.AcknowledgedAt = asset.AcknowledgedAt

	if asset.AcknowledgedByProfileID != nil {
		node.AcknowledgedBy = &Profile{ID: *asset.AcknowledgedByProfileID}
	}

	return node
}
