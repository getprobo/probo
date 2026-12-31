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
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/connectorprotocol"
	"go.probo.inc/probo/pkg/crypto/cipher"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/iam/policy"
	"go.probo.inc/probo/pkg/page"
)

// jsonRawMessageOrNull is a json.RawMessage that scans NULL as an empty
// slice and serialises an empty/nil value as SQL NULL.  This avoids the
// need for *json.RawMessage and keeps the zero-value useful.
type jsonRawMessageOrNull json.RawMessage

func (j *jsonRawMessageOrNull) Scan(src any) error {
	if src == nil {
		*j = nil
		return nil
	}

	switch v := src.(type) {
	case []byte:
		cp := make(jsonRawMessageOrNull, len(v))
		copy(cp, v)
		*j = cp

		return nil
	case string:
		*j = jsonRawMessageOrNull(v)
		return nil
	default:
		return fmt.Errorf("unsupported type for jsonRawMessageOrNull: %T", src)
	}
}

type (
	Connector struct {
		ID                  gid.GID                      `db:"id"`
		OrganizationID      gid.GID                      `db:"organization_id"`
		Provider            ConnectorProvider            `db:"provider"`
		Protocol            ConnectorProtocol            `db:"protocol"`
		Name                string                       `db:"name"`
		RawSettings         jsonRawMessageOrNull         `db:"settings"`
		Connection          connectorprotocol.Connection `db:"-"`
		EncryptedConnection []byte                       `db:"encrypted_connection"`
		CreatedAt           time.Time                    `db:"created_at"`
		UpdatedAt           time.Time                    `db:"updated_at"`
	}

	Connectors []*Connector
)

func (c *Connector) CursorKey(orderBy ConnectorOrderField) page.CursorKey {
	switch orderBy {
	case ConnectorOrderFieldCreatedAt:
		return page.CursorKey{ID: c.ID, Value: c.CreatedAt}
	case ConnectorOrderFieldProvider:
		return page.CursorKey{ID: c.ID, Value: c.Provider}
	}

	panic(fmt.Sprintf("unsupported order by: %s", orderBy))
}

// AuthorizationAttributes returns the authorization attributes for policy evaluation.
func (c *Connector) AuthorizationAttributes(
	ctx context.Context,
	conn pg.Querier,
	resourceIDs []gid.GID,
) (policy.AttributesByID, error) {
	q := `SELECT id, organization_id FROM connectors WHERE id = ANY(@resource_ids::text[])`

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

// LoadSlackMessagingConnector resolves the Slack connector the legacy
// messaging fallback sends with (probot delivers via its own
// installation tokens, not this table). The pick is deterministic
// under several Slack rows: channel-configured settings win — only the
// legacy messaging connect flow ever captured one — then oldest
// created_at, then id. Returns ErrResourceNotFound if no OAuth2 Slack
// row exists.
func (c *Connector) LoadSlackMessagingConnector(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	encryptionKey cipher.Backend,
	organizationID gid.GID,
) error {
	q := `
SELECT
    id,
    organization_id,
    provider,
    protocol,
    name,
    settings,
    encrypted_connection,
    created_at,
    updated_at
FROM
    connectors
WHERE
    %s
    AND organization_id = @organization_id
    AND provider = @provider
    AND protocol = @protocol
ORDER BY
    (COALESCE(settings->>'channel_id', '') <> '') DESC,
    created_at ASC,
    id ASC
LIMIT 1;
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"organization_id": organizationID,
		"provider":        ConnectorProviderSlack,
		"protocol":        ConnectorProtocolOAuth2,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query connectors: %w", err)
	}

	loadedConnector, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Connector])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect connector row: %w", err)
	}

	*c = loadedConnector

	if err := c.DecryptConnection(ctx, scope, encryptionKey); err != nil {
		return fmt.Errorf("cannot decrypt connection: %w", err)
	}

	return nil
}

func (c *Connectors) LoadByOrganizationIDWithoutDecryptedConnection(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
	cursor *page.Cursor[ConnectorOrderField],
	filter *ConnectorFilter,
) error {
	return c.loadByOrganizationIDWithPagination(ctx, conn, scope, organizationID, cursor, filter)
}

func (c *Connectors) LoadAllByOrganizationIDWithoutDecryptedConnection(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
	filter *ConnectorFilter,
) error {
	return c.loadAllByOrganizationID(ctx, conn, scope, organizationID, filter)
}

func (c *Connector) LoadByID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	connectorID gid.GID,
	encryptionKey cipher.Backend,
) error {
	if err := c.LoadMetadataByID(ctx, conn, scope, connectorID); err != nil {
		return err
	}

	if err := c.DecryptConnection(ctx, scope, encryptionKey); err != nil {
		return fmt.Errorf("cannot decrypt connection: %w", err)
	}

	return nil
}

// LoadMetadataByID loads connector metadata without decrypting the connection.
// Use this when you only need provider, organization, or other metadata.
func (c *Connector) LoadMetadataByID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	connectorID gid.GID,
) error {
	q := `
SELECT
    id,
    organization_id,
    provider,
    protocol,
    name,
    settings,
    encrypted_connection,
    created_at,
    updated_at
FROM
    connectors
WHERE
    %s
    AND id = @id
LIMIT 1;
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"id": connectorID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query connectors: %w", err)
	}

	loadedConnector, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Connector])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect connector row: %w", err)
	}

	*c = loadedConnector

	return nil
}

