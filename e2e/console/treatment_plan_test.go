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

const (
	createTreatmentPlanMutation = `
		mutation($input: CreateTreatmentPlanInput!) {
			createTreatmentPlan(input: $input) {
				treatmentPlanEdge {
					node {
						id
						title
						description
						dueDate
						owner { id }
						organization { id }
						findings(first: 10) {
							totalCount
							edges { node { id } }
						}
						createdAt
						updatedAt
					}
				}
			}
		}
	`

	updateTreatmentPlanMutation = `
		mutation($input: UpdateTreatmentPlanInput!) {
			updateTreatmentPlan(input: $input) {
				treatmentPlan {
					id
					title
					description
					dueDate
					owner { id }
					createdAt
					updatedAt
				}
			}
		}
	`

	deleteTreatmentPlanMutation = `
		mutation($input: DeleteTreatmentPlanInput!) {
			deleteTreatmentPlan(input: $input) {
				deletedTreatmentPlanId
			}
		}
	`

	createTreatmentPlanFindingMappingMutation = `
		mutation($input: CreateTreatmentPlanFindingMappingInput!) {
			createTreatmentPlanFindingMapping(input: $input) {
				treatmentPlanEdge { node { id } }
				findingEdge { node { id } }
			}
		}
	`

	deleteTreatmentPlanFindingMappingMutation = `
		mutation($input: DeleteTreatmentPlanFindingMappingInput!) {
			deleteTreatmentPlanFindingMapping(input: $input) {
				deletedTreatmentPlanId
				deletedFindingId
			}
		}
	`

	createTreatmentPlanTaskMappingMutation = `
		mutation($input: CreateTreatmentPlanTaskMappingInput!) {
			createTreatmentPlanTaskMapping(input: $input) {
				treatmentPlanEdge { node { id } }
				taskEdge { node { id } }
			}
		}
	`

	deleteTreatmentPlanTaskMappingMutation = `
		mutation($input: DeleteTreatmentPlanTaskMappingInput!) {
			deleteTreatmentPlanTaskMapping(input: $input) {
				deletedTreatmentPlanId
				deletedTaskId
			}
		}
	`

	treatmentPlanNodeQuery = `
		query($id: ID!) {
			node(id: $id) {
				... on TreatmentPlan {
					id
					title
					findings(first: 10) {
						totalCount
						edges { node { id } }
					}
					tasks(first: 10) {
						totalCount
						edges { node { id } }
					}
				}
			}
		}
	`

	findingNodeQuery = `
		query($id: ID!) {
			node(id: $id) {
				... on Finding {
					treatmentPlans(first: 10) {
						totalCount
						edges { node { id title } }
					}
					tasks(first: 10) {
						totalCount
						edges { node { id } }
					}
				}
			}
		}
	`

	taskNodeQuery = `
		query($id: ID!) {
			node(id: $id) {
				... on Task {
					treatmentPlans(first: 10) {
						totalCount
						edges { node { id } }
					}
					findings(first: 10) {
						totalCount
						edges { node { id } }
					}
				}
			}
		}
	`
)

type (
	idNode struct {
		ID string `json:"id"`
	}

	idConnection struct {
		TotalCount int `json:"totalCount"`
		Edges      []struct {
			Node idNode `json:"node"`
		} `json:"edges"`
	}

	treatmentPlanNode struct {
		ID           string       `json:"id"`
		Title        string       `json:"title"`
		Description  *string      `json:"description"`
		DueDate      *string      `json:"dueDate"`
		Owner        *idNode      `json:"owner"`
		Organization idNode       `json:"organization"`
		Findings     idConnection `json:"findings"`
		CreatedAt    string       `json:"createdAt"`
		UpdatedAt    string       `json:"updatedAt"`
	}
)

func (c idConnection) ids() []string {
	ids := make([]string, 0, len(c.Edges))
	for _, edge := range c.Edges {
		ids = append(ids, edge.Node.ID)
	}

	return ids
}

