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
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/internal/test"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

func TestSlackbotInteractiveCommand_SkipsUnresolvedRowsUntilRetention(t *testing.T) {
	t.Parallel()

	client := test.PGClient(t)
	org, scope := newInstallStateClaimOrganization(t, client, "legacy command owner")
	now := time.Now().UTC()
	old := now.Add(-24 * time.Hour)
	id := gid.New(gid.NilTenant, coredata.SlackbotInteractiveCommandEntityType)
	ownedID := gid.New(gid.NilTenant, coredata.SlackbotInteractiveCommandEntityType)
	digest := []byte(id.String())
	rollback := errors.New("roll back command fixtures")
	err := client.WithTx(
		t.Context(),
		func(ctx context.Context, tx pg.Tx) error {
			_, err := tx.Exec(
				ctx,
				`INSERT INTO slackbot_interactive_commands
				 (id, request_digest, encrypted_payload, attempt_count, max_attempts, created_at, updated_at, tenant_id, organization_id)
				 VALUES ($1, $2, $3, 0, 5, $4, $4, NULL, NULL),
				        ($5, $6, $3, 0, 5, $7, $7, $8, $9)`,
				id,
				digest,
				[]byte("legacy"),
				old,
				ownedID,
				[]byte(ownedID.String()),
				old.Add(time.Minute),
				org.TenantID,
				org.ID,
			)
			require.NoError(t, err)

			var command coredata.SlackbotInteractiveCommand
			require.NoError(t, command.ClaimNextForUpdateSkipLocked(ctx, tx, now))
			require.Equal(t, ownedID, command.ID)
			tenant, err := command.PayloadTenant()
			require.NoError(t, err)
			assert.Equal(t, org.TenantID, tenant)
			assert.Equal(t, &org.ID, command.OrganizationID)
			command.ProcessedAt = &now
			command.ProcessingStartedAt = nil
			require.NoError(t, command.UpdateProcessingState(ctx, tx))

			_, err = tx.Exec(
				ctx,
				`UPDATE slackbot_interactive_commands SET processing_started_at = $2 WHERE id = $1`,
				id,
				old,
			)
			require.NoError(t, err)
			require.NoError(t, coredata.ResetStaleSlackbotInteractiveCommands(ctx, tx, now, time.Hour))
			require.NoError(t, command.LoadByRequestDigest(ctx, tx, digest))
			assert.Nil(t, command.OrganizationID)
			assert.Nil(t, command.TenantID)
			assert.NotNil(t, command.ProcessingStartedAt)
			assert.Zero(t, command.AttemptCount)

			_, err = tx.Exec(
				ctx,
				`UPDATE slackbot_interactive_commands SET processing_started_at = NULL, dead_lettered_at = $2 WHERE id = $1`,
				id,
				old,
			)
			require.NoError(t, err)

			replay := coredata.NewSlackbotInteractiveCommand(scope, org.ID, digest, []byte("replacement"))
			inserted, err := replay.Insert(ctx, tx)
			require.NoError(t, err)
			assert.False(t, inserted)

			reset, err := replay.ResetDeadLetteredByRequestDigest(ctx, tx, now)
			require.NoError(t, err)
			assert.False(t, reset)

			deleted, err := coredata.DeleteDeadLetteredSlackbotInteractiveCommandsBefore(ctx, tx, now, 100)
			require.NoError(t, err)
			assert.GreaterOrEqual(t, deleted, int64(1))
			require.ErrorIs(t, command.LoadByRequestDigest(ctx, tx, digest), coredata.ErrResourceNotFound)

			_, err = tx.Exec(
				ctx,
				`INSERT INTO slackbot_interactive_commands
				 (id, request_digest, encrypted_payload, attempt_count, max_attempts, processed_at, created_at, updated_at, tenant_id, organization_id)
				 VALUES ($1, $2, $3, 1, 5, $4, $4, $4, NULL, NULL)`,
				id,
				digest,
				[]byte("legacy"),
				old,
			)
			require.NoError(t, err)

			deleted, err = coredata.DeleteCompletedSlackbotInteractiveCommandsBefore(ctx, tx, now, 100)
			require.NoError(t, err)
			assert.GreaterOrEqual(t, deleted, int64(1))
			require.ErrorIs(t, command.LoadByRequestDigest(ctx, tx, digest), coredata.ErrResourceNotFound)

			return rollback
		},
	)
	require.ErrorIs(t, err, rollback)
}

func TestSlackbotInteractiveCommand_RejectsNewUnscopedCommands(t *testing.T) {
	t.Parallel()

	tenant := gid.NewTenantID()
	org := gid.New(tenant, coredata.OrganizationEntityType)

	scope := coredata.NewScopeFromObjectID(org)
	for _, mutate := range []func(*coredata.SlackbotInteractiveCommand){
		func(c *coredata.SlackbotInteractiveCommand) { c.TenantID = nil },
		func(c *coredata.SlackbotInteractiveCommand) { c.OrganizationID = nil },
		func(c *coredata.SlackbotInteractiveCommand) { c.TenantID = new(gid.NewTenantID()) },
		func(c *coredata.SlackbotInteractiveCommand) {
			c.OrganizationID = new(gid.New(tenant, coredata.IdentityEntityType))
		},
		func(c *coredata.SlackbotInteractiveCommand) { c.ID = gid.New(tenant, coredata.SlackbotEventEntityType) },
		func(c *coredata.SlackbotInteractiveCommand) {
			c.ID = gid.New(gid.NilTenant, coredata.SlackbotInteractiveCommandEntityType)
		},
	} {
		command := coredata.NewSlackbotInteractiveCommand(scope, org, []byte("digest"), []byte("payload"))
		mutate(command)
		inserted, err := command.Insert(t.Context(), nil)
		assert.Error(t, err)
		assert.False(t, inserted)
	}
}

