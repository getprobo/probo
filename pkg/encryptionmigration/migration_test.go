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

package encryptionmigration

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/kms"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/pg"
	"go.gearno.de/kit/worker"
	"go.probo.inc/probo/internal/test"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/crypto/cipher"
	"go.probo.inc/probo/pkg/gid"
)

const nextPrefix = "v2:"

var (
	tenant      = gid.NewTenantID()
	orgID       = gid.New(tenant, coredata.OrganizationEntityType)
	connectorID = gid.New(tenant, coredata.ConnectorEntityType)
)

type backend struct {
	writer           string
	wrongKey         bool
	onEncrypt        func(gid.TenantID, string)
	onEncryptContext func(map[string]string, string)
	corrupt          string
	decrypts         int
}

func (b *backend) WriteKey() string { return b.writer }

func (b *backend) IsCurrent(data []byte) bool {
	return bytes.HasPrefix(data, []byte(nextPrefix)) == (b.writer == "v2")
}

// Fixtures use a human-readable key:value payload so SQL assertions can check
// exact contents and malformed values without ':' fail decryption.
func (b *backend) Encrypt(_ context.Context, tenantID gid.TenantID, data []byte) ([]byte, error) {
	if b.onEncrypt != nil {
		b.onEncrypt(tenantID, string(data))
	}

	return b.seal(data), nil
}

func (b *backend) EncryptWithContext(_ context.Context, encryptionContext map[string]string, data []byte) ([]byte, error) {
	if b.onEncryptContext != nil {
		b.onEncryptContext(encryptionContext, string(data))
	}

	return b.seal(data), nil
}

func (b *backend) seal(data []byte) []byte {
	value := data
	if b.corrupt != "" && string(value) == b.corrupt {
		value = []byte("wrong:plaintext")
	}

	result := string(value)
	if (b.writer == "v2") != b.wrongKey {
		result = nextPrefix + result
	}

	return []byte(result)
}

func (b *backend) Decrypt(_ context.Context, _ gid.TenantID, data []byte) ([]byte, error) {
	return b.open(data)
}

func (b *backend) DecryptWithContext(_ context.Context, _ map[string]string, data []byte) ([]byte, error) {
	return b.open(data)
}

func (b *backend) open(data []byte) ([]byte, error) {
	b.decrypts++

	plain := bytes.TrimPrefix(data, []byte(nextPrefix))
	if !bytes.Contains(plain, []byte(":")) {
		return nil, fmt.Errorf("private error: %s", data)
	}

	return bytes.Clone(plain), nil
}

