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
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

func TestFinding_CreateNonconformity(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	profileID := factory.CreateUser(owner)

	query := `
		mutation CreateFinding($input: CreateFindingInput!) {
			createFinding(input: $input) {
				findingEdge {
					node {
						id
						kind
						referenceId
						title
						description
						rootCause
						correctiveAction
						status
						priority
					}
				}
			}
		}
	`

	var result struct {
		CreateFinding struct {
			FindingEdge struct {
				Node struct {
					ID               string `json:"id"`
					Kind             string `json:"kind"`
					ReferenceID      string `json:"referenceId"`
					Title            string `json:"title"`
					Description      string `json:"description"`
					RootCause        string `json:"rootCause"`
					CorrectiveAction string `json:"correctiveAction"`
					Status           string `json:"status"`
					Priority         string `json:"priority"`
				} `json:"node"`
			} `json:"findingEdge"`
		} `json:"createFinding"`
	}

	err := owner.Execute(query, map[string]any{
		"input": map[string]any{
			"organizationId":   owner.GetOrganizationID().String(),
			"kind":             "MINOR_NONCONFORMITY",
			"title":            "Access review gap",
			"description":      "Unauthorized access detected",
			"rootCause":        "Insufficient access controls",
			"correctiveAction": "Implement MFA",
			"ownerId":          profileID,
			"status":           "OPEN",
			"priority":         "HIGH",
		},
	}, &result)
	require.NoError(t, err)

	node := result.CreateFinding.FindingEdge.Node
	assert.NotEmpty(t, node.ID)
	assert.Equal(t, "MINOR_NONCONFORMITY", node.Kind)
	assert.Equal(t, "Access review gap", node.Title)
	assert.Equal(t, "Unauthorized access detected", node.Description)
	assert.Equal(t, "Insufficient access controls", node.RootCause)
	assert.Equal(t, "Implement MFA", node.CorrectiveAction)
	assert.Equal(t, "OPEN", node.Status)
	assert.Equal(t, "HIGH", node.Priority)
}

func TestFinding_CreateObservation(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	profileID := factory.CreateUser(owner)

	query := `
		mutation CreateFinding($input: CreateFindingInput!) {
			createFinding(input: $input) {
				findingEdge {
					node {
						id
						kind
						description
						source
						status
						priority
					}
				}
			}
		}
	`

	var result struct {
		CreateFinding struct {
			FindingEdge struct {
				Node struct {
					ID          string `json:"id"`
					Kind        string `json:"kind"`
					Description string `json:"description"`
					Source      string `json:"source"`
					Status      string `json:"status"`
					Priority    string `json:"priority"`
				} `json:"node"`
			} `json:"findingEdge"`
		} `json:"createFinding"`
	}

	err := owner.Execute(query, map[string]any{
		"input": map[string]any{
			"organizationId": owner.GetOrganizationID().String(),
			"kind":           "OBSERVATION",
			"title":          "Access review gap",
			"description":    "Improve security training program",
			"source":         "Internal Audit",
			"ownerId":        profileID,
			"status":         "OPEN",
			"priority":       "MEDIUM",
		},
	}, &result)
	require.NoError(t, err)

	node := result.CreateFinding.FindingEdge.Node
	assert.NotEmpty(t, node.ID)
	assert.Equal(t, "OBSERVATION", node.Kind)
	assert.Equal(t, "Improve security training program", node.Description)
	assert.Equal(t, "Internal Audit", node.Source)
	assert.Equal(t, "OPEN", node.Status)
	assert.Equal(t, "MEDIUM", node.Priority)
}

func TestFinding_Update(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	profileID := factory.CreateUser(owner)

	createQuery := `
		mutation CreateFinding($input: CreateFindingInput!) {
			createFinding(input: $input) {
				findingEdge {
					node {
						id
					}
				}
			}
		}
	`

	var createResult struct {
		CreateFinding struct {
			FindingEdge struct {
				Node struct {
					ID string `json:"id"`
				} `json:"node"`
			} `json:"findingEdge"`
		} `json:"createFinding"`
	}

	err := owner.Execute(createQuery, map[string]any{
		"input": map[string]any{
			"organizationId": owner.GetOrganizationID().String(),
			"kind":           "MINOR_NONCONFORMITY",
			"title":          "Access review gap",
			"description":    "Original description",
			"ownerId":        profileID,
			"status":         "OPEN",
			"priority":       "LOW",
		},
	}, &createResult)
	require.NoError(t, err)

	findingID := createResult.CreateFinding.FindingEdge.Node.ID

	query := `
		mutation UpdateFinding($input: UpdateFindingInput!) {
			updateFinding(input: $input) {
				finding {
					id
					description
					rootCause
					correctiveAction
					status
					priority
				}
			}
		}
	`

	var result struct {
		UpdateFinding struct {
			Finding struct {
				ID               string `json:"id"`
				Description      string `json:"description"`
				RootCause        string `json:"rootCause"`
				CorrectiveAction string `json:"correctiveAction"`
				Status           string `json:"status"`
				Priority         string `json:"priority"`
			} `json:"finding"`
		} `json:"updateFinding"`
	}

	err = owner.Execute(query, map[string]any{
		"input": map[string]any{
			"id":               findingID,
			"description":      "Updated description",
			"rootCause":        "Updated root cause",
			"correctiveAction": "New corrective action",
			"status":           "IN_PROGRESS",
			"priority":         "HIGH",
		},
	}, &result)
	require.NoError(t, err)

	f := result.UpdateFinding.Finding
	assert.Equal(t, findingID, f.ID)
	assert.Equal(t, "Updated description", f.Description)
	assert.Equal(t, "Updated root cause", f.RootCause)
	assert.Equal(t, "New corrective action", f.CorrectiveAction)
	assert.Equal(t, "IN_PROGRESS", f.Status)
	assert.Equal(t, "HIGH", f.Priority)
}

