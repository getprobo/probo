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
	"go.probo.inc/probo/pkg/server/api/mcp/v1/types"
	"go.probo.inc/probo/pkg/tag"
)

func (r *Resolver) authorizeAppliedTagChanges(
	ctx context.Context,
	input *types.ApplyTagChangesInput,
) (*coredata.Scope, error) {
	var (
		scope *coredata.Scope
		err   error
	)

	if len(input.DetachTagIds) > 0 {
		scope, err = r.Authorize(ctx, input.ResourceID, tag.ActionAssignmentDetach)
		if err != nil {
			return nil, err
		}
	}

	if len(input.AttachTagIds) > 0 || len(input.CreateNames) > 0 {
		scope, err = r.Authorize(ctx, input.ResourceID, tag.ActionAssignmentAttach)
		if err != nil {
			return nil, err
		}
	}

	if len(input.CreateNames) > 0 {
		if _, err = r.Authorize(ctx, input.OrganizationID, tag.ActionCreate); err != nil {
			return nil, err
		}
	}

	return scope, nil
}
