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

package accessreview

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/internal/test"
	"go.probo.inc/probo/pkg/connectorprotocol/provider"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/crypto/cipher"
	"go.probo.inc/probo/pkg/gid"
)

func TestBackfillInventoryFromLatestCampaignEntries(t *testing.T) {
	t.Parallel()

	client := test.PGClient(t)
	ctx := context.Background()
	logger := log.NewLogger(log.WithOutput(io.Discard))
	svc := NewService(client, cipher.EncryptionKey{}, nil, provider.NewBuiltinRegistry(), logger)

	fx := seedFetchFixture(t, ctx, client, "email,full_name,role\nunused@example.com,Unused,Admin\n")
	now := time.Now().UTC()

	insertCampaignEntry(
		t,
		ctx,
		client,
		fx,
		"alice@example.com",
		"Alice",
		[]string{"Admin", "Billing"},
		now,
	)
	insertCampaignEntry(
		t,
		ctx,
		client,
		fx,
		"bob@example.com",
		"Bob",
		nil,
		now,
	)

	completedAt := now
	attempt := &coredata.AccessReviewCampaignSourceFetchAttempt{
		ID:                           gid.New(fx.scope.GetTenantID(), coredata.AccessReviewCampaignSourceFetchAttemptEntityType),
		OrganizationID:               fx.organizationID,
		TenantID:                     fx.scope.GetTenantID(),
		AccessReviewCampaignSourceID: fx.campaignSourceID,
		Status:                       coredata.AccessReviewCampaignSourceFetchStatusSuccess,
		FetchedAccountsCount:         2,
		StartedAt:                    &now,
		CompletedAt:                  &completedAt,
		CreatedAt:                    now,
		UpdatedAt:                    now,
	}

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		return attempt.Insert(ctx, tx, fx.scope)
	}))

	count, err := svc.BackfillInventoryFromLatestCampaignEntries(
		ctx,
		fx.scope,
		fx.organizationID,
	)
	require.NoError(t, err)
	assert.Equal(t, 3, count)

	inventoryFX := inventorySyncFixture{
		scope:          fx.scope,
		organizationID: fx.organizationID,
		sourceID:       fx.sourceID,
	}
	grants := loadInventoryGrants(t, ctx, client, inventoryFX)
	require.Len(t, grants, 3)

	byKey := make(map[string]*coredata.AccessInventoryGrant, len(grants))
	for _, grant := range grants {
		byKey[grant.PrincipalKey+"|"+grant.EntitlementKey] = grant
		assert.Equal(t, DefaultResourceKey, grant.ResourceKey)
		assert.Equal(t, coredata.AccessInventoryGrantPresencePresent, grant.Presence)
		assert.Equal(t, 0, grant.ConsecutiveMissingSyncs)
	}

	require.Contains(t, byKey, "alice@example.com|Admin")
	require.Contains(t, byKey, "alice@example.com|Billing")
	require.Contains(t, byKey, "bob@example.com|member")
	assert.Equal(t, ImplicitMemberEntitlementDisplayName, byKey["bob@example.com|member"].EntitlementDisplayName)

	assert.Empty(t, loadInventoryChangeEvents(t, ctx, client, inventoryFX))

	again, err := svc.BackfillInventoryFromLatestCampaignEntries(
		ctx,
		fx.scope,
		fx.organizationID,
	)
	require.NoError(t, err)
	assert.Equal(t, 0, again)
	assert.Len(t, loadInventoryGrants(t, ctx, client, inventoryFX), 3)
	assert.Empty(t, loadInventoryChangeEvents(t, ctx, client, inventoryFX))
}

