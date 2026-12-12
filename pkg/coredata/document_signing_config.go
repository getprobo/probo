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
	DocumentSigningConfigState string

	DocumentSigningConfigMode string

	DocumentSigningConfigKind string

	DocumentSigningReacceptancePolicy string

	DocumentSigningConfig struct {
		ID                 gid.GID                           `db:"id"`
		OrganizationID     gid.GID                           `db:"organization_id"`
		DocumentID         gid.GID                           `db:"document_id"`
		Name               string                            `db:"name"`
		PublishableKey     string                            `db:"publishable_key"`
		State              DocumentSigningConfigState        `db:"state"`
		Mode               DocumentSigningConfigMode         `db:"mode"`
		Kind               DocumentSigningConfigKind         `db:"kind"`
		ReacceptancePolicy DocumentSigningReacceptancePolicy `db:"reacceptance_policy"`
		AllowedOrigins     []string                          `db:"allowed_origins"`
		CreatedAt          time.Time                         `db:"created_at"`
		UpdatedAt          time.Time                         `db:"updated_at"`
	}

	DocumentSigningConfigs []*DocumentSigningConfig
)

const (
	DocumentSigningConfigStateDraft    DocumentSigningConfigState = "DRAFT"
	DocumentSigningConfigStateActive   DocumentSigningConfigState = "ACTIVE"
	DocumentSigningConfigStateArchived DocumentSigningConfigState = "ARCHIVED"

	DocumentSigningConfigModeLive DocumentSigningConfigMode = "LIVE"
	DocumentSigningConfigModeTest DocumentSigningConfigMode = "TEST"

	DocumentSigningConfigKindTermsOfService      DocumentSigningConfigKind = "TERMS_OF_SERVICE"
	DocumentSigningConfigKindAcceptableUsePolicy DocumentSigningConfigKind = "ACCEPTABLE_USE_POLICY"
	DocumentSigningConfigKindOther               DocumentSigningConfigKind = "OTHER"

	DocumentSigningReacceptancePolicyOnMajor DocumentSigningReacceptancePolicy = "ON_MAJOR"
	DocumentSigningReacceptancePolicyOnAny   DocumentSigningReacceptancePolicy = "ON_ANY"
	DocumentSigningReacceptancePolicyNever   DocumentSigningReacceptancePolicy = "NEVER"
)

var (
	_ fmt.Stringer             = DocumentSigningConfigState("")
	_ encoding.TextMarshaler   = DocumentSigningConfigState("")
	_ encoding.TextUnmarshaler = (*DocumentSigningConfigState)(nil)
	_ fmt.Stringer             = DocumentSigningConfigMode("")
	_ encoding.TextMarshaler   = DocumentSigningConfigMode("")
	_ encoding.TextUnmarshaler = (*DocumentSigningConfigMode)(nil)
	_ fmt.Stringer             = DocumentSigningConfigKind("")
	_ encoding.TextMarshaler   = DocumentSigningConfigKind("")
	_ encoding.TextUnmarshaler = (*DocumentSigningConfigKind)(nil)
	_ fmt.Stringer             = DocumentSigningReacceptancePolicy("")
	_ encoding.TextMarshaler   = DocumentSigningReacceptancePolicy("")
	_ encoding.TextUnmarshaler = (*DocumentSigningReacceptancePolicy)(nil)
)

func (s DocumentSigningConfigState) String() string        { return string(s) }
func (m DocumentSigningConfigMode) String() string         { return string(m) }
func (k DocumentSigningConfigKind) String() string         { return string(k) }
func (p DocumentSigningReacceptancePolicy) String() string { return string(p) }

func (s DocumentSigningConfigState) IsValid() bool {
	switch s {
	case DocumentSigningConfigStateDraft, DocumentSigningConfigStateActive, DocumentSigningConfigStateArchived:
		return true
	}

	return false
}

func (s DocumentSigningConfigState) MarshalText() ([]byte, error) {
	return []byte(s.String()), nil
}

func (s *DocumentSigningConfigState) UnmarshalText(text []byte) error {
	value := DocumentSigningConfigState(text)
	if !value.IsValid() {
		return fmt.Errorf("invalid document signing config state %q", text)
	}

	*s = value

	return nil
}

