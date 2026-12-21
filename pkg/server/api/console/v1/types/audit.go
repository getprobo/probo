// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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
)

type (
	AuditOrderBy   = OrderBy[coredata.AuditOrderField]
	FindingOrderBy = OrderBy[coredata.FindingOrderField]

	AuditEdge struct {
		Cursor      page.CursorKey
		ReferenceID *string
		Node        *Audit
	}

	AuditConnection struct {
		TotalCount int
		Edges      []*AuditEdge
		PageInfo   PageInfo

		Resolver any
		ParentID gid.GID
		Filter   *coredata.AuditFilter
	}
)

func NewFindingAuditConnection(
	p *page.Page[*coredata.Audit, coredata.AuditOrderField],
	findingAudits coredata.FindingAudits,
	parentType any,
	parentID gid.GID,
) *AuditConnection {
	referenceIDs := make(map[gid.GID]string, len(findingAudits))
	for _, findingAudit := range findingAudits {
		referenceIDs[findingAudit.AuditID] = findingAudit.ReferenceID
	}

	edges := make([]*AuditEdge, len(p.Data))
	for i, audit := range p.Data {
		var referenceID *string
		if value, ok := referenceIDs[audit.ID]; ok {
			referenceID = &value
		}

		edges[i] = NewFindingAuditEdge(
			audit,
			page.KeyFor(p.Cursor, audit),
			referenceID,
		)
	}

	return &AuditConnection{
		Edges:    edges,
		PageInfo: *NewPageInfo(p),

		Resolver: parentType,
		ParentID: parentID,
	}
}

func NewAuditConnection(
	p *page.Page[*coredata.Audit, coredata.AuditOrderField],
	parentType any,
	parentID gid.GID,
	filter *coredata.AuditFilter,
) *AuditConnection {
	edges := make([]*AuditEdge, len(p.Data))
	for i, audit := range p.Data {
		edges[i] = NewAuditEdge(audit, page.KeyFor(p.Cursor, audit))
	}

	return &AuditConnection{
		Edges:    edges,
		PageInfo: *NewPageInfo(p),

		Resolver: parentType,
		ParentID: parentID,
		Filter:   filter,
	}
}

func NewFindingAuditEdge(
	a *coredata.Audit,
	cursor page.CursorKey,
	referenceID *string,
) *AuditEdge {
	return &AuditEdge{
		Node:        NewAudit(a),
		Cursor:      cursor,
		ReferenceID: referenceID,
	}
}

func NewAuditEdge(a *coredata.Audit, cursor page.CursorKey) *AuditEdge {
	return &AuditEdge{
		Node:   NewAudit(a),
		Cursor: cursor,
	}
}

func NewAudit(a *coredata.Audit) *Audit {
	node := &Audit{
		ID: a.ID,
		Organization: &Organization{
			ID: a.OrganizationID,
		},
		Validity:         NewPeriod(a.ValidFrom, a.ValidUntil),
		AuditDates:       NewPeriod(a.AuditStartDate, a.AuditEndDate),
		State:            a.State,
		Name:             a.Name,
		Firm:             a.Firm,
		AuditProgramRole: a.AuditProgramRole,
		CreatedAt:        a.CreatedAt,
		UpdatedAt:        a.UpdatedAt,
	}

	if a.AuditProgramID != nil {
		node.AuditProgram = &AuditProgram{
			ID: *a.AuditProgramID,
		}
	}

	return node
}
