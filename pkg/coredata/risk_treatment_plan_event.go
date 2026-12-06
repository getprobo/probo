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
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/gid"
)

type (
	RiskTreatmentPlanEvent struct {
		OrganizationID             gid.GID                    `db:"organization_id"`
		RiskAnalysisID             gid.GID                    `db:"risk_analysis_id"`
		RiskTreatmentPlanID        gid.GID                    `db:"risk_treatment_plan_id"`
		EventType                  RiskTreatmentPlanEventType `db:"event_type"`
		RiskID                     gid.GID                    `db:"risk_id"`
		OwnerID                    gid.GID                    `db:"owner_profile_id"`
		Treatment                  RiskTreatment              `db:"treatment"`
		InherentLikelihood         int                        `db:"inherent_likelihood"`
		InherentImpact             int                        `db:"inherent_impact"`
		ResidualLikelihood         int                        `db:"residual_likelihood"`
		ResidualImpact             int                        `db:"residual_impact"`
		InternalControlIDs         []string                   `db:"internal_control_ids"`
		Category                   string                     `db:"category"`
		RiskTreatmentPlanCreatedAt time.Time                  `db:"risk_treatment_plan_created_at"`
		RiskTreatmentPlanUpdatedAt time.Time                  `db:"risk_treatment_plan_updated_at"`
		CreatedAt                  time.Time                  `db:"created_at"`
	}

	RiskTreatmentPlanEvents []*RiskTreatmentPlanEvent
)

func InternalControlIDStrings(ids []gid.GID) []string {
	if len(ids) == 0 {
		return []string{}
	}

	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, id.String())
	}

	slices.Sort(out)

	return out
}

func NewRiskTreatmentPlanEvent(
	tp *RiskTreatmentPlan,
	eventType RiskTreatmentPlanEventType,
	internalControlIDs []gid.GID,
	now time.Time,
) *RiskTreatmentPlanEvent {
	return &RiskTreatmentPlanEvent{
		OrganizationID:             tp.OrganizationID,
		RiskAnalysisID:             tp.RiskAnalysisID,
		RiskTreatmentPlanID:        tp.ID,
		EventType:                  eventType,
		RiskID:                     tp.RiskID,
		OwnerID:                    tp.OwnerID,
		Treatment:                  tp.Treatment,
		InherentLikelihood:         tp.InherentLikelihood,
		InherentImpact:             tp.InherentImpact,
		ResidualLikelihood:         tp.ResidualLikelihood,
		ResidualImpact:             tp.ResidualImpact,
		InternalControlIDs:         InternalControlIDStrings(internalControlIDs),
		Category:                   tp.Category,
		RiskTreatmentPlanCreatedAt: tp.CreatedAt,
		RiskTreatmentPlanUpdatedAt: tp.UpdatedAt,
		CreatedAt:                  now,
	}
}

func (e *RiskTreatmentPlanEvent) LinkedInternalControlIDs() ([]gid.GID, error) {
	ids := make([]gid.GID, 0, len(e.InternalControlIDs))
	for _, raw := range e.InternalControlIDs {
		id, err := gid.ParseGID(raw)
		if err != nil {
			return nil, fmt.Errorf("cannot parse internal control id %q: %w", raw, err)
		}

		ids = append(ids, id)
	}

	return ids, nil
}

func (e *RiskTreatmentPlanEvent) RiskTreatmentPlan() *RiskTreatmentPlan {
	return &RiskTreatmentPlan{
		ID:                 e.RiskTreatmentPlanID,
		OrganizationID:     e.OrganizationID,
		RiskID:             e.RiskID,
		RiskAnalysisID:     e.RiskAnalysisID,
		Treatment:          e.Treatment,
		OwnerID:            e.OwnerID,
		InherentLikelihood: e.InherentLikelihood,
		InherentImpact:     e.InherentImpact,
		InherentRiskScore:  e.InherentLikelihood * e.InherentImpact,
		ResidualLikelihood: e.ResidualLikelihood,
		ResidualImpact:     e.ResidualImpact,
		ResidualRiskScore:  e.ResidualLikelihood * e.ResidualImpact,
		Category:           e.Category,
		CreatedAt:          e.RiskTreatmentPlanCreatedAt,
		UpdatedAt:          e.RiskTreatmentPlanUpdatedAt,
	}
}

func (e *RiskTreatmentPlanEvent) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := `
INSERT INTO
    risk_treatment_plan_events (
        tenant_id,
        organization_id,
        risk_analysis_id,
        risk_treatment_plan_id,
        event_type,
        risk_id,
        owner_profile_id,
        treatment,
        inherent_likelihood,
        inherent_impact,
        residual_likelihood,
        residual_impact,
        internal_control_ids,
        category,
        risk_treatment_plan_created_at,
        risk_treatment_plan_updated_at,
        created_at
    )
VALUES (
    @tenant_id,
    @organization_id,
    @risk_analysis_id,
    @risk_treatment_plan_id,
    @event_type,
    @risk_id,
    @owner_profile_id,
    @treatment,
    @inherent_likelihood,
    @inherent_impact,
    @residual_likelihood,
    @residual_impact,
    @internal_control_ids,
    @category,
    @risk_treatment_plan_created_at,
    @risk_treatment_plan_updated_at,
    @created_at
);
`

	args := pgx.StrictNamedArgs{
		"tenant_id":                      scope.GetTenantID(),
		"organization_id":                e.OrganizationID,
		"risk_analysis_id":               e.RiskAnalysisID,
		"risk_treatment_plan_id":         e.RiskTreatmentPlanID,
		"event_type":                     e.EventType,
		"risk_id":                        e.RiskID,
		"owner_profile_id":               e.OwnerID,
		"treatment":                      e.Treatment,
		"inherent_likelihood":            e.InherentLikelihood,
		"inherent_impact":                e.InherentImpact,
		"residual_likelihood":            e.ResidualLikelihood,
		"residual_impact":                e.ResidualImpact,
		"internal_control_ids":           e.InternalControlIDs,
		"category":                       e.Category,
		"risk_treatment_plan_created_at": e.RiskTreatmentPlanCreatedAt,
		"risk_treatment_plan_updated_at": e.RiskTreatmentPlanUpdatedAt,
		"created_at":                     e.CreatedAt,
	}

	_, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot insert risk treatment plan event: %w", err)
	}

	return nil
}

