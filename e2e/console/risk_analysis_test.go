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
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

func TestRiskAnalysis_Create(t *testing.T) {
	t.Parallel()

	t.Run("with required fields", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)

		var result struct {
			CreateRiskAnalysis struct {
				RiskAnalysisEdge struct {
					Node struct {
						ID         string `json:"id"`
						Name       string `json:"name"`
						MatrixSize struct {
							Rows int `json:"rows"`
							Cols int `json:"cols"`
						} `json:"matrixSize"`
						ScoreLevels []struct {
							Level    string `json:"level"`
							MinScore int    `json:"minScore"`
						} `json:"scoreLevels"`
					} `json:"node"`
				} `json:"riskAnalysisEdge"`
			} `json:"createRiskAnalysis"`
		}

		err := owner.Execute(`
			mutation($input: CreateRiskAnalysisInput!) {
				createRiskAnalysis(input: $input) {
					riskAnalysisEdge { node { id name matrixSize { rows cols } scoreLevels { level minScore } } }
				}
			}
		`, map[string]any{
			"input": map[string]any{
				"organizationId": owner.GetOrganizationID().String(),
				"name":           "Platform Threat Model",
				"matrixSize":     map[string]any{"rows": 5, "cols": 5},
				"scoreLevels": []map[string]any{
					{"level": "LOW", "minScore": 1},
					{"level": "MEDIUM", "minScore": 5},
					{"level": "HIGH", "minScore": 10},
					{"level": "CRITICAL", "minScore": 15},
				},
			},
		}, &result)

		require.NoError(t, err)
		assert.NotEmpty(t, result.CreateRiskAnalysis.RiskAnalysisEdge.Node.ID)
		assert.Equal(t, "Platform Threat Model", result.CreateRiskAnalysis.RiskAnalysisEdge.Node.Name)
		assert.Equal(t, 5, result.CreateRiskAnalysis.RiskAnalysisEdge.Node.MatrixSize.Rows)
		assert.Equal(t, 5, result.CreateRiskAnalysis.RiskAnalysisEdge.Node.MatrixSize.Cols)
		levels := result.CreateRiskAnalysis.RiskAnalysisEdge.Node.ScoreLevels
		require.Len(t, levels, 4)
		assert.Equal(t, "LOW", levels[0].Level)
		assert.Equal(t, 1, levels[0].MinScore)
		assert.Equal(t, "MEDIUM", levels[1].Level)
		assert.Equal(t, 5, levels[1].MinScore)
		assert.Equal(t, "HIGH", levels[2].Level)
		assert.Equal(t, 10, levels[2].MinScore)
		assert.Equal(t, "CRITICAL", levels[3].Level)
		assert.Equal(t, 15, levels[3].MinScore)
	})
}

func TestRiskAnalysis_ScoreLevels(t *testing.T) {
	t.Parallel()

	t.Run("rejects a single level", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)

		_, err := owner.Do(`
			mutation($input: CreateRiskAnalysisInput!) {
				createRiskAnalysis(input: $input) { riskAnalysisEdge { node { id } } }
			}
		`, map[string]any{
			"input": map[string]any{
				"organizationId": owner.GetOrganizationID().String(),
				"name":           "One level",
				"matrixSize":     map[string]any{"rows": 5, "cols": 5},
				"scoreLevels": []map[string]any{
					{"level": "LOW", "minScore": 1},
				},
			},
		})
		require.Error(t, err)
	})

	t.Run("uses the ratio bands when score levels are omitted", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)

		var result struct {
			CreateRiskAnalysis struct {
				RiskAnalysisEdge struct {
					Node struct {
						ScoreLevels []struct {
							Level    string `json:"level"`
							MinScore int    `json:"minScore"`
						} `json:"scoreLevels"`
					} `json:"node"`
				} `json:"riskAnalysisEdge"`
			} `json:"createRiskAnalysis"`
		}

		err := owner.Execute(`
			mutation($input: CreateRiskAnalysisInput!) {
				createRiskAnalysis(input: $input) {
					riskAnalysisEdge { node { scoreLevels { level minScore } } }
				}
			}
		`, map[string]any{
			"input": map[string]any{
				"organizationId": owner.GetOrganizationID().String(),
				"name":           "Default bands",
				"matrixSize":     map[string]any{"rows": 3, "cols": 3},
			},
		}, &result)

		require.NoError(t, err)

		levels := result.CreateRiskAnalysis.RiskAnalysisEdge.Node.ScoreLevels
		require.Len(t, levels, 4)
		assert.Equal(t, "LOW", levels[0].Level)
		assert.Equal(t, 1, levels[0].MinScore)
		assert.Equal(t, "MEDIUM", levels[1].Level)
		assert.Equal(t, 2, levels[1].MinScore)
		assert.Equal(t, "HIGH", levels[2].Level)
		assert.Equal(t, 4, levels[2].MinScore)
		assert.Equal(t, "CRITICAL", levels[3].Level)
		assert.Equal(t, 6, levels[3].MinScore)
	})

	t.Run("can omit critical", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		raID := factory.CreateRiskAnalysis(owner)

		var result struct {
			UpdateRiskAnalysis struct {
				RiskAnalysis struct {
					ScoreLevels []struct {
						Level    string `json:"level"`
						MinScore int    `json:"minScore"`
					} `json:"scoreLevels"`
				} `json:"riskAnalysis"`
			} `json:"updateRiskAnalysis"`
		}

		err := owner.Execute(`
			mutation($input: UpdateRiskAnalysisInput!) {
				updateRiskAnalysis(input: $input) {
					riskAnalysis { scoreLevels { level minScore } }
				}
			}
		`, map[string]any{
			"input": map[string]any{
				"id": raID,
				"scoreLevels": []map[string]any{
					{"level": "LOW", "minScore": 1},
					{"level": "MEDIUM", "minScore": 6},
					{"level": "HIGH", "minScore": 13},
				},
			},
		}, &result)
		require.NoError(t, err)
		require.Len(t, result.UpdateRiskAnalysis.RiskAnalysis.ScoreLevels, 3)
		assert.Equal(t, "HIGH", result.UpdateRiskAnalysis.RiskAnalysis.ScoreLevels[2].Level)
		assert.Equal(t, 13, result.UpdateRiskAnalysis.RiskAnalysis.ScoreLevels[2].MinScore)
	})
}

func TestRiskAnalysis_Delete(t *testing.T) {
	t.Parallel()

	t.Run("cascades to scopes", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)

		raID := factory.CreateRiskAnalysis(owner)
		scopeID := factory.CreateRiskAnalysisDiagram(owner, raID)

		_, err := owner.Do(`
			mutation($input: DeleteRiskAnalysisInput!) {
				deleteRiskAnalysis(input: $input) { deletedRiskAnalysisId }
			}
		`, map[string]any{"input": map[string]any{"riskAnalysisId": raID}})
		require.NoError(t, err)

		var result struct {
			Node *struct {
				ID string `json:"id"`
			} `json:"node"`
		}

		err = owner.Execute(`query($id: ID!) { node(id: $id) { ... on RiskAnalysisDiagram { id } } }`,
			map[string]any{"id": scopeID}, &result)
		testutil.AssertNodeNotAccessible(t, err, result.Node == nil, "RiskAnalysisDiagram")
	})
}

func TestRiskAnalysisDiagram_CRUD(t *testing.T) {
	t.Parallel()

	t.Run("create and list via assessment", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)

		raID := factory.CreateRiskAnalysis(owner)
		factory.CreateRiskAnalysisDiagram(owner, raID, factory.Attrs{"name": "API scope"})
		factory.CreateRiskAnalysisDiagram(owner, raID, factory.Attrs{"name": "Infra diagram"})

		var result struct {
			Node struct {
				Scopes struct {
					TotalCount int `json:"totalCount"`
					Edges      []struct {
						Node struct {
							ID   string `json:"id"`
							Name string `json:"name"`
						} `json:"node"`
					} `json:"edges"`
				} `json:"diagrams"`
			} `json:"node"`
		}

		err := owner.Execute(`
			query($id: ID!) {
				node(id: $id) {
					... on RiskAnalysis {
						diagrams(first: 10) {
							totalCount
							edges { node { id name } }
						}
					}
				}
			}
		`, map[string]any{"id": raID}, &result)

		require.NoError(t, err)
		assert.Equal(t, 2, result.Node.Scopes.TotalCount)
		assert.Len(t, result.Node.Scopes.Edges, 2)
	})
}