// Give each test a private session and temporary tables
// so it cannot migrate another test's fixtures. The pool also detects nested acquires.
func database(t *testing.T) *pg.Client {
	t.Helper()

	// Install the real request schema and the shared Slack owner predicate.
	test.PGClient(t)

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
			_, err := conn.Exec(ctx, "SET search_path TO pg_temp, public")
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
CREATE TEMP TABLE connectors (id text PRIMARY KEY, provider text, encrypted_connection bytea NOT NULL, settings jsonb, tenant_id text, organization_id text);
CREATE TEMP TABLE certificates (id text PRIMARY KEY, encrypted_ssl_private_key bytea, tenant_id text);
CREATE TEMP TABLE cached_certificates (domain text PRIMARY KEY, private_key_pem text NOT NULL);
CREATE TEMP TABLE webhook_subscriptions (id text PRIMARY KEY, encrypted_signing_secret bytea NOT NULL, tenant_id text, organization_id text);
CREATE TEMP TABLE slackbot_installations (id text PRIMARY KEY, encrypted_access_token bytea NOT NULL, encrypted_refresh_token bytea, tenant_id text, organization_id text);
CREATE TEMP TABLE slackbot_bind_callbacks (team_id text, user_id text, encrypted_response_url bytea NOT NULL, PRIMARY KEY (team_id, user_id));
CREATE TEMP TABLE slackbot_interactive_commands (id text PRIMARY KEY, encrypted_payload bytea NOT NULL, tenant_id text, organization_id text);
CREATE TEMP TABLE encryption_migration (LIKE public.encryption_migration INCLUDING ALL);
CREATE TEMP TABLE asana_webhook_handshakes (nonce text PRIMARY KEY, secret_ciphertext bytea NOT NULL, connector_id text);`,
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
	return base64.StdEncoding.EncodeToString([]byte("hook_secret:" + value))
}

func startMigration(t *testing.T, db *pg.Client, target string) {
	t.Helper()
	exec(t, db, `INSERT INTO encryption_migration (target) VALUES ($1)`, target)
}

// Advance the database clock between claims rather than sleeping. Recreate
// the handler for each page to exercise restart and replica handoff.
func runPass(t *testing.T, db *pg.Client, target Keyring) (Stats, error) {
	t.Helper()

	var total Stats

	for range 200 {
		exec(t, db, `UPDATE encryption_migration SET available_at = '-infinity'`)
		h := handler{db: db, target: target}
		task, err := h.Claim(t.Context())
		require.NoError(t, err)

		stats, done, err := h.process(t.Context(), task)
		total.Scanned += stats.Scanned
		total.Migrated += stats.Migrated

		total.Conflicts += stats.Conflicts
		if done || err != nil {
			return total, err
		}
	}

	t.Fatal("pass did not finish")

	return total, nil
}

func TestWorker_RequiresMatchingRequest(t *testing.T) {
	t.Parallel()
	db := database(t)
	ctx := t.Context()
	h := handler{db: db, target: &backend{writer: "v2"}}

	check(t, db, `SELECT NOT EXISTS (SELECT FROM encryption_migration)`)

	_, err := h.Claim(ctx)
	require.ErrorIs(t, err, worker.ErrNoTask)

	startMigration(t, db, "v1")
	exec(t, db, `UPDATE encryption_migration SET available_at = '-infinity', updated_at = '-infinity'`)

	_, err = h.Claim(ctx)
	require.ErrorIs(t, err, worker.ErrNoTask)
	check(t, db, `SELECT target = 'v1' AND updated_at = '-infinity' FROM encryption_migration`)

	err = db.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		_, err := conn.Exec(ctx, `INSERT INTO encryption_migration (target) VALUES ('v2')`)
		return err
	})

	var duplicate *pgconn.PgError

	require.ErrorAs(t, err, &duplicate)
	assert.Equal(t, "23505", duplicate.Code)

	exec(t, db, `DELETE FROM encryption_migration WHERE target = 'v1'`)
	startMigration(t, db, "v2")
	check(t, db, `SELECT source_index IS NULL AND updated_at IS NULL FROM encryption_migration`)

	task, err := h.Claim(ctx)
	require.NoError(t, err)
	check(t, db, `SELECT lease_id IS NOT NULL AND available_at > now() FROM encryption_migration`)
	require.NoError(t, h.Process(ctx, task))
	check(t, db, `SELECT target = 'v2' AND source_index = 1 AND lease_id IS NULL AND last_pass_at IS NULL FROM encryption_migration`)
}

func TestWorker_DeleteAndReinsertFencesClaims(t *testing.T) {
	t.Parallel()
	db := database(t)
	ctx := t.Context()
	h := handler{db: db, target: &backend{writer: "v2"}}
	exec(t, db, `INSERT INTO connectors VALUES ($1, 'ASANA', 'connection:token', NULL, $2, $3)`, connectorID, tenant, orgID)
	startMigration(t, db, "v2")

	stale, err := h.Claim(ctx)
	require.NoError(t, err)

	exec(t, db, `DELETE FROM encryption_migration WHERE target = 'v2'`)
	require.Error(t, h.Process(ctx, stale))
	_, err = h.Claim(ctx)
	require.ErrorIs(t, err, worker.ErrNoTask)

	startMigration(t, db, "v2")

	current, err := h.Claim(ctx)
	require.NoError(t, err)
	require.Error(t, h.Process(ctx, stale))
	check(t, db, `SELECT encrypted_connection = 'connection:token' FROM connectors`)
	require.NoError(t, h.Process(ctx, current))
	check(t, db, `SELECT encrypted_connection = 'v2:connection:token' FROM connectors`)
}

func TestWorker_StopFencesPurgeAndCheckpoint(t *testing.T) {
	t.Parallel()
	db := database(t)
	ctx := t.Context()
	h := handler{db: db, target: &backend{writer: "v2"}}
	exec(t, db, `INSERT INTO cached_certificates VALUES ('example.org', 'sensitive')`)
	exec(t, db, `INSERT INTO encryption_migration (target, source_index) VALUES ('v2', $1)`, len(sources))

	stale, err := h.Claim(ctx)
	require.NoError(t, err)
	exec(t, db, `DELETE FROM encryption_migration WHERE target = 'v2'`)
	startMigration(t, db, "v1")
	other := handler{db: db, target: &backend{writer: "v1"}}
	current, err := other.Claim(ctx)
	require.NoError(t, err)
	assert.Zero(t, current.source)
	require.Error(t, h.Process(ctx, stale))
	check(t, db, `SELECT COUNT(*) = 1 FROM cached_certificates`)
	require.NoError(t, other.Process(ctx, current))
	check(t, db, `SELECT target = 'v1' AND source_index = 1 FROM encryption_migration`)
}

func TestWorker_LeaseFencesExpiredClaims(t *testing.T) {
	t.Parallel()
	db := database(t)
	startMigration(t, db, "v2")
	ctx := t.Context()
	exec(t, db, `INSERT INTO connectors VALUES ($1, 'ASANA', 'connection:token', NULL, $2, $3)`, connectorID, tenant, orgID)
	h := handler{db: db, target: &backend{writer: "v2"}}
	stale, err := h.Claim(ctx)
	require.NoError(t, err)
	_, err = h.Claim(ctx)
	require.ErrorIs(t, err, worker.ErrNoTask)
	exec(t, db, `UPDATE encryption_migration SET available_at = '-infinity'`)
	other := handler{db: db, target: &backend{writer: "v1"}}
	_, err = other.Claim(ctx)
	require.ErrorIs(t, err, worker.ErrNoTask)
	current, err := h.Claim(ctx)
	require.NoError(t, err)
	require.Error(t, h.Process(ctx, stale))
	check(t, db, `SELECT encrypted_connection = 'connection:token' FROM connectors`)
	require.NoError(t, h.Process(ctx, current))
	check(t, db, `SELECT encrypted_connection = 'v2:connection:token' FROM connectors`)

	_, err = h.Claim(ctx)
	assert.ErrorIs(t, err, worker.ErrNoTask)
}

func TestWorker_BoundsAndResumes(t *testing.T) {
	t.Parallel()
	db := database(t)
	startMigration(t, db, "v2")

	ids := make([]string, 100)
	for i := range ids {
		ids[i] = gid.New(tenant, coredata.ConnectorEntityType).String()
	}

	exec(t, db, `INSERT INTO connectors SELECT unnest($1::text[]), 'ASANA', 'connection:token', NULL, $2, $3`, ids, tenant, orgID)
	h := handler{db: db, target: &backend{writer: "v2"}}
	task, err := h.Claim(t.Context())
	require.NoError(t, err)
	require.NoError(t, h.Process(t.Context(), task))
	check(t, db, `SELECT count(*) = $1 FROM connectors WHERE encrypted_connection = 'v2:connection:token'`, batchSize)
	stats, err := runPass(t, db, h.target)
	require.NoError(t, err)
	assert.Equal(t, 100-batchSize, stats.Scanned)
	assert.Equal(t, stats.Scanned, stats.Migrated)
}

func TestWorker_RotateAndRetireKeys(t *testing.T) {
	t.Parallel()

	type request struct {
		KeyID             string `json:"KeyId"`
		EncryptionContext map[string]string
		CiphertextBlob    []byte
		Plaintext         []byte
	}

	var mu sync.Mutex

	records := make(map[string]request)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input request
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			// A wrong-tenant rejection cancels concurrent chunk uploads.
			if r.Context().Err() == nil {
				t.Errorf("cannot decode KMS request: %v", err)
			}

			return
		}

		mu.Lock()
		defer mu.Unlock()

		output := request{KeyID: input.KeyID}

		switch r.Header.Get("X-Amz-Target") {
		case "TrentService.Encrypt":
			assert.LessOrEqual(t, len(input.Plaintext), 4096)
			key := fmt.Sprint(len(records))
			records[key] = input
			output.CiphertextBlob = []byte(key)
		case "TrentService.Decrypt":
			original := records[string(input.CiphertextBlob)]
			if input.KeyID != original.KeyID || !maps.Equal(input.EncryptionContext, original.EncryptionContext) {
				http.Error(w, "unexpected key or context", http.StatusBadRequest)
				return
			}

			output.Plaintext = original.Plaintext
		default:
			t.Errorf("unexpected KMS operation")
		}

		assert.NoError(t, json.NewEncoder(w).Encode(output))
	}))
	t.Cleanup(server.Close)
	client := kms.New(kms.Options{
		Region: "eu-west-1", BaseEndpoint: &server.URL,
		Credentials: credentials.NewStaticCredentialsProvider("test", "test", ""), RetryMaxAttempts: 1,
	})

	const prefix = "arn:aws:kms:eu-west-1:123456789012:key/"

	old := cipher.EncryptionKey{1}
	keys := map[string]cipher.Backend{
		"v1": old,
		"v2": cipher.NewKMS(client, prefix+"12345678-1234-1234-1234-123456789012"),
		"v3": cipher.NewKMS(client, prefix+"12345678-1234-1234-1234-123456789013"),
		"v4": cipher.EncryptionKey{4},
	}
	db := database(t)
	ctx := t.Context()
	plain := bytes.Repeat([]byte("fixture"), 2000)
	legacy, err := cipher.Encrypt(plain, old)
	require.NoError(t, err)
	exec(t, db, `INSERT INTO connectors VALUES ($1, 'ASANA', $2, NULL, $3, $4)`, connectorID, legacy, tenant, orgID)
	exec(t, db, `INSERT INTO slackbot_bind_callbacks VALUES ('ab', 'c', $1)`, legacy)
	// Released commands had a global queue ID, even after establishing ownership.
	commandID := gid.New(gid.NilTenant, coredata.SlackbotInteractiveCommandEntityType)
	exec(t, db, `INSERT INTO slackbot_interactive_commands VALUES ($1, $2, $3, $4)`, commandID, legacy, tenant, orgID)

	// Both remote and local keys can rotate independently. Only the current
	// key must be necessary after each successful pass, including reversal.
	for _, writer := range []string{"v2", "v3", "v4", "v1"} {
		ring, err := cipher.NewKeyring(keys, writer)
		require.NoError(t, err)
		startMigration(t, db, writer)
		stats, err := runPass(t, db, ring)
		require.NoError(t, err)
		exec(t, db, `DELETE FROM encryption_migration WHERE target = $1`, writer)
		assert.Equal(t, Stats{Scanned: 3, Migrated: 3}, stats)

		only, err := cipher.NewKeyring(map[string]cipher.Backend{writer: keys[writer]}, writer)
		require.NoError(t, err)

		var sealed, callback, command []byte

		require.NoError(t, db.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
			return conn.QueryRow(ctx, `SELECT encrypted_connection, encrypted_response_url, encrypted_payload
FROM connectors CROSS JOIN slackbot_bind_callbacks CROSS JOIN slackbot_interactive_commands`).Scan(&sealed, &callback, &command)
		}))

		for _, data := range [][]byte{command, sealed} {
			assert.True(t, only.IsCurrent(data))

			got, err := only.Decrypt(ctx, tenant, data)
			require.NoError(t, err)
			assert.Equal(t, plain, got)

			_, err = only.Decrypt(ctx, gid.NewTenantID(), data)
			require.Error(t, err)

			_, err = only.DecryptWithContext(ctx, coredata.SlackbotBindCallbackEncryptionContext("ab", "c"), data)
			require.Error(t, err)
		}

		assert.True(t, only.IsCurrent(callback))

		got, err := only.DecryptWithContext(ctx, coredata.SlackbotBindCallbackEncryptionContext("ab", "c"), callback)
		require.NoError(t, err)
		assert.Equal(t, plain, got)

		for _, wrong := range []map[string]string{
			coredata.SlackbotBindCallbackEncryptionContext("other", "c"),
			coredata.SlackbotBindCallbackEncryptionContext("ab", "other"),
			coredata.SlackbotBindCallbackEncryptionContext("a", "bc"),
		} {
			_, err = only.DecryptWithContext(ctx, wrong, callback)
			require.Error(t, err)
		}

		_, err = only.Decrypt(ctx, tenant, callback)
		require.Error(t, err)
	}
}

func TestWorker_PurgesLegacyPlaintextCacheInBatches(t *testing.T) {
	t.Parallel()
	db := database(t)
	exec(t, db, `INSERT INTO cached_certificates SELECT i::text, 'sensitive' FROM generate_series(1, $1::int) i`, batchSize+1)

	target := &backend{writer: "v2"}

	check(t, db, `SELECT COUNT(*) = $1 FROM cached_certificates`, batchSize+1)
	exec(t, db, `INSERT INTO encryption_migration (target, source_index) VALUES ('v2', $1)`, len(sources)-1)
	h := handler{db: db, target: target}
	task, err := h.Claim(t.Context())
	require.NoError(t, err)
	require.NoError(t, h.Process(t.Context(), task))
	check(t, db, `SELECT COUNT(*) = 1 FROM cached_certificates`)
	check(t, db, `SELECT last_pass_at IS NULL FROM encryption_migration`)

	_, err = runPass(t, db, target)
	require.NoError(t, err)
	check(t, db, `SELECT COUNT(*) = 0 FROM cached_certificates`)
	check(t, db, `SELECT source_index = 0 AND last_pass_at IS NOT NULL AND available_at > now() FROM encryption_migration`)
}

func TestSources_PersistedOrder(t *testing.T) {
	t.Parallel()

	want := []string{
		"connectors.encrypted_connection",
		"certificates.encrypted_ssl_private_key",
		"webhook_subscriptions.encrypted_signing_secret",
		"slackbot_installations.encrypted_access_token",
		"slackbot_installations.encrypted_refresh_token",
		"slackbot_bind_callbacks.encrypted_response_url",
		"slackbot_interactive_commands.encrypted_payload",
		"asana_webhook_handshakes.secret_ciphertext",
		"connectors.settings.webhooks.secret",
	}
	require.Len(t, sources, len(want))

	for i, src := range sources {
		assert.Equal(t, want[i], src.name)
	}
}

func TestWorker_MigrateAndRollBack(t *testing.T) {
	t.Parallel()
	db := database(t)
	startMigration(t, db, "v2")
	exec(t, db, `INSERT INTO connectors VALUES ($1, 'SLACK', '', '{"webhooks":{"42":{"secret":"not base64"}}}', $2, $3)`, gid.New(tenant, coredata.ConnectorEntityType), tenant, orgID)
	exec(t, db, `INSERT INTO certificates VALUES ($1, NULL, $3), ($2, 'private_key_pem:key', $3)`, gid.New(tenant, coredata.CertificateEntityType), gid.New(tenant, coredata.CertificateEntityType), tenant)
	exec(t, db, `INSERT INTO webhook_subscriptions VALUES ($1, 'signing_secret:signature', $2, $3)`, gid.New(tenant, coredata.WebhookSubscriptionEntityType), tenant, orgID)
	exec(
		t,
		db,
		`INSERT INTO slackbot_installations VALUES
($1, 'access_token:first', NULL, $3, $4),
($2, 'access_token:second', 'refresh_token:refresh', $3, $5)`,
		gid.New(tenant, coredata.SlackbotInstallationEntityType),
		gid.New(tenant, coredata.SlackbotInstallationEntityType),
		tenant,
		orgID,
		gid.New(tenant, coredata.OrganizationEntityType),
	)
	exec(t, db, `INSERT INTO slackbot_bind_callbacks VALUES ('team', 'user', 'response_url:url')`)
	exec(t, db, `INSERT INTO asana_webhook_handshakes VALUES ('reserved', '', $1), ('active', 'hook_secret:handshake', $1), ('orphaned-reservation', '', 'missing')`, connectorID)

	settings := fmt.Sprintf(
		`{"future":9007199254740993,"webhooks":{"1":{"secret":"%s","nonce":"n","new":[1,2]},"2":{"secret":"%s"},"3":{"secret":""}}}`,
		encoded("one"),
		encoded("two"),
	)
	exec(t, db, `INSERT INTO connectors VALUES ($1, 'ASANA', 'connection:token', $2, $3, $4)`, connectorID, settings, tenant, orgID)

	const count = 10

	target := &backend{
		writer: "v2",
		onEncrypt: func(tenantID gid.TenantID, data string) {
			assert.Equal(t, tenant, tenantID, data)
		},
		onEncryptContext: func(encCtx map[string]string, data string) {
			assert.Equal(t, "response_url:url", data)
			assert.Equal(t, coredata.SlackbotBindCallbackEncryptionContext("team", "user"), encCtx)
		},
	}
	stats, err := runPass(t, db, target)
	require.NoError(t, err)
	assert.Equal(t, Stats{Scanned: count, Migrated: count}, stats)
	assert.Equal(t, 2*count, target.decrypts, "decrypt each original and its replacement")

	stats, err = runPass(t, db, target)
	require.NoError(t, err)
	assert.Equal(t, Stats{Scanned: count}, stats)
	assert.Equal(t, 2*count, target.decrypts, "skip values already marked with the writer")

	exec(t, db, `DELETE FROM encryption_migration WHERE target = 'v2'`)
	startMigration(t, db, "v1")
	stats, err = runPass(t, db, &backend{writer: "v1"})
	require.NoError(t, err)
	assert.Equal(t, Stats{Scanned: count, Migrated: count}, stats)
	check(t, db, `SELECT settings = $1::jsonb AND encrypted_connection = 'connection:token' FROM connectors WHERE id=$2`, settings, connectorID)
	check(t, db, `SELECT encrypted_refresh_token IS NULL FROM slackbot_installations WHERE encrypted_access_token='access_token:first'`)
	check(t, db, `SELECT secret_ciphertext = '' FROM asana_webhook_handshakes WHERE nonce='reserved'`)
}

func TestRun_ConcurrentUpdates(t *testing.T) {
	t.Parallel()
	db := database(t)
	startMigration(t, db, "v2")
	exec(
		t,
		db,
		`INSERT INTO connectors VALUES ($1, 'ASANA', 'connection:old', $2, $3, $4)`,
		connectorID,
		fmt.Sprintf(`{"webhooks":{"1":{"secret":"%s"},"2":{"secret":"%s"}}}`, encoded("old"), encoded("unchanged")),
		tenant,
		orgID,
	)

	exec(t, db, `INSERT INTO slackbot_bind_callbacks VALUES ('team', 'user', 'response_url:old')`)

	target := &backend{
		writer: "v2",
		onEncrypt: func(_ gid.TenantID, data string) {
			switch data {
			case "connection:old":
				exec(t, db, `UPDATE connectors SET encrypted_connection = 'connection:new'`)
			case "hook_secret:old":
				exec(
					t,
					db,
					`UPDATE connectors SET settings = jsonb_set(settings, '{webhooks,1,secret}', to_jsonb($1::text)) || '{"concurrent":true}'`,
					encoded("new"),
				)
			}
		},
		onEncryptContext: func(_ map[string]string, data string) {
			if data == "response_url:old" {
				exec(t, db, `UPDATE slackbot_bind_callbacks SET encrypted_response_url = 'response_url:new'`)
			}
		},
	}
	stats, err := runPass(t, db, target)
	require.NoError(t, err)
	assert.Equal(t, Stats{Scanned: 4, Migrated: 1, Conflicts: 3}, stats)
	check(
		t,
		db,
		`SELECT encrypted_connection = 'connection:new' AND settings->>'concurrent' = 'true' AND settings#>>'{webhooks,1,secret}' = $1 FROM connectors`,
		encoded("new"),
	)
	check(t, db, `SELECT encrypted_response_url = 'response_url:new' FROM slackbot_bind_callbacks`)

	target.onEncrypt = nil
	target.onEncryptContext = nil
	stats, err = runPass(t, db, target)
	require.NoError(t, err)
	assert.Equal(t, Stats{Scanned: 4, Migrated: 3}, stats)
	check(t, db, `SELECT encrypted_connection = 'v2:connection:new' FROM connectors`)
	check(t, db, `SELECT encrypted_response_url = 'v2:response_url:new' FROM slackbot_bind_callbacks`)
}

