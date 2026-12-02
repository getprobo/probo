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
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/internal/test"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/crypto/cipher"
	"go.probo.inc/probo/pkg/gid"
)

// FTR: nameSyncEpoch backdates the fixtures far enough that they sort ahead of any
// row another test leaves behind. LoadNextUnsyncedNameForUpdateSkipLocked is
// deliberately cross-tenant and ordered by created_at, and only five of the
// packages sharing this database hold the global queue lock, so these tests
// have to win the ordering rather than clear the queue: deleting other
// tenants' claimable rows would pull fixtures out from under whichever
// package is running alongside.
var nameSyncEpoch = time.Date(1991, time.August, 6, 0, 0, 0, 0, time.UTC)

// FTR: seedNameSyncAccount inserts an organization, a connector and one account
// whose name is unresolved, which is the state the name worker claims from.
func seedNameSyncAccount(
	t *testing.T,
	ctx context.Context,
	client *pg.Client,
	createdAt time.Time,
) (coredata.Scoper, *coredata.ConnectorAccount, gid.GID) {
	t.Helper()

	scope, organizationID := seedConnectorOrg(t, ctx, client)

	var key cipher.EncryptionKey

	connectorID, err := insertConnector(ctx, client, scope, organizationID, coredata.ConnectorProviderMetabase, key)
	require.NoError(t, err)

	account := &coredata.ConnectorAccount{
		ID:                gid.New(scope.GetTenantID(), coredata.ConnectorAccountEntityType),
		OrganizationID:    organizationID,
		ConnectorID:       connectorID,
		ExternalAccountID: "implied",
		Name:              "Metabase",
		CreatedAt:         createdAt,
		UpdatedAt:         time.Now().UTC(),
	}

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		_, err := account.Upsert(ctx, tx, scope)

		return err
	}))

	// FTR: A backdated unsynced row left behind would be claimed ahead of every
	// later test's fixture, so it must not outlive this one.
	t.Cleanup(func() {
		err := client.WithTx(context.Background(), func(ctx context.Context, tx pg.Tx) error {
			_, err := tx.Exec(ctx, `DELETE FROM connector_accounts WHERE id = $1`, account.ID)

			return err
		})
		assert.NoError(t, err, "cleanup: cannot delete seeded connector account %s", account.ID)
	})

	return scope, account, connectorID
}

// TestRecordNameSyncAttemptHoldsSourceOutOfQueue pins the invariant the
// production incident turned on: a charged attempt must make the row
// invisible to the very next claim. Without it the worker re-claims the same
// failing source at process latency, because a failed Process transitions
// nothing.
func TestRecordNameSyncAttemptHoldsSourceOutOfQueue(t *testing.T) {
	ctx := context.Background()
	client := test.PGClient(t)

	scope, source, _ := seedNameSyncAccount(t, ctx, client, nameSyncEpoch)

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		var claimed coredata.ConnectorAccount

		require.NoError(t, claimed.LoadNextUnsyncedNameForUpdateSkipLocked(ctx, tx))
		require.Equal(t, source.ID, claimed.ID)
		assert.Equal(t, 0, claimed.NameSyncAttempts)

		return claimed.RecordNameSyncAttempt(ctx, tx, scope, time.Minute)
	}))

	// A second claim in a fresh transaction must not see it.
	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		var claimed coredata.ConnectorAccount

		err := claimed.LoadNextUnsyncedNameForUpdateSkipLocked(ctx, tx)
		if err == nil {
			assert.NotEqual(t, source.ID, claimed.ID, "a charged account must not be re-claimed before its backoff")

			return nil
		}

		require.ErrorIs(t, err, coredata.ErrNoConnectorAccountNameSyncAvailable)

		return nil
	}))

	var reloaded coredata.ConnectorAccount

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		return reloaded.LoadByID(ctx, tx, scope, source.ID)
	}))

	assert.Equal(t, 1, reloaded.NameSyncAttempts)
	require.NotNil(t, reloaded.NameSyncNextAttemptAt)

	// FTR: The deadline is computed from the database clock, so it has to be read
	// against that same clock: comparing it to the host's would flake on any
	// skew between the two rather than on a regression.
	var dbNow time.Time

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		return tx.QueryRow(ctx, `SELECT NOW()`).Scan(&dbNow)
	}))

	assert.WithinDuration(t, dbNow.Add(time.Minute), *reloaded.NameSyncNextAttemptAt, 30*time.Second)
}