func TestSlackbotInteractiveCommand_ProcessingCannotChangeOwner(t *testing.T) {
	t.Parallel()

	client := test.PGClient(t)
	organization, scope := newInstallStateClaimOrganization(t, client, "interactive command owner")
	other, _ := newInstallStateClaimOrganization(t, client, "other command owner")
	digest := []byte(organization.ID.String())
	command := coredata.NewSlackbotInteractiveCommand(scope, organization.ID, digest, []byte("payload"))
	command.ProcessingOwnerToken = new("db925d27-29ad-4cf0-b5c4-3be58d30dc15")
	command.ProcessingStartedAt = new(time.Now())
	err := client.WithTx(
		t.Context(),
		func(ctx context.Context, tx pg.Tx) error {
			inserted, err := command.Insert(ctx, tx)
			require.NoError(t, err)
			require.True(t, inserted)

			command.OrganizationID = &other.ID
			command.TenantID = &other.TenantID
			command.ProcessedAt = new(time.Now())
			assert.Error(t, command.UpdateProcessingState(ctx, tx))

			return nil
		},
	)
	require.NoError(t, err)
	stored := loadSlackbotInteractiveCommand(t, client, digest)
	assert.Equal(t, &organization.ID, stored.OrganizationID)
	assert.Equal(t, &organization.TenantID, stored.TenantID)
	assert.Nil(t, stored.ProcessedAt)
}

func TestResetStaleSlackbotInteractiveCommands_RequeuesWhenAttemptsRemain(t *testing.T) {
	t.Parallel()

	pgClient := test.PGClient(t)
	now := time.Now().UTC()
	command := insertStaleSlackbotInteractiveCommand(t, pgClient, now, 1)

	require.NoError(
		t,
		pgClient.WithConn(
			t.Context(),
			func(ctx context.Context, conn pg.Querier) error {
				return coredata.ResetStaleSlackbotInteractiveCommands(
					ctx,
					conn,
					now,
					10*time.Minute,
				)
			},
		),
	)

	persisted := loadSlackbotInteractiveCommand(t, pgClient, command.RequestDigest)
	assert.Nil(t, persisted.ProcessingStartedAt)
	require.NotNil(t, persisted.NextAttemptAt)
	assert.WithinDuration(t, now, *persisted.NextAttemptAt, time.Second)
	assert.Nil(t, persisted.DeadLetteredAt)
	require.NotNil(t, persisted.LastError)
	assert.Equal(t, "Slack interactive command processing lease expired", *persisted.LastError)
}

func TestResetStaleSlackbotInteractiveCommands_DeadLettersWhenAttemptsExhausted(t *testing.T) {
	t.Parallel()

	pgClient := test.PGClient(t)
	now := time.Now().UTC()
	command := insertStaleSlackbotInteractiveCommand(
		t,
		pgClient,
		now,
		coredata.SlackbotInteractiveCommandDefaultMaxAttempts,
	)

	require.NoError(
		t,
		pgClient.WithConn(
			t.Context(),
			func(ctx context.Context, conn pg.Querier) error {
				return coredata.ResetStaleSlackbotInteractiveCommands(
					ctx,
					conn,
					now,
					10*time.Minute,
				)
			},
		),
	)

	persisted := loadSlackbotInteractiveCommand(t, pgClient, command.RequestDigest)
	assert.Nil(t, persisted.ProcessingStartedAt)
	assert.Nil(t, persisted.NextAttemptAt)
	require.NotNil(t, persisted.DeadLetteredAt)
	assert.WithinDuration(t, now, *persisted.DeadLetteredAt, time.Second)
	require.NotNil(t, persisted.LastError)
	assert.Equal(t, "Slack interactive command processing lease expired", *persisted.LastError)
}

func insertStaleSlackbotInteractiveCommand(
	t *testing.T,
	pgClient *pg.Client,
	now time.Time,
	attemptCount int,
) *coredata.SlackbotInteractiveCommand {
	t.Helper()

	digest := []byte(gid.New(gid.NilTenant, coredata.SlackbotInteractiveCommandEntityType).String())
	startedAt := now.Add(-time.Hour)
	org, scope := newInstallStateClaimOrganization(t, pgClient, "stale interactive command")
	command := coredata.NewSlackbotInteractiveCommand(scope, org.ID, digest, []byte("payload"))
	command.ProcessingStartedAt = &startedAt
	command.AttemptCount = attemptCount

	require.NoError(
		t,
		pgClient.WithConn(
			t.Context(),
			func(ctx context.Context, conn pg.Querier) error {
				_, err := command.Insert(ctx, conn)

				return err
			},
		),
	)
	t.Cleanup(
		func() {
			_ = pgClient.WithConn(
				context.Background(),
				func(ctx context.Context, conn pg.Querier) error {
					_, err := conn.Exec(
						ctx,
						`DELETE FROM slackbot_interactive_commands WHERE id = $1`,
						command.ID,
					)

					return err
				},
			)
		},
	)

	return command
}

func loadSlackbotInteractiveCommand(
	t *testing.T,
	pgClient *pg.Client,
	requestDigest []byte,
) *coredata.SlackbotInteractiveCommand {
	t.Helper()

	var persisted coredata.SlackbotInteractiveCommand

	require.NoError(
		t,
		pgClient.WithConn(
			t.Context(),
			func(ctx context.Context, conn pg.Querier) error {
				return persisted.LoadByRequestDigest(ctx, conn, requestDigest)
			},
		),
	)

	return &persisted
}
