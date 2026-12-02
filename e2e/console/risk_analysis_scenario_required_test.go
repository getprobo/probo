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

package console_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

const riskAnalysisScenarioRequiredQuery = `
	query($id: ID!) {
		node(id: $id) {
			... on RiskAnalysis { scenarioRequired }
		}
	}
`

func queryScenarioRequired(t *testing.T, c *testutil.Client, riskAnalysisID string) bool {
	t.Helper()

	var result struct {
		Node struct {
			ScenarioRequired bool `json:"scenarioRequired"`
		} `json:"node"`
	}

	err := c.Execute(riskAnalysisScenarioRequiredQuery, map[string]any{"id": riskAnalysisID}, &result)
	require.NoError(t, err)

	return result.Node.ScenarioRequired
}

func TestRiskAnalysis_ScenarioRequired(t *testing.T) {
	t.Parallel()

	t.Run("defaults to true", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		analysisID := factory.CreateRiskAnalysis(owner)

		assert.True(t, queryScenarioRequired(t, owner, analysisID))
	})

	t.Run("can be turned off at creation", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		analysisID := factory.CreateRiskAnalysis(owner, factory.Attrs{"scenarioRequired": false})

		assert.False(t, queryScenarioRequired(t, owner, analysisID))
	})

	t.Run("can be updated", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		analysisID := factory.CreateRiskAnalysis(owner)

		var result struct {
			UpdateRiskAnalysis struct {
				RiskAnalysis struct {
					ScenarioRequired bool `json:"scenarioRequired"`
				} `json:"riskAnalysis"`
			} `json:"updateRiskAnalysis"`
		}

		err := owner.Execute(`
			mutation($input: UpdateRiskAnalysisInput!) {
				updateRiskAnalysis(input: $input) {
					riskAnalysis { scenarioRequired }
				}
			}
		`, map[string]any{
			"input": map[string]any{
				"id":               analysisID,
				"scenarioRequired": false,
			},
		}, &result)
		require.NoError(t, err)
		assert.False(t, result.UpdateRiskAnalysis.RiskAnalysis.ScenarioRequired)
		assert.False(t, queryScenarioRequired(t, owner, analysisID))
	})

	t.Run("is copied by fork", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		analysisID := factory.CreateRiskAnalysis(owner, factory.Attrs{"scenarioRequired": false})

		var result forkRiskAnalysisResult

		err := owner.Execute(forkRiskAnalysisMutation, map[string]any{
			"input": map[string]any{
				"riskAnalysisId": analysisID,
				"name":           factory.SafeName("Forked Analysis"),
			},
		}, &result)
		require.NoError(t, err)

		forkedID := result.ForkRiskAnalysis.RiskAnalysisEdge.Node.ID
		assert.False(t, queryScenarioRequired(t, owner, forkedID))
	})
}

