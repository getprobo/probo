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
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

func (s *MessageService) OnSlackbotDeliverySuccess(
	ctx context.Context,
	tx pg.Tx,
	scope coredata.Scoper,
	message *coredata.SlackbotMessage,
) error {
	if raw, ok := message.Metadata[deliveryAgentExecutionMetadata].(string); ok {
		executionID, err := gid.ParseGID(raw)
		if err == nil &&
			executionID.EntityType() == coredata.AgentExecutionEntityType &&
			message.ChannelID != nil &&
			message.MessageTS != nil {
			if err := bindExecutionAnchor(
				ctx,
				tx,
				scope,
				message.OrganizationID,
				executionID,
				*message.ChannelID,
				*message.MessageTS,
			); err != nil {
				return fmt.Errorf("cannot bind Slack execution anchor: %w", err)
			}
		}
	}

	if err := s.bindThreadSubject(ctx, tx, scope, message); err != nil {
		return fmt.Errorf("cannot bind Slack thread subject: %w", err)
	}

	namespace, namespaceOK := message.Metadata[deliveryTargetNamespaceMetadata].(string)

	key, keyOK := message.Metadata[deliveryTargetKeyMetadata].(string)
	if !namespaceOK || !keyOK {
		return nil
	}

	var destination coredata.BotDeliveryDestination
	if err := destination.LoadByTarget(
		ctx,
		tx,
		scope,
		message.OrganizationID,
		ProviderName,
		namespace,
		key,
	); err != nil {
		if errors.Is(err, coredata.ErrResourceNotFound) {
			if s.logger != nil {
				s.logger.InfoCtx(
					ctx,
					"skipping verification of missing bot destination",
					log.String("organization_id", message.OrganizationID.String()),
					log.String("target_namespace", namespace),
				)
			}

			return nil
		}

		return fmt.Errorf("cannot load delivered bot destination: %w", err)
	}

	now := time.Now()
	destination.VerifiedAt = &now

	destination.UpdatedAt = now
	if err := destination.MarkVerified(ctx, tx, scope); err != nil {
		if errors.Is(err, coredata.ErrResourceNotFound) {
			if s.logger != nil {
				s.logger.InfoCtx(
					ctx,
					"skipping verification of deleted bot destination",
					log.String("organization_id", message.OrganizationID.String()),
					log.String("target_namespace", namespace),
				)
			}

			return nil
		}

		return fmt.Errorf("cannot verify delivered bot destination: %w", err)
	}

	return nil
}

func (s *MessageService) bindThreadSubject(
	ctx context.Context,
	tx pg.Tx,
	scope coredata.Scoper,
	message *coredata.SlackbotMessage,
) error {
	if message.ChannelID == nil || message.MessageTS == nil {
		return nil
	}

	namespace, namespaceOK := message.Metadata[deliverySubjectNamespaceMetadata].(string)
	key, keyOK := message.Metadata[deliverySubjectKeyMetadata].(string)

	capability, capabilityOK := message.Metadata[deliveryCapabilityMetadata].(string)
	if !namespaceOK || namespace == "" || !keyOK || key == "" || !capabilityOK || capability == "" {
		return nil
	}

	messageType := message.MessageType
	if original, ok := message.Metadata[deliveryMessageTypeMetadata].(string); ok && original != "" {
		messageType = original
	}

	attributes := cloneNotificationData(message.Metadata)
	delete(attributes, deliveryTargetNamespaceMetadata)
	delete(attributes, deliveryTargetKeyMetadata)
	delete(attributes, deliveryMessageTypeMetadata)
	delete(attributes, deliverySourceEventMetadata)
	delete(attributes, deliveryAgentExecutionMetadata)
	delete(attributes, deliverySubjectNamespaceMetadata)
	delete(attributes, deliverySubjectKeyMetadata)
	delete(attributes, deliveryCapabilityMetadata)

	encoded, err := json.Marshal(attributes)
	if err != nil {
		return fmt.Errorf("cannot encode bot thread subject attributes: %w", err)
	}

	now := time.Now()

	subject := &coredata.BotThreadSubject{
		ID:                     gid.New(scope.GetTenantID(), coredata.BotThreadSubjectEntityType),
		OrganizationID:         message.OrganizationID,
		Provider:               ProviderName,
		ExternalConversationID: *message.ChannelID,
		ExternalMessageID:      *message.MessageTS,
		Capability:             capability,
		MessageType:            messageType,
		Attributes:             encoded,
		SubjectNamespace:       namespace,
		SubjectKey:             key,
		CreatedAt:              now,
		UpdatedAt:              now,
	}

	var current coredata.BotThreadSubject

	err = current.LoadBySubject(ctx, tx, scope, message.OrganizationID, namespace, key)
	if err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
		return fmt.Errorf("cannot load current bot thread subject: %w", err)
	}

	if err == nil &&
		current.ExternalConversationID == *message.ChannelID &&
		slackTSBefore(*message.MessageTS, current.ExternalMessageID) {
		return nil
	}

	if err == nil &&
		(current.ExternalConversationID != *message.ChannelID ||
			current.ExternalMessageID != *message.MessageTS) {
		// Failing to edit the old message must not fail this delivery.
		if markErr := markPreviousMessageSuperseded(
			ctx,
			tx,
			scope,
			message,
			&current,
		); markErr != nil && s.logger != nil {
			s.logger.ErrorCtx(
				ctx,
				"cannot mark previous bot message as superseded",
				log.String("organization_id", message.OrganizationID.String()),
				log.Error(markErr),
			)
		}
	}

	// The latest message becomes the one that later updates edit.
	if err := coredata.DeleteBotThreadSubjectBySubject(
		ctx,
		tx,
		scope,
		message.OrganizationID,
		namespace,
		key,
	); err != nil {
		return fmt.Errorf("cannot release previous bot thread subject: %w", err)
	}

	if _, err := subject.Upsert(ctx, tx, scope); err != nil {
		return fmt.Errorf("cannot bind delivered bot thread subject: %w", err)
	}

	return nil
}

