// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
//
// Permission to use, copy, modify, and/or distribute this software for any
// purpose with or without fee is hereby granted, provided that the above
// copyright notice and this permission notice appear in all copies.
//
// THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES WITH
// REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF MERCHANTABILITY
// AND FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR ANY SPECIAL, DIRECT,
// INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES WHATSOEVER RESULTING FROM
// LOSS OF USE, DATA OR PROFITS, WHETHER IN AN ACTION OF CONTRACT, NEGLIGENCE OR
// OTHER TORTIOUS ACTION, ARISING OUT OF OR IN CONNECTION WITH THE USE OR
// PERFORMANCE OF THIS SOFTWARE.

package coredata

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"maps"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/crypto/cipher"
	"go.probo.inc/probo/pkg/gid"
)

type (
	// Certificate is a generic TLS certificate together with its ACME
	// provisioning lifecycle for a single hostname. It carries no knowledge of
	// the resource it protects; the hostname is globally unique.
	Certificate struct {
		ID                     gid.GID           `db:"id"`
		TenantID               gid.TenantID      `db:"tenant_id"`
		Hostname               string            `db:"hostname"`
		HTTPChallengeToken     *string           `db:"http_challenge_token"`
		HTTPChallengeKeyAuth   *string           `db:"http_challenge_key_auth"`
		HTTPChallengeURL       *string           `db:"http_challenge_url"`
		HTTPOrderURL           *string           `db:"http_order_url"`
		SSLCertificate         *tls.Certificate  `db:"-"`
		SSLCertificatePEM      []byte            `db:"ssl_certificate"`
		EncryptedSSLPrivateKey []byte            `db:"encrypted_ssl_private_key"`
		SSLCertificateChain    *string           `db:"ssl_certificate_chain"`
		Status                 CertificateStatus `db:"status"`
		SSLExpiresAt           *time.Time        `db:"ssl_expires_at"`
		SSLRetryCount          int               `db:"ssl_retry_count"`
		SSLLastAttemptAt       *time.Time        `db:"ssl_last_attempt_at"`
		ProvisioningError      *string           `db:"provisioning_error"`
		CreatedAt              time.Time         `db:"created_at"`
		UpdatedAt              time.Time         `db:"updated_at"`
	}

	Certificates []*Certificate
)

// RoutableCertificateID checks the current TLS route, including on cache hits.
// Neither the hostname nor a certificate reference alone establishes ownership.
func RoutableCertificateID(ctx context.Context, conn pg.Querier, hostname string) (gid.GID, error) {
	const q = `
SELECT c.id
FROM custom_domains d
JOIN certificates c ON c.id = d.certificate_id AND c.hostname = d.domain AND c.tenant_id = d.tenant_id
JOIN organizations o ON o.id = d.organization_id AND o.tenant_id = d.tenant_id
WHERE d.domain = @hostname
`

	var certificateID gid.GID

	err := conn.QueryRow(ctx, q, pgx.StrictNamedArgs{"hostname": hostname}).Scan(&certificateID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return gid.Nil, ErrResourceNotFound
		}

		return gid.Nil, fmt.Errorf("cannot load certificate route: %w", err)
	}

	return certificateID, nil
}

