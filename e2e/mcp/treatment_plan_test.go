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

package mcp_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

func TestMCP_TreatmentPlan(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	mc := testutil.NewMCPClient(t, owner)
	orgID := owner.GetOrganizationID().String()
	taskID := factory.CreateTask(owner, nil)

	var finding struct {
		Finding struct {
			ID string `json:"id"`
		} `json:"finding"`
	}
	mc.CallToolInto("addFinding", map[string]any{
		"organization_id": orgID,
		"kind":            "MINOR_NONCONFORMITY",
		"title":           factory.SafeName("Finding"),
	}, &finding)
	findingID := finding.Finding.ID

	type plan struct {
		ID             string  `json:"id"`
		OrganizationID string  `json:"organization_id"`
		Title          string  `json:"title"`
		Description    *string `json:"description"`
		DueDate        *string `json:"due_date"`
	}

	var added struct {
		TreatmentPlan plan `json:"treatment_plan"`
	}
	mc.CallToolInto("addTreatmentPlan", map[string]any{
		"organization_id": orgID,
		"finding_id":      findingID,
		"title":           "Restore access reviews",
		"description":     "Quarterly access reviews",
		"due_date":        "2027-01-15T00:00:00Z",
	}, &added)
	planID := added.TreatmentPlan.ID
	require.NotEmpty(t, planID)
	assert.Equal(t, orgID, added.TreatmentPlan.OrganizationID)
	assert.Equal(t, "Restore access reviews", added.TreatmentPlan.Title)
	require.NotNil(t, added.TreatmentPlan.Description)
	assert.Equal(t, "Quarterly access reviews", *added.TreatmentPlan.Description)
	require.NotNil(t, added.TreatmentPlan.DueDate)
	assert.Equal(t, "2027-01-15T00:00:00Z", *added.TreatmentPlan.DueDate)

	var updated struct {
		TreatmentPlan plan `json:"treatment_plan"`
	}
	mc.CallToolInto("updateTreatmentPlan", map[string]any{
		"id":          planID,
		"title":       "Restore quarterly access reviews",
		"description": nil,
		"due_date":    nil,
	}, &updated)
	assert.Equal(t, "Restore quarterly access reviews", updated.TreatmentPlan.Title)
	assert.Nil(t, updated.TreatmentPlan.Description)
	assert.Nil(t, updated.TreatmentPlan.DueDate)

	var got struct {
		TreatmentPlan plan `json:"treatment_plan"`
	}
	mc.CallToolInto("getTreatmentPlan", map[string]any{"id": planID}, &got)
	assert.Equal(t, planID, got.TreatmentPlan.ID)

	var listed struct {
		TreatmentPlans []plan `json:"treatment_plans"`
	}
	mc.CallToolInto("listTreatmentPlans", map[string]any{"organization_id": orgID}, &listed)
	require.Len(t, listed.TreatmentPlans, 1)
	assert.Equal(t, planID, listed.TreatmentPlans[0].ID)

	mc.CallToolInto("listFindingTreatmentPlans", map[string]any{"finding_id": findingID}, &listed)
	require.Len(t, listed.TreatmentPlans, 1)
	assert.Equal(t, planID, listed.TreatmentPlans[0].ID)

	mc.CallToolInto("linkTreatmentPlanTask", map[string]any{
		"treatment_plan_id": planID,
		"task_id":           taskID,
		"type":              "CORRECTIVE_ACTION",
	}, &struct{}{})

	mc.CallToolInto("listTaskTreatmentPlans", map[string]any{"task_id": taskID}, &listed)
	require.Len(t, listed.TreatmentPlans, 1)
	assert.Equal(t, planID, listed.TreatmentPlans[0].ID)

	var planTasks struct {
		Tasks []struct {
			ID string `json:"id"`
		} `json:"tasks"`
	}
	mc.CallToolInto("listTreatmentPlanTasks", map[string]any{"treatment_plan_id": planID}, &planTasks)
	require.Len(t, planTasks.Tasks, 1)
	assert.Equal(t, taskID, planTasks.Tasks[0].ID)

	mc.CallToolInto("listFindingTasks", map[string]any{"finding_id": findingID}, &planTasks)
	require.Len(t, planTasks.Tasks, 1)
	assert.Equal(t, taskID, planTasks.Tasks[0].ID)

	var planFindings struct {
		Findings []struct {
			ID string `json:"id"`
		} `json:"findings"`
	}
	mc.CallToolInto("listTreatmentPlanFindings", map[string]any{"treatment_plan_id": planID}, &planFindings)
	require.Len(t, planFindings.Findings, 1)
	assert.Equal(t, findingID, planFindings.Findings[0].ID)

	mc.CallToolInto("unlinkTreatmentPlanFinding", map[string]any{
		"treatment_plan_id": planID,
		"finding_id":        findingID,
	}, &struct{}{})

	mc.CallToolInto("listTreatmentPlanFindings", map[string]any{"treatment_plan_id": planID}, &planFindings)
	assert.Empty(t, planFindings.Findings)

	mc.CallToolInto("linkTreatmentPlanFinding", map[string]any{
		"treatment_plan_id": planID,
		"finding_id":        findingID,
	}, &struct{}{})

	mc.CallToolInto("listTreatmentPlanFindings", map[string]any{"treatment_plan_id": planID}, &planFindings)
	require.Len(t, planFindings.Findings, 1)

	mc.CallToolInto("unlinkTreatmentPlanTask", map[string]any{
		"treatment_plan_id": planID,
		"task_id":           taskID,
	}, &struct{}{})

	mc.CallToolInto("listFindingTasks", map[string]any{"finding_id": findingID}, &planTasks)
	assert.Empty(t, planTasks.Tasks)

	var deleted struct {
		DeletedTreatmentPlanID string `json:"deleted_treatment_plan_id"`
	}
	mc.CallToolInto("deleteTreatmentPlan", map[string]any{"id": planID}, &deleted)
	assert.Equal(t, planID, deleted.DeletedTreatmentPlanID)
}
