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

package coredata

import (
	"context"
	"encoding"
	"errors"
	"fmt"
	"maps"
	"time"

	"github.com/jackc/pgx/v5"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/iam/policy"
	"go.probo.inc/probo/pkg/page"
)

type (
	AgreementAcceptance struct {
		ID                      gid.GID       `db:"id"`
		OrganizationID          gid.GID       `db:"organization_id"`
		AgreementID             gid.GID       `db:"agreement_id"`
		DocumentVersionID       gid.GID       `db:"document_version_id"`
		SubjectID               gid.GID       `db:"subject_id"`
		AcceptedEmail           string        `db:"accepted_email"`
		AcceptedFullName        *string       `db:"accepted_full_name"`
		AcceptedAccountID       *string       `db:"accepted_account_id"`
		ConsentText             string        `db:"consent_text"`
		ContentSha256           string        `db:"content_sha256"`
		IPAddress               string        `db:"ip_address"`
		UserAgent               string        `db:"user_agent"`
		SdkVersion              *string       `db:"sdk_version"`
		CountryCode             *string       `db:"country_code"`
		Mode                    AgreementMode `db:"mode"`
		IdempotencyKey          *string       `db:"idempotency_key"`
		RevokedAt               *time.Time    `db:"revoked_at"`
		RevocationReason        *string       `db:"revocation_reason"`
		Seal                    *string       `db:"seal"`
		SealVersion             int           `db:"seal_version"`
		TSAToken                []byte        `db:"tsa_token"`
		SealedAt                *time.Time    `db:"sealed_at"`
		SealAttemptCount        int           `db:"seal_attempt_count"`
		SealMaxAttempts         int           `db:"seal_max_attempts"`
		SealLastAttemptedAt     *time.Time    `db:"seal_last_attempted_at"`
		SealLastError           *string       `db:"seal_last_error"`
		SealProcessingStartedAt *time.Time    `db:"seal_processing_started_at"`
		AcceptedAt              time.Time     `db:"accepted_at"`
		CreatedAt               time.Time     `db:"created_at"`
		UpdatedAt               time.Time     `db:"updated_at"`
	}

	AgreementAcceptances []*AgreementAcceptance
)

var agreementAcceptanceColumns = `
	id, organization_id, agreement_id, document_version_id, subject_id,
	accepted_email, accepted_full_name, accepted_account_id,
	consent_text, content_sha256, ip_address, user_agent, sdk_version, country_code,
	mode, idempotency_key,
	revoked_at, revocation_reason,
	seal, seal_version, tsa_token, sealed_at,
	seal_attempt_count, seal_max_attempts, seal_last_attempted_at, seal_last_error,
	seal_processing_started_at,
	accepted_at, created_at, updated_at
`

func (a *AgreementAcceptance) AuthorizationAttributes(
	ctx context.Context,
	conn pg.Querier,
	resourceIDs []gid.GID,
) (policy.AttributesByID, error) {
	q := `SELECT id, organization_id FROM agreement_acceptances WHERE id = ANY(@resource_ids::text[])`

	args := pgx.StrictNamedArgs{"resource_ids": resourceIDs}

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return nil, fmt.Errorf("cannot query agreement acceptance authorization attributes: %w", err)
	}
	defer rows.Close()

	attrsByID := make(policy.AttributesByID)

	for rows.Next() {
		var id, organizationID gid.GID
		if err := rows.Scan(&id, &organizationID); err != nil {
			return nil, fmt.Errorf("cannot scan agreement acceptance authorization attributes: %w", err)
		}

		attrsByID[id] = policy.Attributes{
			"organization_id": organizationID.String(),
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("cannot iterate agreement acceptance authorization attributes: %w", err)
	}

	return attrsByID, nil
}