func (m DocumentSigningConfigMode) IsValid() bool {
	switch m {
	case DocumentSigningConfigModeLive, DocumentSigningConfigModeTest:
		return true
	}

	return false
}

func (m DocumentSigningConfigMode) MarshalText() ([]byte, error) {
	return []byte(m.String()), nil
}

func (m *DocumentSigningConfigMode) UnmarshalText(text []byte) error {
	value := DocumentSigningConfigMode(text)
	if !value.IsValid() {
		return fmt.Errorf("invalid document signing config mode %q", text)
	}

	*m = value

	return nil
}

func (k DocumentSigningConfigKind) IsValid() bool {
	switch k {
	case DocumentSigningConfigKindTermsOfService, DocumentSigningConfigKindAcceptableUsePolicy, DocumentSigningConfigKindOther:
		return true
	}

	return false
}

func (k DocumentSigningConfigKind) MarshalText() ([]byte, error) {
	return []byte(k.String()), nil
}

func (k *DocumentSigningConfigKind) UnmarshalText(text []byte) error {
	value := DocumentSigningConfigKind(text)
	if !value.IsValid() {
		return fmt.Errorf("invalid document signing config kind %q", text)
	}

	*k = value

	return nil
}

func DocumentSigningConfigKinds() []DocumentSigningConfigKind {
	return []DocumentSigningConfigKind{
		DocumentSigningConfigKindTermsOfService,
		DocumentSigningConfigKindAcceptableUsePolicy,
		DocumentSigningConfigKindOther,
	}
}

func DocumentSigningReacceptancePolicies() []DocumentSigningReacceptancePolicy {
	return []DocumentSigningReacceptancePolicy{
		DocumentSigningReacceptancePolicyOnMajor,
		DocumentSigningReacceptancePolicyOnAny,
		DocumentSigningReacceptancePolicyNever,
	}
}

func (p DocumentSigningReacceptancePolicy) IsValid() bool {
	switch p {
	case DocumentSigningReacceptancePolicyOnMajor, DocumentSigningReacceptancePolicyOnAny, DocumentSigningReacceptancePolicyNever:
		return true
	}

	return false
}

func (p DocumentSigningReacceptancePolicy) MarshalText() ([]byte, error) {
	return []byte(p.String()), nil
}

func (p *DocumentSigningReacceptancePolicy) UnmarshalText(text []byte) error {
	value := DocumentSigningReacceptancePolicy(text)
	if !value.IsValid() {
		return fmt.Errorf("invalid document signing reacceptance policy %q", text)
	}

	*p = value

	return nil
}

func (c *DocumentSigningConfig) AuthorizationAttributes(
	ctx context.Context,
	conn pg.Querier,
	resourceIDs []gid.GID,
) (policy.AttributesByID, error) {
	q := `SELECT id, organization_id FROM document_signing_configs WHERE id = ANY(@resource_ids::text[])`

	args := pgx.StrictNamedArgs{
		"resource_ids": resourceIDs,
	}

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return nil, fmt.Errorf("cannot query document signing config authorization attributes: %w", err)
	}
	defer rows.Close()

	attrsByID := make(policy.AttributesByID)

	for rows.Next() {
		var id, organizationID gid.GID
		if err := rows.Scan(&id, &organizationID); err != nil {
			return nil, fmt.Errorf("cannot scan document signing config authorization attributes: %w", err)
		}

		attrsByID[id] = policy.Attributes{
			"organization_id": organizationID.String(),
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("cannot iterate document signing config authorization attributes: %w", err)
	}

	return attrsByID, nil
}

func (c *DocumentSigningConfig) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO document_signing_configs (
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
		return fmt.Errorf("cannot insert document signing config: %w", err)
	}

	return nil
}

func (c *DocumentSigningConfig) Update(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
UPDATE document_signing_configs SET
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
		return fmt.Errorf("cannot update document signing config: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	return nil
}

func (c *DocumentSigningConfig) LoadByID(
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
FROM document_signing_configs
WHERE %s AND id = @id
LIMIT 1
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"id": id}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query document signing config: %w", err)
	}

	cfg, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[DocumentSigningConfig])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect document signing config: %w", err)
	}

	*c = cfg

	return nil
}

