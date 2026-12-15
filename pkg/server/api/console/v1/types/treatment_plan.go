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
)

type (
	TreatmentPlanOrderBy OrderBy[coredata.TreatmentPlanOrderField]

	TreatmentPlanConnection struct {
		TotalCount int
		Edges      []*TreatmentPlanEdge
		PageInfo   PageInfo

		Resolver any
		ParentID gid.GID
	}

	TreatmentPlanTaskConnection struct {
		TotalCount int
		Edges      []*TreatmentPlanTaskEdge
		PageInfo   PageInfo

		ParentID gid.GID
		Filters  *coredata.TaskFilter
	}
)

func NewTreatmentPlanTaskConnection(
	p *page.Page[*coredata.Task, coredata.TaskOrderField],
	taskTypes map[gid.GID]coredata.TreatmentPlanTaskType,
	parentID gid.GID,
	filters *coredata.TaskFilter,
) *TreatmentPlanTaskConnection {
	edges := make([]*TreatmentPlanTaskEdge, len(p.Data))
	for i, t := range p.Data {
		edges[i] = NewTreatmentPlanTaskEdge(t, p.Cursor.OrderBy.Field, taskTypes[t.ID])
	}

	return &TreatmentPlanTaskConnection{
		Edges:    edges,
		PageInfo: *NewPageInfo(p),

		ParentID: parentID,
		Filters:  filters,
	}
}

func NewTreatmentPlanTaskEdge(
	t *coredata.Task,
	orderField coredata.TaskOrderField,
	taskType coredata.TreatmentPlanTaskType,
) *TreatmentPlanTaskEdge {
	return &TreatmentPlanTaskEdge{
		Cursor: t.CursorKey(orderField),
		Node:   NewTask(t),
		Type:   taskType,
	}
}

func NewTreatmentPlanConnection(
	p *page.Page[*coredata.TreatmentPlan, coredata.TreatmentPlanOrderField],
	parentType any,
	parentID gid.GID,
) *TreatmentPlanConnection {
	edges := make([]*TreatmentPlanEdge, len(p.Data))
	for i, plan := range p.Data {
		edges[i] = NewTreatmentPlanEdge(plan, p.Cursor.OrderBy.Field)
	}

	return &TreatmentPlanConnection{
		Edges:    edges,
		PageInfo: *NewPageInfo(p),

		Resolver: parentType,
		ParentID: parentID,
	}
}

func NewTreatmentPlanEdge(
	p *coredata.TreatmentPlan,
	orderField coredata.TreatmentPlanOrderField,
) *TreatmentPlanEdge {
	return &TreatmentPlanEdge{
		Cursor: p.CursorKey(orderField),
		Node:   NewTreatmentPlan(p),
	}
}

func NewTreatmentPlan(p *coredata.TreatmentPlan) *TreatmentPlan {
	plan := &TreatmentPlan{
		ID:          p.ID,
		Title:       p.Title,
		Description: p.Description,
		DueDate:     p.DueDate,
		Organization: &Organization{
			ID: p.OrganizationID,
		},
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}

	if p.OwnerID != nil {
		plan.Owner = &Profile{
			ID: *p.OwnerID,
		}
	}

	if p.DocumentID != nil {
		plan.Document = &Document{
			ID: *p.DocumentID,
		}
	}

	return plan
}