func TestFinding_Delete(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	profileID := factory.CreateUser(owner)

	createQuery := `
		mutation CreateFinding($input: CreateFindingInput!) {
			createFinding(input: $input) {
				findingEdge {
					node {
						id
					}
				}
			}
		}
	`

	var createResult struct {
		CreateFinding struct {
			FindingEdge struct {
				Node struct {
					ID string `json:"id"`
				} `json:"node"`
			} `json:"findingEdge"`
		} `json:"createFinding"`
	}

	err := owner.Execute(createQuery, map[string]any{
		"input": map[string]any{
			"organizationId": owner.GetOrganizationID().String(),
			"kind":           "OBSERVATION",
			"title":          "Access review gap",
			"ownerId":        profileID,
			"status":         "OPEN",
			"priority":       "LOW",
		},
	}, &createResult)
	require.NoError(t, err)

	findingID := createResult.CreateFinding.FindingEdge.Node.ID

	query := `
		mutation DeleteFinding($input: DeleteFindingInput!) {
			deleteFinding(input: $input) {
				deletedFindingId
			}
		}
	`

	var result struct {
		DeleteFinding struct {
			DeletedFindingID string `json:"deletedFindingId"`
		} `json:"deleteFinding"`
	}

	err = owner.Execute(query, map[string]any{
		"input": map[string]any{
			"findingId": findingID,
		},
	}, &result)
	require.NoError(t, err)
	assert.Equal(t, findingID, result.DeleteFinding.DeletedFindingID)
}

func TestFinding_List(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	profileID := factory.CreateUser(owner)

	createQuery := `
		mutation CreateFinding($input: CreateFindingInput!) {
			createFinding(input: $input) {
				findingEdge {
					node {
						id
					}
				}
			}
		}
	`

	for i := range 3 {
		var createResult struct {
			CreateFinding struct {
				FindingEdge struct {
					Node struct {
						ID string `json:"id"`
					} `json:"node"`
				} `json:"findingEdge"`
			} `json:"createFinding"`
		}

		err := owner.Execute(createQuery, map[string]any{
			"input": map[string]any{
				"organizationId": owner.GetOrganizationID().String(),
				"kind":           "MINOR_NONCONFORMITY",
				"title":          "Access review gap",
				"description":    fmt.Sprintf("Finding %d", i),
				"ownerId":        profileID,
				"status":         "OPEN",
				"priority":       "MEDIUM",
			},
		}, &createResult)
		require.NoError(t, err)
	}

	query := `
		query GetFindings($id: ID!) {
			node(id: $id) {
				... on Organization {
					findings(first: 10) {
						edges {
							node {
								id
								kind
								referenceId
								status
								priority
							}
						}
						totalCount
					}
				}
			}
		}
	`

	var result struct {
		Node struct {
			Findings struct {
				Edges []struct {
					Node struct {
						ID          string `json:"id"`
						Kind        string `json:"kind"`
						ReferenceID string `json:"referenceId"`
						Status      string `json:"status"`
						Priority    string `json:"priority"`
					} `json:"node"`
				} `json:"edges"`
				TotalCount int `json:"totalCount"`
			} `json:"findings"`
		} `json:"node"`
	}

	err := owner.Execute(query, map[string]any{
		"id": owner.GetOrganizationID().String(),
	}, &result)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, result.Node.Findings.TotalCount, 3)
}