// TestNameSyncClaimYieldsToOtherSources pins the head-of-line fix: a source
// inside its backoff must let a newer one through, and come back when the
// backoff expires.
func TestNameSyncClaimYieldsToOtherSources(t *testing.T) {
	ctx := context.Background()
	client := test.PGClient(t)

	olderScope, older, _ := seedNameSyncAccount(t, ctx, client, nameSyncEpoch)
	_, newer, _ := seedNameSyncAccount(t, ctx, client, nameSyncEpoch.Add(time.Hour))

	// FTR: Charge the older source, which is the one the failing provider owns.
	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		return older.RecordNameSyncAttempt(ctx, tx, olderScope, time.Hour)
	}))

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		var claimed coredata.ConnectorAccount

		require.NoError(t, claimed.LoadNextUnsyncedNameForUpdateSkipLocked(ctx, tx))
		assert.Equal(t, newer.ID, claimed.ID, "a backing-off source must not block the queue")

		return nil
	}))

	// Once the backoff lapses it is claimable again, and oldest-first puts it
	// back at the head.
	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		return older.RecordNameSyncAttempt(ctx, tx, olderScope, -time.Minute)
	}))

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		var claimed coredata.ConnectorAccount

		require.NoError(t, claimed.LoadNextUnsyncedNameForUpdateSkipLocked(ctx, tx))
		assert.Equal(t, older.ID, claimed.ID)

		return nil
	}))
}

// TestMarkNameSyncedYieldsToConcurrentReset pins that a reconnect landing
// during a resolve is not overwritten by the worker's own write, which would
// silently strip the fresh retry budget the reconnect just granted.
func TestMarkNameSyncedYieldsToConcurrentReset(t *testing.T) {
	ctx := context.Background()
	client := test.PGClient(t)

	scope, source, connectorID := seedNameSyncAccount(t, ctx, client, nameSyncEpoch)

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		return source.RecordNameSyncAttempt(ctx, tx, scope, time.Minute)
	}))

	// A reconnect resets the budget while the resolve is still in flight.
	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		sources := coredata.ConnectorAccounts{}

		return sources.ResetNameSyncByConnectorID(ctx, tx, scope, connectorID)
	}))

	// FTR: The worker finishes and writes the name it resolved against the old
	// connector. It must not land.
	stale := *source
	stale.Name = "Stale Instance"

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		_, err := stale.MarkNameSynced(ctx, tx, scope, time.Now().UTC())

		return err
	}))

	var reloaded coredata.ConnectorAccount

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		return reloaded.LoadByID(ctx, tx, scope, source.ID)
	}))

	assert.Nil(t, reloaded.NameSyncedAt, "the reconnect must keep the account claimable")
	assert.Equal(t, 0, reloaded.NameSyncAttempts, "the fresh budget must survive")
	assert.Equal(t, "Metabase", reloaded.Name)
}

// TestResetNameSyncByConnectorIDReleasesBackedOffSource pins the widened
// predicate: a source still inside its backoff has name_synced_at NULL, so the
// old "IS NOT NULL" guard skipped exactly the rows a reconnect must free.
func TestResetNameSyncByConnectorIDReleasesBackedOffSource(t *testing.T) {
	ctx := context.Background()
	client := test.PGClient(t)

	scope, source, connectorID := seedNameSyncAccount(t, ctx, client, nameSyncEpoch)

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		return source.RecordNameSyncAttempt(ctx, tx, scope, time.Hour)
	}))

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		sources := coredata.ConnectorAccounts{}

		return sources.ResetNameSyncByConnectorID(ctx, tx, scope, connectorID)
	}))

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		var claimed coredata.ConnectorAccount

		require.NoError(t, claimed.LoadNextUnsyncedNameForUpdateSkipLocked(ctx, tx))
		assert.Equal(t, source.ID, claimed.ID)
		assert.Equal(t, 0, claimed.NameSyncAttempts)

		return nil
	}))
}

