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
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

func TestMCP_Mitigation_CRUD(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	mc := testutil.NewMCPClient(t, owner)
	orgID := owner.GetOrganizationID().String()

	riskID := factory.CreateRisk(owner)
	analysisID := factory.CreateRiskAnalysis(owner)
	factory.LinkRiskToAnalysis(owner, riskID, analysisID)

	var addResult struct {
		Mitigation struct {
			ID                 string `json:"id"`
			Treatment          string `json:"treatment"`
			InherentLikelihood int    `json:"inherent_likelihood"`
			InherentImpact     int    `json:"inherent_impact"`
			InherentRiskScore  int    `json:"inherent_risk_score"`
			ResidualLikelihood int    `json:"residual_likelihood"`
			ResidualImpact     int    `json:"residual_impact"`
		} `json:"mitigation"`
	}
	mc.CallToolInto("addMitigation", map[string]any{
		"risk_id":             riskID,
		"risk_analysis_id":    analysisID,
		"treatment":           "MITIGATED",
		"owner_id":            owner.GetProfileID().String(),
		"inherent_likelihood": 3,
		"inherent_impact":     4,
	}, &addResult)
	require.NotEmpty(t, addResult.Mitigation.ID)
	assert.Equal(t, "MITIGATED", addResult.Mitigation.Treatment)
	assert.Equal(t, 3, addResult.Mitigation.InherentLikelihood)
	assert.Equal(t, 4, addResult.Mitigation.InherentImpact)
	assert.Equal(t, 12, addResult.Mitigation.InherentRiskScore)
	assert.Equal(t, 3, addResult.Mitigation.ResidualLikelihood)
	assert.Equal(t, 4, addResult.Mitigation.ResidualImpact)

	var getResult struct {
		Mitigation struct {
			ID        string `json:"id"`
			Treatment string `json:"treatment"`
		} `json:"mitigation"`
	}
	mc.CallToolInto("getMitigation", map[string]any{
		"id": addResult.Mitigation.ID,
	}, &getResult)
	assert.Equal(t, addResult.Mitigation.ID, getResult.Mitigation.ID)
	assert.Equal(t, "MITIGATED", getResult.Mitigation.Treatment)

	var updateResult struct {
		Mitigation struct {
			ID                 string `json:"id"`
			Treatment          string `json:"treatment"`
			ResidualLikelihood int    `json:"residual_likelihood"`
			ResidualImpact     int    `json:"residual_impact"`
		} `json:"mitigation"`
	}
	mc.CallToolInto("updateMitigation", map[string]any{
		"id":                  addResult.Mitigation.ID,
		"treatment":           "AVOIDED",
		"residual_likelihood": 2,
		"residual_impact":     2,
	}, &updateResult)
	assert.Equal(t, "AVOIDED", updateResult.Mitigation.Treatment)
	assert.Equal(t, 2, updateResult.Mitigation.ResidualLikelihood)
	assert.Equal(t, 2, updateResult.Mitigation.ResidualImpact)

	var listResult struct {
		Mitigations []struct {
			ID string `json:"id"`
		} `json:"mitigations"`
	}
	mc.CallToolInto("listMitigations", map[string]any{
		"organization_id": orgID,
	}, &listResult)
	assert.NotEmpty(t, listResult.Mitigations)

	var listByAnalysis struct {
		Mitigations []struct {
			ID string `json:"id"`
		} `json:"mitigations"`
	}
	mc.CallToolInto("listMitigations", map[string]any{
		"organization_id":  orgID,
		"risk_analysis_id": analysisID,
	}, &listByAnalysis)
	require.Len(t, listByAnalysis.Mitigations, 1)
	assert.Equal(t, addResult.Mitigation.ID, listByAnalysis.Mitigations[0].ID)

	var deleteResult struct {
		DeletedMitigationID string `json:"deleted_mitigation_id"`
	}
	mc.CallToolInto("deleteMitigation", map[string]any{
		"id": addResult.Mitigation.ID,
	}, &deleteResult)
	assert.Equal(t, addResult.Mitigation.ID, deleteResult.DeletedMitigationID)

	msg := mc.CallToolExpectToolError("getMitigation", map[string]any{
		"id": addResult.Mitigation.ID,
	})
	assert.Equal(t, "resource not found", msg)
}

func TestMCP_Mitigation_PermissionDenied(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	viewer := testutil.NewClientInOrg(t, testutil.RoleViewer, owner)
	viewerMC := testutil.NewMCPClient(t, viewer)

	riskID := factory.CreateRisk(owner)
	analysisID := factory.CreateRiskAnalysis(owner)
	factory.LinkRiskToAnalysis(owner, riskID, analysisID)

	msg := viewerMC.CallToolExpectToolError("addMitigation", map[string]any{
		"risk_id":             riskID,
		"risk_analysis_id":    analysisID,
		"treatment":           "MITIGATED",
		"owner_id":            owner.GetProfileID().String(),
		"inherent_likelihood": 2,
		"inherent_impact":     2,
	})
	assert.Contains(t, msg, "permission denied")
}

