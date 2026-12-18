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
	AgreementState string

	AgreementMode string

	AgreementKind string

	AgreementReacceptancePolicy string

	Agreement struct {
		ID                 gid.GID                     `db:"id"`
		OrganizationID     gid.GID                     `db:"organization_id"`
		DocumentID         gid.GID                     `db:"document_id"`
		Name               string                      `db:"name"`
		PublishableKey     string                      `db:"publishable_key"`
		State              AgreementState              `db:"state"`
		Mode               AgreementMode               `db:"mode"`
		Kind               AgreementKind               `db:"kind"`
		ReacceptancePolicy AgreementReacceptancePolicy `db:"reacceptance_policy"`
		AllowedOrigins     []string                    `db:"allowed_origins"`
		CreatedAt          time.Time                   `db:"created_at"`
		UpdatedAt          time.Time                   `db:"updated_at"`
	}

	Agreements []*Agreement
)

const (
	AgreementStateDraft    AgreementState = "DRAFT"
	AgreementStateActive   AgreementState = "ACTIVE"
	AgreementStateArchived AgreementState = "ARCHIVED"

	AgreementModeLive AgreementMode = "LIVE"
	AgreementModeTest AgreementMode = "TEST"

	AgreementKindTermsOfService      AgreementKind = "TERMS_OF_SERVICE"
	AgreementKindAcceptableUsePolicy AgreementKind = "ACCEPTABLE_USE_POLICY"
	AgreementKindOther               AgreementKind = "OTHER"

	AgreementReacceptancePolicyOnMajor AgreementReacceptancePolicy = "ON_MAJOR"
	AgreementReacceptancePolicyOnAny   AgreementReacceptancePolicy = "ON_ANY"
	AgreementReacceptancePolicyNever   AgreementReacceptancePolicy = "NEVER"
)

var (
	_ fmt.Stringer             = AgreementState("")
	_ encoding.TextMarshaler   = AgreementState("")
	_ encoding.TextUnmarshaler = (*AgreementState)(nil)
	_ fmt.Stringer             = AgreementMode("")
	_ encoding.TextMarshaler   = AgreementMode("")
	_ encoding.TextUnmarshaler = (*AgreementMode)(nil)
	_ fmt.Stringer             = AgreementKind("")
	_ encoding.TextMarshaler   = AgreementKind("")
	_ encoding.TextUnmarshaler = (*AgreementKind)(nil)
	_ fmt.Stringer             = AgreementReacceptancePolicy("")
	_ encoding.TextMarshaler   = AgreementReacceptancePolicy("")
	_ encoding.TextUnmarshaler = (*AgreementReacceptancePolicy)(nil)
)

func (s AgreementState) String() string              { return string(s) }
func (m AgreementMode) String() string               { return string(m) }
func (k AgreementKind) String() string               { return string(k) }
func (p AgreementReacceptancePolicy) String() string { return string(p) }

func (s AgreementState) IsValid() bool {
	switch s {
	case AgreementStateDraft, AgreementStateActive, AgreementStateArchived:
		return true
	}

	return false
}

func (s AgreementState) MarshalText() ([]byte, error) {
	return []byte(s.String()), nil
}

func (s *AgreementState) UnmarshalText(text []byte) error {
	value := AgreementState(text)
	if !value.IsValid() {
		return fmt.Errorf("invalid agreement state %q", text)
	}

	*s = value

	return nil
}

func (m AgreementMode) IsValid() bool {
	switch m {
	case AgreementModeLive, AgreementModeTest:
		return true
	}

	return false
}

func (m AgreementMode) MarshalText() ([]byte, error) {
	return []byte(m.String()), nil
}

func (m *AgreementMode) UnmarshalText(text []byte) error {
	value := AgreementMode(text)
	if !value.IsValid() {
		return fmt.Errorf("invalid agreement mode %q", text)
	}

	*m = value

	return nil
}

func (k AgreementKind) IsValid() bool {
	switch k {
	case AgreementKindTermsOfService, AgreementKindAcceptableUsePolicy, AgreementKindOther:
		return true
	}

	return false
}

func (k AgreementKind) MarshalText() ([]byte, error) {
	return []byte(k.String()), nil
}

func (k *AgreementKind) UnmarshalText(text []byte) error {
	value := AgreementKind(text)
	if !value.IsValid() {
		return fmt.Errorf("invalid agreement kind %q", text)
	}

	*k = value

	return nil
}