func TestFinding_ListWithKindFilter(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	profileID := factory.CreateUser(owner)

	createQuery := `
		mutation CreateFinding($input: CreateFindingInput!) {
			createFinding(input: $input) {
				findingEdge {
					node {
						id
					}
				}
			}
		}
	`

	kinds := []string{"MINOR_NONCONFORMITY", "MAJOR_NONCONFORMITY", "OBSERVATION", "EXCEPTION"}
	for _, kind := range kinds {
		var createResult struct {
			CreateFinding struct {
				FindingEdge struct {
					Node struct {
						ID string `json:"id"`
					} `json:"node"`
				} `json:"findingEdge"`
			} `json:"createFinding"`
		}

		err := owner.Execute(createQuery, map[string]any{
			"input": map[string]any{
				"organizationId": owner.GetOrganizationID().String(),
				"kind":           kind,
				"title":          "Access review gap",
				"ownerId":        profileID,
				"status":         "OPEN",
				"priority":       "LOW",
			},
		}, &createResult)
		require.NoError(t, err)
	}

	query := `
		query GetFindings($id: ID!, $filter: FindingFilter) {
			node(id: $id) {
				... on Organization {
					findings(first: 10, filter: $filter) {
						edges {
							node {
								id
								kind
							}
						}
						totalCount
					}
				}
			}
		}
	`

	var result struct {
		Node struct {
			Findings struct {
				Edges []struct {
					Node struct {
						ID   string `json:"id"`
						Kind string `json:"kind"`
					} `json:"node"`
				} `json:"edges"`
				TotalCount int `json:"totalCount"`
			} `json:"findings"`
		} `json:"node"`
	}

	err := owner.Execute(query, map[string]any{
		"id":     owner.GetOrganizationID().String(),
		"filter": map[string]any{"kind": "OBSERVATION"},
	}, &result)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, result.Node.Findings.TotalCount, 1)

	for _, edge := range result.Node.Findings.Edges {
		assert.Equal(t, "OBSERVATION", edge.Node.Kind)
	}
}

func TestFinding_ListWithAuditFilter(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	profileID := factory.CreateUser(owner)
	frameworkID := factory.CreateFramework(owner)
	auditID := factory.CreateAudit(owner, frameworkID)
	otherAuditID := factory.CreateAudit(owner, frameworkID)

	createQuery := `
		mutation CreateFinding($input: CreateFindingInput!) {
			createFinding(input: $input) {
				findingEdge {
					node {
						id
					}
				}
			}
		}
	`

	createFinding := func() string {
		var createResult struct {
			CreateFinding struct {
				FindingEdge struct {
					Node struct {
						ID string `json:"id"`
					} `json:"node"`
				} `json:"findingEdge"`
			} `json:"createFinding"`
		}

		err := owner.Execute(createQuery, map[string]any{
			"input": map[string]any{
				"organizationId": owner.GetOrganizationID().String(),
				"kind":           "OBSERVATION",
				"title":          "Access review gap",
				"ownerId":        profileID,
				"status":         "OPEN",
				"priority":       "LOW",
			},
		}, &createResult)
		require.NoError(t, err)

		return createResult.CreateFinding.FindingEdge.Node.ID
	}

	linkQuery := `
		mutation CreateFindingAuditMapping($input: CreateFindingAuditMappingInput!) {
			createFindingAuditMapping(input: $input) {
				findingEdge {
					node {
						id
					}
				}
			}
		}
	`

	linkFinding := func(findingID string, auditID string, referenceID string) {
		var linkResult struct {
			CreateFindingAuditMapping struct {
				FindingEdge struct {
					Node struct {
						ID string `json:"id"`
					} `json:"node"`
				} `json:"findingEdge"`
			} `json:"createFindingAuditMapping"`
		}

		err := owner.Execute(linkQuery, map[string]any{
			"input": map[string]any{
				"findingId":   findingID,
				"auditId":     auditID,
				"referenceId": referenceID,
			},
		}, &linkResult)
		require.NoError(t, err)
	}

	linkedFindingID := createFinding()
	otherFindingID := createFinding()
	unlinkedFindingID := createFinding()

	linkFinding(linkedFindingID, auditID, "OBS/001")
	linkFinding(otherFindingID, otherAuditID, "OBS/002")

	query := `
		query GetFindings($id: ID!, $filter: FindingFilter) {
			node(id: $id) {
				... on Organization {
					findings(first: 100, filter: $filter) {
						edges {
							node {
								id
							}
						}
						totalCount
					}
				}
			}
		}
	`

	var result struct {
		Node struct {
			Findings struct {
				Edges []struct {
					Node struct {
						ID string `json:"id"`
					} `json:"node"`
				} `json:"edges"`
				TotalCount int `json:"totalCount"`
			} `json:"findings"`
		} `json:"node"`
	}

	err := owner.Execute(query, map[string]any{
		"id":     owner.GetOrganizationID().String(),
		"filter": map[string]any{"auditId": auditID},
	}, &result)
	require.NoError(t, err)

	require.Equal(t, 1, result.Node.Findings.TotalCount)
	require.Len(t, result.Node.Findings.Edges, 1)
	assert.Equal(t, linkedFindingID, result.Node.Findings.Edges[0].Node.ID)

	err = owner.Execute(query, map[string]any{
		"id":     owner.GetOrganizationID().String(),
		"filter": map[string]any{"auditId": otherAuditID},
	}, &result)
	require.NoError(t, err)

	require.Len(t, result.Node.Findings.Edges, 1)
	assert.Equal(t, otherFindingID, result.Node.Findings.Edges[0].Node.ID)

	err = owner.Execute(query, map[string]any{
		"id": owner.GetOrganizationID().String(),
	}, &result)
	require.NoError(t, err)

	findingIDs := make([]string, 0, len(result.Node.Findings.Edges))
	for _, edge := range result.Node.Findings.Edges {
		findingIDs = append(findingIDs, edge.Node.ID)
	}

	assert.Contains(t, findingIDs, unlinkedFindingID)
}