func (es *RiskTreatmentPlanEvents) LoadLatestByRiskAnalysisIDAsOf(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	riskAnalysisID gid.GID,
	asOf time.Time,
) error {
	q := `
SELECT
    organization_id,
    risk_analysis_id,
    risk_treatment_plan_id,
    event_type,
    risk_id,
    owner_profile_id,
    treatment,
    inherent_likelihood,
    inherent_impact,
    residual_likelihood,
    residual_impact,
    internal_control_ids,
    category,
    risk_treatment_plan_created_at,
    risk_treatment_plan_updated_at,
    created_at
FROM (
    SELECT DISTINCT ON (risk_treatment_plan_id)
        organization_id,
        risk_analysis_id,
        risk_treatment_plan_id,
        event_type,
        risk_id,
        owner_profile_id,
        treatment,
        inherent_likelihood,
        inherent_impact,
        residual_likelihood,
        residual_impact,
        internal_control_ids,
        category,
        risk_treatment_plan_created_at,
        risk_treatment_plan_updated_at,
        created_at
    FROM
        risk_treatment_plan_events
    WHERE
        %s
        AND risk_analysis_id = @risk_analysis_id
        AND created_at < @as_of
    ORDER BY
        risk_treatment_plan_id,
        created_at DESC
) latest
WHERE
    event_type <> @deleted
ORDER BY
    risk_treatment_plan_created_at ASC,
    risk_treatment_plan_id ASC
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"risk_analysis_id": riskAnalysisID,
		"as_of":            asOf,
		"deleted":          RiskTreatmentPlanEventTypeDeleted,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query risk treatment plan events: %w", err)
	}

	events, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[RiskTreatmentPlanEvent])
	if err != nil {
		return fmt.Errorf("cannot collect risk treatment plan events: %w", err)
	}

	*es = events

	return nil
}

func (es *RiskTreatmentPlanEvents) LoadLatestByRiskTreatmentPlanIDsAsOf(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	riskAnalysisID gid.GID,
	riskTreatmentPlanIDs []gid.GID,
	asOf time.Time,
) error {
	if len(riskTreatmentPlanIDs) == 0 {
		*es = nil
		return nil
	}

	q := `
SELECT
    organization_id,
    risk_analysis_id,
    risk_treatment_plan_id,
    event_type,
    risk_id,
    owner_profile_id,
    treatment,
    inherent_likelihood,
    inherent_impact,
    residual_likelihood,
    residual_impact,
    internal_control_ids,
    category,
    risk_treatment_plan_created_at,
    risk_treatment_plan_updated_at,
    created_at
FROM (
    SELECT DISTINCT ON (risk_treatment_plan_id)
        organization_id,
        risk_analysis_id,
        risk_treatment_plan_id,
        event_type,
        risk_id,
        owner_profile_id,
        treatment,
        inherent_likelihood,
        inherent_impact,
        residual_likelihood,
        residual_impact,
        internal_control_ids,
        category,
        risk_treatment_plan_created_at,
        risk_treatment_plan_updated_at,
        created_at
    FROM
        risk_treatment_plan_events
    WHERE
        %s
        AND risk_analysis_id = @risk_analysis_id
        AND risk_treatment_plan_id = ANY(@risk_treatment_plan_ids)
        AND created_at < @as_of
    ORDER BY
        risk_treatment_plan_id,
        created_at DESC
) latest
WHERE
    event_type <> @deleted
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"risk_analysis_id":        riskAnalysisID,
		"risk_treatment_plan_ids": riskTreatmentPlanIDs,
		"as_of":                   asOf,
		"deleted":                 RiskTreatmentPlanEventTypeDeleted,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query risk treatment plan events: %w", err)
	}

	events, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[RiskTreatmentPlanEvent])
	if err != nil {
		return fmt.Errorf("cannot collect risk treatment plan events: %w", err)
	}

	*es = events

	return nil
}

func (es *RiskTreatmentPlanEvents) CountRiskAnalysisIDsByRiskID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	riskID gid.GID,
) (int, error) {
	q := `
SELECT COUNT(DISTINCT risk_analysis_id)
FROM risk_treatment_plan_events
WHERE
	%s
	AND risk_id = @risk_id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"risk_id": riskID}
	maps.Copy(args, scope.SQLArguments())

	var count int
	if err := conn.QueryRow(ctx, q, args).Scan(&count); err != nil {
		return 0, fmt.Errorf("cannot count risk analysis history: %w", err)
	}

	return count, nil
}

func (c *RiskTreatmentPlanEvents) DeleteByOrganizationID(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	organizationID gid.GID,
) error {
	q := `
DELETE FROM risk_treatment_plan_events
WHERE
	%s
	AND organization_id = @organization_id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"organization_id": organizationID}
	maps.Copy(args, scope.SQLArguments())

	_, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot delete risk treatment plan events: %w", err)
	}

	return nil
}