// supersededMessageNotice replaces the actions of a replaced message. It is
// applied to stored Slack blocks, since revisions do not re-render the intent.
const supersededMessageNotice = "Superseded by a newer request."

// markPreviousMessageSuperseded queues a revision that drops the previous
// message's actions. It runs in a savepoint: a failed statement aborts the
// transaction, which the caller still needs to bind the new message.
func markPreviousMessageSuperseded(
	ctx context.Context,
	tx pg.Tx,
	scope coredata.Scoper,
	message *coredata.SlackbotMessage,
	previous *coredata.BotThreadSubject,
) error {
	const savepoint = "superseded_message_revision"

	if _, err := tx.Exec(ctx, "SAVEPOINT "+savepoint); err != nil {
		return fmt.Errorf("cannot create superseded revision savepoint: %w", err)
	}

	err := queuePreviousMessageSuperseded(ctx, tx, scope, message, previous)
	if err != nil {
		if _, rbErr := tx.Exec(ctx, "ROLLBACK TO SAVEPOINT "+savepoint); rbErr != nil {
			return fmt.Errorf("cannot roll back superseded revision savepoint: %w", rbErr)
		}

		return err
	}

	if _, err := tx.Exec(ctx, "RELEASE SAVEPOINT "+savepoint); err != nil {
		return fmt.Errorf("cannot release superseded revision savepoint: %w", err)
	}

	return nil
}

func queuePreviousMessageSuperseded(
	ctx context.Context,
	tx pg.Tx,
	scope coredata.Scoper,
	message *coredata.SlackbotMessage,
	previous *coredata.BotThreadSubject,
) error {
	var previousMessage coredata.SlackbotMessage

	err := previousMessage.LoadLatestDeliveredByOrganizationIDChannelAndTS(
		ctx,
		tx,
		scope,
		message.OrganizationID,
		previous.ExternalConversationID,
		previous.ExternalMessageID,
	)
	if err == nil {
		return queueSupersededRevision(ctx, tx, scope, &previousMessage)
	}

	if !errors.Is(err, coredata.ErrResourceNotFound) {
		return fmt.Errorf("cannot load superseded Slack message: %w", err)
	}

	var legacy coredata.SlackMessage

	err = legacy.LoadLatestDeliveredByOrganizationIDChannelAndTS(
		ctx,
		tx,
		scope,
		message.OrganizationID,
		previous.ExternalConversationID,
		previous.ExternalMessageID,
	)
	if errors.Is(err, coredata.ErrSlackMessageNotFound{}) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("cannot load superseded legacy Slack message: %w", err)
	}

	return queueLegacySupersededRevision(ctx, tx, scope, &legacy)
}

func queueSupersededRevision(
	ctx context.Context,
	tx pg.Tx,
	scope coredata.Scoper,
	previous *coredata.SlackbotMessage,
) error {
	body := supersededMessageBody(previous.Body)

	metadata := supersededMessageMetadata(previous.Metadata)

	revision := coredata.NewSlackbotMessage(
		scope,
		previous.OrganizationID,
		previous.MessageType,
		body,
		metadata,
	)
	revision.ChannelID = previous.ChannelID
	revision.MessageTS = previous.MessageTS
	revision.InitialSlackbotMessageID = previous.InitialSlackbotMessageID

	if err := revision.Insert(ctx, tx, scope); err != nil {
		return fmt.Errorf("cannot queue superseded Slack message revision: %w", err)
	}

	return nil
}

