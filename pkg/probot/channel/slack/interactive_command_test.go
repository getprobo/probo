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

package slack

import (
	"context"
	"crypto/sha256"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/crypto/cipher"
	"go.probo.inc/probo/pkg/gid"
)

type interactiveEncryptionHook struct {
	cipher.Backend
	beforeEncrypt func()
}

func (k interactiveEncryptionHook) Encrypt(ctx context.Context, tenantID gid.TenantID, raw []byte) ([]byte, error) {
	k.beforeEncrypt()

	return k.Backend.Encrypt(ctx, tenantID, raw)
}

func TestInteractiveCommandInbox_EncryptsForWorkspaceNotActor(t *testing.T) {
	t.Parallel()

	client, _, org := newQueueTestOrganization(t)
	teamID := uniqueSlackTeamID(t)
	insertActiveInstallation(t, client, org, teamID, "B1")
	payload := interactivePayload(teamID)
	digest := sha256.Sum256(payload)
	ring, err := cipher.NewKeyring(map[string]cipher.Backend{"v1": testEncryptionKey()}, "v1")
	require.NoError(t, err)

	inbox := NewInteractiveCommandInbox(client, ring)
	inserted, err := inbox.Enqueue(t.Context(), payload)
	require.NoError(t, err)
	assert.True(t, inserted)
	duplicate, err := inbox.Enqueue(t.Context(), payload)
	require.NoError(t, err)
	assert.False(t, duplicate)

	command := loadInteractiveCommand(t, client, digest[:])
	assert.Equal(t, &org, command.OrganizationID)
	assert.Equal(t, new(org.TenantID()), command.TenantID)
	assert.Equal(t, org.TenantID(), command.ID.TenantID())
	assert.Equal(t, coredata.SlackbotInteractiveCommandEntityType, command.ID.EntityType())
	plain, err := ring.Decrypt(t.Context(), org.TenantID(), command.EncryptedPayload)
	require.NoError(t, err)
	assert.Equal(t, payload, plain)

	_, err = ring.Decrypt(t.Context(), gid.NewTenantID(), command.EncryptedPayload)
	assert.Error(t, err)
}

func TestInteractiveCommandInbox_RejectsUnavailableInstallationBeforeEncryption(t *testing.T) {
	t.Parallel()

	client, _, org := newQueueTestOrganization(t)
	teamID := uniqueSlackTeamID(t)
	payload := interactivePayload(teamID)
	inbox := NewInteractiveCommandInbox(client, nil)
	inserted, err := inbox.Enqueue(t.Context(), payload)
	require.Error(t, err)
	assert.False(t, inserted)

	insertActiveInstallation(t, client, org, teamID, "B1")

	for _, status := range []coredata.SlackbotInstallationStatus{
		coredata.SlackbotInstallationStatusDisabled, coredata.SlackbotInstallationStatusActive,
	} {
		tenant := org.TenantID()
		if status == coredata.SlackbotInstallationStatusActive {
			tenant = gid.NewTenantID()
		}

		require.NoError(
			t,
			client.WithConn(
				t.Context(),
				func(ctx context.Context, conn pg.Querier) error {
					_, err := conn.Exec(ctx, `UPDATE slackbot_installations SET status = $1, tenant_id = $2 WHERE team_id = $3`, status, tenant, teamID)
					return err
				},
			),
		)
		inserted, err = inbox.Enqueue(t.Context(), payload)
		require.Error(t, err)
		assert.False(t, inserted)
	}
}

func TestInteractiveCommandInbox_RechecksInstallationAfterEncryption(t *testing.T) {
	t.Parallel()

	client, _, org := newQueueTestOrganization(t)
	teamID := uniqueSlackTeamID(t)
	insertActiveInstallation(t, client, org, teamID, "B1")

	key := interactiveEncryptionHook{
		Backend: testEncryptionKey(),
		beforeEncrypt: func() {
			insertActiveInstallation(t, client, org, uniqueSlackTeamID(t), "B2")
		},
	}
	inbox := NewInteractiveCommandInbox(client, key)
	inserted, err := inbox.Enqueue(t.Context(), interactivePayload(teamID))
	require.Error(t, err)
	assert.False(t, inserted)
}

