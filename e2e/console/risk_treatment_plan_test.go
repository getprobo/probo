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

func TestRiskTreatmentPlan_Create(t *testing.T) {
	t.Parallel()

	t.Run("with required fields", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		riskID := factory.CreateRisk(owner)
		analysisID := factory.CreateRiskAnalysis(owner)
		factory.LinkRiskToAnalysis(owner, riskID, analysisID)

		var result struct {
			CreateRiskTreatmentPlan struct {
				RiskTreatmentPlanEdge struct {
					Node struct {
						ID                 string `json:"id"`
						Treatment          string `json:"treatment"`
						InherentLikelihood int    `json:"inherentLikelihood"`
						InherentImpact     int    `json:"inherentImpact"`
						InherentRiskScore  int    `json:"inherentRiskScore"`
						ResidualLikelihood int    `json:"residualLikelihood"`
						ResidualImpact     int    `json:"residualImpact"`
						ResidualRiskScore  int    `json:"residualRiskScore"`
					} `json:"node"`
				} `json:"riskTreatmentPlanEdge"`
			} `json:"createRiskTreatmentPlan"`
		}

		err := owner.Execute(`
			mutation($input: CreateRiskTreatmentPlanInput!) {
				createRiskTreatmentPlan(input: $input) {
					riskTreatmentPlanEdge {
						node {
							id
							treatment
							inherentLikelihood
							inherentImpact
							inherentRiskScore
							residualLikelihood
							residualImpact
							residualRiskScore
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
				"inherentLikelihood": 3,
				"inherentImpact":     4,
			},
		}, &result)

		require.NoError(t, err)

		node := result.CreateRiskTreatmentPlan.RiskTreatmentPlanEdge.Node
		assert.NotEmpty(t, node.ID)
		assert.Equal(t, "MITIGATED", node.Treatment)
		assert.Equal(t, 3, node.InherentLikelihood)
		assert.Equal(t, 4, node.InherentImpact)
		assert.Equal(t, 12, node.InherentRiskScore)
		assert.Equal(t, 3, node.ResidualLikelihood)
		assert.Equal(t, 4, node.ResidualImpact)
		assert.Equal(t, 12, node.ResidualRiskScore)
	})

	t.Run("with owner and residual scores", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		riskID := factory.CreateRisk(owner)
		analysisID := factory.CreateRiskAnalysis(owner)
		factory.LinkRiskToAnalysis(owner, riskID, analysisID)
		profileID := owner.GetProfileID().String()

		var result struct {
			CreateRiskTreatmentPlan struct {
				RiskTreatmentPlanEdge struct {
					Node struct {
						ID                 string `json:"id"`
						ResidualLikelihood int    `json:"residualLikelihood"`
						ResidualImpact     int    `json:"residualImpact"`
						ResidualRiskScore  int    `json:"residualRiskScore"`
						Owner              struct {
							ID string `json:"id"`
						} `json:"owner"`
					} `json:"node"`
				} `json:"riskTreatmentPlanEdge"`
			} `json:"createRiskTreatmentPlan"`
		}

		err := owner.Execute(`
			mutation($input: CreateRiskTreatmentPlanInput!) {
				createRiskTreatmentPlan(input: $input) {
					riskTreatmentPlanEdge {
						node {
							id
							residualLikelihood
							residualImpact
							residualRiskScore
							owner { id }
						}
					}
				}
			}
		`, map[string]any{
			"input": map[string]any{
				"riskId":             riskID,
				"riskAnalysisId":     analysisID,
				"treatment":          "MITIGATED",
				"ownerId":            profileID,
				"inherentLikelihood": 4,
				"inherentImpact":     4,
				"residualLikelihood": 2,
				"residualImpact":     3,
			},
		}, &result)

		require.NoError(t, err)

		node := result.CreateRiskTreatmentPlan.RiskTreatmentPlanEdge.Node
		assert.Equal(t, profileID, node.Owner.ID)
		assert.Equal(t, 2, node.ResidualLikelihood)
		assert.Equal(t, 3, node.ResidualImpact)
		assert.Equal(t, 6, node.ResidualRiskScore)
	})

	t.Run("rejects unpaired residual score", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		riskID := factory.CreateRisk(owner)
		analysisID := factory.CreateRiskAnalysis(owner)

		_, err := owner.Do(`
			mutation($input: CreateRiskTreatmentPlanInput!) {
				createRiskTreatmentPlan(input: $input) {
					riskTreatmentPlanEdge { node { id } }
				}
			}
		`, map[string]any{
			"input": map[string]any{
				"riskId":             riskID,
				"riskAnalysisId":     analysisID,
				"treatment":          "MITIGATED",
				"ownerId":            owner.GetProfileID().String(),
				"inherentLikelihood": 3,
				"inherentImpact":     3,
				"residualLikelihood": 1,
			},
		})
		testutil.RequireErrorCode(t, err, "INVALID", "residual fields must be set together")
	})

	t.Run("rejects risk not linked to a scenario", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		riskID := factory.CreateRisk(owner)
		analysisID := factory.CreateRiskAnalysis(owner)

		_, err := owner.Do(`
			mutation($input: CreateRiskTreatmentPlanInput!) {
				createRiskTreatmentPlan(input: $input) {
					riskTreatmentPlanEdge { node { id } }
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

	t.Run("rejects duplicate risk and analysis", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		riskID := factory.CreateRisk(owner)
		analysisID := factory.CreateRiskAnalysis(owner)
		factory.LinkRiskToAnalysis(owner, riskID, analysisID)
		factory.CreateRiskTreatmentPlan(owner, riskID, analysisID)

		_, err := owner.Do(`
			mutation($input: CreateRiskTreatmentPlanInput!) {
				createRiskTreatmentPlan(input: $input) {
					riskTreatmentPlanEdge { node { id } }
				}
			}
		`, map[string]any{
			"input": map[string]any{
				"riskId":             riskID,
				"riskAnalysisId":     analysisID,
				"treatment":          "AVOIDED",
				"ownerId":            owner.GetProfileID().String(),
				"inherentLikelihood": 2,
				"inherentImpact":     2,
			},
		})
		testutil.RequireConflictError(t, err, "duplicate risk treatment plan for risk and analysis")
	})

	t.Run("rejects scores outside analysis matrix", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		riskID := factory.CreateRisk(owner)
		analysisID := factory.CreateRiskAnalysis(owner, factory.Attrs{"matrixRows": 3, "matrixCols": 3})
		factory.LinkRiskToAnalysis(owner, riskID, analysisID)

		_, err := owner.Do(`
			mutation($input: CreateRiskTreatmentPlanInput!) {
				createRiskTreatmentPlan(input: $input) {
					riskTreatmentPlanEdge { node { id } }
				}
			}
		`, map[string]any{
			"input": map[string]any{
				"riskId":             riskID,
				"riskAnalysisId":     analysisID,
				"treatment":          "MITIGATED",
				"ownerId":            owner.GetProfileID().String(),
				"inherentLikelihood": 4,
				"inherentImpact":     2,
			},
		})
		testutil.RequireErrorCode(t, err, "INVALID", "score exceeds analysis matrix")
	})

	t.Run("rejects accepted residual that differs from inherent", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		riskID := factory.CreateRisk(owner)
		analysisID := factory.CreateRiskAnalysis(owner)
		factory.LinkRiskToAnalysis(owner, riskID, analysisID)

		_, err := owner.Do(`
			mutation($input: CreateRiskTreatmentPlanInput!) {
				createRiskTreatmentPlan(input: $input) {
					riskTreatmentPlanEdge { node { id } }
				}
			}
		`, map[string]any{
			"input": map[string]any{
				"riskId":             riskID,
				"riskAnalysisId":     analysisID,
				"treatment":          "ACCEPTED",
				"ownerId":            owner.GetProfileID().String(),
				"inherentLikelihood": 4,
				"inherentImpact":     4,
				"residualLikelihood": 1,
				"residualImpact":     2,
			},
		})
		testutil.RequireErrorCode(t, err, "INVALID", "accepted residual must match inherent")
	})
}

func TestRiskTreatmentPlan_Update(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	riskID := factory.CreateRisk(owner)
	analysisID := factory.CreateRiskAnalysis(owner)
	factory.LinkRiskToAnalysis(owner, riskID, analysisID)
	tpID := factory.CreateRiskTreatmentPlan(owner, riskID, analysisID)

	var result struct {
		UpdateRiskTreatmentPlan struct {
			RiskTreatmentPlan struct {
				ID        string `json:"id"`
				Treatment string `json:"treatment"`
			} `json:"riskTreatmentPlan"`
		} `json:"updateRiskTreatmentPlan"`
	}

	err := owner.Execute(`
		mutation($input: UpdateRiskTreatmentPlanInput!) {
			updateRiskTreatmentPlan(input: $input) {
				riskTreatmentPlan { id treatment }
			}
		}
	`, map[string]any{
		"input": map[string]any{
			"id":        tpID,
			"treatment": "TRANSFERRED",
		},
	}, &result)
	require.NoError(t, err)
	assert.Equal(t, "TRANSFERRED", result.UpdateRiskTreatmentPlan.RiskTreatmentPlan.Treatment)

	var ownerResult struct {
		UpdateRiskTreatmentPlan struct {
			RiskTreatmentPlan struct {
				Owner struct {
					ID string `json:"id"`
				} `json:"owner"`
			} `json:"riskTreatmentPlan"`
		} `json:"updateRiskTreatmentPlan"`
	}

	err = owner.Execute(`
		mutation($input: UpdateRiskTreatmentPlanInput!) {
			updateRiskTreatmentPlan(input: $input) {
				riskTreatmentPlan { owner { id } }
			}
		}
	`, map[string]any{
		"input": map[string]any{
			"id":      tpID,
			"ownerId": owner.GetProfileID().String(),
		},
	}, &ownerResult)
	require.NoError(t, err)
	assert.Equal(t, owner.GetProfileID().String(), ownerResult.UpdateRiskTreatmentPlan.RiskTreatmentPlan.Owner.ID)

	var clearResult struct {
		UpdateRiskTreatmentPlan struct {
			RiskTreatmentPlan struct {
				Owner *struct {
					ID string `json:"id"`
				} `json:"owner"`
			} `json:"riskTreatmentPlan"`
		} `json:"updateRiskTreatmentPlan"`
	}

	err = owner.Execute(`
		mutation($input: UpdateRiskTreatmentPlanInput!) {
			updateRiskTreatmentPlan(input: $input) {
				riskTreatmentPlan { owner { id } }
			}
		}
	`, map[string]any{
		"input": map[string]any{
			"id":      tpID,
			"ownerId": nil,
		},
	}, &clearResult)
	testutil.RequireErrorCode(t, err, "INVALID", "cannot clear risk treatment plan owner")
}

func TestRiskTreatmentPlan_Update_AcceptedRejectsMismatchedResidual(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	riskID := factory.CreateRisk(owner)
	analysisID := factory.CreateRiskAnalysis(owner)
	factory.LinkRiskToAnalysis(owner, riskID, analysisID)
	tpID := factory.CreateRiskTreatmentPlan(owner, riskID, analysisID, factory.Attrs{
		"inherentLikelihood": 4,
		"inherentImpact":     4,
		"residualLikelihood": 1,
		"residualImpact":     2,
	})

	_, err := owner.Do(`
		mutation($input: UpdateRiskTreatmentPlanInput!) {
			updateRiskTreatmentPlan(input: $input) {
				riskTreatmentPlan { id }
			}
		}
	`, map[string]any{
		"input": map[string]any{
			"id":        tpID,
			"treatment": "ACCEPTED",
		},
	})
	testutil.RequireErrorCode(t, err, "INVALID", "accepted residual must match inherent")
}

func TestRiskTreatmentPlan_Delete(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	riskID := factory.CreateRisk(owner)
	analysisID := factory.CreateRiskAnalysis(owner)
	factory.LinkRiskToAnalysis(owner, riskID, analysisID)
	tpID := factory.CreateRiskTreatmentPlan(owner, riskID, analysisID)

	var result struct {
		DeleteRiskTreatmentPlan struct {
			DeletedRiskTreatmentPlanID string `json:"deletedRiskTreatmentPlanId"`
		} `json:"deleteRiskTreatmentPlan"`
	}

	err := owner.Execute(`
		mutation($input: DeleteRiskTreatmentPlanInput!) {
			deleteRiskTreatmentPlan(input: $input) {
				deletedRiskTreatmentPlanId
			}
		}
	`, map[string]any{
		"input": map[string]any{"riskTreatmentPlanId": tpID},
	}, &result)
	require.NoError(t, err)
	assert.Equal(t, tpID, result.DeleteRiskTreatmentPlan.DeletedRiskTreatmentPlanID)
}

func TestRiskTreatmentPlan_List(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	riskID := factory.CreateRisk(owner)
	analysisID := factory.CreateRiskAnalysis(owner)
	factory.LinkRiskToAnalysis(owner, riskID, analysisID)
	tpID := factory.CreateRiskTreatmentPlan(owner, riskID, analysisID)

	var result struct {
		Node struct {
			RiskTreatmentPlans struct {
				TotalCount int `json:"totalCount"`
				Edges      []struct {
					Node struct {
						ID string `json:"id"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"riskTreatmentPlans"`
		} `json:"node"`
	}

	err := owner.Execute(`
		query($id: ID!) {
			node(id: $id) {
				... on Organization {
					riskTreatmentPlans(first: 10) {
						totalCount
						edges { node { id } }
					}
				}
			}
		}
	`, map[string]any{"id": owner.GetOrganizationID().String()}, &result)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, result.Node.RiskTreatmentPlans.TotalCount, 1)

	found := false

	for _, edge := range result.Node.RiskTreatmentPlans.Edges {
		if edge.Node.ID == tpID {
			found = true
			break
		}
	}

	assert.True(t, found)

	t.Run("on risk", func(t *testing.T) {
		var riskResult struct {
			Node struct {
				RiskTreatmentPlans struct {
					TotalCount int `json:"totalCount"`
					Edges      []struct {
						Node struct {
							ID string `json:"id"`
						} `json:"node"`
					} `json:"edges"`
				} `json:"riskTreatmentPlans"`
			} `json:"node"`
		}

		err := owner.Execute(`
			query($id: ID!) {
				node(id: $id) {
					... on Risk {
						riskTreatmentPlans(first: 10) {
							totalCount
							edges { node { id } }
						}
					}
				}
			}
		`, map[string]any{"id": riskID}, &riskResult)
		require.NoError(t, err)
		assert.Equal(t, 1, riskResult.Node.RiskTreatmentPlans.TotalCount)
		require.Len(t, riskResult.Node.RiskTreatmentPlans.Edges, 1)
		assert.Equal(t, tpID, riskResult.Node.RiskTreatmentPlans.Edges[0].Node.ID)
	})

	t.Run("on risk analysis", func(t *testing.T) {
		var analysisResult struct {
			Node struct {
				RiskTreatmentPlans struct {
					TotalCount int `json:"totalCount"`
					Edges      []struct {
						Node struct {
							ID string `json:"id"`
						} `json:"node"`
					} `json:"edges"`
				} `json:"riskTreatmentPlans"`
			} `json:"node"`
		}

		err := owner.Execute(`
			query($id: ID!) {
				node(id: $id) {
					... on RiskAnalysis {
						riskTreatmentPlans(first: 10) {
							totalCount
							edges { node { id } }
						}
					}
				}
			}
		`, map[string]any{"id": analysisID}, &analysisResult)
		require.NoError(t, err)
		assert.Equal(t, 1, analysisResult.Node.RiskTreatmentPlans.TotalCount)
		require.Len(t, analysisResult.Node.RiskTreatmentPlans.Edges, 1)
		assert.Equal(t, tpID, analysisResult.Node.RiskTreatmentPlans.Edges[0].Node.ID)
	})

	t.Run("scenario risks exclude planned", func(t *testing.T) {
		plannedRiskID := factory.CreateRisk(owner)
		unplannedRiskID := factory.CreateRisk(owner)
		analysisID := factory.CreateRiskAnalysis(owner)
		factory.LinkRiskToAnalysis(owner, plannedRiskID, analysisID)
		factory.LinkRiskToAnalysis(owner, unplannedRiskID, analysisID)
		factory.CreateRiskTreatmentPlan(owner, plannedRiskID, analysisID)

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
		assert.Equal(t, 1, result.Node.ScenarioRisks.TotalCount)
		require.Len(t, result.Node.ScenarioRisks.Edges, 1)
		assert.Equal(t, unplannedRiskID, result.Node.ScenarioRisks.Edges[0].Node.ID)
	})

	t.Run("scenario risks filter by query", func(t *testing.T) {
		matchedRiskID := factory.CreateRisk(owner, factory.Attrs{"name": "FilterableScenarioRiskAlpha"})
		otherRiskID := factory.CreateRisk(owner, factory.Attrs{"name": "UnrelatedScenarioRiskBeta"})
		analysisID := factory.CreateRiskAnalysis(owner)
		factory.LinkRiskToAnalysis(owner, matchedRiskID, analysisID)
		factory.LinkRiskToAnalysis(owner, otherRiskID, analysisID)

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
			"filter": map[string]any{"query": "FilterableScenarioRiskAlpha"},
		}, &result)
		require.NoError(t, err)
		assert.Equal(t, 1, result.Node.ScenarioRisks.TotalCount)
		require.Len(t, result.Node.ScenarioRisks.Edges, 1)
		assert.Equal(t, matchedRiskID, result.Node.ScenarioRisks.Edges[0].Node.ID)
	})
}

func TestRiskTreatmentPlan_LinkInternalControl(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	riskID := factory.CreateRisk(owner)
	analysisID := factory.CreateRiskAnalysis(owner)
	factory.LinkRiskToAnalysis(owner, riskID, analysisID)
	tpID := factory.CreateRiskTreatmentPlan(owner, riskID, analysisID)
	internalControlID := factory.CreateInternalControl(owner, factory.Attrs{"name": "Access reviews"})

	factory.LinkRiskTreatmentPlanInternalControl(owner, tpID, internalControlID)

	var listResult struct {
		Node struct {
			InternalControls struct {
				TotalCount int `json:"totalCount"`
				Edges      []struct {
					Node struct {
						ID string `json:"id"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"internalControls"`
		} `json:"node"`
	}

	err := owner.Execute(`
		query($id: ID!) {
			node(id: $id) {
				... on RiskTreatmentPlan {
					internalControls(first: 10) {
						totalCount
						edges { node { id } }
					}
				}
			}
		}
	`, map[string]any{"id": tpID}, &listResult)
	require.NoError(t, err)
	assert.Equal(t, 1, listResult.Node.InternalControls.TotalCount)
	require.Len(t, listResult.Node.InternalControls.Edges, 1)
	assert.Equal(t, internalControlID, listResult.Node.InternalControls.Edges[0].Node.ID)
}

func TestRiskTreatmentPlan_NetFromInternalControlProgress(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	riskID := factory.CreateRisk(owner)
	analysisID := factory.CreateRiskAnalysis(owner)
	factory.LinkRiskToAnalysis(owner, riskID, analysisID)
	tpID := factory.CreateRiskTreatmentPlan(owner, riskID, analysisID, factory.Attrs{
		"treatment":          "MITIGATED",
		"inherentLikelihood": 4,
		"inherentImpact":     4,
		"residualLikelihood": 1,
		"residualImpact":     2,
	})

	assertRiskTreatmentPlanNet(t, owner, tpID, 4, 4, 16)

	internalControlIDs := []string{
		factory.CreateInternalControl(owner, factory.Attrs{"name": "First mitigation internal control"}),
		factory.CreateInternalControl(owner, factory.Attrs{"name": "Second mitigation internal control"}),
	}
	factory.LinkRiskTreatmentPlanInternalControl(owner, tpID, internalControlIDs[0])
	factory.LinkRiskTreatmentPlanInternalControl(owner, tpID, internalControlIDs[1])

	assertRiskTreatmentPlanNet(t, owner, tpID, 4, 4, 16)

	updateInternalControlState(t, owner, internalControlIDs[0], "IN_PROGRESS")
	assertRiskTreatmentPlanNet(t, owner, tpID, 4, 4, 16)

	updateInternalControlState(t, owner, internalControlIDs[0], "IMPLEMENTED")
	assertRiskTreatmentPlanNet(t, owner, tpID, 4, 4, 16)

	updateInternalControlState(t, owner, internalControlIDs[1], "IMPLEMENTED")
	assertRiskTreatmentPlanNet(t, owner, tpID, 1, 2, 2)
}

func TestRiskTreatmentPlan_AcceptedEmptyNet(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	riskID := factory.CreateRisk(owner)
	analysisID := factory.CreateRiskAnalysis(owner)
	factory.LinkRiskToAnalysis(owner, riskID, analysisID)
	tpID := factory.CreateRiskTreatmentPlan(owner, riskID, analysisID, factory.Attrs{
		"treatment":          "ACCEPTED",
		"inherentLikelihood": 4,
		"inherentImpact":     4,
		"residualLikelihood": 4,
		"residualImpact":     4,
	})

	assertRiskTreatmentPlanNet(t, owner, tpID, 4, 4, 16)
}

func TestRiskTreatmentPlan_AcceptedRejectsInternalControlLink(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	riskID := factory.CreateRisk(owner)
	analysisID := factory.CreateRiskAnalysis(owner)
	factory.LinkRiskToAnalysis(owner, riskID, analysisID)
	tpID := factory.CreateRiskTreatmentPlan(owner, riskID, analysisID, factory.Attrs{
		"treatment": "ACCEPTED",
	})
	internalControlID := factory.CreateInternalControl(owner)

	_, err := owner.Do(`
		mutation($input: CreateRiskTreatmentPlanInternalControlMappingInput!) {
			createRiskTreatmentPlanInternalControlMapping(input: $input) {
				internalControlEdge { node { id } }
			}
		}
	`, map[string]any{
		"input": map[string]any{
			"riskTreatmentPlanId": tpID,
			"internalControlId":   internalControlID,
		},
	})
	testutil.RequireErrorCode(t, err, "INVALID", "accepted risk treatment plan cannot link internal controls")
}

type riskTreatmentPlanNet struct {
	NetLikelihood int `json:"netLikelihood"`
	NetImpact     int `json:"netImpact"`
	NetRiskScore  int `json:"netRiskScore"`
}

func assertRiskTreatmentPlanNet(
	t *testing.T,
	owner *testutil.Client,
	tpID string,
	likelihood, impact, score int,
) {
	t.Helper()

	var result struct {
		Node riskTreatmentPlanNet `json:"node"`
	}

	err := owner.Execute(`
		query($id: ID!) {
			node(id: $id) {
				... on RiskTreatmentPlan {
					netLikelihood
					netImpact
					netRiskScore
				}
			}
		}
	`, map[string]any{"id": tpID}, &result)
	require.NoError(t, err)
	assert.Equal(t, likelihood, result.Node.NetLikelihood)
	assert.Equal(t, impact, result.Node.NetImpact)
	assert.Equal(t, score, result.Node.NetRiskScore)
}

func updateInternalControlState(t *testing.T, owner *testutil.Client, internalControlID, state string) {
	t.Helper()

	var result struct {
		UpdateInternalControl struct {
			InternalControl struct {
				ID    string `json:"id"`
				State string `json:"state"`
			} `json:"internalControl"`
		} `json:"updateInternalControl"`
	}

	err := owner.Execute(`
		mutation($input: UpdateInternalControlInput!) {
			updateInternalControl(input: $input) {
				internalControl { id state }
			}
		}
	`, map[string]any{
		"input": map[string]any{
			"id":    internalControlID,
			"state": state,
		},
	}, &result)
	require.NoError(t, err)
	assert.Equal(t, state, result.UpdateInternalControl.InternalControl.State)
}

func TestRiskTreatmentPlan_FilterByMatrixCell(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	highRiskID := factory.CreateRisk(owner)
	lowRiskID := factory.CreateRisk(owner)
	analysisID := factory.CreateRiskAnalysis(owner)
	factory.LinkRiskToAnalysis(owner, highRiskID, analysisID)
	factory.LinkRiskToAnalysis(owner, lowRiskID, analysisID)

	highPlanID := factory.CreateRiskTreatmentPlan(owner, highRiskID, analysisID, factory.Attrs{
		"treatment":          "MITIGATED",
		"inherentLikelihood": 4,
		"inherentImpact":     4,
		"residualLikelihood": 1,
		"residualImpact":     2,
	})
	lowPlanID := factory.CreateRiskTreatmentPlan(owner, lowRiskID, analysisID, factory.Attrs{
		"treatment":          "MITIGATED",
		"inherentLikelihood": 2,
		"inherentImpact":     3,
		"residualLikelihood": 2,
		"residualImpact":     3,
	})

	assertFilteredPlanIDs(t, owner, analysisID, "INHERENT", 4, 4, highPlanID)
	assertFilteredPlanIDs(t, owner, analysisID, "RESIDUAL", 1, 2, highPlanID)
	assertFilteredPlanIDs(t, owner, analysisID, "NET", 4, 4, highPlanID)
	assertFilteredPlanIDs(t, owner, analysisID, "INHERENT", 2, 3, lowPlanID)
	assertFilteredPlanIDs(t, owner, analysisID, "NET", 1, 2)

	internalControlID := factory.CreateInternalControl(owner, factory.Attrs{"name": "Close residual gap"})
	factory.LinkRiskTreatmentPlanInternalControl(owner, highPlanID, internalControlID)
	updateInternalControlState(t, owner, internalControlID, "IMPLEMENTED")

	assertFilteredPlanIDs(t, owner, analysisID, "NET", 1, 2, highPlanID)
	assertFilteredPlanIDs(t, owner, analysisID, "NET", 4, 4)
	assertFilteredPlanIDs(t, owner, analysisID, "INHERENT", 4, 4, highPlanID)

	openInternalControlID := factory.CreateInternalControl(owner, factory.Attrs{"name": "Still in progress"})
	factory.LinkRiskTreatmentPlanInternalControl(owner, highPlanID, openInternalControlID)

	assertFilteredPlanIDs(t, owner, analysisID, "NET", 4, 4, highPlanID)
	assertFilteredPlanIDs(t, owner, analysisID, "NET", 1, 2)
}

func TestRiskTreatmentPlan_RejectIncompleteFilter(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	analysisID := factory.CreateRiskAnalysis(owner)

	query := `
		query($id: ID!, $filter: RiskTreatmentPlanFilter) {
			node(id: $id) {
				... on RiskAnalysis {
					riskTreatmentPlans(first: 50, filter: $filter) {
						totalCount
					}
				}
			}
		}
	`

	_, err := owner.Do(query, map[string]any{
		"id": analysisID,
		"filter": map[string]any{
			"scoreType": "NET",
		},
	})
	testutil.RequireErrorCode(t, err, "INVALID")

	_, err = owner.Do(query, map[string]any{
		"id": analysisID,
		"filter": map[string]any{
			"scoreType":  "INHERENT",
			"likelihood": 4,
		},
	})
	testutil.RequireErrorCode(t, err, "INVALID")

	var emptyResult struct {
		Node struct {
			RiskTreatmentPlans struct {
				TotalCount int `json:"totalCount"`
			} `json:"riskTreatmentPlans"`
		} `json:"node"`
	}

	err = owner.Execute(query, map[string]any{
		"id":     analysisID,
		"filter": map[string]any{},
	}, &emptyResult)
	require.NoError(t, err)
	assert.Equal(t, 0, emptyResult.Node.RiskTreatmentPlans.TotalCount)
}

func TestRiskTreatmentPlan_OrderByCategory(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	zetaRiskID := factory.CreateRisk(owner, factory.Attrs{"category": "ZETA"})
	alphaRiskID := factory.CreateRisk(owner, factory.Attrs{"category": "ALPHA"})
	analysisID := factory.CreateRiskAnalysis(owner)
	factory.LinkRiskToAnalysis(owner, zetaRiskID, analysisID)
	factory.LinkRiskToAnalysis(owner, alphaRiskID, analysisID)

	zetaPlanID := factory.CreateRiskTreatmentPlan(owner, zetaRiskID, analysisID)
	alphaPlanID := factory.CreateRiskTreatmentPlan(owner, alphaRiskID, analysisID)

	var result struct {
		Node struct {
			RiskTreatmentPlans struct {
				Edges []struct {
					Node struct {
						ID string `json:"id"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"riskTreatmentPlans"`
		} `json:"node"`
	}

	err := owner.Execute(`
		query($id: ID!) {
			node(id: $id) {
				... on RiskAnalysis {
					riskTreatmentPlans(first: 50, orderBy: { field: CATEGORY, direction: ASC }) {
						edges { node { id } }
					}
				}
			}
		}
	`, map[string]any{"id": analysisID}, &result)
	require.NoError(t, err)
	require.Len(t, result.Node.RiskTreatmentPlans.Edges, 2)
	assert.Equal(t, alphaPlanID, result.Node.RiskTreatmentPlans.Edges[0].Node.ID)
	assert.Equal(t, zetaPlanID, result.Node.RiskTreatmentPlans.Edges[1].Node.ID)
}

func TestRiskTreatmentPlan_MatrixCounts(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	highRiskID := factory.CreateRisk(owner)
	lowRiskID := factory.CreateRisk(owner)
	analysisID := factory.CreateRiskAnalysis(owner)
	factory.LinkRiskToAnalysis(owner, highRiskID, analysisID)
	factory.LinkRiskToAnalysis(owner, lowRiskID, analysisID)

	highPlanID := factory.CreateRiskTreatmentPlan(owner, highRiskID, analysisID, factory.Attrs{
		"treatment":          "MITIGATED",
		"inherentLikelihood": 4,
		"inherentImpact":     4,
		"residualLikelihood": 1,
		"residualImpact":     2,
	})
	factory.CreateRiskTreatmentPlan(owner, lowRiskID, analysisID, factory.Attrs{
		"treatment":          "MITIGATED",
		"inherentLikelihood": 2,
		"inherentImpact":     3,
		"residualLikelihood": 2,
		"residualImpact":     3,
	})

	counts := queryMatrixCells(t, owner, analysisID)
	assert.Equal(t, 1, matrixCellCount(counts, "INHERENT", 4, 4))
	assert.Equal(t, 1, matrixCellCount(counts, "INHERENT", 2, 3))
	assert.Equal(t, 1, matrixCellCount(counts, "RESIDUAL", 1, 2))
	assert.Equal(t, 1, matrixCellCount(counts, "RESIDUAL", 2, 3))
	assert.Equal(t, 1, matrixCellCount(counts, "NET", 4, 4))
	assert.Equal(t, 1, matrixCellCount(counts, "NET", 2, 3))
	assert.Equal(t, 0, matrixCellCount(counts, "NET", 1, 2))

	internalControlID := factory.CreateInternalControl(owner, factory.Attrs{"name": "Finish mitigation"})
	factory.LinkRiskTreatmentPlanInternalControl(owner, highPlanID, internalControlID)
	updateInternalControlState(t, owner, internalControlID, "IMPLEMENTED")

	counts = queryMatrixCells(t, owner, analysisID)
	assert.Equal(t, 1, matrixCellCount(counts, "INHERENT", 4, 4))
	assert.Equal(t, 1, matrixCellCount(counts, "RESIDUAL", 1, 2))
	assert.Equal(t, 1, matrixCellCount(counts, "NET", 1, 2))
	assert.Equal(t, 1, matrixCellCount(counts, "NET", 2, 3))
	assert.Equal(t, 0, matrixCellCount(counts, "NET", 4, 4))

	openInternalControlID := factory.CreateInternalControl(owner, factory.Attrs{"name": "Still in progress"})
	factory.LinkRiskTreatmentPlanInternalControl(owner, highPlanID, openInternalControlID)

	counts = queryMatrixCells(t, owner, analysisID)
	assert.Equal(t, 1, matrixCellCount(counts, "INHERENT", 4, 4))
	assert.Equal(t, 1, matrixCellCount(counts, "RESIDUAL", 1, 2))
	assert.Equal(t, 1, matrixCellCount(counts, "NET", 4, 4))
	assert.Equal(t, 1, matrixCellCount(counts, "NET", 2, 3))
	assert.Equal(t, 0, matrixCellCount(counts, "NET", 1, 2))
}

type matrixCellCountRow struct {
	Type       string `json:"type"`
	Likelihood int    `json:"likelihood"`
	Impact     int    `json:"impact"`
	Count      int    `json:"count"`
}

func queryMatrixCells(
	t *testing.T,
	owner *testutil.Client,
	analysisID string,
) []matrixCellCountRow {
	t.Helper()

	var result struct {
		Node struct {
			MatrixCells []matrixCellCountRow `json:"matrixCells"`
		} `json:"node"`
	}

	err := owner.Execute(`
		query($id: ID!) {
			node(id: $id) {
				... on RiskAnalysis {
					matrixCells {
						type
						likelihood
						impact
						count
					}
				}
			}
		}
	`, map[string]any{"id": analysisID}, &result)
	require.NoError(t, err)

	return result.Node.MatrixCells
}

func matrixCellCount(
	counts []matrixCellCountRow,
	scoreType string,
	likelihood, impact int,
) int {
	for _, cell := range counts {
		if cell.Type == scoreType && cell.Likelihood == likelihood && cell.Impact == impact {
			return cell.Count
		}
	}

	return 0
}

func assertFilteredPlanIDs(
	t *testing.T,
	owner *testutil.Client,
	analysisID, scoreType string,
	likelihood, impact int,
	wantIDs ...string,
) {
	t.Helper()

	var result struct {
		Node struct {
			RiskTreatmentPlans struct {
				TotalCount int `json:"totalCount"`
				Edges      []struct {
					Node struct {
						ID string `json:"id"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"riskTreatmentPlans"`
		} `json:"node"`
	}

	err := owner.Execute(`
		query($id: ID!, $filter: RiskTreatmentPlanFilter) {
			node(id: $id) {
				... on RiskAnalysis {
					riskTreatmentPlans(first: 50, filter: $filter) {
						totalCount
						edges { node { id } }
					}
				}
			}
		}
	`, map[string]any{
		"id": analysisID,
		"filter": map[string]any{
			"scoreType":  scoreType,
			"likelihood": likelihood,
			"impact":     impact,
		},
	}, &result)
	require.NoError(t, err)
	assert.Equal(t, len(wantIDs), result.Node.RiskTreatmentPlans.TotalCount)

	gotIDs := make([]string, 0, len(result.Node.RiskTreatmentPlans.Edges))
	for _, edge := range result.Node.RiskTreatmentPlans.Edges {
		gotIDs = append(gotIDs, edge.Node.ID)
	}

	assert.ElementsMatch(t, wantIDs, gotIDs)
}
