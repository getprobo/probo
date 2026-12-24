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

package encryptionmigration_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"net"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/encryptionmigration"
)

const kmsPrefix = "ProboKMS\x01"

type backend struct {
	toKMS     bool
	onEncrypt func(string)
	corrupt   string
	decrypts  int
}

func (b *backend) Encrypt(_ context.Context, purpose string, data []byte) ([]byte, error) {
	if b.onEncrypt != nil {
		b.onEncrypt(purpose)
	}

	value := string(data)
	if value == b.corrupt {
		value = "wrong plaintext"
	}

	result := purpose + ":" + value
	if b.toKMS {
		result = kmsPrefix + result
	}

	return []byte(result), nil
}

func (b *backend) Decrypt(_ context.Context, purpose string, data []byte) ([]byte, error) {
	b.decrypts++

	value, ok := bytes.CutPrefix(bytes.TrimPrefix(data, []byte(kmsPrefix)), []byte(purpose+":"))
	if !ok {
		return nil, fmt.Errorf("private error: %s", data)
	}

	return value, nil
}

// Run scans entire tables. Give each test a private session and temporary tables
// so it cannot migrate another test's fixtures. The pool also detects nested acquires.
func database(t *testing.T) *pg.Client {
	t.Helper()

	dsn := os.Getenv("PROBO_TEST_PG_URL")
	if dsn == "" {
		dsn = "postgres://probod:probod@localhost:5432/probod_test"
	}

	cfg, err := pgx.ParseConfig(dsn)
	require.NoError(t, err)
	db, err := pg.NewClient(
		pg.WithAddr(net.JoinHostPort(cfg.Host, fmt.Sprint(cfg.Port))),
		pg.WithDatabase(cfg.Database),
		pg.WithUser(cfg.User),
		pg.WithPassword(cfg.Password),
		pg.WithRegisterer(prometheus.NewRegistry()),
		pg.WithPoolSize(1),
	)
	require.NoError(t, err)
	t.Cleanup(db.Close)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	err = db.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			_, err := conn.Exec(ctx, "SET search_path TO pg_temp")
			return err
		},
	)
	if err != nil && os.Getenv("PROBO_TEST_PG_URL") == "" {
		t.Skipf("local test database unavailable: %v", err)
	}

	require.NoError(t, err)
	exec(
		t,
		db,
		`
CREATE TEMP TABLE connectors (id text PRIMARY KEY, provider text, encrypted_connection bytea NOT NULL, settings jsonb);
CREATE TEMP TABLE certificates (id text PRIMARY KEY, encrypted_ssl_private_key bytea);
CREATE TEMP TABLE cached_certificates (domain text PRIMARY KEY, private_key_pem text NOT NULL);
CREATE TEMP TABLE webhook_subscriptions (id text PRIMARY KEY, encrypted_signing_secret bytea NOT NULL);
CREATE TEMP TABLE slackbot_installations (id text PRIMARY KEY, encrypted_access_token bytea NOT NULL, encrypted_refresh_token bytea);
CREATE TEMP TABLE slackbot_bind_callbacks (team_id text, user_id text, encrypted_response_url bytea NOT NULL, PRIMARY KEY (team_id, user_id));
CREATE TEMP TABLE slackbot_interactive_commands (id text PRIMARY KEY, encrypted_payload bytea NOT NULL);
CREATE TEMP TABLE asana_webhook_handshakes (nonce text PRIMARY KEY, secret_ciphertext bytea NOT NULL);`,
	)

	return db
}

func exec(t *testing.T, db *pg.Client, query string, args ...any) {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	err := db.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			_, err := conn.Exec(ctx, query, args...)
			return err
		},
	)
	require.NoError(t, err)
}

func check(t *testing.T, db *pg.Client, query string, args ...any) {
	t.Helper()

	var ok bool

	err := db.WithConn(
		t.Context(),
		func(ctx context.Context, conn pg.Querier) error {
			return conn.QueryRow(ctx, query, args...).Scan(&ok)
		},
	)
	require.NoError(t, err)
	assert.True(t, ok, query)
}