func TestInteractiveCommandInbox_DoesNotRequeueForNewOwner(t *testing.T) {
	t.Parallel()

	client, _, org := newQueueTestOrganization(t)
	_, _, other := newQueueTestOrganizationInTenant(t, org.TenantID())
	teamID := uniqueSlackTeamID(t)
	insertActiveInstallation(t, client, org, teamID, "B1")
	payload := interactivePayload(teamID)
	digest := sha256.Sum256(payload)
	inbox := NewInteractiveCommandInbox(client, testEncryptionKey())
	inserted, err := inbox.Enqueue(t.Context(), payload)
	require.NoError(t, err)
	require.True(t, inserted)
	require.NoError(
		t,
		client.WithConn(
			t.Context(),
			func(ctx context.Context, conn pg.Querier) error {
				_, err := conn.Exec(ctx, `UPDATE slackbot_interactive_commands SET dead_lettered_at = NOW() WHERE request_digest = $1`, digest[:])
				return err
			},
		),
	)
	insertActiveInstallation(t, client, org, uniqueSlackTeamID(t), "B1")
	insertActiveInstallation(t, client, other, teamID, "B2")
	requeued, err := inbox.Enqueue(t.Context(), payload)
	require.NoError(t, err)
	assert.False(t, requeued)
	command := loadInteractiveCommand(t, client, digest[:])
	assert.Equal(t, &org, command.OrganizationID)
	assert.NotNil(t, command.DeadLetteredAt)
}

func TestInteractiveCommandInbox_RequeuesDeadLetteredDigest(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	client, _, org := newQueueTestOrganization(t)
	teamID := uniqueSlackTeamID(t)
	insertActiveInstallation(t, client, org, teamID, "B1")
	inbox := NewInteractiveCommandInbox(client, testEncryptionKey())
	payload := interactivePayload(teamID)
	digest := sha256.Sum256(payload)

	inserted, err := inbox.Enqueue(ctx, payload)
	require.NoError(t, err)
	assert.True(t, inserted)

	require.NoError(
		t,
		client.WithConn(
			ctx,
			func(ctx context.Context, conn pg.Querier) error {
				now := time.Now()
				_, err := conn.Exec(
					ctx,
					`UPDATE slackbot_interactive_commands
					 SET dead_lettered_at = $1,
					     attempt_count = max_attempts,
					     last_error = 'permanent',
					     updated_at = $1
					 WHERE request_digest = $2`,
					now,
					digest[:],
				)

				return err
			},
		),
	)

	requeued, err := inbox.Enqueue(ctx, payload)
	require.NoError(t, err)
	assert.True(t, requeued)

	command := loadInteractiveCommand(t, client, digest[:])
	assert.Nil(t, command.DeadLetteredAt)
	assert.Nil(t, command.ProcessedAt)
	assert.Nil(t, command.ProcessingStartedAt)
	assert.Nil(t, command.NextAttemptAt)
	assert.Equal(t, 0, command.AttemptCount)
}

func TestInteractiveCommandInbox_DoesNotResetProcessedDigest(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	client, _, org := newQueueTestOrganization(t)
	teamID := uniqueSlackTeamID(t)
	insertActiveInstallation(t, client, org, teamID, "B1")
	inbox := NewInteractiveCommandInbox(client, testEncryptionKey())
	payload := interactivePayload(teamID)
	digest := sha256.Sum256(payload)

	inserted, err := inbox.Enqueue(ctx, payload)
	require.NoError(t, err)
	assert.True(t, inserted)

	processedAt := time.Now().UTC().Truncate(time.Microsecond)

	require.NoError(
		t,
		client.WithConn(
			ctx,
			func(ctx context.Context, conn pg.Querier) error {
				_, err := conn.Exec(
					ctx,
					`UPDATE slackbot_interactive_commands
					 SET processed_at = $1,
					     processing_started_at = NULL,
					     updated_at = $1
					 WHERE request_digest = $2`,
					processedAt,
					digest[:],
				)

				return err
			},
		),
	)

	replayed, err := inbox.Enqueue(ctx, payload)
	require.NoError(t, err)
	assert.False(t, replayed)

	command := loadInteractiveCommand(t, client, digest[:])
	require.NotNil(t, command.ProcessedAt)
	assert.WithinDuration(t, processedAt, *command.ProcessedAt, time.Second)
	assert.Nil(t, command.DeadLetteredAt)
}

func interactivePayload(teamID string) []byte {
	return fmt.Appendf(nil, `{"team":{"id":%q},"user":{"id":"U1","team_id":"T-actor"}}`, teamID)
}

func loadInteractiveCommand(
	t *testing.T,
	client *pg.Client,
	digest []byte,
) coredata.SlackbotInteractiveCommand {
	t.Helper()

	var command coredata.SlackbotInteractiveCommand

	require.NoError(
		t,
		client.WithConn(
			context.Background(),
			func(ctx context.Context, conn pg.Querier) error {
				return command.LoadByRequestDigest(ctx, conn, digest)
			},
		),
	)

	return command
}
