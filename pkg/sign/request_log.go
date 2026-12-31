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

package sign

import (
	"context"
	"fmt"
	"time"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

// RecordRejectedRequest persists a rejected API request for health metrics.
func (s *Service) RecordRejectedRequest(
	ctx context.Context,
	resourceIDStr string,
	route string,
	method string,
	statusCode int,
	errCode string,
	requestID string,
) {
	if resourceIDStr == "" {
		return
	}

	id, err := gid.ParseGID(resourceIDStr)
	if err != nil {
		return
	}

	_ = s.pg.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		scope := coredata.NewScopeFromObjectID(id)

		var (
			orgID gid.GID
			cfgID *gid.GID
		)

		switch id.EntityType() {
		case coredata.AgreementEntityType:
			var cfg coredata.Agreement
			if err := cfg.LoadByID(ctx, tx, scope, id); err != nil {
				return nil
			}

			orgID = cfg.OrganizationID
			cfgID = &cfg.ID
		case coredata.AgreementAcceptanceEntityType:
			var acceptance coredata.AgreementAcceptance
			if err := acceptance.LoadByID(ctx, tx, scope, id); err != nil {
				return nil
			}

			orgID = acceptance.OrganizationID
			cfgID = &acceptance.AgreementID
		default:
			return nil
		}

		entry := &coredata.SignRequestLog{
			ID:             gid.New(scope.GetTenantID(), coredata.SignRequestLogEntityType),
			OrganizationID: orgID,
			AgreementID:    cfgID,
			RequestPath:    route,
			Method:         method,
			StatusCode:     statusCode,
			ErrorCode:      errCode,
			RequestID:      requestID,
			OccurredAt:     time.Now(),
		}

		if err := entry.Insert(ctx, tx, scope); err != nil {
			return fmt.Errorf("cannot insert API request log: %w", err)
		}

		return nil
	})
}
