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
	"fmt"

	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/richtext/mention"
)

var errMentionedProfileNotMember = fmt.Errorf("mentioned profile is not a member of the organization")

func omittableContentJSON(content **string) *string {
	if content == nil {
		return nil
	}

	return *content
}

func (r *Resolver) validateTaskMentions(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
	content *string,
) error {
	if content == nil {
		return nil
	}

	ids, err := mention.ProfileIDs(*content)
	if err != nil {
		r.logger.ErrorCtx(ctx, "cannot collect task mentions", log.Error(err))

		return fmt.Errorf("internal server error")
	}

	if len(ids) == 0 {
		return nil
	}

	profiles, err := r.iamSvc.OrganizationService.GetProfilesByIDs(ctx, scope, ids...)
	if err != nil {
		r.logger.ErrorCtx(ctx, "cannot load mentioned profiles", log.Error(err))

		return fmt.Errorf("internal server error")
	}

	if len(profiles) != len(ids) {
		return errMentionedProfileNotMember
	}

	for _, profile := range profiles {
		if profile.OrganizationID != organizationID {
			return errMentionedProfileNotMember
		}
	}

	return nil
}