func TestRun_RejectCorruptReplacementAndResume(t *testing.T) {
	t.Parallel()
	db := database(t)
	startMigration(t, db, "v2")

	first := gid.New(tenant, coredata.CertificateEntityType)
	second := first
	first[len(first)-1], second[len(second)-1] = 0, 1
	exec(t, db, `INSERT INTO certificates VALUES ($1, 'private_key_pem:first', $3), ($2, 'private_key_pem:sensitive', $3)`, first, second, tenant)

	target := &backend{writer: "v2", corrupt: "private_key_pem:sensitive"}
	stats, err := runPass(t, db, target)
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "sensitive")
	assert.Equal(t, Stats{Scanned: 2, Migrated: 1}, stats)
	check(t, db, `SELECT encrypted_ssl_private_key = 'private_key_pem:sensitive' FROM certificates WHERE id=$1`, second)

	target.corrupt = ""
	stats, err = runPass(t, db, target)
	require.NoError(t, err)
	assert.Equal(t, Stats{Scanned: 2, Migrated: 1}, stats)
}

func TestRun_RejectWrongWriterFormat(t *testing.T) {
	t.Parallel()
	db := database(t)
	startMigration(t, db, "v2")
	exec(t, db, `INSERT INTO certificates VALUES ($1, 'private_key_pem:old', $2)`, gid.New(tenant, coredata.CertificateEntityType), tenant)
	stats, err := runPass(t, db, &backend{writer: "v2", wrongKey: true})
	require.Error(t, err)
	assert.Equal(t, Stats{Scanned: 1}, stats)
	check(t, db, `SELECT encrypted_ssl_private_key = 'private_key_pem:old' FROM certificates`)
}

