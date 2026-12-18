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

package coredata

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"time"

	"github.com/jackc/pgx/v5"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/iam/policy"
	"go.probo.inc/probo/pkg/page"
)

type (
	AccessInventorySnapshotPrincipal struct {
		ID                   gid.GID                      `db:"id"`
		OrganizationID       gid.GID                      `db:"organization_id"`
		SnapshotID           gid.GID                      `db:"snapshot_id"`
		SourcePrincipalID    gid.GID                      `db:"source_principal_id"`
		AccessReviewSourceID gid.GID                      `db:"access_review_source_id"`
		PrincipalKey         string                       `db:"principal_key"`
		Email                string                       `db:"email"`
		FullName             string                       `db:"full_name"`
		ExternalID           string                       `db:"external_id"`
		JobTitle             string                       `db:"job_title"`
		IsAdmin              *bool                        `db:"is_admin"`
		MFAStatus            MFAStatus                    `db:"mfa_status"`
		AuthMethod           AccessReviewEntryAuthMethod  `db:"auth_method"`
		AccountType          AccessReviewEntryAccountType `db:"account_type"`
		Active               *bool                        `db:"active"`
		LastLogin            *time.Time                   `db:"last_login"`
		AccountCreatedAt     *time.Time                   `db:"account_created_at"`
		FirstSeenAt          time.Time                    `db:"first_seen_at"`
		LastSeenAt           time.Time                    `db:"last_seen_at"`
		CaptureRunID         *gid.GID                     `db:"capture_run_id"`
		CreatedAt            time.Time                    `db:"created_at"`
	}

	AccessInventorySnapshotPrincipals []*AccessInventorySnapshotPrincipal
)

func (p AccessInventorySnapshotPrincipal) CursorKey(
	orderBy AccessInventorySnapshotPrincipalOrderField,
) page.CursorKey {
	switch orderBy {
	case AccessInventorySnapshotPrincipalOrderFieldCreatedAt:
		return page.NewCursorKey(p.ID, p.CreatedAt)
	}

	panic(fmt.Sprintf("unsupported order by: %s", orderBy))
}

func (p *AccessInventorySnapshotPrincipal) AuthorizationAttributes(
	ctx context.Context,
	conn pg.Querier,
	resourceIDs []gid.GID,
) (policy.AttributesByID, error) {
	q := `SELECT id, organization_id FROM access_inventory_snapshot_principals WHERE id = ANY(@resource_ids::text[])`

	args := pgx.StrictNamedArgs{
		"resource_ids": resourceIDs,
	}

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return nil, fmt.Errorf("cannot query authorization attributes: %w", err)
	}

	defer rows.Close()

	attrsByID := make(policy.AttributesByID)

	for rows.Next() {
		var id, organizationID gid.GID

		if err := rows.Scan(&id, &organizationID); err != nil {
			return nil, fmt.Errorf("cannot scan authorization attributes: %w", err)
		}

		attrsByID[id] = policy.Attributes{
			"organization_id": organizationID.String(),
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("cannot iterate authorization attributes: %w", err)
	}

	return attrsByID, nil
}