func createFindingForTreatmentPlan(t *testing.T, c *testutil.Client) string {
	t.Helper()

	var result struct {
		CreateFinding struct {
			FindingEdge struct {
				Node idNode `json:"node"`
			} `json:"findingEdge"`
		} `json:"createFinding"`
	}

	err := c.Execute(`
		mutation($input: CreateFindingInput!) {
			createFinding(input: $input) {
				findingEdge { node { id } }
			}
		}
	`, map[string]any{
		"input": map[string]any{
			"organizationId": c.GetOrganizationID().String(),
			"kind":           "MINOR_NONCONFORMITY",
			"title":          factory.SafeName("Finding"),
			"ownerId":        factory.CreateUser(c),
			"status":         "OPEN",
			"priority":       "HIGH",
		},
	}, &result)
	require.NoError(t, err)

	return result.CreateFinding.FindingEdge.Node.ID
}

func createTreatmentPlan(t *testing.T, c *testutil.Client, input map[string]any) treatmentPlanNode {
	t.Helper()

	if input == nil {
		input = map[string]any{}
	}

	input["organizationId"] = c.GetOrganizationID().String()
	if _, ok := input["title"]; !ok {
		input["title"] = factory.SafeName("Plan")
	}

	var result struct {
		CreateTreatmentPlan struct {
			TreatmentPlanEdge struct {
				Node treatmentPlanNode `json:"node"`
			} `json:"treatmentPlanEdge"`
		} `json:"createTreatmentPlan"`
	}

	err := c.Execute(createTreatmentPlanMutation, map[string]any{"input": input}, &result)
	require.NoError(t, err)

	return result.CreateTreatmentPlan.TreatmentPlanEdge.Node
}

func linkTreatmentPlanFinding(t *testing.T, c *testutil.Client, planID, findingID string) {
	t.Helper()

	err := c.Execute(createTreatmentPlanFindingMappingMutation, map[string]any{
		"input": map[string]any{"treatmentPlanId": planID, "findingId": findingID},
	}, nil)
	require.NoError(t, err)
}

func linkTreatmentPlanTask(t *testing.T, c *testutil.Client, planID, taskID string) {
	t.Helper()

	err := c.Execute(createTreatmentPlanTaskMappingMutation, map[string]any{
		"input": map[string]any{
			"treatmentPlanId": planID,
			"taskId":          taskID,
			"type":            "CORRECTIVE_ACTION",
		},
	}, nil)
	require.NoError(t, err)
}

func TestTreatmentPlan_Create(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)

	t.Run("with required fields", func(t *testing.T) {
		t.Parallel()

		plan := createTreatmentPlan(t, owner, map[string]any{"title": "Restore access reviews"})

		assert.NotEmpty(t, plan.ID)
		assert.Equal(t, "Restore access reviews", plan.Title)
		assert.Nil(t, plan.Description)
		assert.Nil(t, plan.DueDate)
		assert.Nil(t, plan.Owner)
		assert.Equal(t, owner.GetOrganizationID().String(), plan.Organization.ID)
		assert.Zero(t, plan.Findings.TotalCount)
		assert.Equal(t, plan.CreatedAt, plan.UpdatedAt)
	})

	t.Run("with all fields and a finding", func(t *testing.T) {
		t.Parallel()

		findingID := createFindingForTreatmentPlan(t, owner)
		profileID := factory.CreateUser(owner)
		plan := createTreatmentPlan(t, owner, map[string]any{
			"title":       "Rotate credentials",
			"description": "Rotate all shared credentials",
			"ownerId":     profileID,
			"dueDate":     "2027-01-15T00:00:00Z",
			"findingId":   findingID,
		})

		require.NotNil(t, plan.Description)
		assert.Equal(t, "Rotate all shared credentials", *plan.Description)
		require.NotNil(t, plan.Owner)
		assert.Equal(t, profileID, plan.Owner.ID)
		require.NotNil(t, plan.DueDate)
		assert.Contains(t, *plan.DueDate, "2027-01-15")
		assert.Equal(t, []string{findingID}, plan.Findings.ids())
	})

	t.Run("rejects HTML in title", func(t *testing.T) {
		t.Parallel()

		_, err := owner.Do(createTreatmentPlanMutation, map[string]any{
			"input": map[string]any{
				"organizationId": owner.GetOrganizationID().String(),
				"title":          "<script>alert(1)</script>",
			},
		})
		require.Error(t, err)
	})

	t.Run("rejects empty title", func(t *testing.T) {
		t.Parallel()

		_, err := owner.Do(createTreatmentPlanMutation, map[string]any{
			"input": map[string]any{
				"organizationId": owner.GetOrganizationID().String(),
				"title":          "",
			},
		})
		require.Error(t, err)
	})
}

