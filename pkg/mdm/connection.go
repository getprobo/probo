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

package mdm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	depclient "github.com/micromdm/nanodep/client"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/crypto/cipher"
	"go.probo.inc/probo/pkg/crypto/rand"
	"go.probo.inc/probo/pkg/gid"
)

type (
	SaveConnectionRequest struct {
		OrganizationID           gid.GID
		APNsTopic                *string
		APNsCertificatePEM       *string
		APNsPrivateKeyPEM        *string
		DEPServerToken           *string
		IdentityCACertificatePEM *string
	}

	ConnectionView struct {
		Connection           *coredata.MDMConnection
		CheckinURL           string
		DEPConfigured        bool
		APNsConfigured       bool
		IdentityCAConfigured bool
	}
)

func (e *Engine) SaveConnection(
	ctx context.Context,
	scope coredata.Scoper,
	req SaveConnectionRequest,
) (*ConnectionView, error) {
	apnsFields := 0
	if req.APNsTopic != nil {
		apnsFields++
	}

	if req.APNsCertificatePEM != nil {
		apnsFields++
	}

	if req.APNsPrivateKeyPEM != nil {
		apnsFields++
	}

	if apnsFields != 0 && apnsFields != 3 {
		return nil, invalidInput("APNs topic, certificate, and private key must be saved together")
	}

	if req.APNsCertificatePEM != nil {
		if err := validateCertificatePEM(*req.APNsCertificatePEM, false); err != nil {
			return nil, fmt.Errorf("cannot save APNs certificate: %w", err)
		}
	}

	if req.APNsPrivateKeyPEM != nil {
		if err := validatePrivateKeyPEM(*req.APNsPrivateKeyPEM); err != nil {
			return nil, fmt.Errorf("cannot save APNs private key: %w", err)
		}
	}

	if apnsFields == 3 {
		if err := validateAPNsPair(*req.APNsCertificatePEM, *req.APNsPrivateKeyPEM); err != nil {
			return nil, err
		}
	}

	if req.IdentityCACertificatePEM != nil {
		if err := validateCertificatePEM(*req.IdentityCACertificatePEM, true); err != nil {
			return nil, fmt.Errorf("cannot save MDM identity CA: %w", err)
		}
	}

	if req.DEPServerToken != nil {
		if err := validateDEPToken(*req.DEPServerToken); err != nil {
			return nil, err
		}
	}

	if req.APNsTopic != nil {
		topic := strings.TrimSpace(*req.APNsTopic)
		if topic == "" {
			return nil, invalidInput("APNs topic is required")
		}

		req.APNsTopic = &topic
	}

	connection := &coredata.MDMConnection{}

	err := e.pg.WithTx(
		ctx,
		func(ctx context.Context, conn pg.Tx) error {
			err := connection.LoadByOrganizationIDForUpdate(ctx, conn, scope, req.OrganizationID)
			if err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
				return fmt.Errorf("cannot load MDM connection: %w", err)
			}

			now := time.Now()

			creating := errors.Is(err, coredata.ErrResourceNotFound)
			if creating {
				enrollmentSecret, err := rand.HexString(32)
				if err != nil {
					return fmt.Errorf("cannot generate enrollment secret: %w", err)
				}

				apiSecret, err := rand.HexString(32)
				if err != nil {
					return fmt.Errorf("cannot generate NanoMDM API secret: %w", err)
				}

				encryptedEnrollment, err := encryptString(enrollmentSecret, e.key)
				if err != nil {
					return err
				}

				encryptedAPI, err := encryptString(apiSecret, e.key)
				if err != nil {
					return err
				}

				orgMagic := uuid.NewString()
				connection = &coredata.MDMConnection{
					ID:                        gid.New(scope.GetTenantID(), coredata.MDMConnectionEntityType),
					TenantID:                  scope.GetTenantID(),
					OrganizationID:            req.OrganizationID,
					EncryptedEnrollmentSecret: encryptedEnrollment,
					EncryptedNanoMDMAPISecret: encryptedAPI,
					DEPOrgMagic:               &orgMagic,
					CreatedAt:                 now,
					UpdatedAt:                 now,
				}
			}

			if err := applyConnectionSecrets(connection, req, e.key); err != nil {
				return err
			}

			connection.UpdatedAt = now
			if creating {
				if err := connection.Insert(ctx, conn, scope); err != nil {
					return err
				}
			} else if err := connection.Update(ctx, conn, scope); err != nil {
				return err
			}

			return nil
		},
	)
	if err != nil {
		if isAPNsTopicConflict(err) {
			return nil, invalidInput("APNs topic is already in use")
		}

		return nil, err
	}

	return e.connectionView(connection)
}

func isAPNsTopicConflict(err error) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return false
	}

	return pgErr.Code == "23505" && pgErr.ConstraintName == "mdm_connections_apns_topic_idx"
}

func (e *Engine) connectionView(connection *coredata.MDMConnection) (*ConnectionView, error) {
	checkinURL, err := CheckinURL(e.baseURL, connection.OrganizationID)
	if err != nil {
		return nil, err
	}

	return &ConnectionView{
		Connection:           connection,
		CheckinURL:           checkinURL,
		DEPConfigured:        len(connection.EncryptedDEPServerToken) > 0,
		APNsConfigured:       len(connection.EncryptedAPNsCertificate) > 0 && len(connection.EncryptedAPNsPrivateKey) > 0,
		IdentityCAConfigured: len(connection.EncryptedIdentityCA) > 0,
	}, nil
}

func applyConnectionSecrets(
	connection *coredata.MDMConnection,
	req SaveConnectionRequest,
	key cipher.EncryptionKey,
) error {
	if req.APNsTopic != nil {
		connection.APNsTopic = req.APNsTopic
	}

	if req.APNsCertificatePEM != nil {
		encrypted, err := encryptString(*req.APNsCertificatePEM, key)
		if err != nil {
			return err
		}

		connection.EncryptedAPNsCertificate = encrypted
	}

	if req.APNsPrivateKeyPEM != nil {
		encrypted, err := encryptString(*req.APNsPrivateKeyPEM, key)
		if err != nil {
			return err
		}

		connection.EncryptedAPNsPrivateKey = encrypted
	}

	if req.DEPServerToken != nil {
		encrypted, err := encryptString(*req.DEPServerToken, key)
		if err != nil {
			return err
		}

		connection.EncryptedDEPServerToken = encrypted
	}

	if req.IdentityCACertificatePEM != nil {
		encrypted, err := encryptString(*req.IdentityCACertificatePEM, key)
		if err != nil {
			return err
		}

		connection.EncryptedIdentityCA = encrypted
	}

	hasCertificate := len(connection.EncryptedAPNsCertificate) > 0

	hasKey := len(connection.EncryptedAPNsPrivateKey) > 0
	if hasCertificate != hasKey {
		return invalidInput("APNs certificate and private key must be saved together")
	}

	if hasCertificate && (connection.APNsTopic == nil || strings.TrimSpace(*connection.APNsTopic) == "") {
		return invalidInput("APNs topic is required")
	}

	return nil
}

func validateDEPToken(raw string) error {
	var tokens depclient.OAuth1Tokens
	if err := json.Unmarshal([]byte(raw), &tokens); err != nil {
		return invalidInput("Apple Business Manager token is invalid")
	}

	if !tokens.Valid() {
		return invalidInput("Apple Business Manager token is incomplete")
	}

	return nil
}