// TestMarkNameSyncedYieldsToAReclaimAtTheSameAttemptCount pins the claim
// generation. A reconnect resets the budget to zero and the next claim charges
// it straight back to one, so the attempt count alone cannot tell the two
// claims apart: a resolve still in flight from before the reconnect would
// match the guard again and overwrite the fresh claim with a stale name.
func TestMarkNameSyncedYieldsToAReclaimAtTheSameAttemptCount(t *testing.T) {
	ctx := context.Background()
	client := test.PGClient(t)

	scope, source, connectorID := seedNameSyncAccount(t, ctx, client, nameSyncEpoch)

	// The in-flight worker claims and starts resolving.
	inFlight := *source

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		return inFlight.RecordNameSyncAttempt(ctx, tx, scope, time.Minute)
	}))
	require.Equal(t, 1, inFlight.NameSyncAttempts)

	// A reconnect lands, then a second worker claims the freed row. Both
	// claims now sit at attempt 1.
	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		sources := coredata.ConnectorAccounts{}

		return sources.ResetNameSyncByConnectorID(ctx, tx, scope, connectorID)
	}))

	reclaimed := *source

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		return reclaimed.RecordNameSyncAttempt(ctx, tx, scope, time.Minute)
	}))
	require.Equal(t, inFlight.NameSyncAttempts, reclaimed.NameSyncAttempts, "the count alone cannot separate the claims")

	// The first worker finishes and writes the name it resolved against the
	// connector that has since been replaced.
	inFlight.Name = "Stale Instance"

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		_, err := inFlight.MarkNameSynced(ctx, tx, scope, time.Now().UTC())

		return err
	}))

	var reloaded coredata.ConnectorAccount

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		return reloaded.LoadByID(ctx, tx, scope, source.ID)
	}))

	assert.Nil(t, reloaded.NameSyncedAt, "the stale write must not retire the fresh claim")
	assert.Equal(t, "Metabase", reloaded.Name, "the stale name must not land")

	// The claim that actually owns the row still retires it.
	reclaimed.Name = "Current Instance"

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		_, err := reclaimed.MarkNameSynced(ctx, tx, scope, time.Now().UTC())

		return err
	}))

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		return reloaded.LoadByID(ctx, tx, scope, source.ID)
	}))

	assert.NotNil(t, reloaded.NameSyncedAt)
	assert.Equal(t, "Current Instance", reloaded.Name)
}

// TestNameSyncBudgetIsSpentOverFiveAttempts walks the whole budget the way a
// failing provider does, so the schedule the worker relies on to stop is
// pinned end to end rather than only in the backoff helper.
func TestNameSyncBudgetIsSpentOverFiveAttempts(t *testing.T) {
	ctx := context.Background()
	client := test.PGClient(t)

	scope, source, _ := seedNameSyncAccount(t, ctx, client, nameSyncEpoch)

	// The schedule the worker charges: 1m, 2m, 4m, 8m, 16m.
	backoffs := []time.Duration{time.Minute, 2 * time.Minute, 4 * time.Minute, 8 * time.Minute, 16 * time.Minute}

	for attempt, backoff := range backoffs {
		require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
			var claimed coredata.ConnectorAccount

			// FTR: Each attempt starts from a claim, so the row must still be
			// visible to the queue at every step below the ceiling.
			if err := claimed.LoadNextUnsyncedNameForUpdateSkipLocked(ctx, tx); err != nil {
				return err
			}

			require.Equal(t, source.ID, claimed.ID)
			require.Equal(t, attempt, claimed.NameSyncAttempts)

			// FTR: Charge with the deadline already elapsed, so the next iteration
			// can claim without waiting out the real backoff.
			return claimed.RecordNameSyncAttempt(ctx, tx, scope, -backoff)
		}))
	}

	var reloaded coredata.ConnectorAccount

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		return reloaded.LoadByID(ctx, tx, scope, source.ID)
	}))

	// FTR: Five charges, which is the point at which the worker keeps the generic
	// name instead of asking the provider again.
	assert.Equal(t, len(backoffs), reloaded.NameSyncAttempts)
	assert.Nil(t, reloaded.NameSyncedAt, "the budget alone must not retire the row; the worker does that")

	// FTR: Retiring it at the exhausted count is what takes it out of the queue.
	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		_, err := reloaded.MarkNameSynced(ctx, tx, scope, time.Now().UTC())

		return err
	}))

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		var claimed coredata.ConnectorAccount

		err := claimed.LoadNextUnsyncedNameForUpdateSkipLocked(ctx, tx)
		if err == nil {
			assert.NotEqual(t, source.ID, claimed.ID, "a retired account must leave the queue")

			return nil
		}

		require.ErrorIs(t, err, coredata.ErrNoConnectorAccountNameSyncAvailable)

		return nil
	}))
}