func (a *AgreementAcceptance) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO agreement_acceptances (
	id, tenant_id, organization_id,
	agreement_id, document_version_id, subject_id,
	accepted_email, accepted_full_name, accepted_account_id,
	consent_text, content_sha256, ip_address, user_agent, sdk_version, country_code,
	mode, idempotency_key,
	seal_version, seal_attempt_count, seal_max_attempts,
	accepted_at, created_at, updated_at
) VALUES (
	@id, @tenant_id, @organization_id,
	@agreement_id, @document_version_id, @subject_id,
	@accepted_email, @accepted_full_name, @accepted_account_id,
	@consent_text, @content_sha256, @ip_address, @user_agent, @sdk_version, @country_code,
	@mode, @idempotency_key,
	@seal_version, @seal_attempt_count, @seal_max_attempts,
	@accepted_at, @created_at, @updated_at
)
ON CONFLICT (organization_id, agreement_id, idempotency_key) DO NOTHING
RETURNING ` + agreementAcceptanceColumns

	args := pgx.StrictNamedArgs{
		"id":                  a.ID,
		"tenant_id":           scope.GetTenantID(),
		"organization_id":     a.OrganizationID,
		"agreement_id":        a.AgreementID,
		"document_version_id": a.DocumentVersionID,
		"subject_id":          a.SubjectID,
		"accepted_email":      a.AcceptedEmail,
		"accepted_full_name":  a.AcceptedFullName,
		"accepted_account_id": a.AcceptedAccountID,
		"consent_text":        a.ConsentText,
		"content_sha256":      a.ContentSha256,
		"ip_address":          a.IPAddress,
		"user_agent":          a.UserAgent,
		"sdk_version":         a.SdkVersion,
		"country_code":        a.CountryCode,
		"mode":                a.Mode,
		"idempotency_key":     a.IdempotencyKey,
		"seal_version":        a.SealVersion,
		"seal_attempt_count":  a.SealAttemptCount,
		"seal_max_attempts":   a.SealMaxAttempts,
		"accepted_at":         a.AcceptedAt,
		"created_at":          a.CreatedAt,
		"updated_at":          a.UpdatedAt,
	}

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot insert agreement acceptance: %w", err)
	}
	defer rows.Close()

	row, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[AgreementAcceptance])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect agreement acceptance insert: %w", err)
	}

	*a = row

	return nil
}

func (a *AgreementAcceptance) Update(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
UPDATE agreement_acceptances SET
	revoked_at               = @revoked_at,
	revocation_reason        = @revocation_reason,
	seal                     = @seal,
	seal_version             = @seal_version,
	tsa_token                = @tsa_token,
	sealed_at                = @sealed_at,
	seal_attempt_count       = @seal_attempt_count,
	seal_last_attempted_at   = @seal_last_attempted_at,
	seal_last_error          = @seal_last_error,
	seal_processing_started_at = @seal_processing_started_at,
	updated_at               = @updated_at
WHERE %s AND id = @id
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"id":                         a.ID,
		"revoked_at":                 a.RevokedAt,
		"revocation_reason":          a.RevocationReason,
		"seal":                       a.Seal,
		"seal_version":               a.SealVersion,
		"tsa_token":                  a.TSAToken,
		"sealed_at":                  a.SealedAt,
		"seal_attempt_count":         a.SealAttemptCount,
		"seal_last_attempted_at":     a.SealLastAttemptedAt,
		"seal_last_error":            a.SealLastError,
		"seal_processing_started_at": a.SealProcessingStartedAt,
		"updated_at":                 a.UpdatedAt,
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot update agreement acceptance: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	return nil
}

func (a *AgreementAcceptance) LoadByID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	id gid.GID,
) error {
	q := `
SELECT ` + agreementAcceptanceColumns + `
FROM agreement_acceptances
WHERE %s AND id = @id
LIMIT 1
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"id": id}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query agreement acceptance: %w", err)
	}

	acc, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[AgreementAcceptance])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect agreement acceptance: %w", err)
	}

	*a = acc

	return nil
}

func (a *AgreementAcceptance) LoadByIdempotencyKey(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
	agreementID gid.GID,
	idempotencyKey string,
) error {
	q := `
SELECT ` + agreementAcceptanceColumns + `
FROM agreement_acceptances
WHERE %s
	AND organization_id   = @organization_id
	AND agreement_id = @agreement_id
	AND idempotency_key   = @idempotency_key
LIMIT 1
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"organization_id": organizationID,
		"agreement_id":    agreementID,
		"idempotency_key": idempotencyKey,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query agreement acceptance by idempotency key: %w", err)
	}

	acc, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[AgreementAcceptance])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect agreement acceptance: %w", err)
	}

	*a = acc

	return nil
}

func (a *AgreementAcceptance) LoadLatestBySubjectAndConfig(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
	agreementID gid.GID,
	subjectID gid.GID,
) error {
	q := `
SELECT ` + agreementAcceptanceColumns + `
FROM agreement_acceptances
WHERE %s
	AND organization_id   = @organization_id
	AND agreement_id = @agreement_id
	AND subject_id        = @subject_id
	AND revoked_at IS NULL
ORDER BY accepted_at DESC
LIMIT 1
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"organization_id": organizationID,
		"agreement_id":    agreementID,
		"subject_id":      subjectID,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query latest agreement acceptance: %w", err)
	}

	acc, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[AgreementAcceptance])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect latest agreement acceptance: %w", err)
	}

	*a = acc

	return nil
}

var (
	_ page.OrderField          = AgreementAcceptanceOrderField("")
	_ fmt.Stringer             = AgreementAcceptanceOrderField("")
	_ encoding.TextMarshaler   = AgreementAcceptanceOrderField("")
	_ encoding.TextUnmarshaler = (*AgreementAcceptanceOrderField)(nil)
)

type AgreementAcceptanceOrderField string

const AgreementAcceptanceOrderFieldAcceptedAt AgreementAcceptanceOrderField = "ACCEPTED_AT"

func AgreementAcceptanceOrderFields() []AgreementAcceptanceOrderField {
	return []AgreementAcceptanceOrderField{AgreementAcceptanceOrderFieldAcceptedAt}
}

func (f AgreementAcceptanceOrderField) IsValid() bool {
	return isValidOrderField(f, AgreementAcceptanceOrderFields())
}

func (f AgreementAcceptanceOrderField) String() string { return string(f) }