func TestTreatmentPlan_UpdateAndDelete(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	findingID := createFindingForTreatmentPlan(t, owner)
	profileID := factory.CreateUser(owner)

	plan := createTreatmentPlan(t, owner, map[string]any{
		"description": "Initial",
		"ownerId":     profileID,
		"dueDate":     "2027-01-15T00:00:00Z",
		"findingId":   findingID,
	})

	var updated struct {
		UpdateTreatmentPlan struct {
			TreatmentPlan treatmentPlanNode `json:"treatmentPlan"`
		} `json:"updateTreatmentPlan"`
	}

	err := owner.Execute(updateTreatmentPlanMutation, map[string]any{
		"input": map[string]any{
			"id":          plan.ID,
			"title":       "Updated plan",
			"description": nil,
			"ownerId":     nil,
			"dueDate":     nil,
		},
	}, &updated)
	require.NoError(t, err)

	got := updated.UpdateTreatmentPlan.TreatmentPlan
	assert.Equal(t, "Updated plan", got.Title)
	assert.Nil(t, got.Description)
	assert.Nil(t, got.Owner)
	assert.Nil(t, got.DueDate)

	origCreatedAt, err := time.Parse(time.RFC3339Nano, plan.CreatedAt)
	require.NoError(t, err)
	gotCreatedAt, err := time.Parse(time.RFC3339Nano, got.CreatedAt)
	require.NoError(t, err)
	gotUpdatedAt, err := time.Parse(time.RFC3339Nano, got.UpdatedAt)
	require.NoError(t, err)
	assert.WithinDuration(t, origCreatedAt, gotCreatedAt, time.Microsecond)
	assert.True(t, gotUpdatedAt.After(gotCreatedAt), "updatedAt advances on update")

	var deleted struct {
		DeleteTreatmentPlan struct {
			DeletedTreatmentPlanID string `json:"deletedTreatmentPlanId"`
		} `json:"deleteTreatmentPlan"`
	}

	err = owner.Execute(deleteTreatmentPlanMutation, map[string]any{
		"input": map[string]any{"treatmentPlanId": plan.ID},
	}, &deleted)
	require.NoError(t, err)
	assert.Equal(t, plan.ID, deleted.DeleteTreatmentPlan.DeletedTreatmentPlanID)

	var listed struct {
		Node struct {
			TreatmentPlans idConnection `json:"treatmentPlans"`
		} `json:"node"`
	}

	err = owner.Execute(findingNodeQuery, map[string]any{"id": findingID}, &listed)
	require.NoError(t, err)
	assert.Zero(t, listed.Node.TreatmentPlans.TotalCount)
}

