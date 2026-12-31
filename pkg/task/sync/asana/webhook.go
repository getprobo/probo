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

package asana

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"time"

	"go.gearno.de/crypto/uuid"
	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	client "go.probo.inc/probo/pkg/task/sync/asana/client"
)

var (
	errAsanaWebhookAlreadyRegistered = errors.New("asana webhook already registered")

	ErrInvalidAsanaWebhookBody = errors.New("invalid asana webhook body")
)

func (s *Service) ensureAsanaWebhook(
	ctx context.Context,
	scope coredata.Scoper,
	connectorID gid.GID,
	projectGID string,
) {
	if err := s.registerAsanaWebhook(ctx, scope, connectorID, projectGID); err != nil && s.logger != nil {
		s.logger.WarnCtx(
			ctx,
			"cannot register Asana webhook",
			log.String("project_gid", projectGID),
			log.Error(err),
		)
	}
}

func (s *Service) registerAsanaWebhook(
	ctx context.Context,
	scope coredata.Scoper,
	connectorID gid.GID,
	projectGID string,
) error {
	account, err := s.asanaClientByConnectorID(ctx, scope, connectorID)
	if err != nil {
		return err
	}

	if registeredAsanaWebhook(&account.settings, projectGID) {
		return nil
	}

	nonce, err := uuid.NewV4()
	if err != nil {
		return fmt.Errorf("cannot create Asana webhook nonce: %w", err)
	}

	pending := &coredata.AsanaWebhookHandshake{
		Nonce:            nonce.String(),
		ConnectorID:      connectorID,
		SecretCiphertext: []byte{},
		CreatedAt:        time.Now(),
	}

	err = s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := pending.Insert(ctx, conn); err != nil {
				return fmt.Errorf("cannot reserve Asana webhook nonce: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return fmt.Errorf("cannot reserve Asana webhook nonce: %w", err)
	}

	target, err := s.asanaWebhookTarget(connectorID, nonce.String())
	if err != nil {
		s.deleteAsanaHandshake(ctx, nonce.String())

		return fmt.Errorf("cannot build Asana webhook target: %w", err)
	}

	webhookGID, err := account.client.CreateWebhook(ctx, projectGID, target)
	if err != nil {
		s.deleteAsanaHandshake(ctx, nonce.String())

		return fmt.Errorf("cannot create Asana webhook: %w", err)
	}

	err = s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := pending.Consume(ctx, tx); err != nil {
				return fmt.Errorf("cannot consume Asana webhook handshake: %w", err)
			}

			err := s.saveAsanaConnectorSettings(
				ctx,
				tx,
				scope,
				connectorID,
				func(settings *coredata.AsanaConnectorSettings) error {
					// Another registration won the row lock; keep its webhook.
					if registeredAsanaWebhook(settings, projectGID) {
						return errAsanaWebhookAlreadyRegistered
					}

					if settings.Webhooks == nil {
						settings.Webhooks = map[string]coredata.AsanaWebhookRegistration{}
					}

					settings.Webhooks[projectGID] = coredata.AsanaWebhookRegistration{
						GID:    webhookGID,
						Nonce:  nonce.String(),
						Secret: base64.StdEncoding.EncodeToString(pending.SecretCiphertext),
					}

					return nil
				},
			)
			if err != nil {
				return fmt.Errorf("cannot save Asana webhook registration: %w", err)
			}

			return nil
		},
	)
	if errors.Is(err, errAsanaWebhookAlreadyRegistered) {
		s.deleteAsanaWebhook(ctx, account, webhookGID)
		s.deleteAsanaHandshake(ctx, nonce.String())

		return nil
	}

	if err != nil {
		s.deleteAsanaWebhook(ctx, account, webhookGID)
		s.deleteAsanaHandshake(ctx, nonce.String())

		return fmt.Errorf("cannot store Asana webhook registration: %w", err)
	}

	return nil
}

func registeredAsanaWebhook(
	settings *coredata.AsanaConnectorSettings,
	projectGID string,
) bool {
	if settings.Webhooks == nil {
		return false
	}

	return settings.Webhooks[projectGID].GID != ""
}

func (s *Service) asanaWebhookTarget(connectorID gid.GID, nonce string) (string, error) {
	target, err := url.JoinPath(
		s.baseURL,
		"api",
		"asana",
		"v1",
		"webhooks",
		url.PathEscape(connectorID.String()),
		url.PathEscape(nonce),
	)
	if err != nil {
		return "", fmt.Errorf("cannot build Asana webhook url: %w", err)
	}

	return target, nil
}

// An Asana callback has no authenticated tenant scope. Require a persisted
// Asana connector whose tenant_id matches both the URL ID and its organization
// before using the tenant for either the pending or the registered secret.
func loadAsanaWebhookOwner(
	ctx context.Context,
	conn pg.Querier,
	connectorID gid.GID,
) (*coredata.Connector, gid.TenantID, error) {
	scope := coredata.NewScopeFromObjectID(connectorID)

	connector := &coredata.Connector{}
	if err := connector.LoadMetadataByID(ctx, conn, scope, connectorID); err != nil {
		return nil, gid.NilTenant, fmt.Errorf("cannot load Asana connector: %w", err)
	}

	if connector.Provider != coredata.ConnectorProviderAsana {
		return nil, gid.NilTenant, coredata.ErrResourceNotFound
	}

	return connector, scope.GetTenantID(), nil
}

