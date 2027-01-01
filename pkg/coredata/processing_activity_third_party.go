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

package coredata

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/gid"
)

type (
	ProcessingActivityThirdParty struct {
		ProcessingActivityID gid.GID      `db:"processing_activity_id"`
		ThirdPartyID         gid.GID      `db:"third_party_id"`
		TenantID             gid.TenantID `db:"tenant_id"`
		CreatedAt            time.Time    `db:"created_at"`
	}

	ProcessingActivityThirdParties []*ProcessingActivityThirdParty
)

func (pav ProcessingActivityThirdParties) Merge(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	processingActivityID gid.GID,
	organizationID gid.GID,
	thirdPartyIDs []gid.GID,
) error {
	q := `
WITH third_party_ids AS (
	SELECT
		unnest(@third_party_ids::text[]) AS third_party_id,
		@tenant_id AS tenant_id,
		@processing_activity_id AS processing_activity_id,
		@organization_id AS organization_id,
		@created_at::timestamptz AS created_at
)
MERGE INTO processing_activity_third_parties AS tgt
USING third_party_ids AS src
ON tgt.tenant_id = src.tenant_id
	AND tgt.processing_activity_id = src.processing_activity_id
	AND tgt.third_party_id = src.third_party_id
WHEN NOT MATCHED
	THEN INSERT (tenant_id, processing_activity_id, third_party_id, organization_id, created_at)
		VALUES (src.tenant_id, src.processing_activity_id, src.third_party_id, src.organization_id, src.created_at)
	WHEN NOT MATCHED BY SOURCE
		AND tgt.tenant_id = @tenant_id AND tgt.processing_activity_id = @processing_activity_id
		THEN DELETE
	`

	args := pgx.StrictNamedArgs{
		"tenant_id":              scope.GetTenantID(),
		"processing_activity_id": processingActivityID,
		"organization_id":        organizationID,
		"created_at":             time.Now(),
		"third_party_ids":        thirdPartyIDs,
	}

	_, err := execRecorded(ctx, conn, scope, "processing_activity_third_parties", q, args)
	if err != nil {
		return fmt.Errorf("cannot merge processing activity thirdParties: %w", err)
	}

	return nil
}

func (pav ProcessingActivityThirdParties) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	processingActivityID gid.GID,
	organizationID gid.GID,
	thirdPartyIDs []gid.GID,
) error {
	q := `
WITH third_party_ids AS (
	SELECT unnest(@third_party_ids::text[]) AS third_party_id
)
INSERT INTO processing_activity_third_parties (tenant_id, processing_activity_id, third_party_id, organization_id, created_at)
SELECT
	@tenant_id AS tenant_id,
	@processing_activity_id AS processing_activity_id,
	third_party_id,
	@organization_id AS organization_id,
	@created_at AS created_at
FROM third_party_ids
`

	args := pgx.StrictNamedArgs{
		"tenant_id":              scope.GetTenantID(),
		"processing_activity_id": processingActivityID,
		"organization_id":        organizationID,
		"created_at":             time.Now(),
		"third_party_ids":        thirdPartyIDs,
	}

	_, err := execRecorded(ctx, conn, scope, "processing_activity_third_parties", q, args)
	if err != nil {
		return fmt.Errorf("cannot insert processing activity thirdParties: %w", err)
	}

	return nil
}
