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

package coredata_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/internal/test"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/crypto/hash"
	"go.probo.inc/probo/pkg/gid"
)

func TestAgentEnrollmentMigration(t *testing.T) {
	t.Parallel()

	client := test.PGClient(t)
	rollback := errors.New("roll back test schema")
	tenantID := gid.NewTenantID()
	schema := pgx.Identifier{"migration_" + tenantID.String()}.Sanitize()

	err := client.WithTx(t.Context(), func(ctx context.Context, tx pg.Tx) error {
		exec := func(query string, args ...any) {
			t.Helper()

			_, err := tx.Exec(ctx, query, args...)
			require.NoError(t, err)
		}

		migrate := func(version string) {
			t.Helper()

			sql, err := coredata.Migrations.ReadFile("migrations/" + version + ".sql")
			require.NoError(t, err)
			exec(string(sql))
		}

		exec("CREATE SCHEMA " + schema)
		exec("SET LOCAL search_path TO " + schema + ", public")
		exec("CREATE TABLE organizations (id TEXT PRIMARY KEY)")
		exec("CREATE TABLE iam_membership_profiles (id TEXT PRIMARY KEY)")
		migrate("20260710T120000Z")
		migrate("20260711T094136Z")
		migrate("20260728T174416Z")
		migrate("20260729T171926Z")
		migrate("20260910T083858Z")

		exec(`INSERT INTO organizations VALUES ('org')`)
		exec(`
INSERT INTO devices (
    id, tenant_id, organization_id, state, api_key_hash, hardware_uuid, hostname,
    platform, os_version, agent_version, enrolled_at, last_seen_at, revoked_at,
    deleted_at, created_at, updated_at
) VALUES
    ('active', $1, 'org', 'ACTIVE', 'key', 'uuid', 'host', 'LINUX', '1', 'v1', now(), now(), NULL, NULL, now(), now()),
    ('old', $1, 'org', 'REVOKED', 'old', 'uuid', 'host', 'LINUX', '1', 'v0', now(), now(), now(), NULL, now(), now()),
    ('deleted', $1, 'org', 'REVOKED', 'deleted', NULL, NULL, NULL, NULL, NULL, NULL, NULL, now(), now(), now(), now()),
    ('pending', $1, 'org', 'PENDING', 'pending', NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, now(), now()),
    ('invite', $1, 'org', 'PENDING', NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, now(), now())
`, tenantID)
		exec(`INSERT INTO device_enrollment_tokens VALUES ('token', $1, 'invite', 'hash', now(), now())`, tenantID)
		exec(`
INSERT INTO device_postures (
    id, tenant_id, organization_id, device_id, check_key, status, observed_at, created_at,
    correlation_id, version, agent_version
) VALUES ('posture', $1, 'org', 'old', 'SCREEN_LOCK', 'PASS', now(), now(), 'report', 'v1', 'v0')
`, tenantID)

		orgID := gid.New(tenantID, coredata.OrganizationEntityType)
		deviceID := gid.New(tenantID, coredata.DeviceEntityType)
		keyHash := hash.SHA256String("existing agent")

		exec(`UPDATE organizations SET id = $1`, orgID)
		exec(`UPDATE devices SET id = $1, api_key_hash = $2 WHERE id = 'active'`, deviceID, keyHash)

		migrate("20261217T170820Z")

		var enrollment coredata.AgentEnrollment
		require.NoError(t, enrollment.LoadByAPIKeyHash(ctx, tx, keyHash))
		assert.Equal(t, deviceID, enrollment.DeviceID)
		assert.Equal(t, orgID, enrollment.OrganizationID)
		assert.Equal(t, tenantID, enrollment.ID.TenantID())
		assert.Equal(t, coredata.AgentEnrollmentEntityType, enrollment.ID.EntityType())
		assert.ErrorIs(t, enrollment.LoadByAPIKeyHash(ctx, tx, []byte("old")), coredata.ErrResourceNotFound)
		assert.ErrorIs(t, enrollment.LoadByAPIKeyHash(ctx, tx, []byte("deleted")), coredata.ErrResourceNotFound)

		result, err := tx.Exec(ctx, `
INSERT INTO agent_enrollments (id, tenant_id, organization_id, device_id, state, created_at, updated_at)
SELECT 'duplicate', tenant_id, organization_id, device_id, 'PENDING', now(), now()
FROM agent_enrollments WHERE state = 'ACTIVE'
ON CONFLICT (device_id) WHERE revoked_at IS NULL DO NOTHING
`)
		require.NoError(t, err)
		assert.Zero(t, result.RowsAffected())

		for _, query := range []string{
			`SELECT count(*) = 5 FROM agent_enrollments`,
			`SELECT last_seen_at = now() AND enrolled_at = now() AND agent_version = 'v1'
                FROM agent_enrollments WHERE state = 'ACTIVE'`,
			`SELECT api_key_hash = 'pending' AND state = 'PENDING' FROM agent_enrollments WHERE device_id = 'pending'`,
			`SELECT state = 'REVOKED' AND revoked_at = now() FROM agent_enrollments WHERE device_id = 'deleted'`,
			`SELECT hashed_value = 'hash' AND a.device_id = 'invite'
                FROM device_enrollment_tokens t JOIN agent_enrollments a ON a.id = t.agent_enrollment_id`,
			`SELECT p.agent_version = 'v0' AND a.device_id = 'old' AND a.state = 'REVOKED'
                FROM device_postures p JOIN agent_enrollments a ON a.id = p.agent_enrollment_id`,
		} {
			var ok bool
			require.NoError(t, tx.QueryRow(ctx, query).Scan(&ok))
			require.True(t, ok, query)
		}

		return rollback
	})
	require.ErrorIs(t, err, rollback)
}