func (s *Service) StoreAsanaHookSecret(
	ctx context.Context,
	connectorID gid.GID,
	nonce string,
	secret string,
) error {
	var (
		handshake coredata.AsanaWebhookHandshake
		tenantID  gid.TenantID
	)

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := handshake.LoadByNonce(ctx, conn, nonce); err != nil {
				return fmt.Errorf("cannot load Asana webhook handshake: %w", err)
			}

			if handshake.ConnectorID != connectorID || len(handshake.SecretCiphertext) != 0 {
				return coredata.ErrResourceNotFound
			}

			var err error

			_, tenantID, err = loadAsanaWebhookOwner(ctx, conn, handshake.ConnectorID)

			return err
		},
	)
	if err != nil {
		return err
	}

	// Release the database connection during KMS I/O. Update rechecks the
	// nonce, connector and empty secret in case a competing callback won.
	handshake.SecretCiphertext, err = s.encryptionKey.Encrypt(
		ctx,
		tenantID,
		[]byte(secret),
	)
	if err != nil {
		return fmt.Errorf("cannot encrypt Asana webhook secret: %w", err)
	}

	if err := s.pg.WithConn(ctx, handshake.Update); err != nil {
		return fmt.Errorf("cannot store Asana webhook secret: %w", err)
	}

	return nil
}

func (s *Service) deleteAsanaWebhook(ctx context.Context, account asanaAccount, webhookGID string) {
	cleanupCtx := context.WithoutCancel(ctx)
	if err := account.client.DeleteWebhook(cleanupCtx, webhookGID); err != nil && s.logger != nil {
		s.logger.WarnCtx(
			cleanupCtx,
			"cannot delete Asana webhook",
			log.Error(err),
		)
	}
}

func (s *Service) deleteAsanaHandshake(ctx context.Context, nonce string) {
	handshake := &coredata.AsanaWebhookHandshake{Nonce: nonce}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return handshake.Delete(ctx, conn)
		},
	)
	if err != nil && s.logger != nil {
		s.logger.WarnCtx(
			ctx,
			"cannot delete Asana webhook handshake",
			log.Error(err),
		)
	}
}

func (s *Service) AsanaHookSecret(
	ctx context.Context,
	connectorID gid.GID,
	nonce string,
) (string, error) {
	var secret string

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			handshake := &coredata.AsanaWebhookHandshake{}

			err := handshake.LoadByNonce(ctx, conn, nonce)
			if err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
				return fmt.Errorf("cannot load Asana webhook handshake: %w", err)
			}

			if err == nil && (handshake.ConnectorID != connectorID || len(handshake.SecretCiphertext) == 0) {
				return coredata.ErrResourceNotFound
			}

			connector, tenantID, err := loadAsanaWebhookOwner(ctx, conn, connectorID)
			if err != nil {
				return err
			}

			if len(handshake.SecretCiphertext) > 0 {
				plain, err := s.encryptionKey.Decrypt(
					ctx,
					tenantID,
					handshake.SecretCiphertext,
				)
				if err != nil {
					return fmt.Errorf("cannot decrypt Asana webhook secret: %w", err)
				}

				secret = string(plain)
				clear(plain)

				return nil
			}

			settings, err := coredata.ConnectorSettings[coredata.AsanaConnectorSettings](connector)
			if err != nil {
				return fmt.Errorf("cannot read Asana settings: %w", err)
			}

			for _, webhook := range settings.Webhooks {
				if webhook.Nonce != nonce || webhook.Secret == "" {
					continue
				}

				plain, err := s.openAsanaSecret(ctx, tenantID, webhook.Secret)
				if err != nil {
					return fmt.Errorf("cannot open Asana webhook secret: %w", err)
				}

				secret = plain

				return nil
			}

			return fmt.Errorf("cannot find Asana webhook secret: %w", coredata.ErrResourceNotFound)
		},
	)
	if err != nil {
		return "", fmt.Errorf("cannot load Asana webhook secret: %w", err)
	}

	if secret == "" {
		return "", fmt.Errorf("cannot find Asana webhook secret: %w", coredata.ErrResourceNotFound)
	}

	return secret, nil
}

func (s *Service) EnqueueAsanaWebhook(
	ctx context.Context,
	connectorID gid.GID,
	body []byte,
) (bool, error) {
	batch, err := client.ParseEvents(body)
	if err != nil {
		return false, fmt.Errorf("cannot parse Asana webhook events: %w: %w", ErrInvalidAsanaWebhookBody, err)
	}

	if len(batch.Events) == 0 {
		return false, nil
	}

	envelope, err := json.Marshal(asanaInbox{
		ConnectorID: connectorID.String(),
		Body:        body,
	})
	if err != nil {
		return false, fmt.Errorf("cannot marshal Asana webhook envelope: %w", err)
	}

	sum := sha256.Sum256(envelope)
	event := coredata.NewAsanaWebhookEvent(hex.EncodeToString(sum[:]), envelope)

	var inserted bool

	err = s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			var insertErr error

			inserted, insertErr = event.Insert(ctx, conn)
			if insertErr != nil {
				return fmt.Errorf("cannot insert Asana webhook event: %w", insertErr)
			}

			return nil
		},
	)
	if err != nil {
		return false, err
	}

	return inserted, nil
}
