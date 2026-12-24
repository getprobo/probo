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

package console_v1

import (
	"context"
	"strings"

	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
	"go.probo.inc/probo/pkg/probo"
	"go.probo.inc/probo/pkg/server/api/console/v1/types"
	"go.probo.inc/probo/pkg/server/gqlx"
	"go.probo.inc/probo/pkg/tag"
)

func (r *organizationResolver) listInventoryAssets(
	ctx context.Context,
	obj *types.Organization,
	status coredata.AssetStatus,
	first *int,
	after *page.CursorKey,
	last *int,
	before *page.CursorKey,
	orderBy *types.AssetOrderBy,
	filter *types.InventoryAssetFilter,
) (*types.AssetConnection, error) {
	scope, err := r.authorize(ctx, obj.ID, probo.ActionAssetList)
	if err != nil {
		return nil, err
	}

	organization, err := r.probo.Organizations.Get(ctx, scope, obj.ID)
	if err != nil {
		return nil, gqlx.MapError(ctx, r.logger, "cannot get organization", err)
	}

	pageOrderBy := page.OrderBy[coredata.AssetOrderField]{
		Field:     coredata.AssetOrderFieldLastSeenAt,
		Direction: page.OrderDirectionDesc,
	}

	if orderBy != nil {
		pageOrderBy = page.OrderBy[coredata.AssetOrderField]{
			Field:     orderBy.Field,
			Direction: orderBy.Direction,
		}
	}

	cursor := types.NewCursor(first, after, last, before, pageOrderBy)

	inventoryFilter, err := r.inventoryAssetFilter(ctx, scope, obj.ID, filter)
	if err != nil {
		r.logger.ErrorCtx(ctx, "cannot build inventory asset filter", log.Error(err))

		return nil, gqlx.Internal(ctx)
	}

	assets, err := r.probo.Assets.ListInventoryForOrganizationID(
		ctx,
		scope,
		obj.ID,
		status,
		organization.AssetInventoryEnabled,
		inventoryFilter,
		cursor,
	)
	if err != nil {
		r.logger.ErrorCtx(ctx, "cannot list inventory assets", log.Error(err))

		return nil, gqlx.Internal(ctx)
	}

	return types.NewInventoryAssetConnection(
		assets,
		r,
		obj.ID,
		status,
		organization.AssetInventoryEnabled,
		inventoryFilter,
	), nil
}

func (r *organizationResolver) inventoryAssetFilter(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
	filter *types.InventoryAssetFilter,
) (*coredata.InventoryAssetFilter, error) {
	built := inventoryAssetFilter(filter)
	if filter == nil || filter.RecentlyDiscovered == nil || !*filter.RecentlyDiscovered {
		return built, nil
	}

	since, err := r.probo.Assets.LastSuccessfulAssetSyncStartedAt(ctx, scope, organizationID)
	if err != nil {
		return nil, err
	}

	return built.WithRecentlyDiscovered(since), nil
}

func inventoryAssetFilter(filter *types.InventoryAssetFilter) *coredata.InventoryAssetFilter {
	if filter == nil {
		return coredata.NewInventoryAssetFilter(nil, nil, nil, nil)
	}

	parsed := tag.InventoryAssetQuery{}
	if filter.Query != nil {
		parsed = tag.ParseInventoryAssetQuery(*filter.Query)
	}

	return coredata.NewInventoryAssetFilter(
		parsed.Text,
		inventoryProviders(filter.Providers),
		inventoryKinds(filter.Kinds),
		filter.OwnerID,
	).WithTagQuery(parsed.TagNames, parsed.Exclude)
}

func inventoryProviders(providers []coredata.ConnectorProvider) []coredata.ConnectorProvider {
	if len(providers) == 0 {
		return nil
	}

	seen := make(map[coredata.ConnectorProvider]struct{}, len(providers))
	cleaned := make([]coredata.ConnectorProvider, 0, len(providers))

	for _, provider := range providers {
		if !provider.IsValid() {
			continue
		}

		if _, ok := seen[provider]; ok {
			continue
		}

		seen[provider] = struct{}{}

		cleaned = append(cleaned, provider)
	}

	if len(cleaned) == 0 {
		return nil
	}

	return cleaned
}

func inventoryKinds(kinds []string) []string {
	if len(kinds) == 0 {
		return nil
	}

	seen := make(map[string]struct{}, len(kinds))
	cleaned := make([]string, 0, len(kinds))

	for _, kind := range kinds {
		kind = strings.TrimSpace(kind)

		if kind == "" {
			continue
		}

		if _, ok := seen[kind]; ok {
			continue
		}

		seen[kind] = struct{}{}

		cleaned = append(cleaned, kind)
	}

	if len(cleaned) == 0 {
		return nil
	}

	return cleaned
}