func TestRun_RejectInvalidAsanaSecret(t *testing.T) {
	t.Parallel()
	db := database(t)
	startMigration(t, db, "v2")
	exec(t, db, `INSERT INTO connectors VALUES ($1, 'ASANA', '', '{"webhooks":{"1":{"secret":"sensitive!"}}}', $2, $3)`, connectorID, tenant, orgID)
	_, err := runPass(t, db, &backend{writer: "v2"})
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "sensitive")
	check(t, db, `SELECT settings#>>'{webhooks,1,secret}' = 'sensitive!' FROM connectors`)
}

func TestRun_RejectUnprovenTenant(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name  string
		query string
		args  []any
	}{
		{"malformed tenant", `INSERT INTO connectors VALUES ($1, 'ASANA', 'connection:token', NULL, 'invalid', $2)`, []any{connectorID, orgID}},
		{"wrong organization tenant on current value", `INSERT INTO connectors VALUES ($1, 'ASANA', 'v2:connection:token', NULL, $2, $3)`, []any{connectorID, tenant, gid.New(gid.NewTenantID(), coredata.OrganizationEntityType)}},
		{"missing organization", `INSERT INTO webhook_subscriptions VALUES ($1, 'signing_secret:value', $2, NULL)`, []any{gid.New(tenant, coredata.WebhookSubscriptionEntityType), tenant}},
		{"mismatched certificate", `INSERT INTO certificates VALUES ($1, 'private_key_pem:key', $2)`, []any{gid.New(gid.NewTenantID(), coredata.CertificateEntityType), tenant}},
		{"empty tenant", `INSERT INTO certificates VALUES ($1, 'private_key_pem:key', $2)`, []any{gid.New(gid.NilTenant, coredata.CertificateEntityType), gid.NilTenant}},
		{"invalid installation ID", `INSERT INTO slackbot_installations VALUES ('bad', 'access_token:value', NULL, $1, $2)`, []any{tenant, orgID}},
		{"missing connector", `INSERT INTO asana_webhook_handshakes VALUES ('nonce', 'hook_secret:token', $1)`, []any{connectorID}},
		{"wrong connector provider", `WITH owner AS (INSERT INTO connectors VALUES ($1, 'SLACK', '', NULL, $2, $3) RETURNING id)
INSERT INTO asana_webhook_handshakes SELECT 'nonce', 'hook_secret:token', id FROM owner`, []any{connectorID, tenant, orgID}},
		{"empty callback team", `INSERT INTO slackbot_bind_callbacks VALUES ('', 'user', 'response_url:url')`, nil},
		{"empty callback user", `INSERT INTO slackbot_bind_callbacks VALUES ('team', '', 'response_url:url')`, nil},
		{"unresolved interactive command", `INSERT INTO slackbot_interactive_commands VALUES ('id', 'payload')`, nil},
		{"wrong command tenant", `INSERT INTO slackbot_interactive_commands VALUES ($1, 'payload', $2, $3)`, []any{gid.New(gid.NewTenantID(), coredata.SlackbotInteractiveCommandEntityType), tenant, orgID}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			db := database(t)
			startMigration(t, db, "v2")
			exec(t, db, test.query, test.args...)

			target := &backend{writer: "v2"}
			stats, err := runPass(t, db, target)
			require.Error(t, err)
			assert.Zero(t, stats.Migrated)
			assert.Zero(t, target.decrypts)
			check(t, db, `SELECT last_pass_at IS NULL AND lease_id IS NOT NULL FROM encryption_migration`)
		})
	}
}