func queueLegacySupersededRevision(
	ctx context.Context,
	tx pg.Tx,
	scope coredata.Scoper,
	previous *coredata.SlackMessage,
) error {
	body := supersededMessageBody(previous.Body)

	metadata := supersededMessageMetadata(previous.Metadata)

	revision := coredata.NewSlackMessage(
		scope,
		previous.OrganizationID,
		previous.Type,
		body,
	)
	revision.Metadata = metadata
	revision.RequesterEmail = previous.RequesterEmail
	revision.ChannelID = previous.ChannelID
	revision.MessageTS = previous.MessageTS
	revision.InitialSlackMessageID = previous.InitialSlackMessageID

	if err := revision.Insert(ctx, tx, scope); err != nil {
		return fmt.Errorf("cannot queue superseded legacy Slack message revision: %w", err)
	}

	return nil
}

// supersededMessageMetadata drops the delivery routing keys. A revision goes
// through the delivery hook too, so keeping them would rebind the subject or
// the execution anchor to the old message.
func supersededMessageMetadata(metadata map[string]any) map[string]any {
	cleaned := cloneNotificationData(metadata)

	for _, key := range []string{
		deliveryTargetNamespaceMetadata,
		deliveryTargetKeyMetadata,
		deliverySourceEventMetadata,
		deliveryAgentExecutionMetadata,
		deliverySubjectNamespaceMetadata,
		deliverySubjectKeyMetadata,
		deliveryCapabilityMetadata,
	} {
		delete(cleaned, key)
	}

	return cleaned
}

// supersededMessageBody drops the actions block and row accessories, then
// appends the superseded notice.
func supersededMessageBody(body map[string]any) map[string]any {
	superseded := cloneNotificationData(body)

	blocks, ok := superseded["blocks"].([]any)
	if !ok {
		return superseded
	}

	kept := make([]any, 0, len(blocks)+1)

	for _, block := range blocks {
		rendered, ok := block.(map[string]any)
		if !ok {
			kept = append(kept, block)

			continue
		}

		if rendered["type"] == "actions" {
			continue
		}

		if _, hasAccessory := rendered["accessory"]; hasAccessory {
			rendered = cloneNotificationData(rendered)
			delete(rendered, "accessory")
		}

		kept = append(kept, rendered)
	}

	kept = append(
		kept,
		map[string]any{
			"type":     "context",
			"block_id": "superseded",
			"elements": []any{
				map[string]any{
					"type":     "mrkdwn",
					"text":     supersededMessageNotice,
					"verbatim": false,
				},
			},
		},
	)

	superseded["blocks"] = kept

	return superseded
}

// slackTSBefore reports whether Slack timestamp a is strictly earlier than b.
// Unparsable timestamps never compare as earlier.
func slackTSBefore(a, b string) bool {
	aSeconds, aMicros, aOK := splitSlackTS(a)
	bSeconds, bMicros, bOK := splitSlackTS(b)

	if !aOK || !bOK {
		return false
	}

	if aSeconds != bSeconds {
		return aSeconds < bSeconds
	}

	return aMicros < bMicros
}

func splitSlackTS(ts string) (int64, int64, bool) {
	secondsPart, microsPart, _ := strings.Cut(ts, ".")

	seconds, err := strconv.ParseInt(secondsPart, 10, 64)
	if err != nil {
		return 0, 0, false
	}

	if microsPart == "" {
		return seconds, 0, true
	}

	micros, err := strconv.ParseInt(microsPart, 10, 64)
	if err != nil {
		return 0, 0, false
	}

	return seconds, micros, true
}

func bindExecutionAnchor(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	organizationID gid.GID,
	executionID gid.GID,
	channelID string,
	messageTS string,
) error {
	now := time.Now()

	anchor := &coredata.AgentExecutionAnchor{
		ID:                     gid.New(scope.GetTenantID(), coredata.AgentExecutionAnchorEntityType),
		OrganizationID:         organizationID,
		AgentExecutionID:       executionID,
		Provider:               ProviderName,
		ExternalConversationID: channelID,
		ExternalMessageID:      messageTS,
		CreatedAt:              now,
		UpdatedAt:              now,
	}
	if _, err := anchor.Upsert(ctx, conn, scope); err != nil {
		return fmt.Errorf("cannot bind delivered execution anchor: %w", err)
	}

	var execution coredata.AgentExecution
	if err := execution.LoadByID(ctx, conn, scope, executionID); err != nil {
		return fmt.Errorf("cannot load delivered execution: %w", err)
	}

	var coordinates ExecutionSourceCoordinates
	if len(execution.SourceCoordinates) > 0 {
		if err := json.Unmarshal(execution.SourceCoordinates, &coordinates); err != nil {
			return fmt.Errorf("cannot decode delivered execution coordinates: %w", err)
		}
	}

	coordinates.ChannelID = channelID
	coordinates.ThreadTS = messageTS

	encoded, err := json.Marshal(coordinates)
	if err != nil {
		return fmt.Errorf("cannot encode delivered execution coordinates: %w", err)
	}

	if err := execution.UpdateSourceCoordinates(ctx, conn, scope, encoded, now); err != nil {
		return fmt.Errorf("cannot update delivered execution coordinates: %w", err)
	}

	return nil
}