func TestTreatmentPlan_CreateWithoutScenario(t *testing.T) {
	t.Parallel()

	t.Run("when the analysis does not require one", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		riskID := factory.CreateRisk(owner)
		analysisID := factory.CreateRiskAnalysis(owner, factory.Attrs{"scenarioRequired": false})

		var result struct {
			CreateTreatmentPlan struct {
				TreatmentPlanEdge struct {
					Node struct {
						ID                string `json:"id"`
						InherentRiskScore int    `json:"inherentRiskScore"`
						Risk              struct {
							ID string `json:"id"`
						} `json:"risk"`
					} `json:"node"`
				} `json:"treatmentPlanEdge"`
			} `json:"createTreatmentPlan"`
		}

		err := owner.Execute(`
			mutation($input: CreateTreatmentPlanInput!) {
				createTreatmentPlan(input: $input) {
					treatmentPlanEdge {
						node {
							id
							inherentRiskScore
							risk { id }
						}
					}
				}
			}
		`, map[string]any{
			"input": map[string]any{
				"riskId":             riskID,
				"riskAnalysisId":     analysisID,
				"treatment":          "MITIGATED",
				"ownerId":            owner.GetProfileID().String(),
				"inherentLikelihood": 4,
				"inherentImpact":     5,
			},
		}, &result)
		require.NoError(t, err)

		node := result.CreateTreatmentPlan.TreatmentPlanEdge.Node
		assert.NotEmpty(t, node.ID)
		assert.Equal(t, riskID, node.Risk.ID)
		assert.Equal(t, 20, node.InherentRiskScore)
	})

	t.Run("still rejects a risk without scenario after the setting is turned back on", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		riskID := factory.CreateRisk(owner)
		analysisID := factory.CreateRiskAnalysis(owner, factory.Attrs{"scenarioRequired": false})

		_, err := owner.Do(`
			mutation($input: UpdateRiskAnalysisInput!) {
				updateRiskAnalysis(input: $input) { riskAnalysis { id } }
			}
		`, map[string]any{
			"input": map[string]any{
				"id":               analysisID,
				"scenarioRequired": true,
			},
		})
		require.NoError(t, err)

		_, err = owner.Do(`
			mutation($input: CreateTreatmentPlanInput!) {
				createTreatmentPlan(input: $input) {
					treatmentPlanEdge { node { id } }
				}
			}
		`, map[string]any{
			"input": map[string]any{
				"riskId":             riskID,
				"riskAnalysisId":     analysisID,
				"treatment":          "MITIGATED",
				"ownerId":            owner.GetProfileID().String(),
				"inherentLikelihood": 2,
				"inherentImpact":     2,
			},
		})
		testutil.RequireErrorCode(t, err, "INVALID", "risk must be linked to a scenario")
	})

	t.Run("lists every unplanned risk as eligible", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		plannedRiskID := factory.CreateRisk(owner)
		unplannedRiskID := factory.CreateRisk(owner)
		analysisID := factory.CreateRiskAnalysis(owner, factory.Attrs{"scenarioRequired": false})
		factory.CreateTreatmentPlan(owner, plannedRiskID, analysisID)

		var result struct {
			Node struct {
				ScenarioRisks struct {
					TotalCount int `json:"totalCount"`
					Edges      []struct {
						Node struct {
							ID string `json:"id"`
						} `json:"node"`
					} `json:"edges"`
				} `json:"scenarioRisks"`
			} `json:"node"`
		}

		err := owner.Execute(`
			query($id: ID!) {
				node(id: $id) {
					... on RiskAnalysis {
						scenarioRisks(first: 50) {
							totalCount
							edges { node { id } }
						}
					}
				}
			}
		`, map[string]any{"id": analysisID}, &result)
		require.NoError(t, err)

		ids := make([]string, 0, len(result.Node.ScenarioRisks.Edges))
		for _, edge := range result.Node.ScenarioRisks.Edges {
			ids = append(ids, edge.Node.ID)
		}

		assert.Equal(t, []string{unplannedRiskID}, ids)
		assert.Equal(t, 1, result.Node.ScenarioRisks.TotalCount)
	})

	t.Run("filters eligible risks by search query", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		name := factory.SafeName("Vendor outage")
		matchingRiskID := factory.CreateRisk(owner, factory.Attrs{"name": name})
		factory.CreateRisk(owner, factory.Attrs{"name": factory.SafeName("Phishing")})
		analysisID := factory.CreateRiskAnalysis(owner, factory.Attrs{"scenarioRequired": false})

		var result struct {
			Node struct {
				ScenarioRisks struct {
					TotalCount int `json:"totalCount"`
					Edges      []struct {
						Node struct {
							ID string `json:"id"`
						} `json:"node"`
					} `json:"edges"`
				} `json:"scenarioRisks"`
			} `json:"node"`
		}

		err := owner.Execute(`
			query($id: ID!, $filter: RiskFilter) {
				node(id: $id) {
					... on RiskAnalysis {
						scenarioRisks(first: 50, filter: $filter) {
							totalCount
							edges { node { id } }
						}
					}
				}
			}
		`, map[string]any{
			"id":     analysisID,
			"filter": map[string]any{"query": name},
		}, &result)
		require.NoError(t, err)
		require.Len(t, result.Node.ScenarioRisks.Edges, 1)
		assert.Equal(t, matchingRiskID, result.Node.ScenarioRisks.Edges[0].Node.ID)
		assert.Equal(t, 1, result.Node.ScenarioRisks.TotalCount)
	})

	// Both risks have no owner, as the API does not set one on a risk, so they
	// tie on the owner name: this checks that the second page loads past the tie.
	t.Run("pages eligible risks when ordering by owner name", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		firstRiskID := factory.CreateRisk(owner)
		secondRiskID := factory.CreateRisk(owner)
		analysisID := factory.CreateRiskAnalysis(owner, factory.Attrs{"scenarioRequired": false})

		const query = `
			query($id: ID!, $after: CursorKey) {
				node(id: $id) {
					... on RiskAnalysis {
						scenarioRisks(
							first: 1
							after: $after
							orderBy: { field: OWNER_FULL_NAME, direction: ASC }
						) {
							edges { node { id } }
							pageInfo {
								hasNextPage
								endCursor
							}
						}
					}
				}
			}
		`

		type scenarioRisksPage struct {
			Node struct {
				ScenarioRisks struct {
					Edges []struct {
						Node struct {
							ID string `json:"id"`
						} `json:"node"`
					} `json:"edges"`
					PageInfo struct {
						HasNextPage bool    `json:"hasNextPage"`
						EndCursor   *string `json:"endCursor"`
					} `json:"pageInfo"`
				} `json:"scenarioRisks"`
			} `json:"node"`
		}

		var firstPage scenarioRisksPage

		err := owner.Execute(query, map[string]any{"id": analysisID}, &firstPage)
		require.NoError(t, err)
		require.Len(t, firstPage.Node.ScenarioRisks.Edges, 1)
		require.True(t, firstPage.Node.ScenarioRisks.PageInfo.HasNextPage)
		require.NotNil(t, firstPage.Node.ScenarioRisks.PageInfo.EndCursor)

		var secondPage scenarioRisksPage

		err = owner.Execute(query, map[string]any{
			"id":    analysisID,
			"after": *firstPage.Node.ScenarioRisks.PageInfo.EndCursor,
		}, &secondPage)
		require.NoError(t, err)
		require.Len(t, secondPage.Node.ScenarioRisks.Edges, 1)
		assert.False(t, secondPage.Node.ScenarioRisks.PageInfo.HasNextPage)

		assert.ElementsMatch(
			t,
			[]string{firstRiskID, secondRiskID},
			[]string{
				firstPage.Node.ScenarioRisks.Edges[0].Node.ID,
				secondPage.Node.ScenarioRisks.Edges[0].Node.ID,
			},
		)
	})
}