func AgreementKinds() []AgreementKind {
	return []AgreementKind{
		AgreementKindTermsOfService,
		AgreementKindAcceptableUsePolicy,
		AgreementKindOther,
	}
}

func AgreementReacceptancePolicies() []AgreementReacceptancePolicy {
	return []AgreementReacceptancePolicy{
		AgreementReacceptancePolicyOnMajor,
		AgreementReacceptancePolicyOnAny,
		AgreementReacceptancePolicyNever,
	}
}

func (p AgreementReacceptancePolicy) IsValid() bool {
	switch p {
	case AgreementReacceptancePolicyOnMajor, AgreementReacceptancePolicyOnAny, AgreementReacceptancePolicyNever:
		return true
	}

	return false
}

func (p AgreementReacceptancePolicy) MarshalText() ([]byte, error) {
	return []byte(p.String()), nil
}

func (p *AgreementReacceptancePolicy) UnmarshalText(text []byte) error {
	value := AgreementReacceptancePolicy(text)
	if !value.IsValid() {
		return fmt.Errorf("invalid document signing reacceptance policy %q", text)
	}

	*p = value

	return nil
}

func (c *Agreement) AuthorizationAttributes(
	ctx context.Context,
	conn pg.Querier,
	resourceIDs []gid.GID,
) (policy.AttributesByID, error) {
	q := `SELECT id, organization_id FROM agreements WHERE id = ANY(@resource_ids::text[])`

	args := pgx.StrictNamedArgs{
		"resource_ids": resourceIDs,
	}

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return nil, fmt.Errorf("cannot query agreement authorization attributes: %w", err)
	}
	defer rows.Close()

	attrsByID := make(policy.AttributesByID)

	for rows.Next() {
		var id, organizationID gid.GID
		if err := rows.Scan(&id, &organizationID); err != nil {
			return nil, fmt.Errorf("cannot scan agreement authorization attributes: %w", err)
		}

		attrsByID[id] = policy.Attributes{
			"organization_id": organizationID.String(),
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("cannot iterate agreement authorization attributes: %w", err)
	}

	return attrsByID, nil
}

func (c *Agreement) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO agreements (
	id, tenant_id, organization_id, document_id, name,
	publishable_key,
	state, mode, kind, reacceptance_policy,
	allowed_origins,
	created_at, updated_at
) VALUES (
	@id, @tenant_id, @organization_id, @document_id, @name,
	@publishable_key,
	@state, @mode, @kind, @reacceptance_policy,
	@allowed_origins,
	@created_at, @updated_at
)
`
	args := pgx.StrictNamedArgs{
		"id":                  c.ID,
		"tenant_id":           scope.GetTenantID(),
		"organization_id":     c.OrganizationID,
		"document_id":         c.DocumentID,
		"name":                c.Name,
		"publishable_key":     c.PublishableKey,
		"state":               c.State,
		"mode":                c.Mode,
		"kind":                c.Kind,
		"reacceptance_policy": c.ReacceptancePolicy,
		"allowed_origins":     c.AllowedOrigins,
		"created_at":          c.CreatedAt,
		"updated_at":          c.UpdatedAt,
	}

	_, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot insert agreement: %w", err)
	}

	return nil
}

func (c *Agreement) Update(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
UPDATE agreements SET
	name                = @name,
	state               = @state,
	mode                = @mode,
	kind                = @kind,
	reacceptance_policy = @reacceptance_policy,
	allowed_origins     = @allowed_origins,
	updated_at          = @updated_at
WHERE %s AND id = @id
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"id":                  c.ID,
		"name":                c.Name,
		"state":               c.State,
		"mode":                c.Mode,
		"kind":                c.Kind,
		"reacceptance_policy": c.ReacceptancePolicy,
		"allowed_origins":     c.AllowedOrigins,
		"updated_at":          c.UpdatedAt,
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot update agreement: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	return nil
}

func (c *Agreement) LoadByID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	id gid.GID,
) error {
	q := `
SELECT
	id, organization_id, document_id, name,
	publishable_key,
	state, mode, kind, reacceptance_policy,
	allowed_origins,
	created_at, updated_at
FROM agreements
WHERE %s AND id = @id
LIMIT 1
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"id": id}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query agreement: %w", err)
	}

	cfg, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Agreement])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect agreement: %w", err)
	}

	*c = cfg

	return nil
}

