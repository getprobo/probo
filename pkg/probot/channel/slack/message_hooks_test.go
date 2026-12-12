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
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

func TestMessageService_OnSlackbotDeliverySuccessBindsThreadAndAnchor(t *testing.T) {
	t.Parallel()

	pgClient, scope, organizationID := newQueueTestOrganization(t)
	service := NewMessageService(pgClient, nil, nil, nil, log.NewLogger())
	target := coredata.NewBotDeliveryDestination(
		scope,
		organizationID,
		ProviderName,
		"compliance_portal",
		organizationID.String(),
	)
	target.ExternalDestinationID = "C-hook"
	channelID := "C-hook"
	messageTS := "123.456"
	source := "provider"
	sessionKey := "hook-session-" + organizationID.String()
	now := time.Now().UTC()
	execution := coredata.AgentExecution{
		ID:                gid.New(scope.GetTenantID(), coredata.AgentExecutionEntityType),
		OrganizationID:    organizationID,
		StartAgentName:    "assistant",
		Source:            &source,
		SessionKey:        &sessionKey,
		SourceCoordinates: []byte(`{"workspace":"opaque"}`),
		SessionMessages:   []byte(`[]`),
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	require.NoError(
		t,
		pgClient.WithTx(
			t.Context(),
			func(ctx context.Context, tx pg.Tx) error {
				if _, err := target.Upsert(ctx, tx, scope); err != nil {
					return err
				}

				_, err := execution.UpsertBySourceSession(ctx, tx, scope)

				return err
			},
		),
	)

	message := &coredata.SlackbotMessage{
		ID:             gid.New(scope.GetTenantID(), coredata.SlackbotMessageEntityType),
		OrganizationID: organizationID,
		MessageType:    "ACCESS_REQUEST",
		ChannelID:      &channelID,
		MessageTS:      &messageTS,
		Metadata: map[string]any{
			deliverySourceEventMetadata:      gid.New(scope.GetTenantID(), coredata.BotMessageEntityType).String(),
			deliveryAgentExecutionMetadata:   execution.ID.String(),
			deliveryTargetNamespaceMetadata:  target.TargetNamespace,
			deliveryTargetKeyMetadata:        target.TargetKey,
			deliverySubjectNamespaceMetadata: "compliance_portal_access",
			deliverySubjectKeyMetadata:       "access-1",
			deliveryCapabilityMetadata:       "compliance_access",
			deliveryMessageTypeMetadata:      "ACCESS_REQUEST",
		},
	}

	require.NoError(
		t,
		pgClient.WithTx(
			t.Context(),
			func(ctx context.Context, tx pg.Tx) error {
				return service.OnSlackbotDeliverySuccess(ctx, tx, scope, message)
			},
		),
	)

	var subject coredata.BotThreadSubject

	require.NoError(
		t,
		pgClient.WithConn(
			t.Context(),
			func(ctx context.Context, conn pg.Querier) error {
				return subject.LoadBySubject(
					ctx,
					conn,
					scope,
					organizationID,
					"compliance_portal_access",
					"access-1",
				)
			},
		),
	)
	assert.Equal(t, channelID, subject.ExternalConversationID)
	assert.Equal(t, messageTS, subject.ExternalMessageID)
	assert.Equal(t, "compliance_access", subject.Capability)

	var anchor coredata.AgentExecutionAnchor

	require.NoError(
		t,
		pgClient.WithConn(
			t.Context(),
			func(ctx context.Context, conn pg.Querier) error {
				return anchor.LoadByProviderCoordinates(
					ctx,
					conn,
					scope,
					organizationID,
					ProviderName,
					channelID,
					messageTS,
				)
			},
		),
	)
	assert.Equal(t, execution.ID, anchor.AgentExecutionID)

	var destination coredata.BotDeliveryDestination

	require.NoError(
		t,
		pgClient.WithConn(
			t.Context(),
			func(ctx context.Context, conn pg.Querier) error {
				return destination.LoadByTarget(
					ctx,
					conn,
					scope,
					organizationID,
					ProviderName,
					target.TargetNamespace,
					target.TargetKey,
				)
			},
		),
	)
	require.NotNil(t, destination.VerifiedAt)
}

func TestMessageService_OnSlackbotDeliverySuccessMarksPreviousMessageSuperseded(t *testing.T) {
	t.Parallel()

	pgClient, scope, organizationID := newQueueTestOrganization(t)
	service := NewMessageService(pgClient, nil, nil, nil, log.NewLogger())
	channelID := "C-supersede"
	now := time.Now().UTC()

	previous := coredata.NewSlackbotMessage(
		scope,
		organizationID,
		"ACCESS_REQUEST",
		map[string]any{
			"text": "New compliance portal access request",
			"blocks": []any{
				map[string]any{"type": "header", "block_id": "headline"},
				map[string]any{"type": "actions", "block_id": "actions"},
				map[string]any{
					"type":      "section",
					"block_id":  "item-1",
					"accessory": map[string]any{"type": "button"},
				},
			},
		},
		map[string]any{
			coredata.SlackbotMessageMetadataSourceEventID: "source-1",
			deliveryAgentExecutionMetadata:                gid.New(scope.GetTenantID(), coredata.AgentExecutionEntityType).String(),
			deliverySubjectNamespaceMetadata:              "compliance_portal_access",
			deliverySubjectKeyMetadata:                    "access-supersede",
			deliveryCapabilityMetadata:                    "compliance_access",
		},
	)
	previous.ChannelID = &channelID
	previous.MessageTS = new("111.111")
	previous.SentAt = &now

	require.NoError(
		t,
		pgClient.WithTx(
			t.Context(),
			func(ctx context.Context, tx pg.Tx) error {
				if err := previous.Insert(ctx, tx, scope); err != nil {
					return err
				}

				subject := &coredata.BotThreadSubject{
					ID:                     gid.New(scope.GetTenantID(), coredata.BotThreadSubjectEntityType),
					OrganizationID:         organizationID,
					Provider:               ProviderName,
					ExternalConversationID: channelID,
					ExternalMessageID:      "111.111",
					Capability:             "compliance_access",
					MessageType:            "ACCESS_REQUEST",
					SubjectNamespace:       "compliance_portal_access",
					SubjectKey:             "access-supersede",
					CreatedAt:              now,
					UpdatedAt:              now,
				}

				_, err := subject.Upsert(ctx, tx, scope)

				return err
			},
		),
	)

	replacement := &coredata.SlackbotMessage{
		ID:             gid.New(scope.GetTenantID(), coredata.SlackbotMessageEntityType),
		OrganizationID: organizationID,
		MessageType:    "ACCESS_REQUEST",
		ChannelID:      &channelID,
		MessageTS:      new("222.222"),
		Metadata: map[string]any{
			deliverySubjectNamespaceMetadata: "compliance_portal_access",
			deliverySubjectKeyMetadata:       "access-supersede",
			deliveryCapabilityMetadata:       "compliance_access",
			deliveryMessageTypeMetadata:      "ACCESS_REQUEST",
		},
	}

	require.NoError(
		t,
		pgClient.WithTx(
			t.Context(),
			func(ctx context.Context, tx pg.Tx) error {
				return service.OnSlackbotDeliverySuccess(ctx, tx, scope, replacement)
			},
		),
	)

	var revision coredata.SlackbotMessage

	require.NoError(
		t,
		pgClient.WithConn(
			t.Context(),
			func(ctx context.Context, conn pg.Querier) error {
				rows, err := conn.Query(
					ctx,
					`SELECT
						id, organization_id, message_type, body, metadata,
						channel_id, message_ts, initial_slackbot_message_id,
						created_at, updated_at, sent_at, processing_started_at,
						attempt_count, max_attempts, last_attempted_at,
						next_attempt_at, last_error, client_msg_id, error
					FROM slackbot_messages
					WHERE initial_slackbot_message_id = @initial_id
						AND id <> @initial_id`,
					pgx.StrictNamedArgs{"initial_id": previous.ID},
				)
				if err != nil {
					return err
				}

				loaded, err := pgx.CollectExactlyOneRow(
					rows,
					pgx.RowToStructByName[coredata.SlackbotMessage],
				)
				if err != nil {
					return err
				}

				revision = loaded

				return nil
			},
		),
	)

	blocks, _ := revision.Body["blocks"].([]any)

	var (
		hasActions   bool
		hasAccessory bool
		hasNotice    bool
	)

	for _, block := range blocks {
		rendered, _ := block.(map[string]any)

		switch rendered["type"] {
		case "actions":
			hasActions = true
		case "context":
			hasNotice = true
		}

		if _, ok := rendered["accessory"]; ok {
			hasAccessory = true
		}
	}

	assert.False(t, hasActions)
	assert.False(t, hasAccessory)
	assert.True(t, hasNotice)
	assert.Nil(t, revision.SentAt)

	for _, key := range []string{
		coredata.SlackbotMessageMetadataSourceEventID,
		deliveryAgentExecutionMetadata,
		deliverySubjectNamespaceMetadata,
		deliverySubjectKeyMetadata,
		deliveryCapabilityMetadata,
	} {
		assert.NotContains(t, revision.Metadata, key)
	}

	revision.SentAt = &now

	require.NoError(
		t,
		pgClient.WithTx(
			t.Context(),
			func(ctx context.Context, tx pg.Tx) error {
				return service.OnSlackbotDeliverySuccess(ctx, tx, scope, &revision)
			},
		),
	)

	var subject coredata.BotThreadSubject

	require.NoError(
		t,
		pgClient.WithConn(
			t.Context(),
			func(ctx context.Context, conn pg.Querier) error {
				return subject.LoadBySubject(
					ctx,
					conn,
					scope,
					organizationID,
					"compliance_portal_access",
					"access-supersede",
				)
			},
		),
	)
	assert.Equal(t, "222.222", subject.ExternalMessageID)
}

func TestSupersededMessageBody(t *testing.T) {
	t.Parallel()

	body := supersededMessageBody(
		map[string]any{
			"text": "request",
			"blocks": []any{
				map[string]any{"type": "actions", "block_id": "actions"},
				map[string]any{"type": "section", "accessory": map[string]any{"type": "button"}},
				"untouched",
			},
		},
	)

	blocks, _ := body["blocks"].([]any)

	require.Len(t, blocks, 3)
	assert.Equal(t, "request", body["text"])
	assert.NotContains(t, blocks[0].(map[string]any), "accessory")
	assert.Equal(t, "untouched", blocks[1])
	assert.Equal(t, "context", blocks[2].(map[string]any)["type"])
}

func TestMessageService_OnSlackbotDeliverySuccessMissingDestinationIsNonFatal(t *testing.T) {
	t.Parallel()

	pgClient, scope, organizationID := newQueueTestOrganization(t)
	service := NewMessageService(pgClient, nil, nil, nil, log.NewLogger())
	channelID := "C-missing-dest"
	messageTS := "123.789"
	message := &coredata.SlackbotMessage{
		ID:             gid.New(scope.GetTenantID(), coredata.SlackbotMessageEntityType),
		OrganizationID: organizationID,
		MessageType:    "ACCESS_REQUEST",
		ChannelID:      &channelID,
		MessageTS:      &messageTS,
		Metadata: map[string]any{
			deliveryTargetNamespaceMetadata: "compliance_portal",
			deliveryTargetKeyMetadata:       organizationID.String(),
		},
	}

	require.NoError(
		t,
		pgClient.WithTx(
			t.Context(),
			func(ctx context.Context, tx pg.Tx) error {
				return service.OnSlackbotDeliverySuccess(ctx, tx, scope, message)
			},
		),
	)
}

func TestMessageService_OnSlackbotDeliverySuccessRebindsSubjectToLatestMessage(t *testing.T) {
	t.Parallel()

	pgClient, scope, organizationID := newQueueTestOrganization(t)
	service := NewMessageService(pgClient, nil, nil, nil, log.NewLogger())
	channelID := "C-rebind"

	deliver := func(messageTS string) {
		t.Helper()

		message := &coredata.SlackbotMessage{
			ID:             gid.New(scope.GetTenantID(), coredata.SlackbotMessageEntityType),
			OrganizationID: organizationID,
			MessageType:    "ACCESS_REQUEST",
			ChannelID:      &channelID,
			MessageTS:      &messageTS,
			Metadata: map[string]any{
				deliverySubjectNamespaceMetadata: "compliance_portal_access",
				deliverySubjectKeyMetadata:       "access-rebind",
				deliveryCapabilityMetadata:       "compliance_access",
				deliveryMessageTypeMetadata:      "ACCESS_REQUEST",
			},
		}

		require.NoError(
			t,
			pgClient.WithTx(
				t.Context(),
				func(ctx context.Context, tx pg.Tx) error {
					return service.OnSlackbotDeliverySuccess(ctx, tx, scope, message)
				},
			),
		)
	}

	deliver("111.111")
	deliver("222.222")
	deliver("111.111")
	deliver("222.000100")

	var subject coredata.BotThreadSubject

	require.NoError(
		t,
		pgClient.WithConn(
			t.Context(),
			func(ctx context.Context, conn pg.Querier) error {
				return subject.LoadBySubject(
					ctx,
					conn,
					scope,
					organizationID,
					"compliance_portal_access",
					"access-rebind",
				)
			},
		),
	)
	assert.Equal(t, channelID, subject.ExternalConversationID)
	assert.Equal(t, "222.222", subject.ExternalMessageID)
}

func TestSlackTSBefore(t *testing.T) {
	t.Parallel()

	assert.True(t, slackTSBefore("111.111111", "222.000001"))
	assert.True(t, slackTSBefore("222.000001", "222.000002"))
	assert.False(t, slackTSBefore("222.000002", "222.000001"))
	assert.False(t, slackTSBefore("222.000001", "222.000001"))
	assert.False(t, slackTSBefore("junk", "222.000001"))
}

func TestBotDeliveryDestination_MarkVerifiedDeletedIsNotFound(t *testing.T) {
	t.Parallel()

	pgClient, scope, organizationID := newQueueTestOrganization(t)
	target := coredata.NewBotDeliveryDestination(
		scope,
		organizationID,
		ProviderName,
		"compliance_portal",
		organizationID.String(),
	)
	target.ExternalDestinationID = "C-deleted-during-verify"

	err := pgClient.WithTx(
		t.Context(),
		func(ctx context.Context, tx pg.Tx) error {
			if _, err := target.Upsert(ctx, tx, scope); err != nil {
				return err
			}

			var destination coredata.BotDeliveryDestination
			if err := destination.LoadByTarget(
				ctx,
				tx,
				scope,
				organizationID,
				ProviderName,
				target.TargetNamespace,
				target.TargetKey,
			); err != nil {
				return err
			}

			if err := destination.Delete(ctx, tx, scope); err != nil {
				return err
			}

			now := time.Now()
			destination.VerifiedAt = &now
			destination.UpdatedAt = now

			return destination.MarkVerified(ctx, tx, scope)
		},
	)
	require.ErrorIs(t, err, coredata.ErrResourceNotFound)
}

func TestMessageService_OnSlackbotDeliverySuccessIgnoresSourceEventIDForAnchor(t *testing.T) {
	t.Parallel()

	pgClient, scope, organizationID := newQueueTestOrganization(t)
	service := NewMessageService(pgClient, nil, nil, nil, log.NewLogger())
	source := "provider"
	sessionKey := "source-event-session-" + organizationID.String()
	now := time.Now().UTC()
	execution := coredata.AgentExecution{
		ID:                gid.New(scope.GetTenantID(), coredata.AgentExecutionEntityType),
		OrganizationID:    organizationID,
		StartAgentName:    "assistant",
		Source:            &source,
		SessionKey:        &sessionKey,
		SourceCoordinates: []byte(`{"workspace":"opaque"}`),
		SessionMessages:   []byte(`[]`),
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	require.NoError(
		t,
		pgClient.WithTx(
			t.Context(),
			func(ctx context.Context, tx pg.Tx) error {
				_, err := execution.UpsertBySourceSession(ctx, tx, scope)

				return err
			},
		),
	)

	channelID := "C-source-only"
	messageTS := "999.001"
	message := &coredata.SlackbotMessage{
		ID:             gid.New(scope.GetTenantID(), coredata.SlackbotMessageEntityType),
		OrganizationID: organizationID,
		MessageType:    "ACCESS_REQUEST",
		ChannelID:      &channelID,
		MessageTS:      &messageTS,
		Metadata: map[string]any{
			deliverySourceEventMetadata: execution.ID.String(),
		},
	}

	require.NoError(
		t,
		pgClient.WithTx(
			t.Context(),
			func(ctx context.Context, tx pg.Tx) error {
				return service.OnSlackbotDeliverySuccess(ctx, tx, scope, message)
			},
		),
	)

	var anchor coredata.AgentExecutionAnchor

	err := pgClient.WithConn(
		t.Context(),
		func(ctx context.Context, conn pg.Querier) error {
			return anchor.LoadByProviderCoordinates(
				ctx,
				conn,
				scope,
				organizationID,
				ProviderName,
				channelID,
				messageTS,
			)
		},
	)
	require.ErrorIs(t, err, coredata.ErrResourceNotFound)
}