func TestBackfillInventoryFromLatestCampaignEntries_SkipsWhenSyncSucceeded(t *testing.T) {
	t.Parallel()

	client := test.PGClient(t)
	ctx := context.Background()
	logger := log.NewLogger(log.WithOutput(io.Discard))
	svc := NewService(client, cipher.EncryptionKey{}, nil, provider.NewBuiltinRegistry(), logger)

	fx := seedFetchFixture(t, ctx, client, "email,full_name,role\nunused@example.com,Unused,Admin\n")
	now := time.Now().UTC()
	later := now.Add(time.Minute)

	insertCampaignEntry(
		t,
		ctx,
		client,
		fx,
		"carol@example.com",
		"Carol",
		[]string{"Viewer"},
		now,
	)

	completedAt := now

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		attempt := &coredata.AccessReviewCampaignSourceFetchAttempt{
			ID:                           gid.New(fx.scope.GetTenantID(), coredata.AccessReviewCampaignSourceFetchAttemptEntityType),
			OrganizationID:               fx.organizationID,
			TenantID:                     fx.scope.GetTenantID(),
			AccessReviewCampaignSourceID: fx.campaignSourceID,
			Status:                       coredata.AccessReviewCampaignSourceFetchStatusSuccess,
			FetchedAccountsCount:         1,
			StartedAt:                    &now,
			CompletedAt:                  &completedAt,
			CreatedAt:                    now,
			UpdatedAt:                    now,
		}
		if err := attempt.Insert(ctx, tx, fx.scope); err != nil {
			return err
		}

		success := &coredata.AccessSourceSyncRun{
			ID:                   gid.New(fx.scope.GetTenantID(), coredata.AccessSourceSyncRunEntityType),
			OrganizationID:       fx.organizationID,
			AccessReviewSourceID: fx.sourceID,
			Status:               coredata.AccessSourceSyncRunStatusSuccess,
			GrantsUpsertedCount:  1,
			StartedAt:            &now,
			CompletedAt:          &completedAt,
			CreatedAt:            now,
			UpdatedAt:            now,
		}
		if err := success.Insert(ctx, tx, fx.scope); err != nil {
			return err
		}

		// A later FAILED run must not re-open the source for campaign backfill.
		failedCompleted := later
		failed := &coredata.AccessSourceSyncRun{
			ID:                   gid.New(fx.scope.GetTenantID(), coredata.AccessSourceSyncRunEntityType),
			OrganizationID:       fx.organizationID,
			AccessReviewSourceID: fx.sourceID,
			Status:               coredata.AccessSourceSyncRunStatusFailed,
			StartedAt:            &later,
			CompletedAt:          &failedCompleted,
			CreatedAt:            later,
			UpdatedAt:            later,
		}

		return failed.Insert(ctx, tx, fx.scope)
	}))

	count, err := svc.BackfillInventoryFromLatestCampaignEntries(
		ctx,
		fx.scope,
		fx.organizationID,
	)
	require.NoError(t, err)
	assert.Equal(t, 0, count)

	inventoryFX := inventorySyncFixture{
		scope:          fx.scope,
		organizationID: fx.organizationID,
		sourceID:       fx.sourceID,
	}
	assert.Empty(t, loadInventoryGrants(t, ctx, client, inventoryFX))
	assert.Empty(t, loadInventoryChangeEvents(t, ctx, client, inventoryFX))
}

