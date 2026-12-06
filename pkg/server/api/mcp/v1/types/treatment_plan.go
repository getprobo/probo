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

func NewTreatmentPlan(p *coredata.TreatmentPlan) *TreatmentPlan {
	return &TreatmentPlan{
		ID:             p.ID,
		OrganizationID: p.OrganizationID,
		Title:          p.Title,
		Description:    p.Description,
		OwnerID:        p.OwnerID,
		DueDate:        p.DueDate,
		CreatedAt:      p.CreatedAt,
		UpdatedAt:      p.UpdatedAt,
	}
}

func NewListTreatmentPlansOutput(
	planPage *page.Page[*coredata.TreatmentPlan, coredata.TreatmentPlanOrderField],
) ListTreatmentPlansOutput {
	plans := make([]*TreatmentPlan, 0, len(planPage.Data))
	for _, v := range planPage.Data {
		plans = append(plans, NewTreatmentPlan(v))
	}

	var nextCursor *page.CursorKey

	if len(planPage.Data) > 0 {
		cursorKey := planPage.Data[len(planPage.Data)-1].CursorKey(planPage.Cursor.OrderBy.Field)
		nextCursor = &cursorKey
	}

	return ListTreatmentPlansOutput{
		NextCursor:     nextCursor,
		TreatmentPlans: plans,
	}
}

func NewListFindingTreatmentPlansOutput(
	planPage *page.Page[*coredata.TreatmentPlan, coredata.TreatmentPlanOrderField],
) ListFindingTreatmentPlansOutput {
	plans := make([]*TreatmentPlan, 0, len(planPage.Data))
	for _, v := range planPage.Data {
		plans = append(plans, NewTreatmentPlan(v))
	}

	var nextCursor *page.CursorKey

	if len(planPage.Data) > 0 {
		cursorKey := planPage.Data[len(planPage.Data)-1].CursorKey(planPage.Cursor.OrderBy.Field)
		nextCursor = &cursorKey
	}

	return ListFindingTreatmentPlansOutput{
		NextCursor:     nextCursor,
		TreatmentPlans: plans,
	}
}

func NewListTaskTreatmentPlansOutput(
	planPage *page.Page[*coredata.TreatmentPlan, coredata.TreatmentPlanOrderField],
) ListTaskTreatmentPlansOutput {
	plans := make([]*TreatmentPlan, 0, len(planPage.Data))
	for _, v := range planPage.Data {
		plans = append(plans, NewTreatmentPlan(v))
	}

	var nextCursor *page.CursorKey

	if len(planPage.Data) > 0 {
		cursorKey := planPage.Data[len(planPage.Data)-1].CursorKey(planPage.Cursor.OrderBy.Field)
		nextCursor = &cursorKey
	}

	return ListTaskTreatmentPlansOutput{
		NextCursor:     nextCursor,
		TreatmentPlans: plans,
	}
}

func NewListTreatmentPlanFindingsOutput(
	findingPage *page.Page[*coredata.Finding, coredata.FindingOrderField],
) ListTreatmentPlanFindingsOutput {
	return ListTreatmentPlanFindingsOutput(NewListFindingsOutput(findingPage))
}

func NewListTreatmentPlanTasksOutput(
	taskPage *page.Page[*coredata.Task, coredata.TaskOrderField],
	links map[gid.GID]*coredata.TaskExternalLink,
	internalControlIDs map[gid.GID][]gid.GID,
) ListTreatmentPlanTasksOutput {
	return ListTreatmentPlanTasksOutput(NewListFindingTasksOutput(taskPage, links, internalControlIDs))
}