// LoadMetadataByOrganizationID loads connector metadata for one organization.
// The organization predicate is the same one the organization connector list
// uses, so a same-tenant row that belongs to another organization is not returned.
func (c *Connector) LoadMetadataByOrganizationID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
	connectorID gid.GID,
) error {
	q := `
SELECT
    id,
    organization_id,
    provider,
    protocol,
    name,
    settings,
    encrypted_connection,
    created_at,
    updated_at
FROM
    connectors
WHERE
    %s
    AND organization_id = @organization_id
    AND id = @id
LIMIT 1;
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"organization_id": organizationID,
		"id":              connectorID,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query connectors: %w", err)
	}

	loadedConnector, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Connector])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect connector row: %w", err)
	}

	*c = loadedConnector

	return nil
}

// LoadMetadataByIDsForOrganization loads connector metadata for the ids that
// belong to organizationID. A page of assets asks for many connectors at
// once. The organization predicate is the same one the organization
// connector list uses, so a same-tenant row from another organization is
// left out of the result.
func (c *Connectors) LoadMetadataByIDsForOrganization(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
	connectorIDs []gid.GID,
) error {
	*c = nil

	if len(connectorIDs) == 0 {
		return nil
	}

	q := `
SELECT
    id,
    organization_id,
    provider,
    protocol,
    name,
    settings,
    encrypted_connection,
    created_at,
    updated_at
FROM
    connectors
WHERE
    %s
    AND organization_id = @organization_id
    AND id = ANY(@ids::text[])
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"organization_id": organizationID,
		"ids":             connectorIDs,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query connectors: %w", err)
	}

	loaded, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Connector])
	if err != nil {
		return fmt.Errorf("cannot collect connector rows: %w", err)
	}

	*c = loaded

	return nil
}