func TestTreatmentPlan_FindingAndTaskLinks(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	findingA := createFindingForTreatmentPlan(t, owner)
	findingB := createFindingForTreatmentPlan(t, owner)
	taskA := factory.CreateTask(owner, nil)
	taskB := factory.CreateTask(owner, nil)
	unrelatedTask := factory.CreateTask(owner, nil)

	planA := createTreatmentPlan(t, owner, map[string]any{"findingId": findingA})
	planB := createTreatmentPlan(t, owner, nil)

	linkTreatmentPlanFinding(t, owner, planA.ID, findingB)
	linkTreatmentPlanFinding(t, owner, planB.ID, findingA)
	linkTreatmentPlanTask(t, owner, planA.ID, taskA)
	linkTreatmentPlanTask(t, owner, planA.ID, taskB)
	linkTreatmentPlanTask(t, owner, planB.ID, taskB)

	_, err := owner.Do(createTreatmentPlanFindingMappingMutation, map[string]any{
		"input": map[string]any{"treatmentPlanId": planA.ID, "findingId": findingA},
	})
	testutil.RequireErrorCode(t, err, "CONFLICT", "linking the same finding twice")

	_, err = owner.Do(createTreatmentPlanTaskMappingMutation, map[string]any{
		"input": map[string]any{"treatmentPlanId": planA.ID, "taskId": taskA, "type": "CORRECTIVE_ACTION"},
	})
	testutil.RequireErrorCode(t, err, "CONFLICT", "linking the same task twice")

	var planNode struct {
		Node struct {
			Findings idConnection `json:"findings"`
			Tasks    idConnection `json:"tasks"`
		} `json:"node"`
	}

	err = owner.Execute(treatmentPlanNodeQuery, map[string]any{"id": planA.ID}, &planNode)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{findingA, findingB}, planNode.Node.Findings.ids())
	assert.ElementsMatch(t, []string{taskA, taskB}, planNode.Node.Tasks.ids())

	var findingNode struct {
		Node struct {
			TreatmentPlans idConnection `json:"treatmentPlans"`
			Tasks          idConnection `json:"tasks"`
		} `json:"node"`
	}

	err = owner.Execute(findingNodeQuery, map[string]any{"id": findingA}, &findingNode)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{planA.ID, planB.ID}, findingNode.Node.TreatmentPlans.ids())
	assert.ElementsMatch(t, []string{taskA, taskB}, findingNode.Node.Tasks.ids())
	assert.Equal(t, 2, findingNode.Node.Tasks.TotalCount, "a task reached through two plans is counted once")

	var taskNode struct {
		Node struct {
			TreatmentPlans idConnection `json:"treatmentPlans"`
			Findings       idConnection `json:"findings"`
		} `json:"node"`
	}

	err = owner.Execute(taskNodeQuery, map[string]any{"id": taskB}, &taskNode)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{planA.ID, planB.ID}, taskNode.Node.TreatmentPlans.ids())
	assert.ElementsMatch(t, []string{findingA, findingB}, taskNode.Node.Findings.ids())
	assert.Equal(t, 2, taskNode.Node.Findings.TotalCount, "a finding reached through two plans is counted once")

	err = owner.Execute(taskNodeQuery, map[string]any{"id": unrelatedTask}, &taskNode)
	require.NoError(t, err)
	assert.Zero(t, taskNode.Node.TreatmentPlans.TotalCount)
	assert.Zero(t, taskNode.Node.Findings.TotalCount)

	var unlinkedTask struct {
		DeleteTreatmentPlanTaskMapping struct {
			DeletedTreatmentPlanID string `json:"deletedTreatmentPlanId"`
			DeletedTaskID          string `json:"deletedTaskId"`
		} `json:"deleteTreatmentPlanTaskMapping"`
	}

	err = owner.Execute(deleteTreatmentPlanTaskMappingMutation, map[string]any{
		"input": map[string]any{"treatmentPlanId": planA.ID, "taskId": taskB},
	}, &unlinkedTask)
	require.NoError(t, err)
	assert.Equal(t, planA.ID, unlinkedTask.DeleteTreatmentPlanTaskMapping.DeletedTreatmentPlanID)
	assert.Equal(t, taskB, unlinkedTask.DeleteTreatmentPlanTaskMapping.DeletedTaskID)

	var unlinkedFinding struct {
		DeleteTreatmentPlanFindingMapping struct {
			DeletedTreatmentPlanID string `json:"deletedTreatmentPlanId"`
			DeletedFindingID       string `json:"deletedFindingId"`
		} `json:"deleteTreatmentPlanFindingMapping"`
	}

	err = owner.Execute(deleteTreatmentPlanFindingMappingMutation, map[string]any{
		"input": map[string]any{"treatmentPlanId": planA.ID, "findingId": findingB},
	}, &unlinkedFinding)
	require.NoError(t, err)
	assert.Equal(t, planA.ID, unlinkedFinding.DeleteTreatmentPlanFindingMapping.DeletedTreatmentPlanID)
	assert.Equal(t, findingB, unlinkedFinding.DeleteTreatmentPlanFindingMapping.DeletedFindingID)

	err = owner.Execute(taskNodeQuery, map[string]any{"id": taskB}, &taskNode)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{planB.ID}, taskNode.Node.TreatmentPlans.ids())
	assert.ElementsMatch(t, []string{findingA}, taskNode.Node.Findings.ids(), "taskB only reaches findingA through planB")

	err = owner.Execute(findingNodeQuery, map[string]any{"id": findingB}, &findingNode)
	require.NoError(t, err)
	assert.Zero(t, findingNode.Node.TreatmentPlans.TotalCount)
	assert.Zero(t, findingNode.Node.Tasks.TotalCount)

	_, err = owner.Do(deleteTreatmentPlanMutation, map[string]any{
		"input": map[string]any{"treatmentPlanId": planB.ID},
	})
	require.NoError(t, err)

	err = owner.Execute(taskNodeQuery, map[string]any{"id": taskB}, &taskNode)
	require.NoError(t, err)
	assert.Zero(t, taskNode.Node.TreatmentPlans.TotalCount)
	assert.Zero(t, taskNode.Node.Findings.TotalCount)
}