func (f AgreementAcceptanceOrderField) MarshalText() ([]byte, error) {
	return []byte(f.String()), nil
}

func (f *AgreementAcceptanceOrderField) UnmarshalText(text []byte) error {
	return unmarshalOrderField(f, text, AgreementAcceptanceOrderFields())
}

func (f AgreementAcceptanceOrderField) Column() string {
	switch f {
	case AgreementAcceptanceOrderFieldAcceptedAt:
		return "accepted_at"
	}

	panic(fmt.Sprintf("unsupported order by: %s", f))
}

func (a AgreementAcceptance) CursorKey(orderBy AgreementAcceptanceOrderField) page.CursorKey {
	switch orderBy {
	case AgreementAcceptanceOrderFieldAcceptedAt:
		return page.NewCursorKey(a.ID, a.AcceptedAt)
	}

	panic(fmt.Sprintf("unsupported order by: %s", orderBy))
}

func (as *AgreementAcceptances) CountByAgreementID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	agreementID gid.GID,
) (int, error) {
	q := `
SELECT
	COUNT(id)
FROM agreement_acceptances
WHERE %s
	AND agreement_id = @agreement_id
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"agreement_id": agreementID}
	maps.Copy(args, scope.SQLArguments())

	var count int
	if err := conn.QueryRow(ctx, q, args).Scan(&count); err != nil {
		return 0, fmt.Errorf("cannot count agreement acceptances: %w", err)
	}

	return count, nil
}

func (as *AgreementAcceptances) CountBySubjectID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	subjectID gid.GID,
) (int, error) {
	q := `
SELECT
	COUNT(id)
FROM agreement_acceptances
WHERE %s
	AND subject_id = @subject_id
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"subject_id": subjectID}
	maps.Copy(args, scope.SQLArguments())

	var count int
	if err := conn.QueryRow(ctx, q, args).Scan(&count); err != nil {
		return 0, fmt.Errorf("cannot count agreement acceptances: %w", err)
	}

	return count, nil
}

func (as *AgreementAcceptances) LoadByAgreementID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	agreementID gid.GID,
	cursor *page.Cursor[AgreementAcceptanceOrderField],
) error {
	q := `
SELECT ` + agreementAcceptanceColumns + `
FROM agreement_acceptances
WHERE %s
	AND agreement_id = @agreement_id
	AND %s
`
	q = fmt.Sprintf(q, scope.SQLFragment(), cursor.SQLFragment())

	args := pgx.StrictNamedArgs{"agreement_id": agreementID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query agreement acceptances: %w", err)
	}

	acceptances, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[AgreementAcceptance])
	if err != nil {
		return fmt.Errorf("cannot collect agreement acceptances: %w", err)
	}

	*as = acceptances

	return nil
}

func (as *AgreementAcceptances) LoadBySubjectID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	subjectID gid.GID,
	cursor *page.Cursor[AgreementAcceptanceOrderField],
) error {
	q := `
SELECT ` + agreementAcceptanceColumns + `
FROM agreement_acceptances
WHERE %s
	AND subject_id = @subject_id
	AND %s
`
	q = fmt.Sprintf(q, scope.SQLFragment(), cursor.SQLFragment())

	args := pgx.StrictNamedArgs{"subject_id": subjectID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query agreement acceptances: %w", err)
	}

	acceptances, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[AgreementAcceptance])
	if err != nil {
		return fmt.Errorf("cannot collect agreement acceptances: %w", err)
	}

	*as = acceptances

	return nil
}

func (a *AgreementAcceptance) LoadNextPendingSealForUpdate(
	ctx context.Context,
	conn pg.Tx,
	staleAfter time.Duration,
) error {
	q := `
SELECT ` + agreementAcceptanceColumns + `
FROM agreement_acceptances
WHERE seal IS NULL
	AND revoked_at IS NULL
	AND seal_attempt_count < seal_max_attempts
	AND (
		seal_processing_started_at IS NULL
		OR seal_processing_started_at < NOW() - @stale_after::interval
	)
ORDER BY created_at ASC
LIMIT 1
FOR UPDATE SKIP LOCKED
`

	rows, err := conn.Query(ctx, q, pgx.StrictNamedArgs{"stale_after": staleAfter.String()})
	if err != nil {
		return fmt.Errorf("cannot query pending seal agreement acceptances: %w", err)
	}

	acc, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[AgreementAcceptance])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect pending seal agreement acceptance: %w", err)
	}

	*a = acc

	return nil
}

func ResetStaleAgreementSeals(
	ctx context.Context,
	conn pg.Querier,
	staleAfter time.Duration,
) error {
	q := `
UPDATE agreement_acceptances
SET seal_processing_started_at = NULL,
	updated_at = NOW()
WHERE seal IS NULL
	AND seal_processing_started_at IS NOT NULL
	AND seal_processing_started_at < NOW() - @stale_after::interval
`

	_, err := conn.Exec(ctx, q, pgx.StrictNamedArgs{"stale_after": staleAfter.String()})
	if err != nil {
		return fmt.Errorf("cannot reset stale agreement seals: %w", err)
	}

	return nil
}
