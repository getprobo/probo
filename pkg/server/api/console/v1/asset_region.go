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

package console_v1

import (
	"context"

	"go.probo.inc/probo/pkg/asset"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/server/api/console/v1/types"
	"go.probo.inc/probo/pkg/server/gqlx"
)

// setAssetRegionStatus lives outside the generated resolver files. gqlgen
// comments out every function in those files that is not a resolver.
func (r *mutationResolver) setAssetRegionStatus(
	ctx context.Context,
	input types.SetAssetRegionStatusInput,
	status coredata.AssetStatus,
	action string,
) (*types.SetAssetRegionStatusPayload, error) {
	scope, err := r.authorize(ctx, input.OrganizationID, action)
	if err != nil {
		return nil, err
	}

	updated, err := r.probo.Assets.SetDiscoveredRegionStatus(
		ctx,
		scope,
		input.OrganizationID,
		input.ConnectorAccountID,
		input.Region,
		status,
		callerIdentityID(ctx),
	)
	if err != nil {
		return nil, gqlx.MapError(ctx, r.logger, "cannot update asset region", err)
	}

	return &types.SetAssetRegionStatusPayload{UpdatedCount: updated}, nil
}

func assetRegionKinds(kinds []asset.DiscoveredRegionKind) []*types.AssetRegionKindCount {
	counts := make([]*types.AssetRegionKindCount, len(kinds))
	for i, kind := range kinds {
		counts[i] = &types.AssetRegionKindCount{
			Kind:  kind.Kind,
			Count: kind.Count,
		}
	}

	return counts
}
