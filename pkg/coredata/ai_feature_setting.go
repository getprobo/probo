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
	"errors"
	"fmt"
	"maps"
	"time"

	"github.com/jackc/pgx/v5"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/gid"
)

type (
	// AiFeatureSetting is an organization's choice for one AI feature. A
	// feature with no stored setting is on.
	AiFeatureSetting struct {
		OrganizationID     gid.GID   `db:"organization_id"`
		Feature            AiFeature `db:"feature"`
		Enabled            bool      `db:"enabled"`
		UpdatedByProfileID *gid.GID  `db:"updated_by_profile_id"`
		CreatedAt          time.Time `db:"created_at"`
		UpdatedAt          time.Time `db:"updated_at"`
	}

	AiFeatureSettings []*AiFeatureSetting
)

// LoadByOrganizationID loads the stored settings of an organization. There
// is at most one row per AiFeature value, so the set is bounded.
func (s *AiFeatureSettings) LoadByOrganizationID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
) error {
	q := `
SELECT
    organization_id,
    feature,
    enabled,
    updated_by_profile_id,
    created_at,
    updated_at
FROM
    ai_feature_settings
WHERE
    %s
    AND organization_id = @organization_id
ORDER BY
    feature
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"organization_id": organizationID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query ai_feature_settings: %w", err)
	}

	settings, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[AiFeatureSetting])
	if err != nil {
		return fmt.Errorf("cannot collect ai_feature_settings: %w", err)
	}

	*s = settings

	return nil
}

// LoadByOrganizationIDAndFeature returns ErrResourceNotFound when the
// organization never changed the feature.
func (s *AiFeatureSetting) LoadByOrganizationIDAndFeature(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
	feature AiFeature,
) error {
	q := `
SELECT
    organization_id,
    feature,
    enabled,
    updated_by_profile_id,
    created_at,
    updated_at
FROM
    ai_feature_settings
WHERE
    %s
    AND organization_id = @organization_id
    AND feature = @feature
LIMIT 1;
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"organization_id": organizationID,
		"feature":         feature,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query ai_feature_settings: %w", err)
	}

	setting, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[AiFeatureSetting])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect ai feature setting: %w", err)
	}

	*s = setting

	return nil
}

// Upsert stores the setting. created_at keeps the first change; the other
// columns take the new values.
func (s *AiFeatureSetting) Upsert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO ai_feature_settings (
    organization_id,
    feature,
    tenant_id,
    enabled,
    updated_by_profile_id,
    created_at,
    updated_at
) VALUES (
    @organization_id,
    @feature,
    @tenant_id,
    @enabled,
    @updated_by_profile_id,
    @created_at,
    @updated_at
)
ON CONFLICT (organization_id, feature) DO UPDATE
SET
    enabled = EXCLUDED.enabled,
    updated_by_profile_id = EXCLUDED.updated_by_profile_id,
    updated_at = EXCLUDED.updated_at
RETURNING
    organization_id,
    feature,
    enabled,
    updated_by_profile_id,
    created_at,
    updated_at
`

	args := pgx.StrictNamedArgs{
		"organization_id":       s.OrganizationID,
		"feature":               s.Feature,
		"tenant_id":             scope.GetTenantID(),
		"enabled":               s.Enabled,
		"updated_by_profile_id": s.UpdatedByProfileID,
		"created_at":            s.CreatedAt,
		"updated_at":            s.UpdatedAt,
	}

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot upsert ai feature setting: %w", err)
	}

	setting, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[AiFeatureSetting])
	if err != nil {
		return fmt.Errorf("cannot collect upserted ai feature setting: %w", err)
	}

	*s = setting

	return nil
}

// IsAiFeatureEnabled reports whether the organization lets feature send its
// data to a model provider. A feature the organization never changed is on.
func IsAiFeatureEnabled(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
	feature AiFeature,
) (bool, error) {
	setting := &AiFeatureSetting{}

	err := setting.LoadByOrganizationIDAndFeature(ctx, conn, scope, organizationID, feature)
	if errors.Is(err, ErrResourceNotFound) {
		return true, nil
	}

	if err != nil {
		return false, err
	}

	return setting.Enabled, nil
}