func (p *AccessInventorySnapshotPrincipal) LoadByID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	id gid.GID,
) error {
	q := `
SELECT
    id,
    organization_id,
    snapshot_id,
    source_principal_id,
    access_review_source_id,
    principal_key,
    email,
    full_name,
    external_id,
    job_title,
    is_admin,
    mfa_status,
    auth_method,
    account_type,
    active,
    last_login,
    account_created_at,
    first_seen_at,
    last_seen_at,
    capture_run_id,
    created_at
FROM
    access_inventory_snapshot_principals
WHERE
    %s
    AND id = @id
LIMIT 1;
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"id": id}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query access_inventory_snapshot_principals: %w", err)
	}

	principal, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[AccessInventorySnapshotPrincipal])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect access inventory snapshot principal: %w", err)
	}

	*p = principal

	return nil
}

func (ps *AccessInventorySnapshotPrincipals) LoadBySnapshotID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	snapshotID gid.GID,
	cursor *page.Cursor[AccessInventorySnapshotPrincipalOrderField],
) error {
	q := `
SELECT
    id,
    organization_id,
    snapshot_id,
    source_principal_id,
    access_review_source_id,
    principal_key,
    email,
    full_name,
    external_id,
    job_title,
    is_admin,
    mfa_status,
    auth_method,
    account_type,
    active,
    last_login,
    account_created_at,
    first_seen_at,
    last_seen_at,
    capture_run_id,
    created_at
FROM
    access_inventory_snapshot_principals
WHERE
    %s
    AND snapshot_id = @snapshot_id
    AND %s
`
	q = fmt.Sprintf(q, scope.SQLFragment(), cursor.SQLFragment())

	args := pgx.StrictNamedArgs{"snapshot_id": snapshotID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query access_inventory_snapshot_principals: %w", err)
	}

	principals, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[AccessInventorySnapshotPrincipal])
	if err != nil {
		return fmt.Errorf("cannot collect access_inventory_snapshot_principals: %w", err)
	}

	*ps = principals

	return nil
}

func (p *AccessInventorySnapshotPrincipal) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO access_inventory_snapshot_principals (
    id,
    tenant_id,
    organization_id,
    snapshot_id,
    source_principal_id,
    access_review_source_id,
    principal_key,
    email,
    full_name,
    external_id,
    job_title,
    is_admin,
    mfa_status,
    auth_method,
    account_type,
    active,
    last_login,
    account_created_at,
    first_seen_at,
    last_seen_at,
    capture_run_id,
    created_at
) VALUES (
    @id,
    @tenant_id,
    @organization_id,
    @snapshot_id,
    @source_principal_id,
    @access_review_source_id,
    @principal_key,
    @email,
    @full_name,
    @external_id,
    @job_title,
    @is_admin,
    @mfa_status,
    @auth_method,
    @account_type,
    @active,
    @last_login,
    @account_created_at,
    @first_seen_at,
    @last_seen_at,
    @capture_run_id,
    @created_at
)
`

	args := pgx.StrictNamedArgs{
		"id":                      p.ID,
		"tenant_id":               scope.GetTenantID(),
		"organization_id":         p.OrganizationID,
		"snapshot_id":             p.SnapshotID,
		"source_principal_id":     p.SourcePrincipalID,
		"access_review_source_id": p.AccessReviewSourceID,
		"principal_key":           p.PrincipalKey,
		"email":                   p.Email,
		"full_name":               p.FullName,
		"external_id":             p.ExternalID,
		"job_title":               p.JobTitle,
		"is_admin":                p.IsAdmin,
		"mfa_status":              p.MFAStatus,
		"auth_method":             p.AuthMethod,
		"account_type":            p.AccountType,
		"active":                  p.Active,
		"last_login":              p.LastLogin,
		"account_created_at":      p.AccountCreatedAt,
		"first_seen_at":           p.FirstSeenAt,
		"last_seen_at":            p.LastSeenAt,
		"capture_run_id":          p.CaptureRunID,
		"created_at":              p.CreatedAt,
	}

	if _, err := conn.Exec(ctx, q, args); err != nil {
		return fmt.Errorf("cannot insert access inventory snapshot principal: %w", err)
	}

	return nil
}

func (ps AccessInventorySnapshotPrincipals) BulkInsert(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
) error {
	if len(ps) == 0 {
		return nil
	}

	rows := make([][]any, 0, len(ps))
	for _, p := range ps {
		rows = append(
			rows,
			[]any{
				p.ID,
				scope.GetTenantID(),
				p.OrganizationID,
				p.SnapshotID,
				p.SourcePrincipalID,
				p.AccessReviewSourceID,
				p.PrincipalKey,
				p.Email,
				p.FullName,
				p.ExternalID,
				p.JobTitle,
				p.IsAdmin,
				p.MFAStatus,
				p.AuthMethod,
				p.AccountType,
				p.Active,
				p.LastLogin,
				p.AccountCreatedAt,
				p.FirstSeenAt,
				p.LastSeenAt,
				p.CaptureRunID,
				p.CreatedAt,
			},
		)
	}

	_, err := conn.CopyFrom(
		ctx,
		pgx.Identifier{"access_inventory_snapshot_principals"},
		[]string{
			"id",
			"tenant_id",
			"organization_id",
			"snapshot_id",
			"source_principal_id",
			"access_review_source_id",
			"principal_key",
			"email",
			"full_name",
			"external_id",
			"job_title",
			"is_admin",
			"mfa_status",
			"auth_method",
			"account_type",
			"active",
			"last_login",
			"account_created_at",
			"first_seen_at",
			"last_seen_at",
			"capture_run_id",
			"created_at",
		},
		pgx.CopyFromRows(rows),
	)
	if err != nil {
		return fmt.Errorf("cannot bulk insert access inventory snapshot principals: %w", err)
	}

	return nil
}
