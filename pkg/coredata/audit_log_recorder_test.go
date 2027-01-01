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
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/internal/test"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

// auditLogUnrecordedTables are the tables left out of the audit log changes on
// purpose: queues, jobs, tokens, sessions, synced data, caches, and tables that
// are already a history.
var auditLogUnrecordedTables = []string{
	"access_inventory_change_events",
	"access_inventory_grants",
	"access_inventory_principals",
	"access_inventory_resources",
	"access_review_campaign_source_fetch_attempts",
	"access_review_entry_decision_history",
	"access_source_sync_runs",
	"agent_execution_anchors",
	"agent_executions",
	"agent_inputs",
	"asana_webhook_events",
	"asana_webhook_handshakes",
	"asset_change_events",
	"asset_syncs",
	"audit_log_changes",
	"audit_log_entries",
	"bot_messages",
	"bot_thread_subjects",
	"cached_certificates",
	"certificates",
	"collaboration_actors",
	"collaboration_changes",
	"collaboration_documents",
	"common_gvl_snapshots",
	"common_gvl_state",
	"common_gvl_vendors",
	"common_ip_country_blocks",
	"common_ip_location_blocks",
	"common_third_parties",
	"common_third_party_domains",
	"common_tracker_patterns",
	"connector_health_events",
	"connector_health_probes",
	"connector_install_state_claims",
	"cookie_banner_daily_page_loads",
	"cookie_banner_discovery_stats",
	"cookie_banner_scans",
	"cookie_consent_records",
	"detected_trackers",
	"device_enrollment_tokens",
	"device_postures",
	"electronic_signature_events",
	"electronic_signatures",
	"email_attachments",
	"emails",
	"export_jobs",
	"findings_tasks",
	"generated_documents",
	"iam_oauth2_access_tokens",
	"iam_oauth2_authorization_codes",
	"iam_oauth2_consents",
	"iam_oauth2_device_codes",
	"iam_oauth2_refresh_tokens",
	"iam_oidc_states",
	"iam_saml_assertions",
	"iam_saml_requests",
	"iam_scim_events",
	"iam_sessions",
	"iam_tokens",
	"identities",
	"internal_control_events",
	"linear_webhook_events",
	"mitigation_events",
	"notification_slack_weekly_sends",
	"notification_weekly_sends",
	"notifications",
	"operation_receipts",
	"probot_identity_binding_challenges",
	"probot_identity_bindings",
	"schema_versions",
	"scim_profile_photos",
	"search_resources",
	"slack_delivery_operations",
	"slack_messages",
	"slackbot_bind_callbacks",
	"slackbot_events",
	"slackbot_install_state_claims",
	"slackbot_interactive_claims",
	"slackbot_interactive_commands",
	"slackbot_messages",
	"slackbot_processed_events",
	"task_activities",
	"task_comment_external_links",
	"task_sync_jobs",
	"tracker_pattern_daily_hits",
	"tracker_pattern_discovery_hits",
	"webhook_data",
	"webhook_events",
}

// A new table or column must be classified here or in auditLogTables, so that
// nobody records a secret by accident.
func TestAuditLogTables_ClassifyEveryColumn(t *testing.T) {
	t.Parallel()

	client := test.PGClient(t)
	columns := map[string][]string{}

	require.NoError(
		t,
		client.WithConn(
			t.Context(),
			func(ctx context.Context, conn pg.Querier) error {
				rows, err := conn.Query(
					ctx,
					`
SELECT
	c.relname::text,
	array_agg(a.attname::text)
FROM
	pg_class c
	JOIN pg_attribute a ON a.attrelid = c.oid AND a.attnum > 0 AND NOT a.attisdropped
WHERE
	c.relnamespace = 'public'::regnamespace
	AND c.relkind IN ('r', 'p')
	AND NOT c.relispartition
GROUP BY
	c.relname
`,
				)
				if err != nil {
					return err
				}

				var (
					table string
					names []string
				)

				_, err = pgx.ForEachRow(
					rows,
					[]any{&table, &names},
					func() error {
						columns[table] = slices.Clone(names)

						return nil
					},
				)

				return err
			},
		),
	)

	for table, names := range columns {
		config, recorded := coredata.AuditLogTables[table]
		if !recorded {
			assert.Contains(t, auditLogUnrecordedTables, table, "table %s is not classified", table)

			continue
		}

		assert.NotContains(t, auditLogUnrecordedTables, table)
		assert.Contains(t, names, config.ResourceColumn, "resource column of %s", table)

		classified := slices.Concat(coredata.AuditLogCommonIgnored, config.Recorded, config.Ignored)
		for _, name := range names {
			assert.Contains(t, classified, name, "column %s.%s is not classified", table, name)
		}

		for _, name := range slices.Concat(config.Recorded, config.Ignored) {
			assert.Contains(t, names, name, "column %s.%s does not exist", table, name)
		}
	}

	for table := range coredata.AuditLogTables {
		assert.Contains(t, columns, table, "table %s does not exist", table)
	}
}