func TestMCP_Mitigation_Duplicate(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	mc := testutil.NewMCPClient(t, owner)

	riskID := factory.CreateRisk(owner)
	analysisID := factory.CreateRiskAnalysis(owner)
	factory.LinkRiskToAnalysis(owner, riskID, analysisID)

	var addResult struct {
		Mitigation struct {
			ID string `json:"id"`
		} `json:"mitigation"`
	}
	mc.CallToolInto("addMitigation", map[string]any{
		"risk_id":             riskID,
		"risk_analysis_id":    analysisID,
		"treatment":           "MITIGATED",
		"owner_id":            owner.GetProfileID().String(),
		"inherent_likelihood": 2,
		"inherent_impact":     2,
	}, &addResult)
	require.NotEmpty(t, addResult.Mitigation.ID)

	msg := mc.CallToolExpectToolError("addMitigation", map[string]any{
		"risk_id":             riskID,
		"risk_analysis_id":    analysisID,
		"treatment":           "ACCEPTED",
		"owner_id":            owner.GetProfileID().String(),
		"inherent_likelihood": 2,
		"inherent_impact":     2,
	})
	assert.Equal(t, "resource already exists", msg)
}

func TestMCP_Mitigation_FilterAndMatrixCounts(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	mc := testutil.NewMCPClient(t, owner)
	orgID := owner.GetOrganizationID().String()

	highRiskID := factory.CreateRisk(owner)
	lowRiskID := factory.CreateRisk(owner)
	analysisID := factory.CreateRiskAnalysis(owner)
	factory.LinkRiskToAnalysis(owner, highRiskID, analysisID)
	factory.LinkRiskToAnalysis(owner, lowRiskID, analysisID)

	highPlanID := factory.CreateMitigation(owner, highRiskID, analysisID, factory.Attrs{
		"treatment":          "MITIGATED",
		"inherentLikelihood": 4,
		"inherentImpact":     4,
		"residualLikelihood": 1,
		"residualImpact":     2,
	})
	lowPlanID := factory.CreateMitigation(owner, lowRiskID, analysisID, factory.Attrs{
		"treatment":          "MITIGATED",
		"inherentLikelihood": 2,
		"inherentImpact":     3,
		"residualLikelihood": 2,
		"residualImpact":     3,
	})

	var inherentFilter struct {
		Mitigations []struct {
			ID string `json:"id"`
		} `json:"mitigations"`
	}
	mc.CallToolInto("listMitigations", map[string]any{
		"organization_id":  orgID,
		"risk_analysis_id": analysisID,
		"filter": map[string]any{
			"score_type": "INHERENT",
			"likelihood": 4,
			"impact":     4,
		},
	}, &inherentFilter)
	require.Len(t, inherentFilter.Mitigations, 1)
	assert.Equal(t, highPlanID, inherentFilter.Mitigations[0].ID)

	var netFilter struct {
		Mitigations []struct {
			ID string `json:"id"`
		} `json:"mitigations"`
	}
	mc.CallToolInto("listMitigations", map[string]any{
		"organization_id":  orgID,
		"risk_analysis_id": analysisID,
		"filter": map[string]any{
			"score_type": "NET",
			"likelihood": 2,
			"impact":     3,
		},
	}, &netFilter)
	require.Len(t, netFilter.Mitigations, 1)
	assert.Equal(t, lowPlanID, netFilter.Mitigations[0].ID)

	var analysisResult struct {
		RiskAnalysis struct {
			ID          string `json:"id"`
			MatrixCells []struct {
				Type       string `json:"type"`
				Likelihood int    `json:"likelihood"`
				Impact     int    `json:"impact"`
				Count      int    `json:"count"`
			} `json:"matrix_cells"`
		} `json:"risk_analysis"`
	}
	mc.CallToolInto("getRiskAnalysis", map[string]any{
		"id": analysisID,
	}, &analysisResult)
	assert.Equal(t, analysisID, analysisResult.RiskAnalysis.ID)

	netCounts := map[string]int{}

	for _, cell := range analysisResult.RiskAnalysis.MatrixCells {
		if cell.Type != "NET" {
			continue
		}

		netCounts[fmt.Sprintf("%d-%d", cell.Likelihood, cell.Impact)] = cell.Count
	}

	assert.Equal(t, 1, netCounts["4-4"])
	assert.Equal(t, 1, netCounts["2-3"])
	assert.Equal(t, 0, netCounts["1-2"])

	msg := mc.CallToolExpectToolError("listMitigations", map[string]any{
		"organization_id":  orgID,
		"risk_analysis_id": analysisID,
		"filter": map[string]any{
			"score_type": "NET",
		},
	})
	assert.Contains(t, msg, "field is required")
}
