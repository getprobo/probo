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
)

type MDMConnection struct {
	ID                        gid.GID      `db:"id"`
	TenantID                  gid.TenantID `db:"tenant_id"`
	OrganizationID            gid.GID      `db:"organization_id"`
	APNsTopic                 *string      `db:"apns_topic"`
	EncryptedAPNsCertificate  []byte       `db:"encrypted_apns_certificate"`
	EncryptedAPNsPrivateKey   []byte       `db:"encrypted_apns_private_key"`
	EncryptedDEPServerToken   []byte       `db:"encrypted_dep_server_token"`
	EncryptedEnrollmentSecret []byte       `db:"encrypted_enrollment_secret"`
	EncryptedNanoMDMAPISecret []byte       `db:"encrypted_nanomdm_api_secret"`
	EncryptedIdentityCA       []byte       `db:"encrypted_identity_ca"`
	DEPCursor                 *string      `db:"dep_cursor"`
	DEPProfileUUID            *string      `db:"dep_profile_uuid"`
	DEPOrgMagic               *string      `db:"dep_org_magic"`
	CreatedAt                 time.Time    `db:"created_at"`
	UpdatedAt                 time.Time    `db:"updated_at"`
}

func (c *MDMConnection) AuthorizationAttributes(
	ctx context.Context,
	conn pg.Querier,
	resourceIDs []gid.GID,
) (policy.AttributesByID, error) {
	q := `
SELECT
    id,
    organization_id
FROM
    mdm_connections
WHERE
    id = ANY(@resource_ids::text[])
`

	rows, err := conn.Query(ctx, q, pgx.StrictNamedArgs{"resource_ids": resourceIDs})
	if err != nil {
		return nil, fmt.Errorf("cannot query MDM connection authorization attributes: %w", err)
	}
	defer rows.Close()

	attrsByID := make(policy.AttributesByID, len(resourceIDs))

	for rows.Next() {
		var id, organizationID gid.GID

		if err := rows.Scan(&id, &organizationID); err != nil {
			return nil, fmt.Errorf("cannot scan MDM connection authorization attributes: %w", err)
		}

		attrsByID[id] = policy.Attributes{
			"organization_id": organizationID.String(),
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("cannot iterate MDM connection authorization attributes: %w", err)
	}

	return attrsByID, nil
}

func (c *MDMConnection) LoadByOrganizationID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
) error {
	return c.loadByOrganizationID(ctx, conn, scope, organizationID, false)
}

func (c *MDMConnection) LoadByOrganizationIDForUpdate(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	organizationID gid.GID,
) error {
	return c.loadByOrganizationID(ctx, conn, scope, organizationID, true)
}

func (c *MDMConnection) loadByOrganizationID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
	forUpdate bool,
) error {
	lock := ""
	if forUpdate {
		lock = "FOR UPDATE"
	}

	q := fmt.Sprintf(`
SELECT
    id,
    tenant_id,
    organization_id,
    apns_topic,
    encrypted_apns_certificate,
    encrypted_apns_private_key,
    encrypted_dep_server_token,
    encrypted_enrollment_secret,
    encrypted_nanomdm_api_secret,
    encrypted_identity_ca,
    dep_cursor,
    dep_profile_uuid,
    dep_org_magic,
    created_at,
    updated_at
FROM
    mdm_connections
WHERE
    %s
    AND organization_id = @organization_id
LIMIT 1
%s
`, scope.SQLFragment(), lock)

	args := pgx.StrictNamedArgs{"organization_id": organizationID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query MDM connection: %w", err)
	}

	connection, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[MDMConnection])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect MDM connection: %w", err)
	}

	*c = connection

	return nil
}

func (c MDMConnection) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO mdm_connections (
    id,
    tenant_id,
    organization_id,
    apns_topic,
    encrypted_apns_certificate,
    encrypted_apns_private_key,
    encrypted_dep_server_token,
    encrypted_enrollment_secret,
    encrypted_nanomdm_api_secret,
    encrypted_identity_ca,
    dep_cursor,
    dep_profile_uuid,
    dep_org_magic,
    created_at,
    updated_at
) VALUES (
    @id,
    @tenant_id,
    @organization_id,
    @apns_topic,
    @encrypted_apns_certificate,
    @encrypted_apns_private_key,
    @encrypted_dep_server_token,
    @encrypted_enrollment_secret,
    @encrypted_nanomdm_api_secret,
    @encrypted_identity_ca,
    @dep_cursor,
    @dep_profile_uuid,
    @dep_org_magic,
    @created_at,
    @updated_at
)
`
	args := pgx.StrictNamedArgs{
		"id":                           c.ID,
		"tenant_id":                    scope.GetTenantID(),
		"organization_id":              c.OrganizationID,
		"apns_topic":                   c.APNsTopic,
		"encrypted_apns_certificate":   c.EncryptedAPNsCertificate,
		"encrypted_apns_private_key":   c.EncryptedAPNsPrivateKey,
		"encrypted_dep_server_token":   c.EncryptedDEPServerToken,
		"encrypted_enrollment_secret":  c.EncryptedEnrollmentSecret,
		"encrypted_nanomdm_api_secret": c.EncryptedNanoMDMAPISecret,
		"encrypted_identity_ca":        c.EncryptedIdentityCA,
		"dep_cursor":                   c.DEPCursor,
		"dep_profile_uuid":             c.DEPProfileUUID,
		"dep_org_magic":                c.DEPOrgMagic,
		"created_at":                   c.CreatedAt,
		"updated_at":                   c.UpdatedAt,
	}

	if _, err := conn.Exec(ctx, q, args); err != nil {
		return fmt.Errorf("cannot insert MDM connection: %w", err)
	}

	return nil
}

func (c MDMConnection) Update(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := fmt.Sprintf(`
UPDATE mdm_connections
SET
    apns_topic = @apns_topic,
    encrypted_apns_certificate = @encrypted_apns_certificate,
    encrypted_apns_private_key = @encrypted_apns_private_key,
    encrypted_dep_server_token = @encrypted_dep_server_token,
    encrypted_enrollment_secret = @encrypted_enrollment_secret,
    encrypted_nanomdm_api_secret = @encrypted_nanomdm_api_secret,
    encrypted_identity_ca = @encrypted_identity_ca,
    dep_cursor = @dep_cursor,
    dep_profile_uuid = @dep_profile_uuid,
    dep_org_magic = @dep_org_magic,
    updated_at = @updated_at