func NewCertificate(
	tenantID gid.TenantID,
	hostname string,
) *Certificate {
	now := time.Now()

	return &Certificate{
		ID:        gid.New(tenantID, CertificateEntityType),
		TenantID:  tenantID,
		Hostname:  hostname,
		Status:    CertificateStatusPending,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func (c *Certificate) DecryptPrivateKey(ctx context.Context, scope Scoper, encryptionKey cipher.Backend) ([]byte, error) {
	if len(c.EncryptedSSLPrivateKey) == 0 {
		return nil, nil
	}

	decrypted, err := encryptionKey.Decrypt(ctx, scope.GetTenantID(), c.EncryptedSSLPrivateKey)
	if err != nil {
		return nil, fmt.Errorf("cannot decrypt SSL private key: %w", err)
	}

	return decrypted, nil
}

func (c *Certificate) EncryptPrivateKey(
	ctx context.Context,
	scope Scoper,
	privateKeyPEM []byte,
	encryptionKey cipher.Backend,
) error {
	if len(privateKeyPEM) == 0 {
		c.EncryptedSSLPrivateKey = nil
		return nil
	}

	encrypted, err := encryptionKey.Encrypt(ctx, scope.GetTenantID(), privateKeyPEM)
	if err != nil {
		return fmt.Errorf("cannot encrypt SSL private key: %w", err)
	}

	c.EncryptedSSLPrivateKey = encrypted

	return nil
}

func (c *Certificate) ParseCertificate(ctx context.Context, scope Scoper, encryptionKey cipher.Backend) error {
	if len(c.SSLCertificatePEM) == 0 {
		return fmt.Errorf("no certificate PEM data")
	}

	privateKeyPEM, err := c.DecryptPrivateKey(ctx, scope, encryptionKey)
	if err != nil {
		return fmt.Errorf("cannot decrypt private key: %w", err)
	}
	defer clear(privateKeyPEM)

	if len(privateKeyPEM) == 0 {
		return fmt.Errorf("no private key data")
	}

	fullCertPEM := string(c.SSLCertificatePEM)
	if c.SSLCertificateChain != nil && *c.SSLCertificateChain != "" {
		fullCertPEM += "\n" + *c.SSLCertificateChain
	}

	tlsCert, err := tls.X509KeyPair([]byte(fullCertPEM), privateKeyPEM)
	if err != nil {
		return fmt.Errorf("cannot parse certificate and key: %w", err)
	}

	c.SSLCertificate = &tlsCert

	return nil
}

func (c *Certificate) LoadByID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	certificateID gid.GID,
) error {
	q := `
SELECT
	id,
	tenant_id,
	hostname,
	http_challenge_token,
	http_challenge_key_auth,
	http_challenge_url,
	http_order_url,
	ssl_certificate,
	encrypted_ssl_private_key,
	ssl_certificate_chain,
	status,
	ssl_expires_at,
	ssl_retry_count,
	ssl_last_attempt_at,
	provisioning_error,
	created_at,
	updated_at
FROM
	certificates
WHERE
	%s
	AND id = @id
LIMIT 1
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.NamedArgs{"id": certificateID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query certificate: %w", err)
	}

	cert, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Certificate])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect certificate: %w", err)
	}

	if !cert.TenantID.IsValid() || cert.TenantID != cert.ID.TenantID() {
		return fmt.Errorf("invalid certificate tenant")
	}

	*c = cert

	return nil
}

func (c *Certificate) LoadByIDForUpdateSkipLocked(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	certificateID gid.GID,
) error {
	q := `
SELECT
	id,
	tenant_id,
	hostname,
	http_challenge_token,
	http_challenge_key_auth,
	http_challenge_url,
	http_order_url,
	ssl_certificate,
	encrypted_ssl_private_key,
	ssl_certificate_chain,
	status,
	ssl_expires_at,
	ssl_retry_count,
	ssl_last_attempt_at,
	provisioning_error,
	created_at,
	updated_at
FROM
	certificates
WHERE
	%s
	AND id = @id
LIMIT 1
FOR UPDATE SKIP LOCKED
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"id": certificateID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query certificate for update: %w", err)
	}

	cert, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Certificate])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect certificate: %w", err)
	}

	if !cert.TenantID.IsValid() || cert.TenantID != cert.ID.TenantID() {
		return fmt.Errorf("invalid certificate tenant")
	}

	*c = cert

	return nil
}

// LoadByIDForUpdate locks the row with a blocking FOR UPDATE. Prefer this for
// write-backs that must not be dropped (e.g. persisting a freshly issued cert).
// Use LoadByIDForUpdateSkipLocked when skipping a locked row is acceptable.
func (c *Certificate) LoadByIDForUpdate(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	certificateID gid.GID,
) error {
	q := `
SELECT
	id,
	tenant_id,
	hostname,
	http_challenge_token,
	http_challenge_key_auth,
	http_challenge_url,
	http_order_url,
	ssl_certificate,
	encrypted_ssl_private_key,
	ssl_certificate_chain,
	status,
	ssl_expires_at,
	ssl_retry_count,
	ssl_last_attempt_at,
	provisioning_error,
	created_at,
	updated_at
FROM
	certificates
WHERE
	%s
	AND id = @id
LIMIT 1
FOR UPDATE
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"id": certificateID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query certificate for update: %w", err)
	}

	cert, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Certificate])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect certificate: %w", err)
	}

	if !cert.TenantID.IsValid() || cert.TenantID != cert.ID.TenantID() {
		return fmt.Errorf("invalid certificate tenant")
	}

	*c = cert

	return nil
}

func (c *Certificate) LoadByHostname(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	hostname string,
) error {
	q := `
SELECT
	id,
	tenant_id,
	hostname,
	http_challenge_token,
	http_challenge_key_auth,
	http_challenge_url,
	http_order_url,
	ssl_certificate,
	encrypted_ssl_private_key,
	ssl_certificate_chain,
	status,
	ssl_expires_at,
	ssl_retry_count,
	ssl_last_attempt_at,
	provisioning_error,
	created_at,
	updated_at
FROM
	certificates
WHERE
	%s
	AND hostname = @hostname
LIMIT 1
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.NamedArgs{"hostname": hostname}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query certificate: %w", err)
	}

	cert, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Certificate])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect certificate: %w", err)
	}

	if !cert.TenantID.IsValid() || cert.TenantID != cert.ID.TenantID() {
		return fmt.Errorf("invalid certificate tenant")
	}

	*c = cert

	return nil
}

