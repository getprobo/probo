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

package types

import (
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
	"go.probo.inc/probo/pkg/riskmanagement"
)

func NewRiskTreatmentPlan(tp *coredata.RiskTreatmentPlan, progress riskmanagement.TreatmentProgress) *RiskTreatmentPlan {
	netLikelihood, netImpact, netRiskScore := riskmanagement.NetScores(tp, progress)

	return &RiskTreatmentPlan{
		ID:                             tp.ID,
		OrganizationID:                 tp.OrganizationID,
		RiskID:                         tp.RiskID,
		RiskAnalysisID:                 tp.RiskAnalysisID,
		Treatment:                      tp.Treatment,
		Category:                       tp.Category,
		OwnerID:                        tp.OwnerID,
		InherentLikelihood:             tp.InherentLikelihood,
		InherentImpact:                 tp.InherentImpact,
		InherentRiskScore:              tp.InherentRiskScore,
		ResidualLikelihood:             tp.ResidualLikelihood,
		ResidualImpact:                 tp.ResidualImpact,
		ResidualRiskScore:              tp.ResidualRiskScore,
		NetLikelihood:                  netLikelihood,
		NetImpact:                      netImpact,
		NetRiskScore:                   netRiskScore,
		InternalControlsTotal:          progress.Total,
		InternalControlsDone:           progress.Done,
		InternalControlsInProgress:     progress.InProgress,
		InternalControlsNotImplemented: progress.NotImplemented,
		CreatedAt:                      tp.CreatedAt,
		UpdatedAt:                      tp.UpdatedAt,
	}
}

func NewRiskTreatmentPlanAsOf(
	tp *coredata.RiskTreatmentPlan,
	progress riskmanagement.TreatmentProgress,
	internalControls []riskmanagement.RiskAnalysisMatrixInternalControl,
) *RiskTreatmentPlan {
	plan := NewRiskTreatmentPlan(tp, progress)
	plan.InternalControls = newRiskTreatmentPlanInternalControls(internalControls)

	return plan
}

func newRiskTreatmentPlanInternalControls(
	internalControls []riskmanagement.RiskAnalysisMatrixInternalControl,
) []*RiskTreatmentPlanInternalControl {
	items := make([]*RiskTreatmentPlanInternalControl, 0, len(internalControls))
	for _, internalControl := range internalControls {
		items = append(items, &RiskTreatmentPlanInternalControl{
			ID:    internalControl.ID,
			Name:  internalControl.Name,
			State: internalControl.State,
		})
	}

	return items
}

func NewListRiskTreatmentPlansOutput(
	p *page.Page[*coredata.RiskTreatmentPlan, coredata.RiskTreatmentPlanOrderField],
	progressByID map[gid.GID]riskmanagement.TreatmentProgress,
) ListRiskTreatmentPlansOutput {
	return NewListRiskTreatmentPlansAsOfOutput(p, progressByID, nil)
}

func NewListRiskTreatmentPlansAsOfOutput(
	p *page.Page[*coredata.RiskTreatmentPlan, coredata.RiskTreatmentPlanOrderField],
	progressByID map[gid.GID]riskmanagement.TreatmentProgress,
	internalControlsByID map[gid.GID][]riskmanagement.RiskAnalysisMatrixInternalControl,
) ListRiskTreatmentPlansOutput {
	items := make([]*RiskTreatmentPlan, 0, len(p.Data))
	for _, v := range p.Data {
		if internalControlsByID != nil {
			items = append(items, NewRiskTreatmentPlanAsOf(v, progressByID[v.ID], internalControlsByID[v.ID]))
			continue
		}

		items = append(items, NewRiskTreatmentPlan(v, progressByID[v.ID]))
	}

	var nextCursor *page.CursorKey

	if len(p.Data) > 0 {
		cursorKey := p.Data[len(p.Data)-1].CursorKey(p.Cursor.OrderBy.Field)
		nextCursor = &cursorKey
	}

	return ListRiskTreatmentPlansOutput{
		NextCursor:         nextCursor,
		RiskTreatmentPlans: items,
	}
}