func TestRun_ConcurrentOwnerChanges(t *testing.T) {
	t.Parallel()
	db := database(t)
	startMigration(t, db, "v2")

	otherConnector := gid.New(tenant, coredata.ConnectorEntityType)
	otherOrg := gid.New(tenant, coredata.OrganizationEntityType)
	exec(
		t,
		db,
		`INSERT INTO connectors VALUES
($1, 'ASANA', 'connection:token', $2, $3, $4),
($5, 'ASANA', '', NULL, $3, $4)`,
		connectorID,
		fmt.Sprintf(`{"webhooks":{"1":{"secret":"%s"}}}`, encoded("old")),
		tenant,
		orgID,
		otherConnector,
	)
	exec(t, db, `INSERT INTO asana_webhook_handshakes VALUES ('nonce', 'hook_secret:token', $1)`, connectorID)

	// Changing even a same-tenant owner must invalidate the snapshot.
	commandID := gid.New(tenant, coredata.SlackbotInteractiveCommandEntityType)
	exec(t, db, `INSERT INTO slackbot_interactive_commands VALUES ($1, 'payload:command', $2, $3)`, commandID, tenant, orgID)

	target := &backend{writer: "v2"}
	handshake := true
	target.onEncrypt = func(_ gid.TenantID, data string) {
		switch data {
		case "connection:token":
			exec(t, db, `UPDATE connectors SET organization_id = $1 WHERE id = $2`, otherOrg, connectorID)
		case "payload:command":
			exec(t, db, `UPDATE slackbot_interactive_commands SET organization_id = $1`, otherOrg)
		case "hook_secret:token", "hook_secret:old":
			if handshake {
				exec(t, db, `UPDATE asana_webhook_handshakes SET connector_id = $1`, otherConnector)

				handshake = false
			} else {
				exec(t, db, `UPDATE connectors SET organization_id = $1 WHERE id = $2`, orgID, connectorID)
			}
		}
	}
	stats, err := runPass(t, db, target)
	require.NoError(t, err)
	assert.Equal(t, Stats{Scanned: 4, Conflicts: 4}, stats)

	target.onEncrypt = nil
	stats, err = runPass(t, db, target)
	require.NoError(t, err)
	assert.Equal(t, Stats{Scanned: 4, Migrated: 4}, stats)
}