func TestBackfillAllInventoryFromLatestCampaignEntries(t *testing.T) {
	// Not parallel: BackfillAll scans every org in the shared test DB and
	// can mutate concurrent tests' fixtures mid-setup.
	client := test.PGClient(t)
	ctx := context.Background()
	logger := log.NewLogger(log.WithOutput(io.Discard))
	svc := NewService(client, cipher.EncryptionKey{}, nil, provider.NewBuiltinRegistry(), logger)

	fxA := seedFetchFixture(t, ctx, client, "email,full_name,role\nunused@example.com,Unused,Admin\n")
	fxB := seedFetchFixture(t, ctx, client, "email,full_name,role\nunused@example.com,Unused,Admin\n")
	now := time.Now().UTC()

	insertCampaignEntry(t, ctx, client, fxA, "a@example.com", "A", []string{"Admin"}, now)
	insertCampaignEntry(t, ctx, client, fxB, "b@example.com", "B", []string{"Viewer"}, now)

	completedAt := now

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		for _, fx := range []fetchFixture{fxA, fxB} {
			attempt := &coredata.AccessReviewCampaignSourceFetchAttempt{
				ID:                           gid.New(fx.scope.GetTenantID(), coredata.AccessReviewCampaignSourceFetchAttemptEntityType),
				OrganizationID:               fx.organizationID,
				TenantID:                     fx.scope.GetTenantID(),
				AccessReviewCampaignSourceID: fx.campaignSourceID,
				Status:                       coredata.AccessReviewCampaignSourceFetchStatusSuccess,
				FetchedAccountsCount:         1,
				StartedAt:                    &now,
				CompletedAt:                  &completedAt,
				CreatedAt:                    now,
				UpdatedAt:                    now,
			}
			if err := attempt.Insert(ctx, tx, fx.scope); err != nil {
				return err
			}
		}

		// Org B already has a SUCCESS sync — BackfillAll must skip it.
		run := &coredata.AccessSourceSyncRun{
			ID:                   gid.New(fxB.scope.GetTenantID(), coredata.AccessSourceSyncRunEntityType),
			OrganizationID:       fxB.organizationID,
			AccessReviewSourceID: fxB.sourceID,
			Status:               coredata.AccessSourceSyncRunStatusSuccess,
			GrantsUpsertedCount:  1,
			StartedAt:            &now,
			CompletedAt:          &completedAt,
			CreatedAt:            now,
			UpdatedAt:            now,
		}

		return run.Insert(ctx, tx, fxB.scope)
	}))

	// BackfillAll scans every org in the shared test DB, so global counts
	// can include parallel sibling fixtures. Assert only this test's orgs.
	count, err := svc.BackfillAllInventoryFromLatestCampaignEntries(ctx)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, count, 1)

	grantsA := loadInventoryGrants(t, ctx, client, inventorySyncFixture{
		scope:          fxA.scope,
		organizationID: fxA.organizationID,
		sourceID:       fxA.sourceID,
	})
	require.Len(t, grantsA, 1)
	assert.Equal(t, "a@example.com", grantsA[0].PrincipalKey)

	assert.Empty(t, loadInventoryGrants(t, ctx, client, inventorySyncFixture{
		scope:          fxB.scope,
		organizationID: fxB.organizationID,
		sourceID:       fxB.sourceID,
	}))

	again, err := svc.BackfillAllInventoryFromLatestCampaignEntries(ctx)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, again, 0)
	assert.Len(t, loadInventoryGrants(t, ctx, client, inventorySyncFixture{
		scope:          fxA.scope,
		organizationID: fxA.organizationID,
		sourceID:       fxA.sourceID,
	}), 1)
	assert.Empty(t, loadInventoryGrants(t, ctx, client, inventorySyncFixture{
		scope:          fxB.scope,
		organizationID: fxB.organizationID,
		sourceID:       fxB.sourceID,
	}))
}