// LoadByOrganizationIDProviderAndSettingForUpdate loads the connector in
// organizationID for provider whose settings carry settingValue at settingKey,
// locking the row for the caller's transaction. It is the idempotency lookup for
// an app-install callback: the vendor tenant id is the ceremony's durable
// output, so a repeat install of the same tenant must find its existing row
// rather than add a second.
//
// It deliberately tolerates duplicates. The (organization_id, provider,
// protocol) unique index was dropped in 20260819T142937Z and the retired API-key
// create path took a customer-typed website id, so an organization may ALREADY
// hold two rows for one tenant. The query therefore orders and takes one row
// instead of asserting there is exactly one: pgx.CollectExactlyOneRow -- the
// house pattern for a singular loader -- returns ErrTooManyRows on exactly that
// pre-existing data, which would turn a tolerated duplicate into a 500 on every
// re-install of that tenant.
//
// The (created_at, id) tiebreak is what makes the choice deterministic: every
// caller converges on the same, oldest row, so two concurrent completions cannot
// each adopt a different duplicate and diverge.
//
// Callers must already hold the advisory lock from LockConnectorInstallResource:
// FOR UPDATE on zero rows locks nothing, so this loader alone does not serialize
// two concurrent first installs of the same tenant.
//
// It does not decrypt the connection. Returns ErrResourceNotFound when there is
// no such connector.
func (c *Connector) LoadByOrganizationIDProviderAndSettingForUpdate(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	organizationID gid.GID,
	provider ConnectorProvider,
	settingKey string,
	settingValue string,
) error {
	q := `
SELECT
    id,
    organization_id,
    provider,
    protocol,
    name,
    settings,
    encrypted_connection,
    created_at,
    updated_at
FROM
    connectors
WHERE
    %s
    AND organization_id = @organization_id
    AND provider = @provider
    AND settings ->> @setting_key = @setting_value
ORDER BY
    created_at, id
LIMIT 1
FOR UPDATE
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"organization_id": organizationID,
		"provider":        provider,
		"setting_key":     settingKey,
		"setting_value":   settingValue,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query connectors: %w", err)
	}

	loadedConnector, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[Connector])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect connector row: %w", err)
	}

	*c = loadedConnector

	return nil
}

// LockByID locks the connector row for the rest of the caller's transaction.
// It does not load the row into the receiver. SyncStandaloneAccount calls it
// before the account check, because FOR UPDATE on a missing account row locks
// nothing and two syncs would both insert.
func (c *Connector) LockByID(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
SELECT
    id
FROM
    connectors
WHERE
    %s
    AND id = @id
FOR UPDATE
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"id": c.ID}
	maps.Copy(args, scope.SQLArguments())

	var id gid.GID

	err := conn.QueryRow(ctx, q, args).Scan(&id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot query connectors: %w", err)
	}

	return nil
}

// LockConnectorInstallResource serializes concurrent install completions that
// target the same (organization, provider, vendor tenant id) for the rest of the
// transaction. It must be taken BEFORE the find-or-create load: two states are
// two distinct claim rows, and FOR UPDATE on a not-yet-existing row locks
// nothing, so without it two tabs both miss and both insert.
//
// resourceID must be the canonical spelling of the vendor tenant id: two
// spellings take two different locks and defeat the mechanism.
func LockConnectorInstallResource(
	ctx context.Context,
	conn pg.Tx,
	organizationID gid.GID,
	provider ConnectorProvider,
	resourceID string,
) error {
	// hashtext is int4, so unrelated keys can collide; a collision costs two
	// installs a serialization, never correctness. The namespace prefix keeps
	// this key space clear of BusinessFunction.Insert's, which hashes a bare
	// organization id.
	q := `
SELECT pg_advisory_xact_lock(
    hashtext(
        'connector-install:'
        || @organization_id::text
        || ':' || @provider::text
        || ':' || @resource_id::text
    )
)
`

	args := pgx.StrictNamedArgs{
		"organization_id": organizationID,
		"provider":        provider,
		"resource_id":     resourceID,
	}

	if _, err := conn.Exec(ctx, q, args); err != nil {
		return fmt.Errorf("cannot acquire connector install advisory lock: %w", err)
	}

	return nil
}

func (c *Connector) Delete(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
DELETE FROM connectors
WHERE %s AND id = @id
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"id": c.ID}
	maps.Copy(args, scope.SQLArguments())

	_, err := conn.Exec(ctx, q, args)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			if pgErr.Code == "23503" || pgErr.Code == "23001" {
				return ErrResourceInUse
			}
		}

		return fmt.Errorf("cannot delete connector: %w", err)
	}

	return nil
}

func (c *Connector) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	encryptionKey cipher.Backend,
) error {
	tenantID := scope.GetTenantID()

	q := `
INSERT INTO connectors (
	id,
	tenant_id,
	organization_id,
	provider,
	protocol,
	name,
	settings,
	encrypted_connection,
	created_at,
	updated_at
) VALUES (
	@id,
	@tenant_id,
	@organization_id,
	@provider,
	@protocol,
	@name,
	@settings,
	@encrypted_connection,
	@created_at,
	@updated_at
)
`

	if c.Connection == nil {
		return fmt.Errorf("connection is nil")
	}

	if c.Provider == ConnectorProviderSlack {
		if slackConn, ok := c.Connection.(*connectorprotocol.SlackConnection); ok {
			_ = c.SetSettings(
				&SlackConnectorSettings{
					Channel:   slackConn.Settings.Channel,
					ChannelID: slackConn.Settings.ChannelID,
				},
			)
		}
	}

	encryptedConnection, err := c.encryptConnection(ctx, encryptionKey, tenantID)
	if err != nil {
		return err
	}

	var settingsArg any
	if len(c.RawSettings) > 0 {
		settingsArg = []byte(c.RawSettings)
	}

	args := pgx.StrictNamedArgs{
		"id":                   c.ID,
		"tenant_id":            tenantID,
		"organization_id":      c.OrganizationID,
		"provider":             c.Provider,
		"protocol":             c.Protocol,
		"name":                 c.Name,
		"settings":             settingsArg,
		"encrypted_connection": encryptedConnection,
		"created_at":           c.CreatedAt,
		"updated_at":           c.UpdatedAt,
	}

	_, err = conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot insert connector: %w", err)
	}

	c.EncryptedConnection = encryptedConnection

	return nil
}

func (c *Connectors) loadByOrganizationIDWithPagination(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
	cursor *page.Cursor[ConnectorOrderField],
	filter *ConnectorFilter,
) error {
	q := `
SELECT
    id,
    organization_id,
    provider,
    protocol,
    name,
    settings,
    encrypted_connection,
	created_at,
	updated_at
FROM
    connectors
WHERE
	%s
    AND organization_id = @organization_id
	AND %s
	AND %s
`

	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment(), cursor.SQLFragment())

	args := pgx.StrictNamedArgs{"organization_id": organizationID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query connectors: %w", err)
	}

	connectors, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Connector])
	if err != nil {
		return fmt.Errorf("cannot collect connectors: %w", err)
	}

	*c = connectors

	return nil
}

func (c *Connectors) loadAllByOrganizationID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
	filter *ConnectorFilter,
) error {
	if filter == nil {
		filter = &ConnectorFilter{}
	}

	q := `
SELECT
    id,
    organization_id,
    provider,
    protocol,
    name,
    settings,
    encrypted_connection,
	created_at,
	updated_at
FROM
    connectors
WHERE
	%s
    AND organization_id = @organization_id
	AND %s
ORDER BY
	created_at ASC
`

	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment())

	args := pgx.StrictNamedArgs{"organization_id": organizationID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query connectors: %w", err)
	}

	connectors, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Connector])
	if err != nil {
		return fmt.Errorf("cannot collect connectors: %w", err)
	}

	*c = connectors

	return nil
}

func (c *Connector) Update(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	encryptionKey cipher.Backend,
) error {
	q := `
UPDATE connectors
SET
    name = @name,
    settings = @settings,
    encrypted_connection = @encrypted_connection,
    updated_at = @updated_at
WHERE
    %s
    AND id = @id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	if c.Connection == nil {
		return fmt.Errorf("connection is nil")
	}

	if c.Provider == ConnectorProviderSlack {
		if slackConn, ok := c.Connection.(*connectorprotocol.SlackConnection); ok {
			_ = c.SetSettings(
				&SlackConnectorSettings{
					Channel:   slackConn.Settings.Channel,
					ChannelID: slackConn.Settings.ChannelID,
				},
			)
		}
	}

	if err := c.LockByID(ctx, conn, scope); err != nil {
		return err
	}

	encryptedConnection, err := c.encryptConnection(ctx, encryptionKey, scope.GetTenantID())
	if err != nil {
		return err
	}

	var settingsArg any
	if len(c.RawSettings) > 0 {
		settingsArg = []byte(c.RawSettings)
	}

	args := pgx.StrictNamedArgs{
		"id":                   c.ID,
		"name":                 c.Name,
		"settings":             settingsArg,
		"encrypted_connection": encryptedConnection,
		"updated_at":           c.UpdatedAt,
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot update connector: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	c.EncryptedConnection = encryptedConnection

	return nil
}

// UpdateName writes only the user-facing name. Reconnect uses Update, which
// writes the name already loaded on the row, so a token refresh cannot clear it.
func (c *Connector) UpdateName(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
UPDATE connectors
SET
    name = @name,
    updated_at = @updated_at
WHERE
    %s
    AND id = @id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"id":         c.ID,
		"name":       c.Name,
		"updated_at": c.UpdatedAt,
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot update connector name: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	return nil
}

// UpdateSettings writes only settings. Update also writes name and
// encrypted_connection from the loaded row, so a settings save cannot revert
// a concurrent rename or token refresh.
func (c *Connector) UpdateSettings(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
UPDATE connectors
SET
    settings = @settings,
    updated_at = @updated_at
WHERE
    %s
    AND id = @id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	var settingsArg any
	if len(c.RawSettings) > 0 {
		settingsArg = []byte(c.RawSettings)
	}

	args := pgx.StrictNamedArgs{
		"id":         c.ID,
		"settings":   settingsArg,
		"updated_at": c.UpdatedAt,
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot update connector settings: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	return nil
}

// UpdateConnection writes only encrypted_connection, so a token refresh cannot
// revert a concurrent rename or settings save.
func (c *Connector) UpdateConnection(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	encryptionKey cipher.Backend,
) error {
	q := `
UPDATE connectors
SET
    encrypted_connection = @encrypted_connection,
    updated_at = @updated_at
WHERE
    %s
    AND id = @id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	if c.Connection == nil {
		return fmt.Errorf("connection is nil")
	}

	if err := c.LockByID(ctx, conn, scope); err != nil {
		return err
	}

	encryptedConnection, err := c.encryptConnection(ctx, encryptionKey, scope.GetTenantID())
	if err != nil {
		return err
	}

	args := pgx.StrictNamedArgs{
		"id":                   c.ID,
		"encrypted_connection": encryptedConnection,
		"updated_at":           c.UpdatedAt,
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot update connector connection: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	c.EncryptedConnection = encryptedConnection

	return nil
}

func (c *Connector) encryptConnection(
	ctx context.Context,
	encryptionKey cipher.Backend,
	tenantID gid.TenantID,
) ([]byte, error) {
	connection, err := json.Marshal(c.Connection)
	if err != nil {
		return nil, fmt.Errorf("cannot marshal connection: %w", err)
	}

	encrypted, err := encryptionKey.Encrypt(ctx, tenantID, connection)
	if err != nil {
		return nil, fmt.Errorf("cannot encrypt connection: %w", err)
	}

	return encrypted, nil
}

// DecryptConnection hydrates Connection from EncryptedConnection already
// present on the struct. Call it after a metadata or list load instead of
// LoadByID, passing the same tenant scope used to load the row.
func (c *Connector) DecryptConnection(ctx context.Context, scope Scoper, encryptionKey cipher.Backend) error {
	if len(c.EncryptedConnection) == 0 {
		return nil
	}

	decryptedConnection, err := encryptionKey.Decrypt(ctx, scope.GetTenantID(), c.EncryptedConnection)
	if err != nil {
		return fmt.Errorf("cannot decrypt connection for %s: %w", c.Provider, err)
	}

	defer clear(decryptedConnection)

	c.Connection, err = connectorprotocol.UnmarshalConnection(c.Protocol.String(), c.Provider.String(), decryptedConnection)
	if err != nil {
		return fmt.Errorf("cannot unmarshal connection for %s: %w", c.Provider, err)
	}

	if c.Provider == ConnectorProviderSlack {
		if slackConn, ok := c.Connection.(*connectorprotocol.SlackConnection); ok {
			settings, _ := ConnectorSettings[SlackConnectorSettings](c)
			slackConn.Settings.Channel = settings.Channel
			slackConn.Settings.ChannelID = settings.ChannelID
		}
	}

	return nil
}

func (c *Connectors) LoadByProviderAndSettings(
	ctx context.Context,
	conn pg.Querier,
	provider ConnectorProvider,
	settings map[string]any,
) error {
	q := `
SELECT
    id,
    organization_id,
    provider,
    protocol,
    name,
    settings,
    encrypted_connection,
    created_at,
    updated_at
FROM
    connectors
WHERE
    provider = @provider
    AND settings @> @settings::jsonb
ORDER BY
    created_at, id
`

	if len(settings) == 0 {
		return fmt.Errorf("connector settings filter is empty")
	}

	encoded, err := json.Marshal(settings)
	if err != nil {
		return fmt.Errorf("cannot encode connector settings filter: %w", err)
	}

	rows, err := conn.Query(ctx, q, pgx.StrictNamedArgs{
		"provider": provider,
		"settings": string(encoded),
	})
	if err != nil {
		return fmt.Errorf("cannot query connectors: %w", err)
	}

	connectors, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Connector])
	if err != nil {
		return fmt.Errorf("cannot collect connectors: %w", err)
	}

	*c = connectors

	return nil
}

// LoadConnectorIDsByProvider lists every connector of provider. The asset
// sync claim has no tenant scope, so this is not limited to one organization.
func LoadConnectorIDsByProvider(
	ctx context.Context,
	conn pg.Querier,
	provider ConnectorProvider,
) ([]gid.GID, error) {
	q := `
SELECT
    id
FROM
    connectors
WHERE
    provider = @provider
ORDER BY
    id
`

	rows, err := conn.Query(ctx, q, pgx.StrictNamedArgs{"provider": provider})
	if err != nil {
		return nil, fmt.Errorf("cannot query connector ids: %w", err)
	}

	type connectorID struct {
		ID gid.GID `db:"id"`
	}

	collected, err := pgx.CollectRows(rows, pgx.RowToStructByName[connectorID])
	if err != nil {
		return nil, fmt.Errorf("cannot collect connector ids: %w", err)
	}

	ids := make([]gid.GID, len(collected))
	for i, row := range collected {
		ids[i] = row.ID
	}

	return ids, nil
}

// LoadInventoryProvidersByOrganizationID lists providers that own an
// inventory row. Fully discovered rows are included only when
// includeDiscovered is true, matching the inventory asset lists.
func LoadInventoryProvidersByOrganizationID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
	includeDiscovered bool,
) ([]ConnectorProvider, error) {
	q := fmt.Sprintf(`
SELECT DISTINCT
	provider
FROM
	connectors
WHERE
	%s
	AND organization_id = @organization_id
	AND id IN (
		SELECT
			connector_id
		FROM
			assets
		WHERE
			%s
			AND organization_id = @organization_id
			AND connector_id IS NOT NULL
			AND (
				@include_discovered::boolean
				OR connector_id IS NULL
				OR kind IS NULL
				OR external_id IS NULL
			)
	)
ORDER BY
	provider ASC
`, scope.SQLFragment(), scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"organization_id":    organizationID,
		"include_discovered": includeDiscovered,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return nil, fmt.Errorf("cannot query inventory asset providers: %w", err)
	}

	providers, err := pgx.CollectRows(rows, pgx.RowTo[ConnectorProvider])
	if err != nil {
		return nil, fmt.Errorf("cannot collect inventory asset providers: %w", err)
	}

	if providers == nil {
		return []ConnectorProvider{}, nil
	}

	return providers, nil
}
