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
	MitigationOrderBy OrderBy[coredata.MitigationOrderField]

	MitigationConnection struct {
		TotalCount int
		Edges      []*MitigationEdge
		PageInfo   PageInfo
		Resolver   any
		ParentID   gid.GID
		Filters    *coredata.MitigationFilter
		AsOf       *time.Time
	}
)

func NewMitigationConnection(
	p *page.Page[*coredata.Mitigation, coredata.MitigationOrderField],
	parentType any,
	parentID gid.GID,
	filters *coredata.MitigationFilter,
) *MitigationConnection {
	edges := make([]*MitigationEdge, len(p.Data))
	for i := range edges {
		edges[i] = NewMitigationEdge(p.Data[i], p.Cursor.OrderBy.Field)
	}

	return &MitigationConnection{
		Edges:    edges,
		PageInfo: *NewPageInfo(p),
		Resolver: parentType,
		ParentID: parentID,
		Filters:  filters,
	}
}

func NewMitigationEdge(tp *coredata.Mitigation, orderBy coredata.MitigationOrderField) *MitigationEdge {
	return &MitigationEdge{
		Cursor: tp.CursorKey(orderBy),
		Node:   NewMitigation(tp),
	}
}

func NewMitigation(tp *coredata.Mitigation) *Mitigation {
	plan := &Mitigation{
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

func NewMitigationAsOf(
	tp *coredata.Mitigation,
	asOf time.Time,
	progress riskmanagement.TreatmentProgress,
) *Mitigation {
	plan := NewMitigation(tp)
	plan.AsOf = &asOf
	netLikelihood, netImpact, netRiskScore := riskmanagement.NetScores(tp, progress)
	plan.NetLikelihood = &netLikelihood
	plan.NetImpact = &netImpact
	plan.NetRiskScore = &netRiskScore
	plan.Progress = &progress

	return plan
}

func NewMitigationConnectionAsOf(
	p *page.Page[*coredata.Mitigation, coredata.MitigationOrderField],
	parentType any,
	parentID gid.GID,
	filters *coredata.MitigationFilter,
	asOf time.Time,
	totalCount int,
	progressByID map[gid.GID]riskmanagement.TreatmentProgress,
) *MitigationConnection {
	edges := make([]*MitigationEdge, len(p.Data))
	for i := range edges {
		edges[i] = &MitigationEdge{
			Cursor: p.Data[i].CursorKey(p.Cursor.OrderBy.Field),
			Node:   NewMitigationAsOf(p.Data[i], asOf, progressByID[p.Data[i].ID]),
		}
	}

	asOfCopy := asOf

	return &MitigationConnection{
		Edges:      edges,
		PageInfo:   *NewPageInfo(p),
		Resolver:   parentType,
		ParentID:   parentID,
		Filters:    filters,
		AsOf:       &asOfCopy,
		TotalCount: totalCount,
	}
}
