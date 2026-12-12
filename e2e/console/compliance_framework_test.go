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

// compliancePortalID creates a compliance portal for the caller's organization.
func compliancePortalID(t *testing.T, c *testutil.Client) string {
	t.Helper()

	return factory.CreateCompliancePortal(c)
}

func TestComplianceFramework_Create(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)

	compliancePortalID := compliancePortalID(t, owner)
	frameworkID := factory.CreateFramework(owner)

	var result struct {
		CreateComplianceFramework struct {
			ComplianceFrameworkEdge struct {
				Node struct {
					ID         string `json:"id"`
					Status     string `json:"status"`
					Visibility string `json:"visibility"`
				} `json:"node"`
			} `json:"complianceFrameworkEdge"`
		} `json:"createComplianceFramework"`
	}

	err := owner.Execute(`
		mutation($input: CreateComplianceFrameworkInput!) {
			createComplianceFramework(input: $input) {
				complianceFrameworkEdge { node { id status visibility } }
			}
		}
	`, map[string]any{
		"input": map[string]any{
			"compliancePortalId": compliancePortalID,
			"frameworkId":        frameworkID,
			"status":             "COMPLIANT",
		},
	}, &result)
	require.NoError(t, err)
	require.NotEmpty(t, result.CreateComplianceFramework.ComplianceFrameworkEdge.Node.ID)
	assert.Equal(t, "COMPLIANT", result.CreateComplianceFramework.ComplianceFrameworkEdge.Node.Status)
	assert.Equal(t, "PUBLIC", result.CreateComplianceFramework.ComplianceFrameworkEdge.Node.Visibility)
}

func TestComplianceFramework_Status(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)

	compliancePortalID := compliancePortalID(t, owner)
	frameworkID := factory.CreateFramework(owner)

	var createResult struct {
		CreateComplianceFramework struct {
			ComplianceFrameworkEdge struct {
				Node struct {
					ID     string `json:"id"`
					Status string `json:"status"`
				} `json:"node"`
			} `json:"complianceFrameworkEdge"`
		} `json:"createComplianceFramework"`
	}

	err := owner.Execute(`
		mutation($input: CreateComplianceFrameworkInput!) {
			createComplianceFramework(input: $input) {
				complianceFrameworkEdge { node { id status } }
			}
		}
	`, map[string]any{
		"input": map[string]any{
			"compliancePortalId": compliancePortalID,
			"frameworkId":        frameworkID,
			"status":             "IN_PROGRESS",
		},
	}, &createResult)
	require.NoError(t, err)

	cfID := createResult.CreateComplianceFramework.ComplianceFrameworkEdge.Node.ID
	require.NotEmpty(t, cfID)
	assert.Equal(t, "IN_PROGRESS", createResult.CreateComplianceFramework.ComplianceFrameworkEdge.Node.Status)

	var updateResult struct {
		UpdateComplianceFramework struct {
			ComplianceFramework struct {
				ID     string `json:"id"`
				Status string `json:"status"`
			} `json:"complianceFramework"`
		} `json:"updateComplianceFramework"`
	}

	err = owner.Execute(`
		mutation($input: UpdateComplianceFrameworkInput!) {
			updateComplianceFramework(input: $input) {
				complianceFramework { id status }
			}
		}
	`, map[string]any{
		"input": map[string]any{
			"id":     cfID,
			"status": "COMPLIANT",
		},
	}, &updateResult)
	require.NoError(t, err)
	assert.Equal(t, cfID, updateResult.UpdateComplianceFramework.ComplianceFramework.ID)
	assert.Equal(t, "COMPLIANT", updateResult.UpdateComplianceFramework.ComplianceFramework.Status)
}

func TestComplianceFramework_UpdateRankMultiplePortals(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)

	portal1ID := compliancePortalID(t, owner)
	portal2ID := compliancePortalID(t, owner)

	createComplianceFramework := func(portalID string) string {
		t.Helper()

		frameworkID := factory.CreateFramework(owner)

		var result struct {
			CreateComplianceFramework struct {
				ComplianceFrameworkEdge struct {
					Node struct {
						ID string `json:"id"`
					} `json:"node"`
				} `json:"complianceFrameworkEdge"`
			} `json:"createComplianceFramework"`
		}

		err := owner.Execute(`
			mutation($input: CreateComplianceFrameworkInput!) {
				createComplianceFramework(input: $input) {
					complianceFrameworkEdge { node { id } }
				}
			}
		`, map[string]any{
			"input": map[string]any{
				"compliancePortalId": portalID,
				"frameworkId":        frameworkID,
				"status":             "COMPLIANT",
			},
		}, &result)
		require.NoError(t, err)

		return result.CreateComplianceFramework.ComplianceFrameworkEdge.Node.ID
	}

	// Create 3 compliance frameworks in portal 1 (ranks 1, 2, 3) and 3 in portal 2 (ranks 1, 2, 3).
	p1f1 := createComplianceFramework(portal1ID)
	p1f2 := createComplianceFramework(portal1ID)
	p1f3 := createComplianceFramework(portal1ID)

	p2f1 := createComplianceFramework(portal2ID)
	p2f2 := createComplianceFramework(portal2ID)
	p2f3 := createComplianceFramework(portal2ID)

	var updateResult struct {
		UpdateComplianceFramework struct {
			ComplianceFramework struct {
				ID   string `json:"id"`
				Rank int    `json:"rank"`
			} `json:"complianceFramework"`
		} `json:"updateComplianceFramework"`
	}

	// Moving rank 2 -> 1 in portal 1 must not shift portal 2's ranks.
	err := owner.Execute(`
		mutation($input: UpdateComplianceFrameworkInput!) {
			updateComplianceFramework(input: $input) {
				complianceFramework { id rank }
			}
		}
	`, map[string]any{
		"input": map[string]any{
			"id":   p1f2,
			"rank": 1,
		},
	}, &updateResult)
	require.NoError(t, err)
	assert.Equal(t, p1f2, updateResult.UpdateComplianceFramework.ComplianceFramework.ID)
	assert.Equal(t, 1, updateResult.UpdateComplianceFramework.ComplianceFramework.Rank)

	queryRanks := func(portalID string) map[string]int {
		t.Helper()

		var result struct {
			Node struct {
				ComplianceFrameworks struct {
					Edges []struct {
						Node struct {
							ID         string `json:"id"`
							Rank       int    `json:"rank"`
							Visibility string `json:"visibility"`
						} `json:"node"`
					} `json:"edges"`
				} `json:"complianceFrameworks"`
			} `json:"node"`
		}

		err := owner.Execute(`
			query($id: ID!) {
				node(id: $id) {
					... on CompliancePortal {
						complianceFrameworks(first: 10) {
							edges {
								node {
									id
									rank
									visibility
								}
							}
						}
					}
				}
			}
		`, map[string]any{"id": portalID}, &result)
		require.NoError(t, err)

		ranks := make(map[string]int)

		for _, edge := range result.Node.ComplianceFrameworks.Edges {
			if edge.Node.Visibility == "PUBLIC" {
				ranks[edge.Node.ID] = edge.Node.Rank
			}
		}

		return ranks
	}

	assert.Equal(t, map[string]int{
		p1f2: 1,
		p1f1: 2,
		p1f3: 3,
	}, queryRanks(portal1ID))

	assert.Equal(t, map[string]int{
		p2f1: 1,
		p2f2: 2,
		p2f3: 3,
	}, queryRanks(portal2ID))
}