type auditLogFixture struct {
	client *pg.Client
	orgID  gid.GID
	entry  *coredata.AuditLogEntry
	scope  *coredata.Scope
}

func newAuditLogFixture(t *testing.T) auditLogFixture {
	t.Helper()

	var (
		client   = test.PGClient(t)
		tenantID = gid.NewTenantID()
		orgID    = gid.New(tenantID, coredata.OrganizationEntityType)
		scope    = coredata.NewScope(tenantID, gid.Nil)
		now      = time.Now()
	)

	entry := &coredata.AuditLogEntry{
		ID:             gid.New(tenantID, coredata.AuditLogEntryEntityType),
		OrganizationID: orgID,
		ActorID:        gid.New(gid.NilTenant, coredata.IdentityEntityType),
		ActorType:      coredata.AuditLogActorTypeUser,
		Action:         "test:recorder:write",
		ResourceType:   "Organization",
		ResourceID:     orgID,
		Outcome:        coredata.AuditLogOutcomeAllowed,
		Metadata:       json.RawMessage(`{}`),
		CreatedAt:      now,
		RecordedAt:     now,
	}

	require.NoError(
		t,
		client.WithTx(
			t.Context(),
			func(ctx context.Context, tx pg.Tx) error {
				organization := &coredata.Organization{
					ID:        orgID,
					TenantID:  tenantID,
					Name:      "Audit Log Recorder",
					CreatedAt: now,
					UpdatedAt: now,
				}
				if err := organization.Insert(ctx, tx); err != nil {
					return err
				}

				return coredata.AuditLogEntries{entry}.BulkInsert(ctx, tx, scope)
			},
		),
	)

	t.Cleanup(
		func() {
			_ = client.WithTx(
				context.Background(),
				func(ctx context.Context, tx pg.Tx) error {
					_, err := tx.Exec(ctx, `DELETE FROM organizations WHERE id = $1`, orgID)

					return err
				},
			)
		},
	)

	return auditLogFixture{
		client: client,
		orgID:  orgID,
		entry:  entry,
		scope:  scope.WithAuditLogEntries(coredata.AuditLogEntries{entry}),
	}
}

func (f auditLogFixture) changes(t *testing.T, scope coredata.Scoper) coredata.AuditLogChanges {
	t.Helper()

	var changes coredata.AuditLogChanges

	require.NoError(
		t,
		f.client.WithConn(
			t.Context(),
			func(ctx context.Context, conn pg.Querier) error {
				return changes.LoadByAuditLogEntryID(ctx, conn, scope, f.entry.ID)
			},
		),
	)

	return changes
}