// LoadByPublishableKey looks up a agreement by its public key.
// The tenant is unknown until the row is found, so this data-plane lookup
// is intentionally cross-tenant and does not take a Scoper.
func (c *Agreement) LoadByPublishableKey(
	ctx context.Context,
	conn pg.Querier,
	publishableKey string,
) error {
	q := `
SELECT
	id, organization_id, document_id, name,
	publishable_key,
	state, mode, kind, reacceptance_policy,
	allowed_origins,
	created_at, updated_at
FROM agreements
WHERE publishable_key = @publishable_key
LIMIT 1
`
	args := pgx.StrictNamedArgs{"publishable_key": publishableKey}

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query agreement by key: %w", err)
	}

	cfg, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Agreement])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect agreement: %w", err)
	}

	*c = cfg

	return nil
}

func (cs *Agreements) LoadByDocumentID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	documentID gid.GID,
) error {
	q := `
SELECT
	id, organization_id, document_id, name,
	publishable_key,
	state, mode, kind, reacceptance_policy,
	allowed_origins,
	created_at, updated_at
FROM agreements
WHERE %s AND document_id = @document_id
ORDER BY created_at DESC
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"document_id": documentID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query agreements: %w", err)
	}

	configs, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Agreement])
	if err != nil {
		return fmt.Errorf("cannot collect agreements: %w", err)
	}

	*cs = configs

	return nil
}

func (c *Agreement) LoadByDocumentID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	documentID gid.GID,
) error {
	q := `
SELECT
	id, organization_id, document_id, name,
	publishable_key,
	state, mode, kind, reacceptance_policy,
	allowed_origins,
	created_at, updated_at
FROM agreements
WHERE %s AND document_id = @document_id
LIMIT 1
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"document_id": documentID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query agreement: %w", err)
	}

	cfg, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Agreement])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect agreement: %w", err)
	}

	*c = cfg

	return nil
}

var (
	_ page.OrderField          = AgreementOrderField("")
	_ fmt.Stringer             = AgreementOrderField("")
	_ encoding.TextMarshaler   = AgreementOrderField("")
	_ encoding.TextUnmarshaler = (*AgreementOrderField)(nil)
)

type AgreementOrderField string

const AgreementOrderFieldCreatedAt AgreementOrderField = "CREATED_AT"

func AgreementOrderFields() []AgreementOrderField {
	return []AgreementOrderField{AgreementOrderFieldCreatedAt}
}

func (f AgreementOrderField) IsValid() bool {
	return isValidOrderField(f, AgreementOrderFields())
}

func (f AgreementOrderField) String() string { return string(f) }

func (f AgreementOrderField) MarshalText() ([]byte, error) {
	return []byte(f.String()), nil
}

func (f *AgreementOrderField) UnmarshalText(text []byte) error {
	return unmarshalOrderField(f, text, AgreementOrderFields())
}

func (f AgreementOrderField) Column() string {
	switch f {
	case AgreementOrderFieldCreatedAt:
		return "created_at"
	}

	panic(fmt.Sprintf("unsupported order by: %s", f))
}

func (c Agreement) CursorKey(orderBy AgreementOrderField) page.CursorKey {
	switch orderBy {
	case AgreementOrderFieldCreatedAt:
		return page.NewCursorKey(c.ID, c.CreatedAt)
	}

	panic(fmt.Sprintf("unsupported order by: %s", orderBy))
}

func (cs *Agreements) CountByOrganizationID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
) (int, error) {
	q := `
SELECT
	COUNT(id)
FROM agreements
WHERE %s
	AND organization_id = @organization_id
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"organization_id": organizationID}
	maps.Copy(args, scope.SQLArguments())

	var count int
	if err := conn.QueryRow(ctx, q, args).Scan(&count); err != nil {
		return 0, fmt.Errorf("cannot count agreements: %w", err)
	}

	return count, nil
}

func (cs *Agreements) LoadByOrganizationID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
	cursor *page.Cursor[AgreementOrderField],
) error {
	q := `
SELECT
	id, organization_id, document_id, name,
	publishable_key,
	state, mode, kind, reacceptance_policy,
	allowed_origins,
	created_at, updated_at
FROM agreements
WHERE %s
	AND organization_id = @organization_id
	AND %s
`
	q = fmt.Sprintf(q, scope.SQLFragment(), cursor.SQLFragment())

	args := pgx.StrictNamedArgs{"organization_id": organizationID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query agreements: %w", err)
	}

	configs, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Agreement])
	if err != nil {
		return fmt.Errorf("cannot collect agreements: %w", err)
	}

	*cs = configs

	return nil
}
