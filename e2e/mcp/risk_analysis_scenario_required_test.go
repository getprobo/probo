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

package mcp_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

func TestMCP_RiskAnalysis_ScenarioRequired(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	mc := testutil.NewMCPClient(t, owner)
	orgID := owner.GetOrganizationID().String()

	var addResult struct {
		RiskAnalysis struct {
			ID               string `json:"id"`
			ScenarioRequired bool   `json:"scenario_required"`
		} `json:"risk_analysis"`
	}
	mc.CallToolInto("addRiskAnalysis", map[string]any{
		"organization_id":   orgID,
		"name":              factory.SafeName("Matrix Analysis"),
		"matrix_size":       map[string]any{"rows": 5, "cols": 5},
		"scenario_required": false,
	}, &addResult)
	require.NotEmpty(t, addResult.RiskAnalysis.ID)
	assert.False(t, addResult.RiskAnalysis.ScenarioRequired)

	analysisID := addResult.RiskAnalysis.ID
	plannedRiskID := factory.CreateRisk(owner)
	unplannedRiskID := factory.CreateRisk(owner)

	var planResult struct {
		TreatmentPlan struct {
			ID string `json:"id"`
		} `json:"treatment_plan"`
	}
	mc.CallToolInto("addTreatmentPlan", map[string]any{
		"risk_id":             plannedRiskID,
		"risk_analysis_id":    analysisID,
		"treatment":           "MITIGATED",
		"owner_id":            owner.GetProfileID().String(),
		"inherent_likelihood": 3,
		"inherent_impact":     3,
	}, &planResult)
	require.NotEmpty(t, planResult.TreatmentPlan.ID)

	var eligible struct {
		Risks []struct {
			ID string `json:"id"`
		} `json:"risks"`
	}
	mc.CallToolInto("listRisks", map[string]any{
		"organization_id":  orgID,
		"risk_analysis_id": analysisID,
	}, &eligible)
	require.Len(t, eligible.Risks, 1)
	assert.Equal(t, unplannedRiskID, eligible.Risks[0].ID)

	var updateResult struct {
		RiskAnalysis struct {
			ScenarioRequired bool `json:"scenario_required"`
		} `json:"risk_analysis"`
	}
	mc.CallToolInto("updateRiskAnalysis", map[string]any{
		"id":                analysisID,
		"scenario_required": true,
	}, &updateResult)
	assert.True(t, updateResult.RiskAnalysis.ScenarioRequired)

	var getResult struct {
		RiskAnalysis struct {
			ScenarioRequired bool `json:"scenario_required"`
		} `json:"risk_analysis"`
	}
	mc.CallToolInto("getRiskAnalysis", map[string]any{
		"id": analysisID,
	}, &getResult)
	assert.True(t, getResult.RiskAnalysis.ScenarioRequired)
}