func TestFinding_CreateAuditMapping(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	profileID := factory.CreateUser(owner)
	frameworkID := factory.CreateFramework(owner)
	auditID := factory.CreateAudit(owner, frameworkID)

	// Create a finding first
	createQuery := `
		mutation CreateFinding($input: CreateFindingInput!) {
			createFinding(input: $input) {
				findingEdge {
					node {
						id
					}
				}
			}
		}
	`

	var createResult struct {
		CreateFinding struct {
			FindingEdge struct {
				Node struct {
					ID string `json:"id"`
				} `json:"node"`
			} `json:"findingEdge"`
		} `json:"createFinding"`
	}

	err := owner.Execute(createQuery, map[string]any{
		"input": map[string]any{
			"organizationId": owner.GetOrganizationID().String(),
			"kind":           "MINOR_NONCONFORMITY",
			"title":          "Access review gap",
			"ownerId":        profileID,
			"status":         "OPEN",
			"priority":       "HIGH",
		},
	}, &createResult)
	require.NoError(t, err)

	findingID := createResult.CreateFinding.FindingEdge.Node.ID

	// Link finding to audit
	linkQuery := `
		mutation CreateFindingAuditMapping($input: CreateFindingAuditMappingInput!) {
			createFindingAuditMapping(input: $input) {
				findingEdge {
					node {
						id
					}
				}
				auditEdge {
					referenceId
					node {
						id
					}
				}
			}
		}
	`

	var linkResult struct {
		CreateFindingAuditMapping struct {
			FindingEdge struct {
				Node struct {
					ID string `json:"id"`
				} `json:"node"`
			} `json:"findingEdge"`
			AuditEdge struct {
				ReferenceID string `json:"referenceId"`
				Node        struct {
					ID string `json:"id"`
				} `json:"node"`
			} `json:"auditEdge"`
		} `json:"createFindingAuditMapping"`
	}

	err = owner.Execute(linkQuery, map[string]any{
		"input": map[string]any{
			"findingId":   findingID,
			"auditId":     auditID,
			"referenceId": "MinNC/001",
		},
	}, &linkResult)
	require.NoError(t, err)
	assert.Equal(t, findingID, linkResult.CreateFindingAuditMapping.FindingEdge.Node.ID)
	assert.Equal(t, auditID, linkResult.CreateFindingAuditMapping.AuditEdge.Node.ID)
	assert.Equal(t, "MinNC/001", linkResult.CreateFindingAuditMapping.AuditEdge.ReferenceID)

	err = owner.Execute(linkQuery, map[string]any{
		"input": map[string]any{
			"findingId":   findingID,
			"auditId":     auditID,
			"referenceId": "MinNC/002",
		},
	}, &linkResult)
	require.NoError(t, err)
	assert.Equal(t, "MinNC/002", linkResult.CreateFindingAuditMapping.AuditEdge.ReferenceID)

	// Verify audits appear on finding
	auditsQuery := `
		query GetFinding($id: ID!) {
			node(id: $id) {
				... on Finding {
					audits(first: 10) {
						edges {
							referenceId
							node {
								id
							}
						}
						totalCount
					}
				}
			}
		}
	`

	var auditsResult struct {
		Node struct {
			Audits struct {
				Edges []struct {
					ReferenceID string `json:"referenceId"`
					Node        struct {
						ID string `json:"id"`
					} `json:"node"`
				} `json:"edges"`
				TotalCount int `json:"totalCount"`
			} `json:"audits"`
		} `json:"node"`
	}

	err = owner.Execute(auditsQuery, map[string]any{
		"id": findingID,
	}, &auditsResult)
	require.NoError(t, err)
	assert.Equal(t, 1, auditsResult.Node.Audits.TotalCount)
	assert.Equal(t, auditID, auditsResult.Node.Audits.Edges[0].Node.ID)
	assert.Equal(t, "MinNC/002", auditsResult.Node.Audits.Edges[0].ReferenceID)
}