func encoded(value string) string {
	return base64.StdEncoding.EncodeToString([]byte("secret_ciphertext:" + value))
}

func TestRun_PurgesLegacyPlaintextCache(t *testing.T) {
	t.Parallel()
	db := database(t)
	exec(t, db, `INSERT INTO cached_certificates VALUES ('test.example', 'sensitive')`)

	target := &backend{toKMS: true}

	_, err := encryptionmigration.Run(t.Context(), db, target, true, true)
	assert.ErrorContains(t, err, "cached_certificates")
	check(t, db, `SELECT COUNT(*) = 1 FROM cached_certificates`)

	_, err = encryptionmigration.Run(t.Context(), db, target, true, false)
	require.NoError(t, err)
	check(t, db, `SELECT COUNT(*) = 0 FROM cached_certificates`)

	_, err = encryptionmigration.Run(t.Context(), db, target, true, true)
	require.NoError(t, err)
}

func TestRun_MigrateVerifyAndRollBack(t *testing.T) {
	t.Parallel()
	db := database(t)
	exec(
		t,
		db,
		`
INSERT INTO connectors VALUES ('other', 'SLACK', '', '{"webhooks":{"42":{"secret":"not base64"}}}');
INSERT INTO certificates VALUES ('a', NULL), ('b', 'encrypted_ssl_private_key:key');
INSERT INTO webhook_subscriptions VALUES ('a', 'encrypted_signing_secret:signature');
INSERT INTO slackbot_installations VALUES ('a', 'encrypted_access_token:first', NULL), ('b', 'encrypted_access_token:second', 'encrypted_refresh_token:refresh');
INSERT INTO slackbot_bind_callbacks SELECT 'team', i::text, 'encrypted_response_url:url' FROM generate_series(1, 257) AS i;
INSERT INTO slackbot_bind_callbacks VALUES ('team2', '1', 'encrypted_response_url:another');
INSERT INTO slackbot_interactive_commands VALUES ('a', 'encrypted_payload:payload');
INSERT INTO asana_webhook_handshakes VALUES ('reserved', ''), ('active', 'secret_ciphertext:handshake');`,
	)

	settings := fmt.Sprintf(
		`{"future":9007199254740993,"webhooks":{"1":{"secret":"%s","nonce":"n","new":[1,2]},"2":{"secret":"%s"},"3":{"secret":""}}}`,
		encoded("one"),
		encoded("two"),
	)
	exec(t, db, `INSERT INTO connectors VALUES ('a', 'ASANA', 'encrypted_connection:token', $1)`, settings)

	const count = 268

	ctx := t.Context()
	target := &backend{toKMS: true}
	stats, err := encryptionmigration.Run(ctx, db, target, true, true)
	require.NoError(t, err)
	assert.Equal(t, encryptionmigration.Stats{Scanned: count, Pending: count}, stats)
	assert.Equal(t, count, target.decrypts)

	stats, err = encryptionmigration.Run(ctx, db, target, true, false)
	require.NoError(t, err)
	assert.Equal(t, encryptionmigration.Stats{Scanned: count, Migrated: count}, stats)
	assert.Equal(t, 3*count, target.decrypts)

	for _, verifyOnly := range []bool{false, true} {
		stats, err = encryptionmigration.Run(ctx, db, target, true, verifyOnly)
		require.NoError(t, err)
		assert.Equal(t, encryptionmigration.Stats{Scanned: count}, stats)
	}

	stats, err = encryptionmigration.Run(ctx, db, &backend{}, false, false)
	require.NoError(t, err)
	assert.Equal(t, encryptionmigration.Stats{Scanned: count, Migrated: count}, stats)
	check(t, db, `SELECT settings = $1::jsonb AND encrypted_connection = 'encrypted_connection:token' FROM connectors WHERE id='a'`, settings)
	check(t, db, `SELECT encrypted_refresh_token IS NULL FROM slackbot_installations WHERE id='a'`)
	check(t, db, `SELECT secret_ciphertext = '' FROM asana_webhook_handshakes WHERE nonce='reserved'`)
	check(t, db, `SELECT encrypted_response_url = 'encrypted_response_url:another' FROM slackbot_bind_callbacks WHERE team_id='team2'`)
}