func (c *Certificate) LoadByHTTPChallengeToken(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	token string,
) error {
	q := `
SELECT
	id,
	tenant_id,
	hostname,
	http_challenge_token,
	http_challenge_key_auth,
	http_challenge_url,
	http_order_url,
	ssl_certificate,
	encrypted_ssl_private_key,
	ssl_certificate_chain,
	status,
	ssl_expires_at,
	ssl_retry_count,
	ssl_last_attempt_at,
	provisioning_error,
	created_at,
	updated_at
FROM
	certificates
WHERE
	%s
	AND http_challenge_token = @token
LIMIT 1
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.NamedArgs{"token": token}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query certificate: %w", err)
	}

	cert, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Certificate])
	if err != nil {
		return fmt.Errorf("cannot collect certificate: %w", err)
	}

	if !cert.TenantID.IsValid() || cert.TenantID != cert.ID.TenantID() {
		return fmt.Errorf("invalid certificate tenant")
	}

	*c = cert

	return nil
}

func (certificates *Certificates) LoadByIDs(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	ids []gid.GID,
) error {
	q := `
SELECT
	id,
	tenant_id,
	hostname,
	http_challenge_token,
	http_challenge_key_auth,
	http_challenge_url,
	http_order_url,
	ssl_certificate,
	encrypted_ssl_private_key,
	ssl_certificate_chain,
	status,
	ssl_expires_at,
	ssl_retry_count,
	ssl_last_attempt_at,
	provisioning_error,
	created_at,
	updated_at
FROM
	certificates
WHERE
	%s
	AND id = ANY(@ids)
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.NamedArgs{"ids": ids}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query certificates: %w", err)
	}

	result, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Certificate])
	if err != nil {
		return fmt.Errorf("cannot collect certificates: %w", err)
	}

	for _, cert := range result {
		if !cert.TenantID.IsValid() || cert.TenantID != cert.ID.TenantID() {
			return fmt.Errorf("invalid certificate tenant")
		}
	}

	*certificates = result

	return nil
}

func (c *Certificate) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	tenantID := scope.GetTenantID()

	var encryptedKey []byte
	if len(c.EncryptedSSLPrivateKey) > 0 {
		encryptedKey = c.EncryptedSSLPrivateKey
	}

	q := `
INSERT INTO certificates (
	id,
	tenant_id,
	hostname,
	http_challenge_token,
	http_challenge_key_auth,
	http_challenge_url,
	http_order_url,
	ssl_certificate,
	encrypted_ssl_private_key,
	ssl_certificate_chain,
	status,
	ssl_expires_at,
	ssl_retry_count,
	ssl_last_attempt_at,
	provisioning_error,
	created_at,
	updated_at
) VALUES (
	@id,
	@tenant_id,
	@hostname,
	@http_challenge_token,
	@http_challenge_key_auth,
	@http_challenge_url,
	@http_order_url,
	@ssl_certificate,
	@encrypted_ssl_private_key,
	@ssl_certificate_chain,
	@status,
	@ssl_expires_at,
	@ssl_retry_count,
	@ssl_last_attempt_at,
	@provisioning_error,
	@created_at,
	@updated_at
)
`

	args := pgx.NamedArgs{
		"id":                        c.ID,
		"tenant_id":                 tenantID,
		"hostname":                  c.Hostname,
		"http_challenge_token":      c.HTTPChallengeToken,
		"http_challenge_key_auth":   c.HTTPChallengeKeyAuth,
		"http_challenge_url":        c.HTTPChallengeURL,
		"http_order_url":            c.HTTPOrderURL,
		"ssl_certificate":           c.SSLCertificatePEM,
		"encrypted_ssl_private_key": encryptedKey,
		"ssl_certificate_chain":     c.SSLCertificateChain,
		"status":                    c.Status,
		"ssl_expires_at":            c.SSLExpiresAt,
		"ssl_retry_count":           c.SSLRetryCount,
		"ssl_last_attempt_at":       c.SSLLastAttemptAt,
		"provisioning_error":        c.ProvisioningError,
		"created_at":                c.CreatedAt,
		"updated_at":                c.UpdatedAt,
	}

	_, err := conn.Exec(ctx, q, args)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			if pgErr.Code == "23505" && pgErr.ConstraintName == "certificates_hostname_key" {
				return ErrResourceAlreadyExists
			}
		}

		return fmt.Errorf("cannot insert certificate: %w", err)
	}

	c.TenantID = tenantID
	c.EncryptedSSLPrivateKey = encryptedKey

	return nil
}