func (f auditLogFixture) newTag(name string) *coredata.Tag {
	now := time.Now()

	return &coredata.Tag{
		ID:             gid.New(f.scope.GetTenantID(), coredata.TagEntityType),
		OrganizationID: f.orgID,
		Name:           name,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
}

func TestRecordedWrites(t *testing.T) {
	t.Parallel()

	t.Run(
		"create, update and delete are recorded in order",
		func(t *testing.T) {
			t.Parallel()

			f := newAuditLogFixture(t)
			tag := f.newTag("first")

			require.NoError(
				t,
				f.client.WithTx(
					t.Context(),
					func(ctx context.Context, tx pg.Tx) error {
						if err := tag.Insert(ctx, tx, f.scope); err != nil {
							return err
						}

						if err := tag.Update(ctx, tx, f.scope); err != nil {
							return err
						}

						tag.Name = "second"

						if err := tag.Update(ctx, tx, f.scope); err != nil {
							return err
						}

						return tag.Delete(ctx, tx, f.scope)
					},
				),
			)

			changes := f.changes(t, f.scope)
			require.Len(t, changes, 3, "the update without a change is not recorded")

			assert.Equal(t, coredata.AuditLogChangeTypeCreated, changes[0].ChangeType)
			assert.Equal(t, "Tag", changes[0].ResourceType)
			assert.Equal(t, tag.ID, changes[0].ResourceID)
			assert.Nil(t, changes[0].Before)
			assert.Contains(t, string(changes[0].After), `"first"`)

			assert.Equal(t, coredata.AuditLogChangeTypeUpdated, changes[1].ChangeType)
			assert.JSONEq(t, `{"name": "first"}`, string(changes[1].Before))
			assert.JSONEq(t, `{"name": "second"}`, string(changes[1].After))

			assert.Equal(t, coredata.AuditLogChangeTypeDeleted, changes[2].ChangeType)
			assert.Contains(t, string(changes[2].Before), `"second"`)
			assert.Nil(t, changes[2].After)
		},
	)

	t.Run(
		"a rolled back write leaves no change",
		func(t *testing.T) {
			t.Parallel()

			f := newAuditLogFixture(t)
			abort := errors.New("abort")

			err := f.client.WithTx(
				t.Context(),
				func(ctx context.Context, tx pg.Tx) error {
					if err := f.newTag("rolled back").Insert(ctx, tx, f.scope); err != nil {
						return err
					}

					return abort
				},
			)
			require.ErrorIs(t, err, abort)
			assert.Empty(t, f.changes(t, f.scope))
		},
	)

	t.Run(
		"a scope without an audit log entry records nothing",
		func(t *testing.T) {
			t.Parallel()

			f := newAuditLogFixture(t)
			scope := coredata.NewScope(f.scope.GetTenantID(), gid.Nil)

			require.NoError(
				t,
				f.client.WithTx(
					t.Context(),
					func(ctx context.Context, tx pg.Tx) error {
						return f.newTag("background").Insert(ctx, tx, scope)
					},
				),
			)
			assert.Empty(t, f.changes(t, f.scope))
		},
	)

	t.Run(
		"another tenant cannot load the changes",
		func(t *testing.T) {
			t.Parallel()

			f := newAuditLogFixture(t)

			require.NoError(
				t,
				f.client.WithTx(
					t.Context(),
					func(ctx context.Context, tx pg.Tx) error {
						return f.newTag("private").Insert(ctx, tx, f.scope)
					},
				),
			)
			assert.Len(t, f.changes(t, f.scope), 1)
			assert.Empty(t, f.changes(t, coredata.NewScope(gid.NewTenantID(), gid.Nil)))
		},
	)

	t.Run(
		"a duplicate still maps to its error",
		func(t *testing.T) {
			t.Parallel()

			f := newAuditLogFixture(t)

			err := f.client.WithTx(
				t.Context(),
				func(ctx context.Context, tx pg.Tx) error {
					if err := f.newTag("same").Insert(ctx, tx, f.scope); err != nil {
						return err
					}

					return f.newTag("same").Insert(ctx, tx, f.scope)
				},
			)
			require.ErrorIs(t, err, coredata.ErrResourceAlreadyExists)
		},
	)
}

func TestScope_WithAuditLogEntries(t *testing.T) {
	t.Parallel()

	var (
		tenantID = gid.NewTenantID()
		first    = gid.New(tenantID, coredata.TagEntityType)
		second   = gid.New(tenantID, coredata.TagEntityType)
		denied   = gid.New(tenantID, coredata.TagEntityType)
		entry    = func(resourceID gid.GID, outcome coredata.AuditLogOutcome) *coredata.AuditLogEntry {
			return &coredata.AuditLogEntry{
				ID:         gid.New(tenantID, coredata.AuditLogEntryEntityType),
				ResourceID: resourceID,
				Outcome:    outcome,
			}
		}
		entries = coredata.AuditLogEntries{
			nil,
			entry(denied, coredata.AuditLogOutcomeDenied),
			entry(first, coredata.AuditLogOutcomeAllowed),
			entry(second, coredata.AuditLogOutcomeAllowed),
		}
	)

	plain := coredata.NewScope(tenantID, gid.Nil)
	scope := plain.WithAuditLogEntries(entries)

	assert.False(t, plain.IsAudited())
	assert.True(t, scope.IsAudited())
	assert.Equal(t, entries[2].ID, scope.AuditLogEntryID(first))
	assert.Equal(t, entries[3].ID, scope.AuditLogEntryID(second))
	assert.Equal(t, entries[2].ID, scope.AuditLogEntryID(denied))
	assert.False(t, plain.WithAuditLogEntries(entries[:2]).IsAudited())
}

func TestMergeScopes(t *testing.T) {
	t.Parallel()

	var (
		tenantID  = gid.NewTenantID()
		principal = gid.New(gid.NilTenant, coredata.IdentityEntityType)
		first     = gid.New(tenantID, coredata.DocumentEntityType)
		second    = gid.New(tenantID, coredata.DocumentEntityType)
		child     = gid.New(tenantID, coredata.DocumentVersionEntityType)
		authorize = func(resourceID gid.GID) (*coredata.Scope, gid.GID) {
			entry := &coredata.AuditLogEntry{
				ID:         gid.New(tenantID, coredata.AuditLogEntryEntityType),
				ResourceID: resourceID,
				Outcome:    coredata.AuditLogOutcomeAllowed,
			}

			return coredata.NewScope(tenantID, principal).
				WithAuditLogEntries(coredata.AuditLogEntries{entry}), entry.ID
		}
	)

	firstScope, firstEntryID := authorize(first)
	secondScope, secondEntryID := authorize(second)

	scope := coredata.MergeScopes(nil, firstScope, secondScope)

	assert.Nil(t, coredata.MergeScopes(nil))
	assert.Equal(t, tenantID, scope.GetTenantID())
	assert.Equal(t, principal, scope.PrincipalID())
	assert.Equal(t, firstEntryID, scope.AuditLogEntryID(first))
	assert.Equal(t, secondEntryID, scope.AuditLogEntryID(second))
	assert.Equal(t, firstEntryID, scope.AuditLogEntryID(child))
	assert.Equal(t, secondEntryID, scope.AuditLogEntryID(child, second))
	assert.Equal(t, secondEntryID, scope.ForResource(second).AuditLogEntryID(child))
	assert.Equal(t, firstEntryID, scope.AuditLogEntryID(child), "narrowing must not change the original scope")
}