func TestRiskAnalysisNode_Create(t *testing.T) {
	t.Parallel()

	for _, nodeType := range []string{"ENTITY", "ASSET", "DATA"} {
		t.Run("nodeType="+nodeType, func(t *testing.T) {
			t.Parallel()
			owner := testutil.NewClient(t, testutil.RoleOwner)
			raID := factory.CreateRiskAnalysis(owner)
			scopeID := factory.CreateRiskAnalysisDiagram(owner, raID)

			var result struct {
				CreateRiskAnalysisNode struct {
					RiskAnalysisNodeEdge struct {
						Node struct {
							ID       string `json:"id"`
							NodeType string `json:"nodeType"`
						} `json:"node"`
					} `json:"riskAnalysisNodeEdge"`
				} `json:"createRiskAnalysisNode"`
			}

			err := owner.Execute(`
				mutation($input: CreateRiskAnalysisNodeInput!) {
					createRiskAnalysisNode(input: $input) {
						riskAnalysisNodeEdge { node { id nodeType } }
					}
				}
			`, map[string]any{
				"input": map[string]any{
					"riskAnalysisDiagramId": scopeID,
					"nodeType":              nodeType,
					"name":                  "Node-" + nodeType,
				},
			}, &result)

			require.NoError(t, err)
			assert.Equal(t, nodeType, result.CreateRiskAnalysisNode.RiskAnalysisNodeEdge.Node.NodeType)
		})
	}
}

func TestRiskAnalysisProcess_Create(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	raID := factory.CreateRiskAnalysis(owner)
	scopeID := factory.CreateRiskAnalysisDiagram(owner, raID)
	src := factory.CreateRiskAnalysisNode(owner, scopeID, factory.Attrs{"nodeType": "ENTITY"})
	dst := factory.CreateRiskAnalysisNode(owner, scopeID, factory.Attrs{"nodeType": "ASSET"})

	var result struct {
		CreateRiskAnalysisProcess struct {
			RiskAnalysisProcessEdge struct {
				Node struct {
					ID           string `json:"id"`
					SourceNodeID string `json:"sourceNodeId"`
					TargetNodeID string `json:"targetNodeId"`
					Name         string `json:"name"`
				} `json:"node"`
			} `json:"riskAnalysisProcessEdge"`
		} `json:"createRiskAnalysisProcess"`
	}

	err := owner.Execute(`
		mutation($input: CreateRiskAnalysisProcessInput!) {
			createRiskAnalysisProcess(input: $input) {
				riskAnalysisProcessEdge { node { id sourceNodeId targetNodeId name } }
			}
		}
	`, map[string]any{
		"input": map[string]any{
			"riskAnalysisDiagramId": scopeID,
			"sourceNodeId":          src,
			"targetNodeId":          dst,
			"name":                  "User → API",
		},
	}, &result)

	require.NoError(t, err)
	assert.Equal(t, src, result.CreateRiskAnalysisProcess.RiskAnalysisProcessEdge.Node.SourceNodeID)
	assert.Equal(t, dst, result.CreateRiskAnalysisProcess.RiskAnalysisProcessEdge.Node.TargetNodeID)
}

func TestRiskAnalysisThreat_Create(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	raID := factory.CreateRiskAnalysis(owner)
	scopeID := factory.CreateRiskAnalysisDiagram(owner, raID)
	src := factory.CreateRiskAnalysisNode(owner, scopeID)
	dst := factory.CreateRiskAnalysisNode(owner, scopeID)
	processID := factory.CreateRiskAnalysisProcess(owner, scopeID, src, dst)

	var result struct {
		CreateRiskAnalysisThreat struct {
			RiskAnalysisThreatEdge struct {
				Node struct {
					ID        string `json:"id"`
					ProcessID string `json:"processId"`
					Category  string `json:"category"`
				} `json:"node"`
			} `json:"riskAnalysisThreatEdge"`
		} `json:"createRiskAnalysisThreat"`
	}

	err := owner.Execute(`
		mutation($input: CreateRiskAnalysisThreatInput!) {
			createRiskAnalysisThreat(input: $input) {
				riskAnalysisThreatEdge { node { id processId category } }
			}
		}
	`, map[string]any{
		"input": map[string]any{
			"riskAnalysisDiagramId": scopeID,
			"processId":             processID,
			"name":                  "SQL injection",
			"category":              "Confidentiality",
		},
	}, &result)

	require.NoError(t, err)
	assert.Equal(t, processID, result.CreateRiskAnalysisThreat.RiskAnalysisThreatEdge.Node.ProcessID)
	assert.Equal(t, "Confidentiality", result.CreateRiskAnalysisThreat.RiskAnalysisThreatEdge.Node.Category)
}

func TestRiskAnalysisScenario_Create(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	raID := factory.CreateRiskAnalysis(owner)
	scopeID := factory.CreateRiskAnalysisDiagram(owner, raID)

	var result struct {
		CreateRiskAnalysisScenario struct {
			RiskAnalysisScenarioEdge struct {
				Node struct {
					ID   string `json:"id"`
					Name string `json:"name"`
				} `json:"node"`
			} `json:"riskAnalysisScenarioEdge"`
		} `json:"createRiskAnalysisScenario"`
	}

	err := owner.Execute(`
		mutation($input: CreateRiskAnalysisScenarioInput!) {
			createRiskAnalysisScenario(input: $input) {
				riskAnalysisScenarioEdge { node { id name } }
			}
		}
	`, map[string]any{
		"input": map[string]any{
			"riskAnalysisDiagramId": scopeID,
			"name":                  "SQL injection impacts data breach risk",
		},
	}, &result)

	require.NoError(t, err)
	assert.NotEmpty(t, result.CreateRiskAnalysisScenario.RiskAnalysisScenarioEdge.Node.ID)
	assert.Equal(t, "SQL injection impacts data breach risk", result.CreateRiskAnalysisScenario.RiskAnalysisScenarioEdge.Node.Name)
}