func (c *Certificate) Update(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	var encryptedKey []byte
	if len(c.EncryptedSSLPrivateKey) > 0 {
		encryptedKey = c.EncryptedSSLPrivateKey
	}

	q := `
UPDATE
	certificates
SET
	hostname = @hostname,
	http_challenge_token = @http_challenge_token,
	http_challenge_key_auth = @http_challenge_key_auth,
	http_challenge_url = @http_challenge_url,
	http_order_url = @http_order_url,
	ssl_certificate = @ssl_certificate,
	encrypted_ssl_private_key = @encrypted_ssl_private_key,
	ssl_certificate_chain = @ssl_certificate_chain,
	status = @status,
	ssl_expires_at = @ssl_expires_at,
	ssl_retry_count = @ssl_retry_count,
	ssl_last_attempt_at = @ssl_last_attempt_at,
	provisioning_error = @provisioning_error,
	updated_at = @updated_at
WHERE
	%s
	AND id = @id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.NamedArgs{
		"id":                        c.ID,
		"hostname":                  c.Hostname,
		"http_challenge_token":      c.HTTPChallengeToken,
		"http_challenge_key_auth":   c.HTTPChallengeKeyAuth,
		"http_challenge_url":        c.HTTPChallengeURL,
		"http_order_url":            c.HTTPOrderURL,
		"ssl_certificate":           c.SSLCertificatePEM,
		"encrypted_ssl_private_key": encryptedKey,
		"ssl_certificate_chain":     c.SSLCertificateChain,
		"status":                    c.Status,
		"ssl_expires_at":            c.SSLExpiresAt,
		"ssl_retry_count":           c.SSLRetryCount,
		"ssl_last_attempt_at":       c.SSLLastAttemptAt,
		"provisioning_error":        c.ProvisioningError,
		"updated_at":                time.Now(),
	}
	maps.Copy(args, scope.SQLArguments())

	_, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot update certificate: %w", err)
	}

	c.EncryptedSSLPrivateKey = encryptedKey

	return nil
}

func (c *Certificate) Delete(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
DELETE FROM
	certificates
WHERE
	%s
	AND id = @id
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.NamedArgs{"id": c.ID}
	maps.Copy(args, scope.SQLArguments())

	_, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot delete certificate: %w", err)
	}

	return nil
}

func (certificates *Certificates) ListForRenewal(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	renewalWindow time.Duration,
) error {
	q := `
SELECT
	id,
	tenant_id,
	hostname,
	http_challenge_token,
	http_challenge_key_auth,
	http_challenge_url,
	http_order_url,
	ssl_certificate,
	encrypted_ssl_private_key,
	ssl_certificate_chain,
	status,
	ssl_expires_at,
	ssl_retry_count,
	ssl_last_attempt_at,
	provisioning_error,
	created_at,
	updated_at
FROM
	certificates
WHERE
	%s
	AND status = @status
	AND ssl_expires_at <= CURRENT_TIMESTAMP + @renewal_window::interval
ORDER BY
	ssl_expires_at ASC
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"status":         string(CertificateStatusActive),
		"renewal_window": renewalWindow,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query certificates for renewal: %w", err)
	}

	result, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Certificate])
	if err != nil {
		return fmt.Errorf("cannot collect certificates: %w", err)
	}

	for _, cert := range result {
		if !cert.TenantID.IsValid() || cert.TenantID != cert.ID.TenantID() {
			return fmt.Errorf("invalid certificate tenant")
		}
	}

	*certificates = result

	return nil
}