func TestTreatmentPlan_RBAC(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	admin := testutil.NewClientInOrg(t, testutil.RoleAdmin, owner)
	viewer := testutil.NewClientInOrg(t, testutil.RoleViewer, owner)
	findingID := createFindingForTreatmentPlan(t, owner)
	taskID := factory.CreateTask(owner, nil)
	plan := createTreatmentPlan(t, owner, nil)

	t.Run("admin can create", func(t *testing.T) {
		t.Parallel()

		created := createTreatmentPlan(t, admin, nil)
		assert.NotEmpty(t, created.ID)
	})

	t.Run("viewer can read", func(t *testing.T) {
		t.Parallel()

		var result struct {
			Node *struct {
				ID string `json:"id"`
			} `json:"node"`
		}

		err := viewer.Execute(treatmentPlanNodeQuery, map[string]any{"id": plan.ID}, &result)
		require.NoError(t, err)
		require.NotNil(t, result.Node)
		assert.Equal(t, plan.ID, result.Node.ID)
	})

	t.Run("viewer cannot create", func(t *testing.T) {
		t.Parallel()

		_, err := viewer.Do(createTreatmentPlanMutation, map[string]any{
			"input": map[string]any{
				"organizationId": owner.GetOrganizationID().String(),
				"title":          "Nope",
			},
		})
		testutil.RequireForbiddenError(t, err, "viewer cannot create")
	})

	t.Run("viewer cannot update", func(t *testing.T) {
		t.Parallel()

		_, err := viewer.Do(updateTreatmentPlanMutation, map[string]any{
			"input": map[string]any{"id": plan.ID, "title": "Nope"},
		})
		testutil.RequireForbiddenError(t, err, "viewer cannot update")
	})

	t.Run("viewer cannot delete", func(t *testing.T) {
		t.Parallel()

		_, err := viewer.Do(deleteTreatmentPlanMutation, map[string]any{
			"input": map[string]any{"treatmentPlanId": plan.ID},
		})
		testutil.RequireForbiddenError(t, err, "viewer cannot delete")
	})

	t.Run("viewer cannot link finding", func(t *testing.T) {
		t.Parallel()

		_, err := viewer.Do(createTreatmentPlanFindingMappingMutation, map[string]any{
			"input": map[string]any{"treatmentPlanId": plan.ID, "findingId": findingID},
		})
		testutil.RequireForbiddenError(t, err, "viewer cannot link finding")
	})

	t.Run("viewer cannot link task", func(t *testing.T) {
		t.Parallel()

		_, err := viewer.Do(createTreatmentPlanTaskMappingMutation, map[string]any{
			"input": map[string]any{"treatmentPlanId": plan.ID, "taskId": taskID, "type": "CORRECTIVE_ACTION"},
		})
		testutil.RequireForbiddenError(t, err, "viewer cannot link task")
	})
}