func TestRiskAnalysisScenario_ListViaRisk(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)

	raID := factory.CreateRiskAnalysis(owner)
	scopeID := factory.CreateRiskAnalysisDiagram(owner, raID)
	riskID := factory.CreateRisk(owner)
	s1 := factory.CreateRiskAnalysisScenario(owner, scopeID, factory.Attrs{"name": "S1"})
	s2 := factory.CreateRiskAnalysisScenario(owner, scopeID, factory.Attrs{"name": "S2"})

	factory.LinkRiskAnalysisScenarioRisk(owner, s1, riskID)
	factory.LinkRiskAnalysisScenarioRisk(owner, s2, riskID)

	var result struct {
		Node struct {
			Scenarios struct {
				TotalCount int `json:"totalCount"`
				Edges      []struct {
					Node struct {
						ID   string `json:"id"`
						Name string `json:"name"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"scenarios"`
		} `json:"node"`
	}

	err := owner.Execute(`
		query($id: ID!) {
			node(id: $id) {
				... on Risk {
					scenarios(first: 10) {
						totalCount
						edges { node { id name } }
					}
				}
			}
		}
	`, map[string]any{"id": riskID}, &result)

	require.NoError(t, err)
	assert.Equal(t, 2, result.Node.Scenarios.TotalCount)
	assert.Len(t, result.Node.Scenarios.Edges, 2)
}

func TestRiskAnalysisScenario_ListViaScope(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)

	raID := factory.CreateRiskAnalysis(owner)
	scopeID := factory.CreateRiskAnalysisDiagram(owner, raID)
	factory.CreateRiskAnalysisScenario(owner, scopeID, factory.Attrs{"name": "Scenario A"})
	factory.CreateRiskAnalysisScenario(owner, scopeID, factory.Attrs{"name": "Scenario B"})

	var result struct {
		Node struct {
			Scenarios struct {
				TotalCount int `json:"totalCount"`
				Edges      []struct {
					Node struct {
						ID   string `json:"id"`
						Name string `json:"name"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"scenarios"`
		} `json:"node"`
	}

	err := owner.Execute(`
		query($id: ID!) {
			node(id: $id) {
				... on RiskAnalysisDiagram {
					scenarios(first: 10) {
						totalCount
						edges { node { id name } }
					}
				}
			}
		}
	`, map[string]any{"id": scopeID}, &result)

	require.NoError(t, err)
	assert.Equal(t, 2, result.Node.Scenarios.TotalCount)
	assert.Len(t, result.Node.Scenarios.Edges, 2)
}

func TestRiskAnalysis_Update(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	raID := factory.CreateRiskAnalysis(owner, factory.Attrs{"name": "Original"})

	var result struct {
		UpdateRiskAnalysis struct {
			RiskAnalysis struct {
				ID          string  `json:"id"`
				Name        string  `json:"name"`
				Description *string `json:"description"`
				MatrixSize  struct {
					Rows int `json:"rows"`
					Cols int `json:"cols"`
				} `json:"matrixSize"`
			} `json:"riskAnalysis"`
		} `json:"updateRiskAnalysis"`
	}

	err := owner.Execute(`
		mutation($input: UpdateRiskAnalysisInput!) {
			updateRiskAnalysis(input: $input) {
				riskAnalysis { id name description matrixSize { rows cols } }
			}
		}
	`, map[string]any{
		"input": map[string]any{
			"id":          raID,
			"name":        "Updated",
			"description": factory.ProseMirrorPlainText("New description"),
		},
	}, &result)

	require.NoError(t, err)
	assert.Equal(t, "Updated", result.UpdateRiskAnalysis.RiskAnalysis.Name)
	require.NotNil(t, result.UpdateRiskAnalysis.RiskAnalysis.Description)
	factory.AssertProseMirrorPlainText(t, "New description", *result.UpdateRiskAnalysis.RiskAnalysis.Description)
	assert.Equal(t, 5, result.UpdateRiskAnalysis.RiskAnalysis.MatrixSize.Rows)
	assert.Equal(t, 5, result.UpdateRiskAnalysis.RiskAnalysis.MatrixSize.Cols)
}

func TestRiskAnalysisDiagram_Update(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	raID := factory.CreateRiskAnalysis(owner)
	scopeID := factory.CreateRiskAnalysisDiagram(owner, raID, factory.Attrs{"name": "Original"})

	var result struct {
		UpdateRiskAnalysisDiagram struct {
			RiskAnalysisDiagram struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"riskAnalysisDiagram"`
		} `json:"updateRiskAnalysisDiagram"`
	}

	err := owner.Execute(`
		mutation($input: UpdateRiskAnalysisDiagramInput!) {
			updateRiskAnalysisDiagram(input: $input) {
				riskAnalysisDiagram { id name }
			}
		}
	`, map[string]any{
		"input": map[string]any{
			"id":   scopeID,
			"name": "Updated scope",
		},
	}, &result)

	require.NoError(t, err)
	assert.Equal(t, "Updated scope", result.UpdateRiskAnalysisDiagram.RiskAnalysisDiagram.Name)
}

func TestRiskAnalysisNode_Update(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	raID := factory.CreateRiskAnalysis(owner)
	scopeID := factory.CreateRiskAnalysisDiagram(owner, raID)
	nodeID := factory.CreateRiskAnalysisNode(owner, scopeID, factory.Attrs{"nodeType": "ENTITY", "name": "Original"})

	var result struct {
		UpdateRiskAnalysisNode struct {
			RiskAnalysisNode struct {
				ID       string `json:"id"`
				Name     string `json:"name"`
				NodeType string `json:"nodeType"`
			} `json:"riskAnalysisNode"`
		} `json:"updateRiskAnalysisNode"`
	}

	err := owner.Execute(`
		mutation($input: UpdateRiskAnalysisNodeInput!) {
			updateRiskAnalysisNode(input: $input) {
				riskAnalysisNode { id name nodeType }
			}
		}
	`, map[string]any{
		"input": map[string]any{
			"id":       nodeID,
			"name":     "Updated node",
			"nodeType": "ASSET",
		},
	}, &result)

	require.NoError(t, err)
	assert.Equal(t, "Updated node", result.UpdateRiskAnalysisNode.RiskAnalysisNode.Name)
	assert.Equal(t, "ASSET", result.UpdateRiskAnalysisNode.RiskAnalysisNode.NodeType)
}

func TestRiskAnalysisProcess_Update(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	raID := factory.CreateRiskAnalysis(owner)
	scopeID := factory.CreateRiskAnalysisDiagram(owner, raID)
	src := factory.CreateRiskAnalysisNode(owner, scopeID, factory.Attrs{"nodeType": "ENTITY"})
	dst := factory.CreateRiskAnalysisNode(owner, scopeID, factory.Attrs{"nodeType": "ASSET"})
	processID := factory.CreateRiskAnalysisProcess(owner, scopeID, src, dst)

	var result struct {
		UpdateRiskAnalysisProcess struct {
			RiskAnalysisProcess struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"riskAnalysisProcess"`
		} `json:"updateRiskAnalysisProcess"`
	}

	err := owner.Execute(`
		mutation($input: UpdateRiskAnalysisProcessInput!) {
			updateRiskAnalysisProcess(input: $input) {
				riskAnalysisProcess { id name }
			}
		}
	`, map[string]any{
		"input": map[string]any{
			"id":   processID,
			"name": "Updated process",
		},
	}, &result)

	require.NoError(t, err)
	assert.Equal(t, "Updated process", result.UpdateRiskAnalysisProcess.RiskAnalysisProcess.Name)
}

func TestRiskAnalysisThreat_Update(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	raID := factory.CreateRiskAnalysis(owner)
	scopeID := factory.CreateRiskAnalysisDiagram(owner, raID)
	src := factory.CreateRiskAnalysisNode(owner, scopeID)
	dst := factory.CreateRiskAnalysisNode(owner, scopeID)
	processID := factory.CreateRiskAnalysisProcess(owner, scopeID, src, dst)
	threatID := factory.CreateRiskAnalysisThreat(owner, scopeID, processID, factory.Attrs{"name": "Original", "category": "Confidentiality"})

	var result struct {
		UpdateRiskAnalysisThreat struct {
			RiskAnalysisThreat struct {
				ID       string `json:"id"`
				Name     string `json:"name"`
				Category string `json:"category"`
			} `json:"riskAnalysisThreat"`
		} `json:"updateRiskAnalysisThreat"`
	}

	err := owner.Execute(`
		mutation($input: UpdateRiskAnalysisThreatInput!) {
			updateRiskAnalysisThreat(input: $input) {
				riskAnalysisThreat { id name category }
			}
		}
	`, map[string]any{
		"input": map[string]any{
			"id":       threatID,
			"name":     "Updated threat",
			"category": "Integrity",
		},
	}, &result)

	require.NoError(t, err)
	assert.Equal(t, "Updated threat", result.UpdateRiskAnalysisThreat.RiskAnalysisThreat.Name)
	assert.Equal(t, "Integrity", result.UpdateRiskAnalysisThreat.RiskAnalysisThreat.Category)
}

func TestRiskAnalysisScenario_Update(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	raID := factory.CreateRiskAnalysis(owner)
	scopeID := factory.CreateRiskAnalysisDiagram(owner, raID)
	scenarioID := factory.CreateRiskAnalysisScenario(owner, scopeID, factory.Attrs{"name": "Original"})

	var result struct {
		UpdateRiskAnalysisScenario struct {
			RiskAnalysisScenario struct {
				ID          string  `json:"id"`
				Name        string  `json:"name"`
				Description *string `json:"description"`
			} `json:"riskAnalysisScenario"`
		} `json:"updateRiskAnalysisScenario"`
	}

	err := owner.Execute(`
		mutation($input: UpdateRiskAnalysisScenarioInput!) {
			updateRiskAnalysisScenario(input: $input) {
				riskAnalysisScenario { id name description }
			}
		}
	`, map[string]any{
		"input": map[string]any{
			"id":          scenarioID,
			"name":        "Updated scenario",
			"description": "Scenario desc",
		},
	}, &result)

	require.NoError(t, err)
	assert.Equal(t, "Updated scenario", result.UpdateRiskAnalysisScenario.RiskAnalysisScenario.Name)
	require.NotNil(t, result.UpdateRiskAnalysisScenario.RiskAnalysisScenario.Description)
	assert.Equal(t, "Scenario desc", *result.UpdateRiskAnalysisScenario.RiskAnalysisScenario.Description)
}

func TestRiskAnalysisScenario_LinkUnlinkThreat(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)

	raID := factory.CreateRiskAnalysis(owner)
	scopeID := factory.CreateRiskAnalysisDiagram(owner, raID)
	src := factory.CreateRiskAnalysisNode(owner, scopeID)
	dst := factory.CreateRiskAnalysisNode(owner, scopeID)
	processID := factory.CreateRiskAnalysisProcess(owner, scopeID, src, dst)
	threatID := factory.CreateRiskAnalysisThreat(owner, scopeID, processID)
	scenarioID := factory.CreateRiskAnalysisScenario(owner, scopeID)

	factory.LinkRiskAnalysisScenarioThreat(owner, scenarioID, threatID)

	var result struct {
		Node struct {
			Threats struct {
				TotalCount int `json:"totalCount"`
			} `json:"threats"`
		} `json:"node"`
	}

	err := owner.Execute(`
		query($id: ID!) {
			node(id: $id) {
				... on RiskAnalysisScenario {
					threats(first: 10) { totalCount }
				}
			}
		}
	`, map[string]any{"id": scenarioID}, &result)
	require.NoError(t, err)
	assert.Equal(t, 1, result.Node.Threats.TotalCount)

	_, err = owner.Do(`
		mutation($input: UnlinkRiskAnalysisScenarioThreatInput!) {
			unlinkRiskAnalysisScenarioThreat(input: $input) { riskAnalysisScenario { id } }
		}
	`, map[string]any{
		"input": map[string]any{
			"riskAnalysisScenarioId": scenarioID,
			"threatId":               threatID,
		},
	})
	require.NoError(t, err)

	err = owner.Execute(`
		query($id: ID!) {
			node(id: $id) {
				... on RiskAnalysisScenario {
					threats(first: 10) { totalCount }
				}
			}
		}
	`, map[string]any{"id": scenarioID}, &result)
	require.NoError(t, err)
	assert.Equal(t, 0, result.Node.Threats.TotalCount)
}

func TestRiskAnalysisScenario_LinkUnlinkRisk(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)

	raID := factory.CreateRiskAnalysis(owner)
	scopeID := factory.CreateRiskAnalysisDiagram(owner, raID)
	riskID := factory.CreateRisk(owner)
	scenarioID := factory.CreateRiskAnalysisScenario(owner, scopeID)

	factory.LinkRiskAnalysisScenarioRisk(owner, scenarioID, riskID)

	var result struct {
		Node struct {
			Risks struct {
				TotalCount int `json:"totalCount"`
			} `json:"risks"`
		} `json:"node"`
	}

	err := owner.Execute(`
		query($id: ID!) {
			node(id: $id) {
				... on RiskAnalysisScenario {
					risks(first: 10) { totalCount }
				}
			}
		}
	`, map[string]any{"id": scenarioID}, &result)
	require.NoError(t, err)
	assert.Equal(t, 1, result.Node.Risks.TotalCount)

	_, err = owner.Do(`
		mutation($input: UnlinkRiskAnalysisScenarioRiskInput!) {
			unlinkRiskAnalysisScenarioRisk(input: $input) { riskAnalysisScenario { id } }
		}
	`, map[string]any{
		"input": map[string]any{
			"riskAnalysisScenarioId": scenarioID,
			"riskId":                 riskID,
		},
	})
	require.NoError(t, err)

	err = owner.Execute(`
		query($id: ID!) {
			node(id: $id) {
				... on RiskAnalysisScenario {
					risks(first: 10) { totalCount }
				}
			}
		}
	`, map[string]any{"id": scenarioID}, &result)
	require.NoError(t, err)
	assert.Equal(t, 0, result.Node.Risks.TotalCount)
}

func TestRiskAnalysisScenario_DeleteRiskRequiresUnlinkedScenario(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	raID := factory.CreateRiskAnalysis(owner)
	scopeID := factory.CreateRiskAnalysisDiagram(owner, raID)
	riskID := factory.CreateRisk(owner)
	scenarioID := factory.CreateRiskAnalysisScenario(owner, scopeID)
	factory.LinkRiskAnalysisScenarioRisk(owner, scenarioID, riskID)

	_, err := owner.Do(`
		mutation($input: DeleteRiskInput!) {
			deleteRisk(input: $input) { deletedRiskId }
		}
	`, map[string]any{
		"input": map[string]any{"riskId": riskID},
	})
	testutil.RequireConflictError(t, err, "cannot delete a risk linked to a scenario")

	var deleteScenario struct {
		DeleteRiskAnalysisScenario struct {
			DeletedRiskAnalysisScenarioID string `json:"deletedRiskAnalysisScenarioId"`
		} `json:"deleteRiskAnalysisScenario"`
	}

	err = owner.Execute(`
		mutation($input: DeleteRiskAnalysisScenarioInput!) {
			deleteRiskAnalysisScenario(input: $input) {
				deletedRiskAnalysisScenarioId
			}
		}
	`, map[string]any{
		"input": map[string]any{"riskAnalysisScenarioId": scenarioID},
	}, &deleteScenario)
	require.NoError(t, err)
	assert.Equal(
		t,
		scenarioID,
		deleteScenario.DeleteRiskAnalysisScenario.DeletedRiskAnalysisScenarioID,
	)

	var riskResult struct {
		Node struct {
			ID string `json:"id"`
		} `json:"node"`
	}

	err = owner.Execute(`
		query($id: ID!) { node(id: $id) { ... on Risk { id } } }
	`, map[string]any{"id": riskID}, &riskResult)
	require.NoError(t, err)
	assert.Equal(t, riskID, riskResult.Node.ID)

	_, err = owner.Do(`
		mutation($input: DeleteRiskInput!) {
			deleteRisk(input: $input) { deletedRiskId }
		}
	`, map[string]any{
		"input": map[string]any{"riskId": riskID},
	})
	require.NoError(t, err)
}

func TestRiskAnalysisBoundary_Create(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	raID := factory.CreateRiskAnalysis(owner)
	scopeID := factory.CreateRiskAnalysisDiagram(owner, raID)
	parentID := factory.CreateRiskAnalysisBoundary(owner, scopeID, factory.Attrs{"name": "External Zone"})

	var result struct {
		CreateRiskAnalysisBoundary struct {
			RiskAnalysisBoundaryEdge struct {
				Node struct {
					ID               string  `json:"id"`
					Name             string  `json:"name"`
					ParentBoundaryID *string `json:"parentBoundaryId"`
				} `json:"node"`
			} `json:"riskAnalysisBoundaryEdge"`
		} `json:"createRiskAnalysisBoundary"`
	}

	err := owner.Execute(`
		mutation($input: CreateRiskAnalysisBoundaryInput!) {
			createRiskAnalysisBoundary(input: $input) {
				riskAnalysisBoundaryEdge { node { id name parentBoundaryId } }
			}
		}
	`, map[string]any{
		"input": map[string]any{
			"riskAnalysisDiagramId": scopeID,
			"parentBoundaryId":      parentID,
			"name":                  "Internal Network",
		},
	}, &result)

	require.NoError(t, err)

	node := result.CreateRiskAnalysisBoundary.RiskAnalysisBoundaryEdge.Node
	assert.NotEmpty(t, node.ID)
	assert.Equal(t, "Internal Network", node.Name)
	require.NotNil(t, node.ParentBoundaryID)
	assert.Equal(t, parentID, *node.ParentBoundaryID)
}

func TestRiskAnalysisBoundary_ListViaScope(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	raID := factory.CreateRiskAnalysis(owner)
	scopeID := factory.CreateRiskAnalysisDiagram(owner, raID)
	factory.CreateRiskAnalysisBoundary(owner, scopeID, factory.Attrs{"name": "Zone A"})
	factory.CreateRiskAnalysisBoundary(owner, scopeID, factory.Attrs{"name": "Zone B"})

	var result struct {
		Node struct {
			Boundaries struct {
				TotalCount int `json:"totalCount"`
				Edges      []struct {
					Node struct {
						ID   string `json:"id"`
						Name string `json:"name"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"boundaries"`
		} `json:"node"`
	}

	err := owner.Execute(`
		query($id: ID!) {
			node(id: $id) {
				... on RiskAnalysisDiagram {
					boundaries(first: 10) {
						totalCount
						edges { node { id name } }
					}
				}
			}
		}
	`, map[string]any{"id": scopeID}, &result)

	require.NoError(t, err)
	assert.Equal(t, 2, result.Node.Boundaries.TotalCount)
	assert.Len(t, result.Node.Boundaries.Edges, 2)
}

func TestRiskAnalysisBoundary_Update(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	raID := factory.CreateRiskAnalysis(owner)
	scopeID := factory.CreateRiskAnalysisDiagram(owner, raID)
	parentID := factory.CreateRiskAnalysisBoundary(owner, scopeID, factory.Attrs{"name": "Parent"})
	boundaryID := factory.CreateRiskAnalysisBoundary(owner, scopeID, factory.Attrs{"name": "Original"})

	const mutation = `
		mutation($input: UpdateRiskAnalysisBoundaryInput!) {
			updateRiskAnalysisBoundary(input: $input) {
				riskAnalysisBoundary { id name parentBoundaryId }
			}
		}
	`

	var result struct {
		UpdateRiskAnalysisBoundary struct {
			RiskAnalysisBoundary struct {
				ID               string  `json:"id"`
				Name             string  `json:"name"`
				ParentBoundaryID *string `json:"parentBoundaryId"`
			} `json:"riskAnalysisBoundary"`
		} `json:"updateRiskAnalysisBoundary"`
	}

	// Rename and assign a parent.
	err := owner.Execute(mutation, map[string]any{
		"input": map[string]any{
			"id":               boundaryID,
			"name":             "Renamed",
			"parentBoundaryId": parentID,
		},
	}, &result)
	require.NoError(t, err)
	assert.Equal(t, "Renamed", result.UpdateRiskAnalysisBoundary.RiskAnalysisBoundary.Name)
	require.NotNil(t, result.UpdateRiskAnalysisBoundary.RiskAnalysisBoundary.ParentBoundaryID)
	assert.Equal(t, parentID, *result.UpdateRiskAnalysisBoundary.RiskAnalysisBoundary.ParentBoundaryID)

	// Clear the parent (move back to the top level).
	err = owner.Execute(mutation, map[string]any{
		"input": map[string]any{
			"id":               boundaryID,
			"parentBoundaryId": nil,
		},
	}, &result)
	require.NoError(t, err)
	assert.Nil(t, result.UpdateRiskAnalysisBoundary.RiskAnalysisBoundary.ParentBoundaryID)
}

func TestRiskAnalysisBoundary_PreventCycle(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	raID := factory.CreateRiskAnalysis(owner)
	scopeID := factory.CreateRiskAnalysisDiagram(owner, raID)
	a := factory.CreateRiskAnalysisBoundary(owner, scopeID, factory.Attrs{"name": "A"})
	b := factory.CreateRiskAnalysisBoundary(owner, scopeID, factory.Attrs{"name": "B", "parentBoundaryId": a})

	// B is nested under A, so nesting A under B would create a cycle.
	_, err := owner.Do(`
		mutation($input: UpdateRiskAnalysisBoundaryInput!) {
			updateRiskAnalysisBoundary(input: $input) {
				riskAnalysisBoundary { id }
			}
		}
	`, map[string]any{
		"input": map[string]any{
			"id":               a,
			"parentBoundaryId": b,
		},
	})
	require.Error(t, err, "nesting a boundary under its own descendant should be rejected")
}

func TestRiskAnalysisBoundary_Delete(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	raID := factory.CreateRiskAnalysis(owner)
	scopeID := factory.CreateRiskAnalysisDiagram(owner, raID)
	parentID := factory.CreateRiskAnalysisBoundary(owner, scopeID, factory.Attrs{"name": "Parent"})
	childID := factory.CreateRiskAnalysisBoundary(owner, scopeID, factory.Attrs{"name": "Child", "parentBoundaryId": parentID})
	nodeID := factory.CreateRiskAnalysisNode(owner, scopeID, factory.Attrs{"name": "Member", "boundaryId": parentID})

	_, err := owner.Do(`
		mutation($input: DeleteRiskAnalysisBoundaryInput!) {
			deleteRiskAnalysisBoundary(input: $input) { deletedRiskAnalysisBoundaryId }
		}
	`, map[string]any{"input": map[string]any{"riskAnalysisBoundaryId": parentID}})
	require.NoError(t, err)

	// Deleting a parent moves its nested boundary and member node to the top
	// level instead of cascading the delete (ON DELETE SET NULL).
	var result struct {
		Child *struct {
			ParentBoundaryID *string `json:"parentBoundaryId"`
		} `json:"child"`
		Member *struct {
			BoundaryID *string `json:"boundaryId"`
		} `json:"member"`
	}

	err = owner.Execute(`
		query($child: ID!, $member: ID!) {
			child: node(id: $child) { ... on RiskAnalysisBoundary { parentBoundaryId } }
			member: node(id: $member) { ... on RiskAnalysisNode { boundaryId } }
		}
	`, map[string]any{"child": childID, "member": nodeID}, &result)
	require.NoError(t, err)
	require.NotNil(t, result.Child)
	assert.Nil(t, result.Child.ParentBoundaryID)
	require.NotNil(t, result.Member)
	assert.Nil(t, result.Member.BoundaryID)
}

func TestRiskAnalysisNode_WithBoundary(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	raID := factory.CreateRiskAnalysis(owner)
	scopeID := factory.CreateRiskAnalysisDiagram(owner, raID)
	boundaryID := factory.CreateRiskAnalysisBoundary(owner, scopeID)

	var createResult struct {
		CreateRiskAnalysisNode struct {
			RiskAnalysisNodeEdge struct {
				Node struct {
					ID         string  `json:"id"`
					BoundaryID *string `json:"boundaryId"`
				} `json:"node"`
			} `json:"riskAnalysisNodeEdge"`
		} `json:"createRiskAnalysisNode"`
	}

	err := owner.Execute(`
		mutation($input: CreateRiskAnalysisNodeInput!) {
			createRiskAnalysisNode(input: $input) {
				riskAnalysisNodeEdge { node { id boundaryId } }
			}
		}
	`, map[string]any{
		"input": map[string]any{
			"riskAnalysisDiagramId": scopeID,
			"nodeType":              "ASSET",
			"name":                  "Member",
			"boundaryId":            boundaryID,
		},
	}, &createResult)
	require.NoError(t, err)

	created := createResult.CreateRiskAnalysisNode.RiskAnalysisNodeEdge.Node
	require.NotNil(t, created.BoundaryID)
	assert.Equal(t, boundaryID, *created.BoundaryID)

	// Clearing boundaryId moves the node back to the top level.
	var updateResult struct {
		UpdateRiskAnalysisNode struct {
			RiskAnalysisNode struct {
				BoundaryID *string `json:"boundaryId"`
			} `json:"riskAnalysisNode"`
		} `json:"updateRiskAnalysisNode"`
	}

	err = owner.Execute(`
		mutation($input: UpdateRiskAnalysisNodeInput!) {
			updateRiskAnalysisNode(input: $input) {
				riskAnalysisNode { boundaryId }
			}
		}
	`, map[string]any{
		"input": map[string]any{
			"id":         created.ID,
			"boundaryId": nil,
		},
	}, &updateResult)
	require.NoError(t, err)
	assert.Nil(t, updateResult.UpdateRiskAnalysisNode.RiskAnalysisNode.BoundaryID)
}

func TestRiskAnalysis_MatrixAsOf(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	riskID := factory.CreateRisk(owner)
	analysisID := factory.CreateRiskAnalysis(owner)
	factory.LinkRiskToAnalysis(owner, riskID, analysisID)
	factory.CreateRiskTreatmentPlan(owner, riskID, analysisID, factory.Attrs{
		"treatment":          "MITIGATED",
		"inherentLikelihood": 4,
		"inherentImpact":     4,
		"residualLikelihood": 1,
		"residualImpact":     2,
	})

	queryPlans := func(asOf *string, first int) asOfPlansResult {
		t.Helper()

		return queryRiskAnalysisPlansAsOf(t, owner, analysisID, asOf, first, nil)
	}

	live := queryPlans(nil, 1)
	require.Equal(t, 1, live.Node.RiskTreatmentPlans.TotalCount)
	require.Len(t, live.Node.RiskTreatmentPlans.Edges, 1)
	livePlan := live.Node.RiskTreatmentPlans.Edges[0].Node
	assert.Nil(t, livePlan.AsOf)
	assert.Equal(t, 4, livePlan.NetLikelihood)
	assert.Equal(t, 4, livePlan.NetImpact)
	require.NotNil(t, livePlan.Owner)
	assert.NotEmpty(t, livePlan.Owner.FullName)
	assert.True(t, livePlan.CanUpdate)
	assert.True(t, livePlan.CanDelete)
	assert.Equal(t, 0, livePlan.Progress.Total)
	assert.Equal(t, 1, asOfMatrixCellCount(live.Node.MatrixCells, "NET", 4, 4))

	asOf := time.Now().UTC().Format(time.RFC3339Nano)
	asOfResult := queryPlans(&asOf, 1)
	require.Equal(t, 1, asOfResult.Node.RiskTreatmentPlans.TotalCount)
	require.Len(t, asOfResult.Node.RiskTreatmentPlans.Edges, 1)
	asOfPlan := asOfResult.Node.RiskTreatmentPlans.Edges[0].Node
	require.NotNil(t, asOfPlan.AsOf)
	assert.Equal(t, 4, asOfPlan.NetLikelihood)
	assert.Equal(t, 4, asOfPlan.NetImpact)
	assert.False(t, asOfPlan.CanUpdate)
	assert.False(t, asOfPlan.CanDelete)
	assert.Equal(t, 1, asOfMatrixCellCount(asOfResult.Node.MatrixCells, "NET", 4, 4))

	internalControlID := factory.CreateInternalControl(owner, factory.Attrs{"name": "Matrix mitigation"})
	createdPlanID := livePlan.ID
	factory.LinkRiskTreatmentPlanInternalControl(owner, createdPlanID, internalControlID)
	updateInternalControlState(t, owner, internalControlID, "IMPLEMENTED")

	afterImplement := queryPlans(nil, 10)
	require.Len(t, afterImplement.Node.RiskTreatmentPlans.Edges, 1)
	afterPlan := afterImplement.Node.RiskTreatmentPlans.Edges[0].Node
	assert.Equal(t, 1, afterPlan.NetLikelihood)
	assert.Equal(t, 2, afterPlan.NetImpact)
	require.Len(t, afterPlan.InternalControls.Edges, 1)
	assert.Equal(t, internalControlID, afterPlan.InternalControls.Edges[0].Node.ID)
	assert.Equal(t, "Matrix mitigation", afterPlan.InternalControls.Edges[0].Node.Name)
	assert.Equal(t, "IMPLEMENTED", afterPlan.InternalControls.Edges[0].Node.State)
	assert.Equal(t, 1, afterPlan.Progress.Total)
	assert.Equal(t, 1, afterPlan.Progress.Done)
	assert.Equal(t, 1, asOfMatrixCellCount(afterImplement.Node.MatrixCells, "NET", 1, 2))
	assert.Equal(t, 0, asOfMatrixCellCount(afterImplement.Node.MatrixCells, "NET", 4, 4))

	implementedAsOf := time.Now().UTC().Format(time.RFC3339Nano)

	var deleteResult struct {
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
	`, map[string]any{"input": map[string]any{"riskTreatmentPlanId": createdPlanID}}, &deleteResult)
	require.NoError(t, err)

	empty := queryPlans(nil, 10)
	assert.Equal(t, 0, empty.Node.RiskTreatmentPlans.TotalCount)
	assert.Empty(t, empty.Node.RiskTreatmentPlans.Edges)
	assert.Equal(t, 0, asOfMatrixCellCount(empty.Node.MatrixCells, "NET", 1, 2))

	restored := queryPlans(&implementedAsOf, 10)
	require.Equal(t, 1, restored.Node.RiskTreatmentPlans.TotalCount)
	require.Len(t, restored.Node.RiskTreatmentPlans.Edges, 1)
	restoredPlan := restored.Node.RiskTreatmentPlans.Edges[0].Node
	assert.Equal(t, createdPlanID, restoredPlan.ID)
	assert.Equal(t, 1, restoredPlan.NetLikelihood)
	assert.Equal(t, 2, restoredPlan.NetImpact)
	require.NotNil(t, restoredPlan.Owner)
	assert.NotEmpty(t, restoredPlan.Owner.FullName)
	assert.False(t, restoredPlan.CanUpdate)
	assert.False(t, restoredPlan.CanDelete)
	require.Len(t, restoredPlan.InternalControls.Edges, 1)
	assert.Equal(t, internalControlID, restoredPlan.InternalControls.Edges[0].Node.ID)
	assert.Equal(t, "IMPLEMENTED", restoredPlan.InternalControls.Edges[0].Node.State)
	assert.Equal(t, 1, restoredPlan.Progress.Total)
	assert.Equal(t, 1, restoredPlan.Progress.Done)
	assert.Equal(t, 1, asOfMatrixCellCount(restored.Node.MatrixCells, "NET", 1, 2))
}

func TestRiskAnalysis_ListInternalControlsAsOfViaNode(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	riskID := factory.CreateRisk(owner)
	analysisID := factory.CreateRiskAnalysis(owner)
	factory.LinkRiskToAnalysis(owner, riskID, analysisID)
	planID := factory.CreateRiskTreatmentPlan(owner, riskID, analysisID, factory.Attrs{
		"treatment":          "MITIGATED",
		"inherentLikelihood": 3,
		"inherentImpact":     3,
	})
	olderInternalControlID := factory.CreateInternalControl(owner, factory.Attrs{
		"name":     "Older as-of internal control",
		"category": "POLICY",
	})
	newerInternalControlID := factory.CreateInternalControl(owner, factory.Attrs{
		"name":     "Newer as-of internal control",
		"category": "TECHNICAL",
	})
	factory.LinkRiskTreatmentPlanInternalControl(owner, planID, olderInternalControlID)
	factory.LinkRiskTreatmentPlanInternalControl(owner, planID, newerInternalControlID)
	updateInternalControlState(t, owner, olderInternalControlID, "IMPLEMENTED")

	asOf := time.Now().UTC().Format(time.RFC3339Nano)

	updateInternalControlState(t, owner, olderInternalControlID, "NOT_IMPLEMENTED")
	_, err := owner.Do(`
		mutation($input: UpdateInternalControlInput!) {
			updateInternalControl(input: $input) { internalControl { id } }
		}
	`, map[string]any{
		"input": map[string]any{
			"id":       olderInternalControlID,
			"category": "TRAINING",
		},
	})
	require.NoError(t, err)

	queryInternalControls := func(asOf *string, first int, after *string, filter map[string]any) asOfInternalControlConnection {
		t.Helper()

		result := queryRiskTreatmentPlanInternalControlsAsOf(t, owner, planID, asOf, first, after, filter)
		assert.Equal(t, "RiskTreatmentPlan", result.Typename)
		assert.Nil(t, result.AsOf)

		return result.InternalControls
	}

	firstPage := queryInternalControls(&asOf, 1, nil, nil)
	require.True(t, firstPage.PageInfo.HasNextPage)
	require.NotNil(t, firstPage.PageInfo.EndCursor)
	require.Len(t, firstPage.Edges, 1)

	secondPage := queryInternalControls(&asOf, 1, firstPage.PageInfo.EndCursor, nil)
	require.Len(t, secondPage.Edges, 1)
	assert.False(t, secondPage.PageInfo.HasNextPage)

	historical := map[string]struct{ State, Category string }{
		firstPage.Edges[0].Node.ID: {
			State:    firstPage.Edges[0].Node.State,
			Category: firstPage.Edges[0].Node.Category,
		},
		secondPage.Edges[0].Node.ID: {
			State:    secondPage.Edges[0].Node.State,
			Category: secondPage.Edges[0].Node.Category,
		},
	}
	assert.Contains(t, historical, olderInternalControlID)
	assert.Contains(t, historical, newerInternalControlID)
	assert.Equal(t, "IMPLEMENTED", historical[olderInternalControlID].State)
	assert.Equal(t, "POLICY", historical[olderInternalControlID].Category)
	assert.Equal(t, "TECHNICAL", historical[newerInternalControlID].Category)

	filtered := queryInternalControls(&asOf, 10, nil, map[string]any{"category": "POLICY"})
	require.Len(t, filtered.Edges, 1)
	assert.Equal(t, olderInternalControlID, filtered.Edges[0].Node.ID)

	filteredByState := queryInternalControls(&asOf, 10, nil, map[string]any{"state": "IMPLEMENTED"})
	require.Len(t, filteredByState.Edges, 1)
	assert.Equal(t, olderInternalControlID, filteredByState.Edges[0].Node.ID)

	for name, filter := range map[string]map[string]any{
		"owner":           {"ownerId": owner.GetProfileID().String()},
		"needs attention": {"needsAttention": true},
	} {
		_, err := owner.Do(riskTreatmentPlanInternalControlsAsOfQuery, map[string]any{
			"id":     planID,
			"asOf":   asOf,
			"first":  10,
			"filter": filter,
		})
		testutil.RequireErrorCode(t, err, "INVALID", name)
	}

	live := queryInternalControls(nil, 10, nil, nil)
	require.Len(t, live.Edges, 2)
	states := map[string]string{
		live.Edges[0].Node.ID: live.Edges[0].Node.State,
		live.Edges[1].Node.ID: live.Edges[1].Node.State,
	}
	categories := map[string]string{
		live.Edges[0].Node.ID: live.Edges[0].Node.Category,
		live.Edges[1].Node.ID: live.Edges[1].Node.Category,
	}

	assert.Equal(t, "NOT_IMPLEMENTED", states[olderInternalControlID])
	assert.Equal(t, "TRAINING", categories[olderInternalControlID])
}

func TestRiskAnalysis_DeleteInternalControlKeepsAsOfHistory(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	riskID := factory.CreateRisk(owner)
	analysisID := factory.CreateRiskAnalysis(owner)
	factory.LinkRiskToAnalysis(owner, riskID, analysisID)
	planID := factory.CreateRiskTreatmentPlan(owner, riskID, analysisID, factory.Attrs{
		"treatment":          "MITIGATED",
		"inherentLikelihood": 3,
		"inherentImpact":     3,
	})
	internalControlID := factory.CreateInternalControl(owner, factory.Attrs{"name": "Keep after delete"})
	factory.LinkRiskTreatmentPlanInternalControl(owner, planID, internalControlID)

	asOf := time.Now().UTC().Format(time.RFC3339Nano)

	_, err := owner.Do(`
		mutation($input: UpdateInternalControlInput!) {
			updateInternalControl(input: $input) { internalControl { id name } }
		}
	`, map[string]any{
		"input": map[string]any{
			"id":   internalControlID,
			"name": "Gone live",
		},
	})
	require.NoError(t, err)

	var deleted struct {
		DeleteInternalControl struct {
			DeletedInternalControlID string `json:"deletedInternalControlId"`
		} `json:"deleteInternalControl"`
	}

	err = owner.Execute(`
		mutation($input: DeleteInternalControlInput!) {
			deleteInternalControl(input: $input) { deletedInternalControlId }
		}
	`, map[string]any{
		"input": map[string]any{"internalControlId": internalControlID},
	}, &deleted)
	require.NoError(t, err)
	assert.Equal(t, internalControlID, deleted.DeleteInternalControl.DeletedInternalControlID)

	queryInternalControls := func(asOf *string) []asOfInternalControlNode {
		t.Helper()

		return asOfInternalControlNodes(
			queryRiskTreatmentPlanInternalControlsAsOf(t, owner, planID, asOf, 10, nil, nil).InternalControls,
		)
	}

	assert.Empty(t, queryInternalControls(nil))

	historical := queryInternalControls(&asOf)
	require.Len(t, historical, 1)
	assert.Equal(t, internalControlID, historical[0].ID)
	assert.Equal(t, "Keep after delete", historical[0].Name)
	require.NotNil(t, historical[0].AsOf)
	assert.Equal(t, 1, historical[0].RiskTreatmentPlans.TotalCount)
	require.Len(t, historical[0].RiskTreatmentPlans.Edges, 1)
	assert.Equal(t, planID, historical[0].RiskTreatmentPlans.Edges[0].Node.ID)
	require.NotNil(t, historical[0].RiskTreatmentPlans.Edges[0].Node.AsOf)

	afterDelete := time.Now().UTC().Format(time.RFC3339Nano)
	assert.Empty(t, queryInternalControls(&afterDelete))
}

func TestRiskAnalysis_RiskTreatmentPlanCategoryAsOf(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	analysisID := factory.CreateRiskAnalysis(owner)
	alphaRiskID := factory.CreateRisk(owner, factory.Attrs{"category": "AlphaCat"})
	zuluRiskID := factory.CreateRisk(owner, factory.Attrs{"category": "ZuluCat"})
	factory.LinkRiskToAnalysis(owner, alphaRiskID, analysisID)
	factory.LinkRiskToAnalysis(owner, zuluRiskID, analysisID)
	alphaPlanID := factory.CreateRiskTreatmentPlan(owner, alphaRiskID, analysisID, factory.Attrs{
		"treatment":          "MITIGATED",
		"inherentLikelihood": 2,
		"inherentImpact":     2,
	})
	zuluPlanID := factory.CreateRiskTreatmentPlan(owner, zuluRiskID, analysisID, factory.Attrs{
		"treatment":          "MITIGATED",
		"inherentLikelihood": 3,
		"inherentImpact":     3,
	})

	asOf := time.Now().UTC().Format(time.RFC3339Nano)

	var updateRisk struct {
		UpdateRisk struct {
			Risk struct {
				ID       string `json:"id"`
				Category string `json:"category"`
			} `json:"risk"`
		} `json:"updateRisk"`
	}

	err := owner.Execute(`
		mutation($input: UpdateRiskInput!) {
			updateRisk(input: $input) {
				risk { id category }
			}
		}
	`, map[string]any{
		"input": map[string]any{
			"id":       alphaRiskID,
			"category": "ZzzCat",
		},
	}, &updateRisk)
	require.NoError(t, err)
	assert.Equal(t, "ZzzCat", updateRisk.UpdateRisk.Risk.Category)

	queryPlans := func(asOf *string) []asOfPlanNode {
		t.Helper()

		return asOfPlanNodes(
			queryRiskAnalysisPlansAsOf(
				t,
				owner,
				analysisID,
				asOf,
				10,
				map[string]any{"field": "CATEGORY", "direction": "ASC"},
			),
		)
	}

	live := queryPlans(nil)
	historical := queryPlans(&asOf)

	assert.Equal(t, []string{zuluPlanID, alphaPlanID}, asOfPlanIDs(live))
	assert.Equal(t, []string{alphaPlanID, zuluPlanID}, asOfPlanIDs(historical))

	liveAlpha := asOfPlanByID(t, live, alphaPlanID)
	assert.Equal(t, "ZzzCat", liveAlpha.Category)
	assert.Equal(t, "ZzzCat", liveAlpha.Risk.Category)

	historicalAlpha := asOfPlanByID(t, historical, alphaPlanID)
	assert.Equal(t, "AlphaCat", historicalAlpha.Category)
	assert.Equal(t, "ZzzCat", historicalAlpha.Risk.Category)
}

func TestRiskAnalysis_NestedRiskTreatmentPlansAsOf(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	historicalRiskID := factory.CreateRisk(owner)
	liveRiskID := factory.CreateRisk(owner)
	analysisID := factory.CreateRiskAnalysis(owner)
	factory.LinkRiskToAnalysis(owner, historicalRiskID, analysisID)
	factory.LinkRiskToAnalysis(owner, liveRiskID, analysisID)
	historicalPlanID := factory.CreateRiskTreatmentPlan(owner, historicalRiskID, analysisID, factory.Attrs{
		"treatment":          "MITIGATED",
		"inherentLikelihood": 2,
		"inherentImpact":     2,
	})
	livePlanID := factory.CreateRiskTreatmentPlan(owner, liveRiskID, analysisID, factory.Attrs{
		"treatment":          "MITIGATED",
		"inherentLikelihood": 4,
		"inherentImpact":     4,
	})
	internalControlID := factory.CreateInternalControl(owner, factory.Attrs{"name": "Nested as-of plans"})
	factory.LinkRiskTreatmentPlanInternalControl(owner, historicalPlanID, internalControlID)

	asOf := time.Now().UTC().Format(time.RFC3339Nano)

	factory.UnlinkRiskTreatmentPlanInternalControl(owner, historicalPlanID, internalControlID)
	factory.LinkRiskTreatmentPlanInternalControl(owner, livePlanID, internalControlID)

	historical := queryRiskTreatmentPlanInternalControlsAsOf(t, owner, historicalPlanID, &asOf, 10, nil, nil)
	require.Len(t, historical.InternalControls.Edges, 1)

	historicalInternalControl := historical.InternalControls.Edges[0].Node
	assert.Equal(t, internalControlID, historicalInternalControl.ID)
	require.NotNil(t, historicalInternalControl.AsOf)
	assert.Equal(t, 1, historicalInternalControl.RiskTreatmentPlans.TotalCount)
	require.Len(t, historicalInternalControl.RiskTreatmentPlans.Edges, 1)
	assert.Equal(t, historicalPlanID, historicalInternalControl.RiskTreatmentPlans.Edges[0].Node.ID)
	require.NotNil(t, historicalInternalControl.RiskTreatmentPlans.Edges[0].Node.AsOf)

	live := queryInternalControlRiskTreatmentPlansAsOf(t, owner, internalControlID, nil)
	assert.Equal(t, 1, live.TotalCount)
	require.Len(t, live.Edges, 1)
	assert.Equal(t, livePlanID, live.Edges[0].Node.ID)
	assert.Nil(t, live.Edges[0].Node.AsOf)
}

func TestRiskAnalysis_DeleteRiskRemovesRiskTreatmentPlanHistory(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	riskID := factory.CreateRisk(owner)
	analysisID := factory.CreateRiskAnalysis(owner)
	diagramID := factory.CreateRiskAnalysisDiagram(owner, analysisID)
	scenarioID := factory.CreateRiskAnalysisScenario(owner, diagramID)
	factory.LinkRiskAnalysisScenarioRisk(owner, scenarioID, riskID)

	queryHistoryCount := func() int {
		t.Helper()

		var result struct {
			Node struct {
				RiskAnalysisHistoryCount int `json:"riskAnalysisHistoryCount"`
			} `json:"node"`
		}

		err := owner.Execute(`
			query($id: ID!) {
				node(id: $id) {
					... on Risk { riskAnalysisHistoryCount }
				}
			}
		`, map[string]any{"id": riskID}, &result)
		require.NoError(t, err)

		return result.Node.RiskAnalysisHistoryCount
	}

	assert.Equal(t, 0, queryHistoryCount())

	planID := factory.CreateRiskTreatmentPlan(owner, riskID, analysisID, factory.Attrs{
		"treatment":          "MITIGATED",
		"inherentLikelihood": 3,
		"inherentImpact":     3,
	})

	assert.Equal(t, 1, queryHistoryCount())

	var deleteScenario struct {
		DeleteRiskAnalysisScenario struct {
			DeletedRiskAnalysisScenarioID string `json:"deletedRiskAnalysisScenarioId"`
		} `json:"deleteRiskAnalysisScenario"`
	}

	err := owner.Execute(`
		mutation($input: DeleteRiskAnalysisScenarioInput!) {
			deleteRiskAnalysisScenario(input: $input) {
				deletedRiskAnalysisScenarioId
			}
		}
	`, map[string]any{"input": map[string]any{"riskAnalysisScenarioId": scenarioID}}, &deleteScenario)
	require.NoError(t, err)

	asOf := time.Now().UTC().Format(time.RFC3339Nano)

	var deletePlan struct {
		DeleteRiskTreatmentPlan struct {
			DeletedRiskTreatmentPlanID string `json:"deletedRiskTreatmentPlanId"`
		} `json:"deleteRiskTreatmentPlan"`
	}

	err = owner.Execute(`
		mutation($input: DeleteRiskTreatmentPlanInput!) {
			deleteRiskTreatmentPlan(input: $input) { deletedRiskTreatmentPlanId }
		}
	`, map[string]any{"input": map[string]any{"riskTreatmentPlanId": planID}}, &deletePlan)
	require.NoError(t, err)
	assert.Equal(t, planID, deletePlan.DeleteRiskTreatmentPlan.DeletedRiskTreatmentPlanID)
	assert.Equal(t, 1, queryHistoryCount())

	restored := queryRiskAnalysisPlansAsOf(t, owner, analysisID, &asOf, 10, nil)
	require.Len(t, restored.Node.RiskTreatmentPlans.Edges, 1)
	assert.Equal(t, planID, restored.Node.RiskTreatmentPlans.Edges[0].Node.ID)
	assert.Equal(t, riskID, restored.Node.RiskTreatmentPlans.Edges[0].Node.Risk.ID)
	assert.NotEmpty(t, restored.Node.RiskTreatmentPlans.Edges[0].Node.Risk.Name)

	var deleteRisk struct {
		DeleteRisk struct {
			DeletedRiskID string `json:"deletedRiskId"`
		} `json:"deleteRisk"`
	}

	err = owner.Execute(`
		mutation($input: DeleteRiskInput!) {
			deleteRisk(input: $input) { deletedRiskId }
		}
	`, map[string]any{"input": map[string]any{"riskId": riskID}}, &deleteRisk)
	require.NoError(t, err)
	assert.Equal(t, riskID, deleteRisk.DeleteRisk.DeletedRiskID)

	wiped := queryRiskAnalysisPlansAsOf(t, owner, analysisID, &asOf, 10, nil)
	assert.Empty(t, wiped.Node.RiskTreatmentPlans.Edges)
}