func TestBackfillInventoryFromLatestCampaignEntries_UsesLatestSuccessfulSnapshot(t *testing.T) {
	t.Parallel()

	client := test.PGClient(t)
	ctx := context.Background()
	logger := log.NewLogger(log.WithOutput(io.Discard))
	svc := NewService(client, cipher.EncryptionKey{}, nil, provider.NewBuiltinRegistry(), logger)

	fx := seedFetchFixture(t, ctx, client, "email,full_name,role\nunused@example.com,Unused,Admin\n")
	older := time.Now().UTC().Add(-time.Hour)
	newer := older.Add(30 * time.Minute)

	insertCampaignEntry(t, ctx, client, fx, "old@example.com", "Old", []string{"Legacy"}, older)

	completedOlder := older

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		attempt := &coredata.AccessReviewCampaignSourceFetchAttempt{
			ID:                           gid.New(fx.scope.GetTenantID(), coredata.AccessReviewCampaignSourceFetchAttemptEntityType),
			OrganizationID:               fx.organizationID,
			TenantID:                     fx.scope.GetTenantID(),
			AccessReviewCampaignSourceID: fx.campaignSourceID,
			Status:                       coredata.AccessReviewCampaignSourceFetchStatusSuccess,
			FetchedAccountsCount:         1,
			StartedAt:                    &older,
			CompletedAt:                  &completedOlder,
			CreatedAt:                    older,
			UpdatedAt:                    older,
		}

		return attempt.Insert(ctx, tx, fx.scope)
	}))

	newerCampaignID := gid.New(fx.scope.GetTenantID(), coredata.AccessReviewCampaignEntityType)
	newerCampaignSourceID := gid.New(fx.scope.GetTenantID(), coredata.AccessReviewCampaignSourceEntityType)

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		campaign := &coredata.AccessReviewCampaign{
			ID:             newerCampaignID,
			OrganizationID: fx.organizationID,
			Name:           "Newer campaign",
			Status:         coredata.AccessReviewCampaignStatusInProgress,
			StartedAt:      &newer,
			CreatedAt:      newer,
			UpdatedAt:      newer,
		}
		if err := campaign.Insert(ctx, tx, fx.scope); err != nil {
			return err
		}

		campaignSource := &coredata.AccessReviewCampaignSource{
			ID:                     newerCampaignSourceID,
			OrganizationID:         fx.organizationID,
			AccessReviewCampaignID: newerCampaignID,
			AccessReviewSourceID:   &fx.sourceID,
			Name:                   "CSV",
			CreatedAt:              newer,
			UpdatedAt:              newer,
		}
		if err := campaignSource.Upsert(ctx, tx, fx.scope); err != nil {
			return err
		}

		entry := &coredata.AccessReviewEntry{
			ID:                           gid.New(fx.scope.GetTenantID(), coredata.AccessReviewEntryEntityType),
			OrganizationID:               fx.organizationID,
			AccessReviewCampaignID:       newerCampaignID,
			AccessReviewCampaignSourceID: newerCampaignSourceID,
			Email:                        "new@example.com",
			FullName:                     "New",
			Roles:                        []string{"Current"},
			JobTitle:                     "",
			MFAStatus:                    coredata.MFAStatusUnknown,
			AuthMethod:                   coredata.AccessReviewEntryAuthMethodUnknown,
			AccountType:                  coredata.AccessReviewEntryAccountTypeUser,
			ExternalID:                   "",
			AccountKey:                   "new@example.com",
			Flags:                        []coredata.AccessReviewEntryFlag{},
			FlagReasons:                  []string{},
			Decision:                     coredata.AccessReviewEntryDecisionPending,
			CreatedAt:                    newer,
			UpdatedAt:                    newer,
		}
		if err := entry.Upsert(ctx, tx, fx.scope); err != nil {
			return err
		}

		completedNewer := newer

		attempt := &coredata.AccessReviewCampaignSourceFetchAttempt{
			ID:                           gid.New(fx.scope.GetTenantID(), coredata.AccessReviewCampaignSourceFetchAttemptEntityType),
			OrganizationID:               fx.organizationID,
			TenantID:                     fx.scope.GetTenantID(),
			AccessReviewCampaignSourceID: newerCampaignSourceID,
			Status:                       coredata.AccessReviewCampaignSourceFetchStatusSuccess,
			FetchedAccountsCount:         1,
			StartedAt:                    &newer,
			CompletedAt:                  &completedNewer,
			CreatedAt:                    newer,
			UpdatedAt:                    newer,
		}
		if err := attempt.Insert(ctx, tx, fx.scope); err != nil {
			return err
		}

		// Newer FAILED attempt on the same snapshot must be ignored; without
		// the SUCCESS filter the ORDER BY would prefer this row.
		failedAt := newer.Add(time.Minute)
		failedCompleted := failedAt
		failed := &coredata.AccessReviewCampaignSourceFetchAttempt{
			ID:                           gid.New(fx.scope.GetTenantID(), coredata.AccessReviewCampaignSourceFetchAttemptEntityType),
			OrganizationID:               fx.organizationID,
			TenantID:                     fx.scope.GetTenantID(),
			AccessReviewCampaignSourceID: newerCampaignSourceID,
			Status:                       coredata.AccessReviewCampaignSourceFetchStatusFailed,
			FetchedAccountsCount:         0,
			StartedAt:                    &failedAt,
			CompletedAt:                  &failedCompleted,
			CreatedAt:                    failedAt,
			UpdatedAt:                    failedAt,
		}

		return failed.Insert(ctx, tx, fx.scope)
	}))

	count, err := svc.BackfillInventoryFromLatestCampaignEntries(
		ctx,
		fx.scope,
		fx.organizationID,
	)
	require.NoError(t, err)
	assert.Equal(t, 1, count)

	inventoryFX := inventorySyncFixture{
		scope:          fx.scope,
		organizationID: fx.organizationID,
		sourceID:       fx.sourceID,
	}
	grants := loadInventoryGrants(t, ctx, client, inventoryFX)
	require.Len(t, grants, 1)
	assert.Equal(t, "new@example.com", grants[0].PrincipalKey)
	assert.Equal(t, "Current", grants[0].EntitlementKey)
	assert.Empty(t, loadInventoryChangeEvents(t, ctx, client, inventoryFX))
}

