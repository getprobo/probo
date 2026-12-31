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

// Package encryptionmigration moves stored application ciphertext between backends.
package encryptionmigration

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/crypto/cipher"
	"go.probo.inc/probo/pkg/gid"
)

const batchSize = 8

type (
	// Keyring identifies the writer without exposing the underlying providers.
	Keyring interface {
		cipher.Backend
		WriteKey() string
		IsCurrent([]byte) bool
	}

	// Stats counts individual ciphertexts, not rows. Conflicts count skipped
	// conditional writes.
	Stats struct {
		Scanned, Migrated, Conflicts int
	}

	source struct {
		name              string
		ownerType         uint16
		selectSQL         string
		updateSQL         string
		compositeKey      bool
		jsonSecret        bool
		allowEmpty        bool
		indirectOwner     bool
		slackBindCallback bool
	}

	record struct {
		ID             string
		Sub            string
		Data           []byte
		OwnerID        string
		TenantID       string
		OrganizationID string
	}

	migration struct {
		db     *pg.Client
		target Keyring
		claim  *claim
		stats  Stats
	}
)

func column(table, columnName string, ownerType uint16, allowEmpty bool) source {
	return source{
		name:       table + "." + columnName,
		ownerType:  ownerType,
		allowEmpty: allowEmpty,
		selectSQL: fmt.Sprintf(
			`SELECT id, ''::text AS sub, %s AS data, id AS owner_id, tenant_id, organization_id FROM %s`,
			columnName,
			table,
		),
		updateSQL: fmt.Sprintf(
			`UPDATE %[1]s SET %[2]s = @new WHERE id = @id AND %[2]s = @old
    AND tenant_id = @tenant_id AND organization_id = @organization_id`,
			table,
			columnName,
		),
	}
}

// Source indexes are persisted. Do not reorder them across deployments.
var sources = []source{
	column("connectors", "encrypted_connection", coredata.ConnectorEntityType, true),
	{
		name:       "certificates.encrypted_ssl_private_key",
		ownerType:  coredata.CertificateEntityType,
		allowEmpty: true,
		selectSQL: `
SELECT id, ''::text AS sub, encrypted_ssl_private_key AS data, id AS owner_id, tenant_id, ''::text AS organization_id
FROM certificates`,
		updateSQL: `
UPDATE certificates SET encrypted_ssl_private_key = @new
WHERE id = @id AND tenant_id = @tenant_id AND encrypted_ssl_private_key = @old`,
	},
	column("webhook_subscriptions", "encrypted_signing_secret", coredata.WebhookSubscriptionEntityType, false),
	column("slackbot_installations", "encrypted_access_token", coredata.SlackbotInstallationEntityType, false),
	column("slackbot_installations", "encrypted_refresh_token", coredata.SlackbotInstallationEntityType, true),
	{
		name:              "slackbot_bind_callbacks.encrypted_response_url",
		compositeKey:      true,
		slackBindCallback: true,
		selectSQL: `
SELECT team_id AS id, user_id AS sub, encrypted_response_url AS data, ''::text AS owner_id, ''::text AS tenant_id, ''::text AS organization_id
FROM slackbot_bind_callbacks`,
		updateSQL: `
UPDATE slackbot_bind_callbacks SET encrypted_response_url = @new
WHERE team_id = @id AND user_id = @sub AND encrypted_response_url = @old`,
	},
	column("slackbot_interactive_commands", "encrypted_payload", coredata.SlackbotInteractiveCommandEntityType, false),
	// LEFT JOIN keeps orphaned ciphertext in the page. NULL owner columns
	// fail the scan rather than silently advancing the cursor. At write time
	// lock the owner through commit, even for changes to non-key columns.
	{
		name:          "asana_webhook_handshakes.secret_ciphertext",
		ownerType:     coredata.ConnectorEntityType,
		indirectOwner: true,
		selectSQL: `
SELECT h.nonce AS id, ''::text AS sub, h.secret_ciphertext AS data, h.connector_id AS owner_id, c.tenant_id, c.organization_id
FROM asana_webhook_handshakes h
LEFT JOIN connectors c ON c.id = h.connector_id AND c.provider = 'ASANA'
WHERE octet_length(h.secret_ciphertext) > 0`,
		updateSQL: `
UPDATE asana_webhook_handshakes SET secret_ciphertext = @new
WHERE nonce = @id AND connector_id = @owner_id AND secret_ciphertext = @old
    AND EXISTS (
        SELECT FROM connectors
        WHERE id = @owner_id AND provider = 'ASANA'
            AND tenant_id = @tenant_id AND organization_id = @organization_id
        FOR SHARE
    )`,
	},
	{
		name:         "connectors.settings.webhooks.secret",
		ownerType:    coredata.ConnectorEntityType,
		jsonSecret:   true,
		compositeKey: true,
		selectSQL: `
SELECT id, hook.key AS sub, hook.value -> 'secret' AS data, id AS owner_id, tenant_id, organization_id
FROM connectors
CROSS JOIN LATERAL jsonb_each(NULLIF(settings -> 'webhooks', 'null'::jsonb)) AS hook
WHERE provider = 'ASANA' AND hook.value ->> 'secret' <> ''`,
		updateSQL: `
UPDATE connectors
SET settings = jsonb_set(settings, ARRAY['webhooks', @sub::text, 'secret'], @new::jsonb, false)
WHERE id = @id AND provider = 'ASANA'
    AND tenant_id = @tenant_id AND organization_id = @organization_id
    AND settings #> ARRAY['webhooks', @sub::text, 'secret'] = @old::jsonb`,
	},
}