func (certificates *Certificates) ListWithPendingHTTPChallenges(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
) error {
	q := `
SELECT
	id,
	tenant_id,
	hostname,
	http_challenge_token,
	http_challenge_key_auth,
	http_challenge_url,
	http_order_url,
	ssl_certificate,
	encrypted_ssl_private_key,
	ssl_certificate_chain,
	status,
	ssl_expires_at,
	ssl_retry_count,
	ssl_last_attempt_at,
	provisioning_error,
	created_at,
	updated_at
FROM
	certificates
WHERE
	%s
	AND status = ANY(@statuses)
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.NamedArgs{
		"statuses": []string{
			string(CertificateStatusPending),
			string(CertificateStatusProvisioning),
			string(CertificateStatusRenewing),
		},
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query certificates with pending challenges: %w", err)
	}

	result, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Certificate])
	if err != nil {
		return fmt.Errorf("cannot collect certificates: %w", err)
	}

	for _, cert := range result {
		if !cert.TenantID.IsValid() || cert.TenantID != cert.ID.TenantID() {
			return fmt.Errorf("invalid certificate tenant")
		}
	}

	*certificates = result

	return nil
}

func (certificates *Certificates) ListStaleProvisioning(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	rateLimitedErrorCode string,
) error {
	// Rate-limited rows are intentionally left in PROVISIONING with their order
	// URL preserved so the next attempt resumes the same order once the ACME
	// cooldown (up to an hour) elapses. Resetting them at the 10-minute stale
	// threshold would discard that resumable order and mint a new one straight
	// into the same rate limit, so exclude them from that branch. They are still
	// recoverable via the 24-hour safety net if they get truly stuck.
	q := `
SELECT
	id,
	tenant_id,
	hostname,
	http_challenge_token,
	http_challenge_key_auth,
	http_challenge_url,
	http_order_url,
	ssl_certificate,
	encrypted_ssl_private_key,
	ssl_certificate_chain,
	status,
	ssl_expires_at,
	ssl_retry_count,
	ssl_last_attempt_at,
	provisioning_error,
	created_at,
	updated_at
FROM
	certificates
WHERE
	%s
	AND (
		(
			status IN (@provisioning_status, @renewing_status)
			AND updated_at < CURRENT_TIMESTAMP - INTERVAL '10 minutes'
			AND (provisioning_error IS NULL OR provisioning_error != @rate_limited_error_code)
		)
		OR
		(ssl_retry_count > 0 AND ssl_last_attempt_at < CURRENT_TIMESTAMP - INTERVAL '24 hours')
	)
	AND status != @failed_status
	AND status != @active_status
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.NamedArgs{
		"provisioning_status":     string(CertificateStatusProvisioning),
		"renewing_status":         string(CertificateStatusRenewing),
		"failed_status":           string(CertificateStatusFailed),
		"active_status":           string(CertificateStatusActive),
		"rate_limited_error_code": rateLimitedErrorCode,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query stale provisioning certificates: %w", err)
	}

	result, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Certificate])
	if err != nil {
		return fmt.Errorf("cannot collect stale provisioning certificates: %w", err)
	}

	for _, cert := range result {
		if !cert.TenantID.IsValid() || cert.TenantID != cert.ID.TenantID() {
			return fmt.Errorf("invalid certificate tenant")
		}
	}

	*certificates = result

	return nil
}

// LoadNextForBeginChallengeForUpdateSkipLocked selects the next PENDING/RENEWING
// row eligible to start a new ACME order. These rows use exponential backoff
// from ssl_last_attempt_at: 15m * 2^min(retry,5). Ordinary failures only reach
// retry counts 0–2 before FAILED; higher exponents are unused by the current
// failure budget but keep the SQL ceiling defensive.
func (c *Certificate) LoadNextForBeginChallengeForUpdateSkipLocked(
	ctx context.Context,
	tx pg.Tx,
) error {
	q := `
SELECT
	id,
	tenant_id,
	hostname,
	http_challenge_token,
	http_challenge_key_auth,
	http_challenge_url,
	http_order_url,
	ssl_certificate,
	encrypted_ssl_private_key,
	ssl_certificate_chain,
	status,
	ssl_expires_at,
	ssl_retry_count,
	ssl_last_attempt_at,
	provisioning_error,
	created_at,
	updated_at
FROM
	certificates
WHERE
	status = ANY(@statuses)
	AND (
		ssl_last_attempt_at IS NULL
		OR ssl_last_attempt_at < CURRENT_TIMESTAMP - (
			INTERVAL '15 minutes' * (POWER(2, LEAST(ssl_retry_count, 5))::int)
		)
	)
ORDER BY
	updated_at ASC
LIMIT 1
FOR UPDATE SKIP LOCKED
`

	rows, err := tx.Query(
		ctx,
		q,
		pgx.StrictNamedArgs{
			"statuses": []string{
				string(CertificateStatusPending),
				string(CertificateStatusRenewing),
			},
		},
	)
	if err != nil {
		return fmt.Errorf("cannot query certificate begin-challenge queue: %w", err)
	}

	cert, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Certificate])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect certificate: %w", err)
	}

	if !cert.TenantID.IsValid() || cert.TenantID != cert.ID.TenantID() {
		return fmt.Errorf("invalid certificate tenant")
	}

	*c = cert

	return nil
}

