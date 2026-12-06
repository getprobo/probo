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
	"time"

	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
	"go.probo.inc/probo/pkg/riskmanagement"
)

type (
	RiskTreatmentPlanOrderBy OrderBy[coredata.RiskTreatmentPlanOrderField]

	RiskTreatmentPlanConnection struct {
		TotalCount int
		Edges      []*RiskTreatmentPlanEdge
		PageInfo   PageInfo
		Resolver   any
		ParentID   gid.GID
		Filters    *coredata.RiskTreatmentPlanFilter
		AsOf       *time.Time
	}
)

func NewRiskTreatmentPlanConnection(
	p *page.Page[*coredata.RiskTreatmentPlan, coredata.RiskTreatmentPlanOrderField],
	parentType any,
	parentID gid.GID,
	filters *coredata.RiskTreatmentPlanFilter,
) *RiskTreatmentPlanConnection {
	edges := make([]*RiskTreatmentPlanEdge, len(p.Data))
	for i := range edges {
		edges[i] = NewRiskTreatmentPlanEdge(p.Data[i], p.Cursor.OrderBy.Field)
	}

	return &RiskTreatmentPlanConnection{
		Edges:    edges,
		PageInfo: *NewPageInfo(p),
		Resolver: parentType,
		ParentID: parentID,
		Filters:  filters,
	}
}

func NewRiskTreatmentPlanEdge(tp *coredata.RiskTreatmentPlan, orderBy coredata.RiskTreatmentPlanOrderField) *RiskTreatmentPlanEdge {
	return &RiskTreatmentPlanEdge{
		Cursor: tp.CursorKey(orderBy),
		Node:   NewRiskTreatmentPlan(tp),
	}
}

func NewRiskTreatmentPlan(tp *coredata.RiskTreatmentPlan) *RiskTreatmentPlan {
	plan := &RiskTreatmentPlan{
		ID:                 tp.ID,
		Treatment:          tp.Treatment,
		InherentLikelihood: tp.InherentLikelihood,
		InherentImpact:     tp.InherentImpact,
		InherentRiskScore:  tp.InherentRiskScore,
		ResidualLikelihood: tp.ResidualLikelihood,
		ResidualImpact:     tp.ResidualImpact,
		ResidualRiskScore:  tp.ResidualRiskScore,
		Category:           tp.Category,
		Risk: &Risk{
			ID: tp.RiskID,
		},
		RiskAnalysis: &RiskAnalysis{
			ID: tp.RiskAnalysisID,
		},
		Organization: &Organization{
			ID: tp.OrganizationID,
		},
		Owner: &Profile{
			ID: tp.OwnerID,
		},
		CreatedAt: tp.CreatedAt,
		UpdatedAt: tp.UpdatedAt,
	}

	return plan
}

func NewRiskTreatmentPlanAsOf(
	tp *coredata.RiskTreatmentPlan,
	asOf time.Time,
	progress riskmanagement.TreatmentProgress,
) *RiskTreatmentPlan {
	plan := NewRiskTreatmentPlan(tp)
	plan.AsOf = &asOf
	plan.NetLikelihood, plan.NetImpact, plan.NetRiskScore = riskmanagement.NetScores(tp, progress)
	plan.Progress = &progress

	return plan
}

func NewRiskTreatmentPlanConnectionAsOf(
	p *page.Page[*coredata.RiskTreatmentPlan, coredata.RiskTreatmentPlanOrderField],
	parentType any,
	parentID gid.GID,
	filters *coredata.RiskTreatmentPlanFilter,
	asOf time.Time,
	totalCount int,
	progressByID map[gid.GID]riskmanagement.TreatmentProgress,
) *RiskTreatmentPlanConnection {
	edges := make([]*RiskTreatmentPlanEdge, len(p.Data))
	for i := range edges {
		edges[i] = &RiskTreatmentPlanEdge{
			Cursor: p.Data[i].CursorKey(p.Cursor.OrderBy.Field),
			Node:   NewRiskTreatmentPlanAsOf(p.Data[i], asOf, progressByID[p.Data[i].ID]),
		}
	}

	asOfCopy := asOf

	return &RiskTreatmentPlanConnection{
		Edges:      edges,
		PageInfo:   *NewPageInfo(p),
		Resolver:   parentType,
		ParentID:   parentID,
		Filters:    filters,
		AsOf:       &asOfCopy,
		TotalCount: totalCount,
	}
}