func TestBackfillInventoryFromLatestCampaignEntries_KeepsConcurrentFirstSync(t *testing.T) {
	t.Parallel()

	client := test.PGClient(t)
	ctx := context.Background()
	logger := log.NewLogger(log.WithOutput(io.Discard))
	svc := NewService(client, cipher.EncryptionKey{}, nil, provider.NewBuiltinRegistry(), logger)

	fx := seedFetchFixture(t, ctx, client, "email,full_name,role\nunused@example.com,Unused,Admin\n")
	now := time.Now().UTC()

	insertCampaignEntry(
		t,
		ctx,
		client,
		fx,
		"alice@example.com",
		"Alice",
		[]string{"Admin"},
		now,
	)

	completedAt := now
	attempt := &coredata.AccessReviewCampaignSourceFetchAttempt{
		ID:                           gid.New(fx.scope.GetTenantID(), coredata.AccessReviewCampaignSourceFetchAttemptEntityType),
		OrganizationID:               fx.organizationID,
		TenantID:                     fx.scope.GetTenantID(),
		AccessReviewCampaignSourceID: fx.campaignSourceID,
		Status:                       coredata.AccessReviewCampaignSourceFetchStatusSuccess,
		FetchedAccountsCount:         1,
		StartedAt:                    &now,
		CompletedAt:                  &completedAt,
		CreatedAt:                    now,
		UpdatedAt:                    now,
	}

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		return attempt.Insert(ctx, tx, fx.scope)
	}))

	started := make(chan int32, 1)
	release := make(chan struct{})
	committed := make(chan error, 1)

	go func() {
		committed <- client.WithTx(
			ctx,
			func(ctx context.Context, tx pg.Tx) error {
				principalID := gid.New(fx.scope.GetTenantID(), coredata.AccessInventoryPrincipalEntityType)
				resourceID := gid.New(fx.scope.GetTenantID(), coredata.AccessInventoryResourceEntityType)

				principal := &coredata.AccessInventoryPrincipal{
					ID:                   principalID,
					OrganizationID:       fx.organizationID,
					AccessReviewSourceID: fx.sourceID,
					PrincipalKey:         "alice@example.com",
					Email:                "alice@example.com",
					FullName:             "Live Alice",
					MFAStatus:            coredata.MFAStatusUnknown,
					AuthMethod:           coredata.AccessReviewEntryAuthMethodUnknown,
					AccountType:          coredata.AccessReviewEntryAccountTypeUser,
					FirstSeenAt:          now,
					LastSeenAt:           now,
					CreatedAt:            now,
					UpdatedAt:            now,
				}
				if _, err := principal.Upsert(ctx, tx, fx.scope); err != nil {
					return err
				}

				resource := &coredata.AccessInventoryResource{
					ID:                   resourceID,
					OrganizationID:       fx.organizationID,
					AccessReviewSourceID: fx.sourceID,
					ResourceKey:          DefaultResourceKey,
					DisplayName:          "Live resource",
					Kind:                 DefaultResourceKind,
					FirstSeenAt:          now,
					LastSeenAt:           now,
					CreatedAt:            now,
					UpdatedAt:            now,
				}
				if _, err := resource.Upsert(ctx, tx, fx.scope); err != nil {
					return err
				}

				grant := &coredata.AccessInventoryGrant{
					ID:                      gid.New(fx.scope.GetTenantID(), coredata.AccessInventoryGrantEntityType),
					OrganizationID:          fx.organizationID,
					AccessReviewSourceID:    fx.sourceID,
					PrincipalID:             principal.ID,
					ResourceID:              resource.ID,
					PrincipalKey:            "alice@example.com",
					ResourceKey:             DefaultResourceKey,
					EntitlementKey:          "Admin",
					EntitlementDisplayName:  "Live Admin",
					Presence:                coredata.AccessInventoryGrantPresenceDisappeared,
					ConsecutiveMissingSyncs: 2,
					FirstSeenAt:             now,
					LastSeenAt:              now,
					CreatedAt:               now,
					UpdatedAt:               now,
				}
				if _, err := grant.Upsert(ctx, tx, fx.scope); err != nil {
					return err
				}

				var pid int32
				if err := tx.QueryRow(ctx, "SELECT pg_backend_pid()").Scan(&pid); err != nil {
					return err
				}

				started <- pid

				<-release

				return nil
			},
		)
	}()

	holder := <-started
	backfilled := make(chan error, 1)

	go func() {
		_, err := svc.BackfillInventoryFromLatestCampaignEntries(
			ctx,
			fx.scope,
			fx.organizationID,
		)
		backfilled <- err
	}()

	require.Eventually(
		t,
		func() bool {
			var waiting bool

			err := client.WithConn(
				ctx,
				func(ctx context.Context, conn pg.Querier) error {
					return conn.QueryRow(
						ctx,
						"SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE $1 = ANY (pg_blocking_pids(pid)))",
						holder,
					).Scan(&waiting)
				},
			)

			return err == nil && waiting
		},
		10*time.Second,
		20*time.Millisecond,
		"campaign backfill must wait on the concurrent first sync insert",
	)

	close(release)
	require.NoError(t, <-committed)
	require.NoError(t, <-backfilled)

	inventoryFX := inventorySyncFixture{
		scope:          fx.scope,
		organizationID: fx.organizationID,
		sourceID:       fx.sourceID,
	}
	grants := loadInventoryGrants(t, ctx, client, inventoryFX)
	require.Len(t, grants, 1)
	assert.Equal(t, "Live Admin", grants[0].EntitlementDisplayName)
	assert.Equal(t, coredata.AccessInventoryGrantPresenceDisappeared, grants[0].Presence)
	assert.Equal(t, 2, grants[0].ConsecutiveMissingSyncs)

	principal := &coredata.AccessInventoryPrincipal{}
	resource := &coredata.AccessInventoryResource{}

	require.NoError(t, client.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		if err := principal.LoadBySourceIDAndPrincipalKey(
			ctx,
			conn,
			fx.scope,
			fx.sourceID,
			"alice@example.com",
		); err != nil {
			return err
		}

		return resource.LoadBySourceIDAndResourceKey(
			ctx,
			conn,
			fx.scope,
			fx.sourceID,
			DefaultResourceKey,
		)
	}))
	assert.Equal(t, "Live Alice", principal.FullName)
	assert.Equal(t, "Live resource", resource.DisplayName)
}