func TestTreatmentPlan_AuditorReadsFindingWithoutTasks(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	auditor := testutil.NewClientInOrg(t, testutil.RoleAuditor, owner)
	findingID := createFindingForTreatmentPlan(t, owner)
	taskID := factory.CreateTask(owner, nil)
	plan := createTreatmentPlan(t, owner, nil)
	linkTreatmentPlanFinding(t, owner, plan.ID, findingID)
	linkTreatmentPlanTask(t, owner, plan.ID, taskID)

	var details struct {
		Node struct {
			ID           string  `json:"id"`
			Title        string  `json:"title"`
			CanListTasks bool    `json:"canListTasks"`
			CanUpdate    bool    `json:"canUpdate"`
			Owner        *idNode `json:"owner"`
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
				}
			}
		}
	`, map[string]any{"id": findingID}, &details)
	assert.Equal(t, findingID, details.Node.ID)
	assert.False(t, details.Node.CanListTasks)
	assert.False(t, details.Node.CanUpdate)

	_, err := auditor.Do(`
		query($id: ID!) {
			node(id: $id) {
				... on Finding {
					treatmentPlans(first: 10) {
						edges { node { id tasks(first: 10) { edges { node { id } } } } }
					}
				}
			}
		}
	`, map[string]any{"id": findingID})
	testutil.RequireForbiddenError(t, err, "auditor cannot list tasks of a finding's treatment plans")
}

func TestTreatmentPlan_TenantIsolation(t *testing.T) {
	t.Parallel()
	owner1 := testutil.NewClient(t, testutil.RoleOwner)
	owner2 := testutil.NewClient(t, testutil.RoleOwner)
	findingID := createFindingForTreatmentPlan(t, owner1)
	plan := createTreatmentPlan(t, owner1, nil)
	otherFindingID := createFindingForTreatmentPlan(t, owner2)
	otherPlan := createTreatmentPlan(t, owner2, nil)
	otherTaskID := factory.CreateTask(owner2, nil)
	otherProfileID := factory.CreateUser(owner2)

	t.Run("other org cannot read plan", func(t *testing.T) {
		t.Parallel()

		var result struct {
			Node *struct {
				ID string `json:"id"`
			} `json:"node"`
		}

		err := owner2.Execute(treatmentPlanNodeQuery, map[string]any{"id": plan.ID}, &result)
		testutil.AssertNodeNotAccessible(t, err, result.Node == nil, "TreatmentPlan")
	})

	t.Run("other org cannot create plan in this organization", func(t *testing.T) {
		t.Parallel()

		_, err := owner2.Do(createTreatmentPlanMutation, map[string]any{
			"input": map[string]any{
				"organizationId": owner1.GetOrganizationID().String(),
				"title":          "Nope",
			},
		})
		require.Error(t, err)
	})

	t.Run("cannot create plan on finding of another org", func(t *testing.T) {
		t.Parallel()

		_, err := owner1.Do(createTreatmentPlanMutation, map[string]any{
			"input": map[string]any{
				"organizationId": owner1.GetOrganizationID().String(),
				"findingId":      otherFindingID,
				"title":          "Cross org finding",
			},
		})
		require.Error(t, err)
	})

	t.Run("other org cannot delete plan", func(t *testing.T) {
		t.Parallel()

		_, err := owner2.Do(deleteTreatmentPlanMutation, map[string]any{
			"input": map[string]any{"treatmentPlanId": plan.ID},
		})
		require.Error(t, err)
	})

	t.Run("cannot link finding of another org", func(t *testing.T) {
		t.Parallel()

		_, err := owner1.Do(createTreatmentPlanFindingMappingMutation, map[string]any{
			"input": map[string]any{"treatmentPlanId": plan.ID, "findingId": otherFindingID},
		})
		require.Error(t, err)
	})

	t.Run("cannot link task of another org", func(t *testing.T) {
		t.Parallel()

		_, err := owner1.Do(createTreatmentPlanTaskMappingMutation, map[string]any{
			"input": map[string]any{"treatmentPlanId": plan.ID, "taskId": otherTaskID, "type": "CORRECTIVE_ACTION"},
		})
		require.Error(t, err)
	})

	t.Run("cannot link own finding to another org plan", func(t *testing.T) {
		t.Parallel()

		_, err := owner1.Do(createTreatmentPlanFindingMappingMutation, map[string]any{
			"input": map[string]any{"treatmentPlanId": otherPlan.ID, "findingId": findingID},
		})
		require.Error(t, err)
	})

	t.Run("cannot assign owner from another org", func(t *testing.T) {
		t.Parallel()

		_, err := owner1.Do(createTreatmentPlanMutation, map[string]any{
			"input": map[string]any{
				"organizationId": owner1.GetOrganizationID().String(),
				"title":          "Cross org owner",
				"ownerId":        otherProfileID,
			},
		})
		require.Error(t, err)
	})
}