// LoadByPublishableKey looks up a signing config by its public key.
// The tenant is unknown until the row is found, so this data-plane lookup
// is intentionally cross-tenant and does not take a Scoper.
func (c *DocumentSigningConfig) LoadByPublishableKey(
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
FROM document_signing_configs
WHERE publishable_key = @publishable_key
LIMIT 1
`
	args := pgx.StrictNamedArgs{"publishable_key": publishableKey}

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query document signing config by key: %w", err)
	}

	cfg, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[DocumentSigningConfig])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect document signing config: %w", err)
	}

	*c = cfg

	return nil
}

func (cs *DocumentSigningConfigs) LoadByDocumentID(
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
FROM document_signing_configs
WHERE %s AND document_id = @document_id
ORDER BY created_at DESC
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"document_id": documentID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query document signing configs: %w", err)
	}

	configs, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[DocumentSigningConfig])
	if err != nil {
		return fmt.Errorf("cannot collect document signing configs: %w", err)
	}

	*cs = configs

	return nil
}

func (c *DocumentSigningConfig) LoadByDocumentID(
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
FROM document_signing_configs
WHERE %s AND document_id = @document_id
LIMIT 1
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"document_id": documentID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query document signing config: %w", err)
	}

	cfg, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[DocumentSigningConfig])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect document signing config: %w", err)
	}

	*c = cfg

	return nil
}

var (
	_ page.OrderField          = DocumentSigningConfigOrderField("")
	_ fmt.Stringer             = DocumentSigningConfigOrderField("")
	_ encoding.TextMarshaler   = DocumentSigningConfigOrderField("")
	_ encoding.TextUnmarshaler = (*DocumentSigningConfigOrderField)(nil)
)

type DocumentSigningConfigOrderField string

const DocumentSigningConfigOrderFieldCreatedAt DocumentSigningConfigOrderField = "CREATED_AT"

func DocumentSigningConfigOrderFields() []DocumentSigningConfigOrderField {
	return []DocumentSigningConfigOrderField{DocumentSigningConfigOrderFieldCreatedAt}
}

func (f DocumentSigningConfigOrderField) IsValid() bool {
	return isValidOrderField(f, DocumentSigningConfigOrderFields())
}

func (f DocumentSigningConfigOrderField) String() string { return string(f) }

func (f DocumentSigningConfigOrderField) MarshalText() ([]byte, error) {
	return []byte(f.String()), nil
}

func (f *DocumentSigningConfigOrderField) UnmarshalText(text []byte) error {
	return unmarshalOrderField(f, text, DocumentSigningConfigOrderFields())
}

func (f DocumentSigningConfigOrderField) Column() string {
	switch f {
	case DocumentSigningConfigOrderFieldCreatedAt:
		return "created_at"
	}

	panic(fmt.Sprintf("unsupported order by: %s", f))
}

func (c DocumentSigningConfig) CursorKey(orderBy DocumentSigningConfigOrderField) page.CursorKey {
	switch orderBy {
	case DocumentSigningConfigOrderFieldCreatedAt:
		return page.NewCursorKey(c.ID, c.CreatedAt)
	}

	panic(fmt.Sprintf("unsupported order by: %s", orderBy))
}

func (cs *DocumentSigningConfigs) CountByOrganizationID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
) (int, error) {
	q := `
SELECT
	COUNT(id)
FROM document_signing_configs
WHERE %s
	AND organization_id = @organization_id
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"organization_id": organizationID}
	maps.Copy(args, scope.SQLArguments())

	var count int
	if err := conn.QueryRow(ctx, q, args).Scan(&count); err != nil {
		return 0, fmt.Errorf("cannot count document signing configs: %w", err)
	}

	return count, nil
}

func (cs *DocumentSigningConfigs) LoadByOrganizationID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
	cursor *page.Cursor[DocumentSigningConfigOrderField],
) error {
	q := `
SELECT
	id, organization_id, document_id, name,
	publishable_key,
	state, mode, kind, reacceptance_policy,
	allowed_origins,
	created_at, updated_at
FROM document_signing_configs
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
		return fmt.Errorf("cannot query document signing configs: %w", err)
	}

	configs, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[DocumentSigningConfig])
	if err != nil {
		return fmt.Errorf("cannot collect document signing configs: %w", err)
	}

	*cs = configs

	return nil
}