WHERE
    %s
    AND id = @id
`, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"id":                           c.ID,
		"apns_topic":                   c.APNsTopic,
		"encrypted_apns_certificate":   c.EncryptedAPNsCertificate,
		"encrypted_apns_private_key":   c.EncryptedAPNsPrivateKey,
		"encrypted_dep_server_token":   c.EncryptedDEPServerToken,
		"encrypted_enrollment_secret":  c.EncryptedEnrollmentSecret,
		"encrypted_nanomdm_api_secret": c.EncryptedNanoMDMAPISecret,
		"encrypted_identity_ca":        c.EncryptedIdentityCA,
		"dep_cursor":                   c.DEPCursor,
		"dep_profile_uuid":             c.DEPProfileUUID,
		"dep_org_magic":                c.DEPOrgMagic,
		"updated_at":                   c.UpdatedAt,
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot update MDM connection: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	return nil
}

// LockMDMEnrollmentProfile serializes profile creation for one organization.
// It does not lock the connection row.
func LockMDMEnrollmentProfile(
	ctx context.Context,
	conn pg.Querier,
	organizationID gid.GID,
) error {
	_, err := conn.Exec(
		ctx,
		`SELECT pg_advisory_xact_lock(hashtext('mdm-dep-profile:' || @organization_id::text))`,
		pgx.StrictNamedArgs{"organization_id": organizationID.String()},
	)
	if err != nil {
		return fmt.Errorf("cannot lock MDM enrollment profile: %w", err)
	}

	return nil
}

// SetDEPProfileUUIDIfEmpty stores the enrollment profile identifier when
// the connection does not have one yet. A false result means no row
// matched: another writer already stored a profile, or the connection is
// not visible in this scope. Reload to tell those apart.
func (c *MDMConnection) SetDEPProfileUUIDIfEmpty(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	profileUUID string,
) (bool, error) {
	q := fmt.Sprintf(`
UPDATE mdm_connections
SET
    dep_profile_uuid = @dep_profile_uuid,
    updated_at = @updated_at
WHERE
    %s
    AND id = @id
    AND (dep_profile_uuid IS NULL OR dep_profile_uuid = '')
`, scope.SQLFragment())

	now := time.Now()
	args := pgx.StrictNamedArgs{
		"id":               c.ID,
		"dep_profile_uuid": profileUUID,
		"updated_at":       now,
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := conn.Exec(ctx, q, args)
	if err != nil {
		return false, fmt.Errorf("cannot store MDM enrollment profile: %w", err)
	}

	if result.RowsAffected() == 0 {
		return false, nil
	}

	c.DEPProfileUUID = &profileUUID
	c.UpdatedAt = now

	return true, nil
}

type APNsMaterial struct {
	EncryptedCertificate []byte    `db:"encrypted_apns_certificate"`
	EncryptedPrivateKey  []byte    `db:"encrypted_apns_private_key"`
	UpdatedAt            time.Time `db:"updated_at"`
}

func LoadAPNsMaterialByTopic(
	ctx context.Context,
	conn pg.Querier,
	topic string,
) (*APNsMaterial, error) {
	rows, err := conn.Query(
		ctx,
		`
SELECT
    encrypted_apns_certificate,
    encrypted_apns_private_key,
    updated_at
FROM
    mdm_connections
WHERE
    apns_topic = @topic
    AND encrypted_apns_certificate IS NOT NULL
    AND encrypted_apns_private_key IS NOT NULL
`,
		pgx.StrictNamedArgs{"topic": topic},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot query APNs certificate: %w", err)
	}

	material, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[APNsMaterial])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrResourceNotFound
		}

		return nil, fmt.Errorf("cannot collect APNs certificate: %w", err)
	}

	return &material, nil
}

func LoadAPNsUpdatedAtByTopic(
	ctx context.Context,
	conn pg.Querier,
	topic string,
) (time.Time, error) {
	rows, err := conn.Query(
		ctx,
		`
SELECT updated_at
FROM mdm_connections
WHERE
    apns_topic = @topic
    AND encrypted_apns_certificate IS NOT NULL
    AND encrypted_apns_private_key IS NOT NULL
`,
		pgx.StrictNamedArgs{"topic": topic},
	)
	if err != nil {
		return time.Time{}, fmt.Errorf("cannot query APNs certificate: %w", err)
	}

	updatedAt, err := pgx.CollectExactlyOneRow(rows, pgx.RowTo[time.Time])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return time.Time{}, ErrResourceNotFound
		}

		return time.Time{}, fmt.Errorf("cannot collect APNs certificate: %w", err)
	}

	return updatedAt, nil
}