func TestRun_ConcurrentUpdates(t *testing.T) {
	t.Parallel()
	db := database(t)
	exec(
		t,
		db,
		`INSERT INTO connectors VALUES ('a', 'ASANA', 'encrypted_connection:old', $1)`,
		fmt.Sprintf(`{"webhooks":{"1":{"secret":"%s"},"2":{"secret":"%s"}}}`, encoded("old"), encoded("unchanged")),
	)

	target := &backend{
		toKMS: true,
		onEncrypt: func(purpose string) {
			switch purpose {
			case "encrypted_connection":
				exec(t, db, `UPDATE connectors SET encrypted_connection = 'encrypted_connection:new'`)
			case "secret_ciphertext":
				exec(
					t,
					db,
					`UPDATE connectors SET settings = jsonb_set(settings, '{webhooks,1,secret}', to_jsonb($1::text)) || '{"concurrent":true}'`,
					encoded("new"),
				)
			}
		},
	}
	stats, err := encryptionmigration.Run(t.Context(), db, target, true, false)
	require.NoError(t, err)
	assert.Equal(t, encryptionmigration.Stats{Scanned: 3, Migrated: 1, Conflicts: 2}, stats)
	check(
		t,
		db,
		`SELECT encrypted_connection = 'encrypted_connection:new' AND settings->>'concurrent' = 'true' AND settings#>>'{webhooks,1,secret}' = $1 FROM connectors`,
		encoded("new"),
	)
}

func TestRun_RejectCorruptReplacementAndResume(t *testing.T) {
	t.Parallel()
	db := database(t)
	exec(t, db, `INSERT INTO certificates VALUES ('a', 'encrypted_ssl_private_key:first'), ('b', 'encrypted_ssl_private_key:sensitive')`)

	target := &backend{toKMS: true, corrupt: "sensitive"}
	stats, err := encryptionmigration.Run(t.Context(), db, target, true, false)
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "sensitive")
	assert.Equal(t, encryptionmigration.Stats{Scanned: 2, Migrated: 1}, stats)
	check(t, db, `SELECT encrypted_ssl_private_key = 'encrypted_ssl_private_key:sensitive' FROM certificates WHERE id='b'`)

	target.corrupt = ""
	stats, err = encryptionmigration.Run(t.Context(), db, target, true, false)
	require.NoError(t, err)
	assert.Equal(t, encryptionmigration.Stats{Scanned: 2, Migrated: 1}, stats)
}

func TestRun_VerifyRejectsUnreadableTarget(t *testing.T) {
	t.Parallel()
	db := database(t)
	exec(t, db, `INSERT INTO certificates VALUES ('a', $1)`, []byte(kmsPrefix+"sensitive"))
	stats, err := encryptionmigration.Run(t.Context(), db, &backend{toKMS: true}, true, true)
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "sensitive")
	assert.Equal(t, encryptionmigration.Stats{Scanned: 1}, stats)
}

func TestRun_RejectWrongWriterFormat(t *testing.T) {
	t.Parallel()
	db := database(t)
	exec(t, db, `INSERT INTO certificates VALUES ('a', 'encrypted_ssl_private_key:old')`)
	stats, err := encryptionmigration.Run(t.Context(), db, &backend{}, true, false)
	require.Error(t, err)
	assert.Equal(t, encryptionmigration.Stats{Scanned: 1}, stats)
	check(t, db, `SELECT encrypted_ssl_private_key = 'encrypted_ssl_private_key:old' FROM certificates`)
}

func TestRun_RejectInvalidAsanaSecret(t *testing.T) {
	t.Parallel()
	db := database(t)
	exec(t, db, `INSERT INTO connectors VALUES ('a', 'ASANA', '', '{"webhooks":{"1":{"secret":"sensitive!"}}}')`)
	_, err := encryptionmigration.Run(t.Context(), db, &backend{toKMS: true}, true, false)
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "sensitive")
	check(t, db, `SELECT settings#>>'{webhooks,1,secret}' = 'sensitive!' FROM connectors`)
}
