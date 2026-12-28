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
	Invitation struct {
		ID             gid.GID          `db:"id"`
		OrganizationID gid.GID          `db:"organization_id"`
		UserID         gid.GID          `db:"user_id"`
		Status         InvitationStatus `db:"status"`
		ExpiresAt      time.Time        `db:"expires_at"`
		AcceptedAt     *time.Time       `db:"accepted_at"`
		CreatedAt      time.Time        `db:"created_at"`
	}

	Invitations []*Invitation
)

func (i Invitation) CursorKey(orderBy InvitationOrderField) page.CursorKey {
	switch orderBy {
	case InvitationOrderFieldCreatedAt:
		return page.NewCursorKey(i.ID, i.CreatedAt)
	}

	panic(fmt.Sprintf("unsupported order by: %s", orderBy))
}

func (i *Invitation) Insert(ctx context.Context, conn pg.Tx, scope Scoper) error {
	query := `
INSERT INTO
    iam_invitations (
        tenant_id,
		organization_id,
		user_id,
        id,
        expires_at,
        created_at
    )
VALUES (
    @tenant_id,
	@organization_id,
	@user_id,
    @id,
    @expires_at,
    @created_at
);
`

	args := pgx.StrictNamedArgs{
		"tenant_id":       scope.GetTenantID(),
		"organization_id": i.OrganizationID,
		"id":              i.ID,
		"user_id":         i.UserID,
		"expires_at":      i.ExpiresAt,
		"created_at":      i.CreatedAt,
	}

	_, err := execRecorded(ctx, conn, scope, "iam_invitations", query, args)
	if err != nil {
		return fmt.Errorf("cannot create invitation: %w", err)
	}

	return nil
}

func (i *Invitation) LoadByID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	id gid.GID,
) error {
	query := `
SELECT
    id,
	organization_id,
	user_id,
    CASE
        WHEN accepted_at IS NOT NULL THEN 'ACCEPTED'
        WHEN expires_at < NOW() THEN 'EXPIRED'
        ELSE 'PENDING'
    END as status,
    expires_at,
    accepted_at,
    created_at
FROM
    iam_invitations
WHERE
    id = @id
    AND %s
`

	query = fmt.Sprintf(query, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"id": id,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, query, args)
	if err != nil {
		return fmt.Errorf("cannot query invitation: %w", err)
	}

	invitation, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Invitation])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect invitation: %w", err)
	}

	*i = invitation

	return nil
}

// AuthorizationAttributes loads the minimal authorization attributes for policy condition evaluation.
// It is intentionally lightweight and does not populate the Invitation struct.
func (i *Invitation) AuthorizationAttributes(
	ctx context.Context,
	conn pg.Querier,
	resourceIDs []gid.GID,
) (policy.AttributesByID, error) {
	q := `
SELECT
    id,
    user_id,
    organization_id
FROM
    iam_invitations
WHERE
    id = ANY(@resource_ids::text[])
`

	args := pgx.StrictNamedArgs{
		"resource_ids": resourceIDs,
	}

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return nil, fmt.Errorf("cannot query invitation authorization attributes: %w", err)
	}
	defer rows.Close()

	type invitationAttr struct {
		id             gid.GID
		userID         gid.GID
		organizationID gid.GID
	}

	found := make([]invitationAttr, 0, len(resourceIDs))

	for rows.Next() {
		var row invitationAttr

		err = rows.Scan(&row.id, &row.userID, &row.organizationID)
		if err != nil {
			return nil, fmt.Errorf("cannot scan invitation authorization attributes: %w", err)
		}

		found = append(found, row)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("cannot iterate invitation authorization attributes: %w", err)
	}

	attrsByID := make(policy.AttributesByID, len(found))
	if len(found) == 0 {
		return attrsByID, nil
	}

	profileIDsByTenant := make(map[gid.TenantID][]gid.GID)

	for _, row := range found {
		tenantID := row.userID.TenantID()
		profileIDsByTenant[tenantID] = append(profileIDsByTenant[tenantID], row.userID)
	}

	emailByProfileID := make(map[gid.GID]string, len(found))

	for tenantID, profileIDs := range profileIDsByTenant {
		var profiles MembershipProfiles
		if err := profiles.LoadExistingByIDs(ctx, conn, NewScope(tenantID, gid.Nil), profileIDs); err != nil {
			return nil, fmt.Errorf("cannot load invitation profile attributes: %w", err)
		}

		for _, profile := range profiles {
			emailByProfileID[profile.ID] = profile.EmailAddress.String()
		}
	}

	for _, row := range found {
		attrsByID[row.id] = policy.Attributes{
			"email":           emailByProfileID[row.userID],
			"organization_id": row.organizationID.String(),
		}
	}

	return attrsByID, nil
}

func (i *Invitation) Update(ctx context.Context, conn pg.Tx, scope Scoper) error {
	query := `
UPDATE
    iam_invitations
SET
    accepted_at = @accepted_at
WHERE
    id = @id
    AND %s
`

	query = fmt.Sprintf(query, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"id":          i.ID,
		"accepted_at": i.AcceptedAt,
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := execRecorded(ctx, conn, scope, "iam_invitations", query, args)
	if err != nil {
		return fmt.Errorf("cannot update invitation: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	return nil
}

func (i *Invitation) Delete(ctx context.Context, conn pg.Tx, scope Scoper, invitationID gid.GID) error {
	query := `
DELETE FROM
    iam_invitations
WHERE
    %s
    AND id = @invitation_id
`

	query = fmt.Sprintf(query, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"invitation_id": invitationID,
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := execRecorded(ctx, conn, scope, "iam_invitations", query, args)
	if err != nil {
		return fmt.Errorf("cannot delete invitation: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	return nil
}

func (i *Invitations) LoadByUserID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	userID gid.GID,
	cursor *page.Cursor[InvitationOrderField],
	filter *InvitationFilter,
) error {
	query := `
SELECT
    id,
    organization_id,
	user_id,
    CASE
        WHEN accepted_at IS NOT NULL THEN 'ACCEPTED'
        WHEN expires_at < NOW() THEN 'EXPIRED'
        ELSE 'PENDING'
    END as status,
    expires_at,
    accepted_at,
    created_at
FROM
    iam_invitations
WHERE
    user_id = @user_id
    AND %s
    AND %s
    AND %s
`

	query = fmt.Sprintf(query, scope.SQLFragment(), filter.SQLFragment(), cursor.SQLFragment())

	args := pgx.StrictNamedArgs{
		"user_id": userID,
	}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, query, args)
	if err != nil {
		return fmt.Errorf("cannot query invitations: %w", err)
	}

	invitations, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Invitation])
	if err != nil {
		return fmt.Errorf("cannot collect invitations: %w", err)
	}

	*i = invitations

	return nil
}

func (i *Invitations) ExpireByUserID(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	userID gid.GID,
	filter *InvitationFilter,
) error {
	q := `
	UPDATE
	    iam_invitations
	SET
	    expires_at = NOW()
	WHERE
	    user_id = @user_id
	    AND %s
	    AND %s
	`

	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment())

	args := pgx.StrictNamedArgs{
		"user_id": userID,
	}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())

	if _, err := execRecorded(ctx, conn, scope, "iam_invitations", q, args); err != nil {
		return fmt.Errorf("cannot expire invitations: %w", err)
	}

	return nil
}