func TestFinding_DeleteAuditMapping(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	profileID := factory.CreateUser(owner)
	frameworkID := factory.CreateFramework(owner)
	auditID := factory.CreateAudit(owner, frameworkID)

	// Create a finding
	createQuery := `
		mutation CreateFinding($input: CreateFindingInput!) {
			createFinding(input: $input) {
				findingEdge {
					node {
						id
					}
				}
			}
		}
	`

	var createResult struct {
		CreateFinding struct {
			FindingEdge struct {
				Node struct {
					ID string `json:"id"`
				} `json:"node"`
			} `json:"findingEdge"`
		} `json:"createFinding"`
	}

	err := owner.Execute(createQuery, map[string]any{
		"input": map[string]any{
			"organizationId": owner.GetOrganizationID().String(),
			"kind":           "OBSERVATION",
			"title":          "Access review gap",
			"ownerId":        profileID,
			"status":         "OPEN",
			"priority":       "LOW",
		},
	}, &createResult)
	require.NoError(t, err)

	findingID := createResult.CreateFinding.FindingEdge.Node.ID

	// Link finding to audit
	linkQuery := `
		mutation CreateFindingAuditMapping($input: CreateFindingAuditMappingInput!) {
			createFindingAuditMapping(input: $input) {
				findingEdge {
					node { id }
				}
				auditEdge {
					node { id }
				}
			}
		}
	`

	var linkResult struct {
		CreateFindingAuditMapping struct {
			FindingEdge struct {
				Node struct {
					ID string `json:"id"`
				} `json:"node"`
			} `json:"findingEdge"`
			AuditEdge struct {
				Node struct {
					ID string `json:"id"`
				} `json:"node"`
			} `json:"auditEdge"`
		} `json:"createFindingAuditMapping"`
	}

	err = owner.Execute(linkQuery, map[string]any{
		"input": map[string]any{
			"findingId":   findingID,
			"auditId":     auditID,
			"referenceId": "MajNC/001",
		},
	}, &linkResult)
	require.NoError(t, err)

	// Delete the mapping
	unlinkQuery := `
		mutation DeleteFindingAuditMapping($input: DeleteFindingAuditMappingInput!) {
			deleteFindingAuditMapping(input: $input) {
				deletedFindingId
				deletedAuditId
			}
		}
	`

	var unlinkResult struct {
		DeleteFindingAuditMapping struct {
			DeletedFindingID string `json:"deletedFindingId"`
			DeletedAuditID   string `json:"deletedAuditId"`
		} `json:"deleteFindingAuditMapping"`
	}

	err = owner.Execute(unlinkQuery, map[string]any{
		"input": map[string]any{
			"findingId": findingID,
			"auditId":   auditID,
		},
	}, &unlinkResult)
	require.NoError(t, err)
	assert.Equal(t, findingID, unlinkResult.DeleteFindingAuditMapping.DeletedFindingID)
	assert.Equal(t, auditID, unlinkResult.DeleteFindingAuditMapping.DeletedAuditID)

	// Verify no audits on finding
	auditsQuery := `
		query GetFinding($id: ID!) {
			node(id: $id) {
				... on Finding {
					audits(first: 10) {
						totalCount
					}
				}
			}
		}
	`

	var auditsResult struct {
		Node struct {
			Audits struct {
				TotalCount int `json:"totalCount"`
			} `json:"audits"`
		} `json:"node"`
	}

	err = owner.Execute(auditsQuery, map[string]any{
		"id": findingID,
	}, &auditsResult)
	require.NoError(t, err)
	assert.Equal(t, 0, auditsResult.Node.Audits.TotalCount)
}

func TestFinding_StatusAndPriorityValues(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	profileID := factory.CreateUser(owner)

	createQuery := `
		mutation CreateFinding($input: CreateFindingInput!) {
			createFinding(input: $input) {
				findingEdge {
					node {
						id
						status
						priority
					}
				}
			}
		}
	`

	t.Run(
		"status values",
		func(t *testing.T) {
			t.Parallel()

			riskID := factory.CreateRisk(owner)
			statuses := []string{"OPEN", "IN_PROGRESS", "CLOSED", "RISK_ACCEPTED", "MITIGATED", "FALSE_POSITIVE"}

			for _, status := range statuses {
				t.Run(
					status,
					func(t *testing.T) {
						t.Parallel()

						var result struct {
							CreateFinding struct {
								FindingEdge struct {
									Node struct {
										ID     string `json:"id"`
										Status string `json:"status"`
									} `json:"node"`
								} `json:"findingEdge"`
							} `json:"createFinding"`
						}

						input := map[string]any{
							"organizationId": owner.GetOrganizationID().String(),
							"kind":           "MINOR_NONCONFORMITY",
							"title":          "Access review gap",
							"ownerId":        profileID,
							"status":         status,
							"priority":       "LOW",
						}

						if status == "RISK_ACCEPTED" {
							input["riskId"] = riskID
						}

						err := owner.Execute(createQuery, map[string]any{
							"input": input,
						}, &result)
						require.NoError(t, err)
						assert.Equal(t, status, result.CreateFinding.FindingEdge.Node.Status)
					},
				)
			}
		},
	)

	t.Run(
		"priority values",
		func(t *testing.T) {
			t.Parallel()

			priorities := []string{"LOW", "MEDIUM", "HIGH"}

			for _, priority := range priorities {
				t.Run(
					priority,
					func(t *testing.T) {
						t.Parallel()

						var result struct {
							CreateFinding struct {
								FindingEdge struct {
									Node struct {
										ID       string `json:"id"`
										Priority string `json:"priority"`
									} `json:"node"`
								} `json:"findingEdge"`
							} `json:"createFinding"`
						}

						err := owner.Execute(createQuery, map[string]any{
							"input": map[string]any{
								"organizationId": owner.GetOrganizationID().String(),
								"kind":           "OBSERVATION",
								"title":          "Access review gap",
								"ownerId":        profileID,
								"status":         "OPEN",
								"priority":       priority,
							},
						}, &result)
						require.NoError(t, err)
						assert.Equal(t, priority, result.CreateFinding.FindingEdge.Node.Priority)
					},
				)
			}
		},
	)
}