func (m *migration) page(ctx context.Context, src source) (bool, error) {
	// Lead with the composite index bound. The separate ID bound lets
	// PostgreSQL seek before expanding Asana hooks, even in generic plans.
	query := fmt.Sprintf(
		`SELECT id, sub, data, owner_id, tenant_id, organization_id FROM (%s) AS secrets
WHERE (id, sub) >= (COALESCE(@id, ''), COALESCE(@sub, ''))
    AND id >= COALESCE(@id, '')
    AND CASE WHEN @id IS NULL THEN TRUE ELSE (id, sub) <> (@id, @sub) END
ORDER BY id, sub LIMIT @limit`,
		src.selectSQL,
	)
	args := pgx.StrictNamedArgs{
		"id":    m.claim.id,
		"sub":   m.claim.sub,
		"limit": batchSize,
	}

	var batch []record

	err := m.db.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			rows, err := conn.Query(ctx, query, args)
			if err != nil {
				return err
			}

			batch, err = pgx.CollectRows(rows, pgx.RowToStructByPos[record])

			return err
		},
	)
	if err != nil {
		return false, errors.New("cannot read ciphertext batch")
	}

	for _, row := range batch {
		tenantID, encryptionContext, err := row.owner(src)
		if err != nil {
			return false, err
		}

		if len(row.Data) == 0 && src.allowEmpty {
			continue
		}

		m.stats.Scanned++
		if err := m.process(ctx, src, row, tenantID, encryptionContext); err != nil {
			return false, fmt.Errorf("cannot process ciphertext %d: %w", m.stats.Scanned, err)
		}
	}

	if len(batch) < batchSize {
		return false, nil
	}

	last := batch[len(batch)-1]
	m.claim.id, m.claim.sub = &last.ID, &last.Sub

	return true, nil
}