func TestRun_ConcurrentParentChanges(t *testing.T) {
	t.Parallel()
	db := database(t)
	startMigration(t, db, "v2")
	exec(t, db, `INSERT INTO connectors VALUES ($1, 'ASANA', '', NULL, $2, $3)`, connectorID, tenant, orgID)
	exec(t, db, `INSERT INTO asana_webhook_handshakes VALUES ('nonce', 'hook_secret:token', $1)`, connectorID)

	// Neither the foreign key nor the old ciphertext changes on the child.
	target := &backend{writer: "v2"}
	target.onEncrypt = func(_ gid.TenantID, data string) {
		if data == "hook_secret:token" {
			exec(t, db, `UPDATE connectors SET organization_id = $1`, gid.New(tenant, coredata.OrganizationEntityType))
		}
	}
	stats, err := runPass(t, db, target)
	require.NoError(t, err)
	assert.Equal(t, Stats{Scanned: 1, Conflicts: 1}, stats)
	check(t, db, `SELECT secret_ciphertext = 'hook_secret:token' FROM asana_webhook_handshakes`)
}

func TestRun_NestedSecretsAcrossTenantPages(t *testing.T) {
	t.Parallel()
	db := database(t)
	startMigration(t, db, "v2")

	tenants := []gid.TenantID{tenant, gid.NewTenantID()}
	for _, id := range tenants {
		exec(
			t,
			db,
			`INSERT INTO connectors
SELECT $1, 'ASANA', '', jsonb_build_object('webhooks', jsonb_object_agg(i::text, jsonb_build_object('secret', $2::text))), $3, $4
FROM generate_series(1, $5::int) i`,
			gid.New(id, coredata.ConnectorEntityType),
			encoded("token"),
			id,
			gid.New(id, coredata.OrganizationEntityType),
			batchSize+1,
		)
	}

	counts := make(map[gid.TenantID]int)
	target := &backend{writer: "v2", onEncrypt: func(tenantID gid.TenantID, data string) {
		assert.Equal(t, "hook_secret:token", data)

		counts[tenantID]++
	}}
	stats, err := runPass(t, db, target)
	require.NoError(t, err)

	want := len(tenants) * (batchSize + 1)
	assert.Equal(t, Stats{Scanned: want, Migrated: want}, stats)

	for _, id := range tenants {
		assert.Equal(t, batchSize+1, counts[id])
	}
}