func TestFinding_LinkTask(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	profileID := factory.CreateUser(owner)
	taskID := factory.CreateTask(owner, nil)

	var created struct {
		CreateFinding struct {
			FindingEdge struct {
				Node struct {
					ID string `json:"id"`
				} `json:"node"`
			} `json:"findingEdge"`
		} `json:"createFinding"`
	}

	err := owner.Execute(`
		mutation($input: CreateFindingInput!) {
			createFinding(input: $input) {
				findingEdge { node { id } }
			}
		}
	`, map[string]any{
		"input": map[string]any{
			"organizationId": owner.GetOrganizationID().String(),
			"kind":           "OBSERVATION",
			"title":          "Access review gap",
			"ownerId":        profileID,
			"status":         "OPEN",
			"priority":       "LOW",
		},
	}, &created)
	require.NoError(t, err)

	findingID := created.CreateFinding.FindingEdge.Node.ID

	err = owner.Execute(`
		mutation($input: CreateFindingTaskMappingInput!) {
			createFindingTaskMapping(input: $input) {
				taskEdge { node { id } }
			}
		}
	`, map[string]any{
		"input": map[string]any{
			"findingId": findingID,
			"taskId":    taskID,
		},
	}, nil)
	require.NoError(t, err)

	var listed struct {
		Node struct {
			Tasks struct {
				TotalCount int `json:"totalCount"`
				Edges      []struct {
					Node struct {
						ID string `json:"id"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"tasks"`
		} `json:"node"`
	}

	err = owner.Execute(`
		query($id: ID!) {
			node(id: $id) {
				... on Finding {
					tasks(first: 10) {
						totalCount
						edges { node { id } }
					}
				}
			}
		}
	`, map[string]any{"id": findingID}, &listed)
	require.NoError(t, err)
	assert.Equal(t, 1, listed.Node.Tasks.TotalCount)
	require.Len(t, listed.Node.Tasks.Edges, 1)
	assert.Equal(t, taskID, listed.Node.Tasks.Edges[0].Node.ID)

	var taskFindings struct {
		Node struct {
			Findings struct {
				TotalCount int `json:"totalCount"`
				Edges      []struct {
					Node struct {
						ID string `json:"id"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"findings"`
		} `json:"node"`
	}

	err = owner.Execute(`
		query($id: ID!) {
			node(id: $id) {
				... on Task {
					findings(first: 10) {
						totalCount
						edges { node { id } }
					}
				}
			}
		}
	`, map[string]any{"id": taskID}, &taskFindings)
	require.NoError(t, err)
	assert.Equal(t, 1, taskFindings.Node.Findings.TotalCount)
	require.Len(t, taskFindings.Node.Findings.Edges, 1)
	assert.Equal(t, findingID, taskFindings.Node.Findings.Edges[0].Node.ID)

	var unlinked struct {
		DeleteFindingTaskMapping struct {
			DeletedFindingID string `json:"deletedFindingId"`
			DeletedTaskID    string `json:"deletedTaskId"`
		} `json:"deleteFindingTaskMapping"`
	}

	err = owner.Execute(`
		mutation($input: DeleteFindingTaskMappingInput!) {
			deleteFindingTaskMapping(input: $input) {
				deletedFindingId
				deletedTaskId
			}
		}
	`, map[string]any{
		"input": map[string]any{
			"findingId": findingID,
			"taskId":    taskID,
		},
	}, &unlinked)
	require.NoError(t, err)
	assert.Equal(t, findingID, unlinked.DeleteFindingTaskMapping.DeletedFindingID)
	assert.Equal(t, taskID, unlinked.DeleteFindingTaskMapping.DeletedTaskID)

	var afterUnlink struct {
		Node struct {
			Tasks struct {
				TotalCount int `json:"totalCount"`
				Edges      []struct {
					Node struct {
						ID string `json:"id"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"tasks"`
		} `json:"node"`
	}

	err = owner.Execute(`
		query($id: ID!) {
			node(id: $id) {
				... on Finding {
					tasks(first: 10) {
						totalCount
						edges { node { id } }
					}
				}
			}
		}
	`, map[string]any{"id": findingID}, &afterUnlink)
	require.NoError(t, err)
	assert.Equal(t, 0, afterUnlink.Node.Tasks.TotalCount)
	assert.Empty(t, afterUnlink.Node.Tasks.Edges)

	err = owner.Execute(`
		query($id: ID!) {
			node(id: $id) {
				... on Task {
					findings(first: 10) {
						totalCount
						edges { node { id } }
					}
				}
			}
		}
	`, map[string]any{"id": taskID}, &taskFindings)
	require.NoError(t, err)
	assert.Equal(t, 0, taskFindings.Node.Findings.TotalCount)
	assert.Empty(t, taskFindings.Node.Findings.Edges)
}

func TestFinding_AuditorReadsFindingWithoutTasks(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	auditor := testutil.NewClientInOrg(t, testutil.RoleAuditor, owner)
	profileID := factory.CreateUser(owner)
	taskID := factory.CreateTask(owner, nil)

	var created struct {
		CreateFinding struct {
			FindingEdge struct {
				Node struct {
					ID string `json:"id"`
				} `json:"node"`
			} `json:"findingEdge"`
		} `json:"createFinding"`
	}

	owner.MustExecute(`
		mutation($input: CreateFindingInput!) {
			createFinding(input: $input) {
				findingEdge { node { id } }
			}
		}
	`, map[string]any{
		"input": map[string]any{
			"organizationId": owner.GetOrganizationID().String(),
			"kind":           "MINOR_NONCONFORMITY",
			"title":          "Missing access review evidence",
			"ownerId":        profileID,
			"status":         "OPEN",
			"priority":       "HIGH",
		},
	}, &created)

	findingID := created.CreateFinding.FindingEdge.Node.ID

	owner.MustExecute(`
		mutation($input: CreateFindingTaskMappingInput!) {
			createFindingTaskMapping(input: $input) {
				taskEdge { node { id } }
			}
		}
	`, map[string]any{
		"input": map[string]any{
			"findingId": findingID,
			"taskId":    taskID,
		},
	}, nil)

	var details struct {
		Node struct {
			ID           string `json:"id"`
			Title        string `json:"title"`
			CanListTasks bool   `json:"canListTasks"`
			CanUpdate    bool   `json:"canUpdate"`
			Owner        struct {
				ID string `json:"id"`
			} `json:"owner"`
			Audits struct {
				TotalCount int `json:"totalCount"`
			} `json:"audits"`
		} `json:"node"`
	}

	auditor.MustExecute(`
		query($id: ID!) {
			node(id: $id) {
				... on Finding {
					id
					title
					canListTasks: permission(action: "core:task:list")
					canUpdate: permission(action: "core:finding:update")
					owner { id }
					audits(first: 0) { totalCount }
				}
			}
		}
	`, map[string]any{"id": findingID}, &details)
	assert.Equal(t, findingID, details.Node.ID)
	assert.Equal(t, "Missing access review evidence", details.Node.Title)
	assert.False(t, details.Node.CanListTasks)
	assert.False(t, details.Node.CanUpdate)
	assert.Equal(t, profileID, details.Node.Owner.ID)

	_, err := auditor.Do(`
		query($id: ID!) {
			node(id: $id) {
				... on Finding {
					tasks(first: 10) { edges { node { id } } }
				}
			}
		}
	`, map[string]any{"id": findingID})
	testutil.RequireForbiddenError(t, err, "auditor cannot list finding tasks")
}

// TestFinding_TenantIsolation covers GHSA-c74x-79w6-63jh: a finding must not
// be able to store a risk_id belonging to another organization, whether set
// on create or on a later update. Before the fix, FindingService.Create/
// Update persisted an attacker-supplied riskId with no scoped ownership
// check, and findingResolver.Risk authorized the finding (caller's org)
// instead of the risk, letting the caller read another org's risk through
// the dataloader's NewScopeFromObjectID(riskID) scope.

func TestFinding_ListWithQuery(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	profileID := factory.CreateUser(owner)

	createQuery := `
		mutation CreateFinding($input: CreateFindingInput!) {
			createFinding(input: $input) {
				findingEdge {
					node {
						id
						referenceId
					}
				}
			}
		}
	`

	createFinding := func(title string) (string, string) {
		var created struct {
			CreateFinding struct {
				FindingEdge struct {
					Node struct {
						ID          string `json:"id"`
						ReferenceID string `json:"referenceId"`
					} `json:"node"`
				} `json:"findingEdge"`
			} `json:"createFinding"`
		}

		err := owner.Execute(createQuery, map[string]any{
			"input": map[string]any{
				"organizationId": owner.GetOrganizationID().String(),
				"kind":           "OBSERVATION",
				"title":          title,
				"ownerId":        profileID,
				"status":         "OPEN",
				"priority":       "LOW",
			},
		}, &created)
		require.NoError(t, err)

		return created.CreateFinding.FindingEdge.Node.ID, created.CreateFinding.FindingEdge.Node.ReferenceID
	}

	linkedID, linkedReference := createFinding("Picker alpha gap")
	createFinding("Picker beta control")

	query := `
		query GetFindings($id: ID!, $filter: FindingFilter) {
			node(id: $id) {
				... on Organization {
					findings(first: 10, filter: $filter) {
						edges {
							node { id }
						}
						totalCount
					}
				}
			}
		}
	`

	var result struct {
		Node struct {
			Findings struct {
				Edges []struct {
					Node struct {
						ID string `json:"id"`
					} `json:"node"`
				} `json:"edges"`
				TotalCount int `json:"totalCount"`
			} `json:"findings"`
		} `json:"node"`
	}

	ids := func() []string {
		found := make([]string, 0, len(result.Node.Findings.Edges))
		for _, edge := range result.Node.Findings.Edges {
			found = append(found, edge.Node.ID)
		}

		return found
	}

	err := owner.Execute(query, map[string]any{
		"id":     owner.GetOrganizationID().String(),
		"filter": map[string]any{"query": "alpha gap"},
	}, &result)
	require.NoError(t, err)
	assert.Equal(t, 1, result.Node.Findings.TotalCount)
	assert.Equal(t, []string{linkedID}, ids())

	err = owner.Execute(query, map[string]any{
		"id":     owner.GetOrganizationID().String(),
		"filter": map[string]any{"query": linkedReference},
	}, &result)
	require.NoError(t, err)
	assert.Equal(t, []string{linkedID}, ids())

	err = owner.Execute(query, map[string]any{
		"id":     owner.GetOrganizationID().String(),
		"filter": map[string]any{"query": "alph"},
	}, &result)
	require.NoError(t, err)
	assert.Equal(t, []string{linkedID}, ids())

	digits := linkedReference[strings.LastIndex(linkedReference, "-")+1:]
	err = owner.Execute(query, map[string]any{
		"id":     owner.GetOrganizationID().String(),
		"filter": map[string]any{"query": digits},
	}, &result)
	require.NoError(t, err)
	assert.Equal(t, []string{linkedID}, ids())

	err = owner.Execute(query, map[string]any{
		"id":     owner.GetOrganizationID().String(),
		"filter": map[string]any{"query": "%"},
	}, &result)
	require.NoError(t, err)
	assert.Equal(t, 2, result.Node.Findings.TotalCount)
}

func TestFinding_CountForAudit(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	profileID := factory.CreateUser(owner)
	frameworkID := factory.CreateFramework(owner)
	auditID := factory.CreateAudit(owner, frameworkID)

	createQuery := `
		mutation CreateFinding($input: CreateFindingInput!) {
			createFinding(input: $input) {
				findingEdge {
					node {
						id
					}
				}
			}
		}
	`

	createFinding := func(kind string) string {
		var created struct {
			CreateFinding struct {
				FindingEdge struct {
					Node struct {
						ID string `json:"id"`
					} `json:"node"`
				} `json:"findingEdge"`
			} `json:"createFinding"`
		}

		err := owner.Execute(createQuery, map[string]any{
			"input": map[string]any{
				"organizationId": owner.GetOrganizationID().String(),
				"kind":           kind,
				"title":          "Audit count " + kind,
				"ownerId":        profileID,
				"status":         "OPEN",
				"priority":       "LOW",
			},
		}, &created)
		require.NoError(t, err)

		return created.CreateFinding.FindingEdge.Node.ID
	}

	linkQuery := `
		mutation CreateFindingAuditMapping($input: CreateFindingAuditMappingInput!) {
			createFindingAuditMapping(input: $input) {
				findingEdge {
					node {
						id
					}
				}
			}
		}
	`

	linkFinding := func(findingID string, referenceID string) {
		err := owner.Execute(linkQuery, map[string]any{
			"input": map[string]any{
				"findingId":   findingID,
				"auditId":     auditID,
				"referenceId": referenceID,
			},
		}, nil)
		require.NoError(t, err)
	}

	observationID := createFinding("OBSERVATION")
	exceptionID := createFinding("EXCEPTION")

	linkFinding(observationID, "OBS/001")
	linkFinding(exceptionID, "EXC/001")

	query := `
		query AuditFindings($id: ID!, $filter: FindingFilter) {
			node(id: $id) {
				... on Audit {
					findings(first: 10, filter: $filter) {
						edges {
							node { id }
						}
						totalCount
					}
				}
			}
		}
	`

	var result struct {
		Node struct {
			Findings struct {
				Edges []struct {
					Node struct {
						ID string `json:"id"`
					} `json:"node"`
				} `json:"edges"`
				TotalCount int `json:"totalCount"`
			} `json:"findings"`
		} `json:"node"`
	}

	ids := func() []string {
		found := make([]string, 0, len(result.Node.Findings.Edges))
		for _, edge := range result.Node.Findings.Edges {
			found = append(found, edge.Node.ID)
		}

		return found
	}

	err := owner.Execute(query, map[string]any{
		"id": auditID,
	}, &result)
	require.NoError(t, err)
	assert.Equal(t, 2, result.Node.Findings.TotalCount)
	assert.ElementsMatch(t, []string{observationID, exceptionID}, ids())

	err = owner.Execute(query, map[string]any{
		"id":     auditID,
		"filter": map[string]any{"kind": "OBSERVATION"},
	}, &result)
	require.NoError(t, err)
	assert.Equal(t, 1, result.Node.Findings.TotalCount)
	assert.Equal(t, []string{observationID}, ids())
}
