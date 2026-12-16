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
	"crypto/tls"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/crypto/cipher"
)

// encryptedPushCerts serves APNs material from Probo's encrypted columns.
// NanoMDM's push_certs table is left empty so the private key is not stored
// in plaintext.
type encryptedPushCerts struct {
	pg  *pg.Client
	key cipher.EncryptionKey
}

func (s *encryptedPushCerts) IsPushCertStale(
	ctx context.Context,
	topic string,
	staleToken string,
) (bool, error) {
	var updated time.Time

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			rows, err := conn.Query(
				ctx,
				`
SELECT updated_at
FROM mdm_connections
WHERE
    apns_topic = $1
    AND encrypted_apns_certificate IS NOT NULL
    AND encrypted_apns_private_key IS NOT NULL
`,
				topic,
			)
			if err != nil {
				return fmt.Errorf("cannot query APNs certificate: %w", err)
			}

			updated, err = pgx.CollectExactlyOneRow(rows, pgx.RowTo[time.Time])
			if err != nil {
				return fmt.Errorf("cannot collect APNs certificate: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return true, err
	}

	return strconv.FormatInt(updated.UTC().UnixNano(), 10) != staleToken, nil
}

func (s *encryptedPushCerts) RetrievePushCert(
	ctx context.Context,
	topic string,
) (*tls.Certificate, string, error) {
	type apnsMaterial struct {
		cert    []byte
		key     []byte
		updated time.Time
	}

	var material apnsMaterial

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			rows, err := conn.Query(
				ctx,
				`
SELECT
    encrypted_apns_certificate,
    encrypted_apns_private_key,
    updated_at
FROM
    mdm_connections
WHERE
    apns_topic = $1
    AND encrypted_apns_certificate IS NOT NULL
    AND encrypted_apns_private_key IS NOT NULL
`,
				topic,
			)
			if err != nil {
				return fmt.Errorf("cannot query APNs certificate: %w", err)
			}

			material, err = pgx.CollectExactlyOneRow(
				rows,
				func(row pgx.CollectableRow) (apnsMaterial, error) {
					var item apnsMaterial
					if err := row.Scan(&item.cert, &item.key, &item.updated); err != nil {
						return apnsMaterial{}, err
					}

					return item, nil
				},
			)
			if err != nil {
				return fmt.Errorf("cannot collect APNs certificate: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, "", err
	}

	encryptedCert := material.cert
	encryptedKey := material.key
	updatedAt := material.updated

	certPEM, err := decryptString(encryptedCert, s.key)
	if err != nil {
		return nil, "", err
	}

	keyPEM, err := decryptString(encryptedKey, s.key)
	if err != nil {
		return nil, "", err
	}

	pair, err := tls.X509KeyPair([]byte(certPEM), []byte(keyPEM))
	if err != nil {
		return nil, "", fmt.Errorf("cannot parse APNs certificate: %w", err)
	}

	return &pair, strconv.FormatInt(updatedAt.UTC().UnixNano(), 10), nil
}

func (s *encryptedPushCerts) StorePushCert(context.Context, []byte, []byte) error {
	return errors.New("APNs certificates are stored encrypted on the MDM connection")
}