// LoadNextForPollOrderForUpdateSkipLocked selects the next PROVISIONING row
// eligible to poll its ACME order. A row with an open order becomes eligible
// again only after pollLease elapses since the last attempt. The caller sizes
// pollLease to exceed the maximum Process window: the claim's FOR UPDATE lock
// is released before Process runs, so a shorter interval would let another
// worker claim the same row while its poll/issue is still in flight. A row
// without an open order is a defensive edge case (the state machine always
// pairs PROVISIONING with an order) and falls back to the same exponential
// backoff as begin-challenge rows.
func (c *Certificate) LoadNextForPollOrderForUpdateSkipLocked(
	ctx context.Context,
	tx pg.Tx,
	pollLease time.Duration,
) error {
	q := `
SELECT
	id,
	tenant_id,
	hostname,
	http_challenge_token,
	http_challenge_key_auth,
	http_challenge_url,
	http_order_url,
	ssl_certificate,
	encrypted_ssl_private_key,
	ssl_certificate_chain,
	status,
	ssl_expires_at,
	ssl_retry_count,
	ssl_last_attempt_at,
	provisioning_error,
	created_at,
	updated_at
FROM
	certificates
WHERE
	status = @provisioning_status
	AND (
		ssl_last_attempt_at IS NULL
		OR (
			http_order_url IS NOT NULL
			AND ssl_last_attempt_at < CURRENT_TIMESTAMP - make_interval(secs => @poll_lease_seconds)
		)
		OR (
			http_order_url IS NULL
			AND ssl_last_attempt_at < CURRENT_TIMESTAMP - (
				INTERVAL '15 minutes' * (POWER(2, LEAST(ssl_retry_count, 5))::int)
			)
		)
	)
ORDER BY
	updated_at ASC
LIMIT 1
FOR UPDATE SKIP LOCKED
`

	rows, err := tx.Query(
		ctx,
		q,
		pgx.StrictNamedArgs{
			"provisioning_status": string(CertificateStatusProvisioning),
			"poll_lease_seconds":  pollLease.Seconds(),
		},
	)
	if err != nil {
		return fmt.Errorf("cannot query certificate poll-order queue: %w", err)
	}

	cert, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Certificate])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect certificate: %w", err)
	}

	if !cert.TenantID.IsValid() || cert.TenantID != cert.ID.TenantID() {
		return fmt.Errorf("invalid certificate tenant")
	}

	*c = cert

	return nil
}

func (c *Certificate) LoadNextForRenewalForUpdateSkipLocked(
	ctx context.Context,
	tx pg.Tx,
	renewalWindow time.Duration,
) error {
	q := `
SELECT
	id,
	tenant_id,
	hostname,
	http_challenge_token,
	http_challenge_key_auth,
	http_challenge_url,
	http_order_url,
	ssl_certificate,
	encrypted_ssl_private_key,
	ssl_certificate_chain,
	status,
	ssl_expires_at,
	ssl_retry_count,
	ssl_last_attempt_at,
	provisioning_error,
	created_at,
	updated_at
FROM
	certificates
WHERE
	status = @status
	AND ssl_expires_at <= CURRENT_TIMESTAMP + @renewal_window::interval
ORDER BY
	ssl_expires_at ASC
LIMIT 1
FOR UPDATE SKIP LOCKED
`

	rows, err := tx.Query(
		ctx,
		q,
		pgx.StrictNamedArgs{
			"status":         string(CertificateStatusActive),
			"renewal_window": renewalWindow,
		},
	)
	if err != nil {
		return fmt.Errorf("cannot query certificate renewal queue: %w", err)
	}

	cert, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Certificate])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect certificate: %w", err)
	}

	if !cert.TenantID.IsValid() || cert.TenantID != cert.ID.TenantID() {
		return fmt.Errorf("invalid certificate tenant")
	}

	*c = cert

	return nil
}