func (r record) owner(src source) (gid.TenantID, map[string]string, error) {
	if src.slackBindCallback {
		if r.ID == "" || r.Sub == "" {
			return gid.NilTenant, nil, errors.New("cannot validate Slack bind callback key")
		}

		return gid.NilTenant, coredata.SlackbotBindCallbackEncryptionContext(r.ID, r.Sub), nil
	}

	var tenantID gid.TenantID
	if err := tenantID.Scan(r.TenantID); err != nil || tenantID.String() != r.TenantID || !tenantID.IsValid() {
		return gid.NilTenant, nil, errors.New("cannot validate ciphertext tenant")
	}

	owner, err := gid.ParseGID(r.OwnerID)
	if err != nil || owner.EntityType() != src.ownerType || owner.String() != r.OwnerID {
		return gid.NilTenant, nil, errors.New("cannot validate ciphertext owner")
	}

	if src.ownerType == coredata.CertificateEntityType {
		if owner.TenantID() != tenantID {
			return gid.NilTenant, nil, errors.New("cannot validate ciphertext tenant")
		}

		return tenantID, nil, nil
	}

	org, err := gid.ParseGID(r.OrganizationID)
	if err != nil || org.EntityType() != coredata.OrganizationEntityType || org.String() != r.OrganizationID {
		return gid.NilTenant, nil, errors.New("cannot validate ciphertext organization")
	}

	if src.ownerType == coredata.SlackbotInteractiveCommandEntityType {
		command := coredata.SlackbotInteractiveCommand{ID: owner, TenantID: &tenantID, OrganizationID: &org}

		resolved, err := command.PayloadTenant()
		if err != nil {
			return gid.NilTenant, nil, err
		}

		return resolved, nil, nil
	}

	if owner.TenantID() != tenantID || org.TenantID() != tenantID {
		return gid.NilTenant, nil, errors.New("cannot validate ciphertext tenant")
	}

	return tenantID, nil, nil
}

func (m *migration) process(ctx context.Context, src source, row record, tenantID gid.TenantID, encryptionContext map[string]string) error {
	data := row.Data

	if src.jsonSecret {
		// Keep the original JSON string for the compare-and-swap, even for
		// non-canonical base64 encodings.
		var decoded []byte
		if len(data) == 0 || data[0] != '"' || json.Unmarshal(data, &decoded) != nil || len(decoded) == 0 {
			return errors.New("cannot decode webhook secret")
		}

		data = decoded
	}

	if m.target.IsCurrent(data) {
		return nil
	}

	var (
		plain []byte
		next  []byte
		err   error
	)
	if encryptionContext != nil {
		plain, err = m.target.DecryptWithContext(ctx, encryptionContext, data)
	} else {
		plain, err = m.target.Decrypt(ctx, tenantID, data)
	}

	if err != nil {
		return errors.New("cannot decrypt stored value")
	}

	defer clear(plain)

	if encryptionContext != nil {
		next, err = m.target.EncryptWithContext(ctx, encryptionContext, plain)
	} else {
		next, err = m.target.Encrypt(ctx, tenantID, plain)
	}

	if err != nil {
		return errors.New("cannot encrypt replacement")
	}

	if len(next) == 0 || !m.target.IsCurrent(next) {
		return errors.New("cannot migrate to unexpected ciphertext format")
	}

	var verified []byte
	if encryptionContext != nil {
		verified, err = m.target.DecryptWithContext(ctx, encryptionContext, next)
	} else {
		verified, err = m.target.Decrypt(ctx, tenantID, next)
	}

	defer clear(verified)

	if err != nil || !bytes.Equal(plain, verified) {
		return errors.New("cannot verify replacement plaintext")
	}

	if src.jsonSecret {
		next, err = json.Marshal(next)
		if err != nil {
			return errors.New("cannot encode webhook secret")
		}
	}

	return m.replace(ctx, src, row, next)
}

func (m *migration) replace(ctx context.Context, src source, row record, next []byte) error {
	args := pgx.StrictNamedArgs{
		"id":  row.ID,
		"old": row.Data,
		"new": next,
	}

	if !src.slackBindCallback {
		args["tenant_id"] = row.TenantID

		if src.ownerType != coredata.CertificateEntityType {
			args["organization_id"] = row.OrganizationID
		}
	}

	if src.indirectOwner {
		args["owner_id"] = row.OwnerID
	}

	if src.compositeKey {
		args["sub"] = row.Sub
	}

	var updated bool

	err := m.db.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := m.claim.lock(ctx, tx, m.target.WriteKey()); err != nil {
				return err
			}

			result, err := tx.Exec(ctx, src.updateSQL, args)
			updated = result.RowsAffected() == 1

			return err
		},
	)
	if err != nil {
		return errors.New("cannot write replacement")
	}

	if updated {
		m.stats.Migrated++
	} else {
		m.stats.Conflicts++
	}

	return nil
}