func insertCampaignEntry(
	t *testing.T,
	ctx context.Context,
	client *pg.Client,
	fx fetchFixture,
	email string,
	fullName string,
	roles []string,
	at time.Time,
) {
	t.Helper()

	entry := &coredata.AccessReviewEntry{
		ID:                           gid.New(fx.scope.GetTenantID(), coredata.AccessReviewEntryEntityType),
		OrganizationID:               fx.organizationID,
		AccessReviewCampaignID:       fx.campaignID,
		AccessReviewCampaignSourceID: fx.campaignSourceID,
		Email:                        email,
		FullName:                     fullName,
		Roles:                        roles,
		JobTitle:                     "",
		MFAStatus:                    coredata.MFAStatusUnknown,
		AuthMethod:                   coredata.AccessReviewEntryAuthMethodUnknown,
		AccountType:                  coredata.AccessReviewEntryAccountTypeUser,
		ExternalID:                   "",
		AccountKey:                   email,
		Flags:                        []coredata.AccessReviewEntryFlag{},
		FlagReasons:                  []string{},
		Decision:                     coredata.AccessReviewEntryDecisionPending,
		CreatedAt:                    at,
		UpdatedAt:                    at,
	}

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		return entry.Upsert(ctx, tx, fx.scope)
	}))
}
