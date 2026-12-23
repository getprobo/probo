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
	"go.probo.inc/probo/pkg/crypto/cipher"
)

const batchSize = 100

type (
	// Stats counts individual ciphertexts, not rows. Pending counts non-target
	// values in verify-only mode. Conflicts count skipped conditional writes.
	Stats struct {
		Scanned, Migrated, Pending, Conflicts int
	}

	source struct {
		name       string
		purpose    string
		selectSQL  string
		updateSQL  string
		jsonSecret bool
		allowEmpty bool
	}

	record struct {
		ID   string
		Sub  string
		Data []byte
	}

	migration struct {
		db         *pg.Client
		target     cipher.Backend
		toKMS      bool
		verifyOnly bool
		stats      Stats
	}
)

func column(table, key, subkey, purpose string, allowEmpty bool) source {
	if subkey == "" {
		subkey = "''::text"
	}

	return source{
		name:       table + "." + purpose,
		purpose:    purpose,
		allowEmpty: allowEmpty,
		selectSQL: fmt.Sprintf(
			`SELECT %s AS id, %s AS sub, %s AS data FROM %s`,
			key,
			subkey,
			purpose,
			table,
		),
		updateSQL: fmt.Sprintf(
			`UPDATE %[1]s SET %[2]s = @new WHERE (%[3]s, %[4]s) = (@id, @sub) AND %[2]s = @old`,
			table,
			purpose,
			key,
			subkey,
		),
	}
}

var sources = []source{
	column("connectors", "id", "", "encrypted_connection", true),
	column("certificates", "id", "", "encrypted_ssl_private_key", true),
	column("webhook_subscriptions", "id", "", "encrypted_signing_secret", false),
	column("slackbot_installations", "id", "", "encrypted_access_token", false),
	column("slackbot_installations", "id", "", "encrypted_refresh_token", true),
	column("slackbot_bind_callbacks", "team_id", "user_id", "encrypted_response_url", false),
	column("slackbot_interactive_commands", "id", "", "encrypted_payload", false),
	column("asana_webhook_handshakes", "nonce", "", "secret_ciphertext", true),
	{
		name:       "connectors.settings.webhooks.secret",
		purpose:    "secret_ciphertext",
		jsonSecret: true,
		selectSQL: `
SELECT id, hook.key AS sub, hook.value -> 'secret' AS data
FROM connectors
CROSS JOIN LATERAL jsonb_each(NULLIF(settings -> 'webhooks', 'null'::jsonb)) AS hook
WHERE provider = 'ASANA' AND hook.value ->> 'secret' <> ''`,
		updateSQL: `
UPDATE connectors
SET settings = jsonb_set(settings, ARRAY['webhooks', @sub::text, 'secret'], @new::jsonb, false)
WHERE id = @id AND provider = 'ASANA'
    AND settings #> ARRAY['webhooks', @sub::text, 'secret'] = @old::jsonb`,
	},
}

// Run makes a single pass with a dual reader configured to write the requested
// format. Re-run after conflicts or failures, and verify before retiring a key.
func Run(
	ctx context.Context,
	db *pg.Client,
	target cipher.Backend,
	toKMS bool,
	verifyOnly bool,
) (Stats, error) {
	m := migration{db: db, target: target, toKMS: toKMS, verifyOnly: verifyOnly}
	for _, src := range sources {
		if err := m.scan(ctx, src); err != nil {
			if ctx.Err() != nil {
				err = ctx.Err()
			}

			return m.stats, fmt.Errorf("cannot process %s: %w", src.name, err)
		}
	}

	// Older replicas can repopulate the unlogged plaintext TLS cache during
	// the first rollout. Only the encrypted certificates table is authoritative.
	err := db.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if !verifyOnly {
				if _, err := conn.Exec(ctx, `DELETE FROM cached_certificates`); err != nil {
					return errors.New("cannot purge cached_certificates")
				}

				return nil
			}

			var found bool
			if err := conn.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM cached_certificates)`).Scan(&found); err != nil {
				return errors.New("cannot check cached_certificates")
			}

			if found {
				return errors.New("cached_certificates still contains legacy private keys; drain old replicas and rerun migration")
			}

			return nil
		},
	)
	if err != nil {
		return m.stats, fmt.Errorf("cannot complete certificate cache cleanup: %w", err)
	}

	return m.stats, nil
}

func (m *migration) scan(ctx context.Context, src source) error {
	query := fmt.Sprintf(
		`SELECT id, sub, data FROM (%s) AS secrets
WHERE (id, sub) >= (@id, @sub) AND (@first OR (id, sub) <> (@id, @sub))
ORDER BY id, sub LIMIT @limit`,
		src.selectSQL,
	)
	args := pgx.StrictNamedArgs{"id": "", "sub": "", "first": true, "limit": batchSize}

	for {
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
			return errors.New("cannot read ciphertext batch")
		}

		for _, row := range batch {
			if len(row.Data) == 0 && src.allowEmpty {
				continue
			}

			m.stats.Scanned++
			if err := m.process(ctx, src, row); err != nil {
				return fmt.Errorf("cannot process ciphertext %d: %w", m.stats.Scanned, err)
			}
		}

		if len(batch) < batchSize {
			return nil
		}

		last := batch[len(batch)-1]
		args["id"], args["sub"], args["first"] = last.ID, last.Sub, false
	}
}

func (m *migration) process(ctx context.Context, src source, row record) error {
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

	atTarget := cipher.IsKMS(data) == m.toKMS
	if atTarget && !m.verifyOnly {
		return nil
	}

	plain, err := m.target.Decrypt(ctx, src.purpose, data)
	if err != nil {
		return errors.New("cannot decrypt stored value")
	}
	defer clear(plain)

	if m.verifyOnly {
		if !atTarget {
			m.stats.Pending++
		}

		return nil
	}

	next, err := m.target.Encrypt(ctx, src.purpose, plain)
	if err != nil {
		return errors.New("cannot encrypt replacement")
	}

	if len(next) == 0 || cipher.IsKMS(next) != m.toKMS {
		return errors.New("cannot migrate to unexpected ciphertext format")
	}

	verified, err := m.target.Decrypt(ctx, src.purpose, next)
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
	args := pgx.StrictNamedArgs{"id": row.ID, "sub": row.Sub, "old": row.Data, "new": next}

	var updated bool

	err := m.db.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			result, err := conn.Exec(ctx, src.updateSQL, args)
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
