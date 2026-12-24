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

package mcp_v1

import (
	"context"

	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/iam"
	"go.probo.inc/probo/pkg/server/api/mcp/mcpx"
)

// setAssetRegionStatusTool lives outside schema.resolvers.go. mcpgen
// comments out every Resolver method in that file that the spec does not name.
func (r *Resolver) setAssetRegionStatusTool(
	ctx context.Context,
	organizationID gid.GID,
	accountID gid.GID,
	region string,
	status coredata.AssetStatus,
	action iam.Action,
) (int, error) {
	scope, err := r.Authorize(ctx, organizationID, action)
	if err != nil {
		return 0, err
	}

	updated, err := r.proboSvc.Assets.SetDiscoveredRegionStatus(
		ctx,
		scope,
		organizationID,
		accountID,
		region,
		status,
		callerIdentityID(ctx),
	)
	if err != nil {
		return 0, mcpx.MapError(ctx, r.logger, "cannot update asset region", err)
	}

	return updated, nil
}
