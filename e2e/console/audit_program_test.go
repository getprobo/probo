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
	"maps"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

type auditProgramNode struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Framework struct {
		ID string `json:"id"`
	} `json:"framework"`
	Validity *struct {
		Start *string `json:"start"`
		End   *string `json:"end"`
	} `json:"validity"`
}

type programAuditNode struct {
	ID               string  `json:"id"`
	Name             *string `json:"name"`
	Firm             *string `json:"firm"`
	State            string  `json:"state"`
	AuditProgramRole *string `json:"auditProgramRole"`
	AuditProgram     *struct {
		ID string `json:"id"`
	} `json:"auditProgram"`
	AuditDates *struct {
		Start *string `json:"start"`
		End   *string `json:"end"`
	} `json:"auditDates"`
	Validity *struct {
		Start *string `json:"start"`
		End   *string `json:"end"`
	} `json:"validity"`
	ReportFiles []struct {
		ID string `json:"id"`
	} `json:"reportFiles"`
	Frameworks struct {
		Edges []struct {
			Node struct {
				ID string `json:"id"`
			} `json:"node"`
		} `json:"edges"`
	} `json:"frameworks"`
}

const auditProgramFields = `
	id
	name
	framework { id }
	validity { start end }
`

const programAuditFields = `
	id
	name
	firm
	state
	auditProgramRole
	auditProgram { id }
	auditDates { start end }
	validity { start end }
	reportFiles { id }
	frameworks(first: 10) { edges { node { id } } }
`

func getAuditProgram(t *testing.T, c *testutil.Client, id string) auditProgramNode {
	t.Helper()

	var result struct {
		Node auditProgramNode `json:"node"`
	}

	err := c.Execute(
		`query($id: ID!) { node(id: $id) { ... on AuditProgram {`+auditProgramFields+`} } }`,
		map[string]any{"id": id},
		&result,
	)
	require.NoError(t, err)

	return result.Node
}

func getProgramAudit(t *testing.T, c *testutil.Client, id string) programAuditNode {
	t.Helper()

	var result struct {
		Node programAuditNode `json:"node"`
	}

	err := c.Execute(
		`query($id: ID!) { node(id: $id) { ... on Audit {`+programAuditFields+`} } }`,
		map[string]any{"id": id},
		&result,
	)
	require.NoError(t, err)

	return result.Node
}

func listProgramAudits(t *testing.T, c *testutil.Client, programID string) []programAuditNode {
	t.Helper()

	var result struct {
		Node struct {
			Audits struct {
				TotalCount int `json:"totalCount"`
				Edges      []struct {
					Node programAuditNode `json:"node"`
				} `json:"edges"`
			} `json:"audits"`
		} `json:"node"`
	}

	err := c.Execute(
		`query($id: ID!) {
			node(id: $id) {
				... on AuditProgram {
					audits(first: 50) {
						totalCount
						edges { node {`+programAuditFields+`} }
					}
				}
			}
		}`,
		map[string]any{"id": programID},
		&result,
	)
	require.NoError(t, err)

	audits := make([]programAuditNode, 0, len(result.Node.Audits.Edges))
	for _, edge := range result.Node.Audits.Edges {
		audits = append(audits, edge.Node)
	}

	return audits
}

func createProgramAudit(t *testing.T, c *testutil.Client, input map[string]any) (string, error) {
	t.Helper()

	input["organizationId"] = c.GetOrganizationID().String()

	var result struct {
		CreateAudit struct {
			AuditEdge struct {
				Node struct {
					ID string `json:"id"`
				} `json:"node"`
			} `json:"auditEdge"`
		} `json:"createAudit"`
	}

	err := c.Execute(
		`mutation($input: CreateAuditInput!) {
			createAudit(input: $input) { auditEdge { node { id } } }
		}`,
		map[string]any{"input": input},
		&result,
	)

	return result.CreateAudit.AuditEdge.Node.ID, err
}

func setAuditProgram(c *testutil.Client, auditID string, auditProgramID any) error {
	_, err := c.Do(
		`mutation($input: UpdateAuditInput!) {
			updateAudit(input: $input) { audit { id auditProgram { id } } }
		}`,
		map[string]any{"input": map[string]any{"id": auditID, "auditProgramId": auditProgramID}},
	)

	return err
}

func updateAuditProgramFramework(c *testutil.Client, programID string, frameworkID string) error {
	_, err := c.Do(
		`mutation($input: UpdateAuditProgramInput!) {
			updateAuditProgram(input: $input) { auditProgram { id } }
		}`,
		map[string]any{"input": map[string]any{"id": programID, "frameworkId": frameworkID}},
	)

	return err
}

func TestAuditProgram_Create(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	frameworkID := factory.NewFramework(owner).WithName("Framework for Audit Program").Create()

	var result struct {
		CreateAuditProgram struct {
			AuditProgramEdge struct {
				Node auditProgramNode `json:"node"`
			} `json:"auditProgramEdge"`
		} `json:"createAuditProgram"`
	}

	err := owner.Execute(
		`mutation($input: CreateAuditProgramInput!) {
			createAuditProgram(input: $input) {
				auditProgramEdge { node {`+auditProgramFields+`} }
			}
		}`,
		map[string]any{
			"input": map[string]any{
				"organizationId": owner.GetOrganizationID().String(),
				"frameworkId":    frameworkID,
				"name":           "  ISO 27001 certification  ",
				"validity":       map[string]any{"start": "2026-01-01T00:00:00Z", "end": "2029-01-01T00:00:00Z"},
			},
		},
		&result,
	)
	require.NoError(t, err)

	node := result.CreateAuditProgram.AuditProgramEdge.Node
	assert.NotEmpty(t, node.ID)
	assert.Equal(t, "ISO 27001 certification", node.Name)
	assert.Equal(t, frameworkID, node.Framework.ID)
	require.NotNil(t, node.Validity)
	require.NotNil(t, node.Validity.Start)
	require.NotNil(t, node.Validity.End)
	assert.Contains(t, *node.Validity.Start, "2026-01-01")
	assert.Contains(t, *node.Validity.End, "2029-01-01")
}

func TestAuditProgram_Create_Validation(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	frameworkID := factory.NewFramework(owner).Create()

	tests := []struct {
		name  string
		input map[string]any
	}{
		{name: "blank name", input: map[string]any{"name": "   "}},
		{
			name: "window ends before it starts",
			input: map[string]any{
				"validity": map[string]any{"start": "2027-01-01T00:00:00Z", "end": "2026-01-01T00:00:00Z"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			input := map[string]any{
				"organizationId": owner.GetOrganizationID().String(),
				"frameworkId":    frameworkID,
				"name":           "Program",
			}
			maps.Copy(input, tt.input)

			_, err := owner.Do(
				`mutation($input: CreateAuditProgramInput!) {
					createAuditProgram(input: $input) { auditProgramEdge { node { id } } }
				}`,
				map[string]any{"input": input},
			)
			testutil.RequireErrorCode(t, err, "INVALID")
		})
	}

	t.Run("no framework", func(t *testing.T) {
		t.Parallel()

		_, err := owner.Do(
			`mutation($input: CreateAuditProgramInput!) {
				createAuditProgram(input: $input) { auditProgramEdge { node { id } } }
			}`,
			map[string]any{
				"input": map[string]any{
					"organizationId": owner.GetOrganizationID().String(),
					"name":           "Program",
				},
			},
		)
		require.Error(t, err)
	})

	t.Run("framework of another organization", func(t *testing.T) {
		t.Parallel()

		other := testutil.NewClient(t, testutil.RoleOwner)
		otherFrameworkID := factory.NewFramework(other).Create()

		_, err := owner.Do(
			`mutation($input: CreateAuditProgramInput!) {
				createAuditProgram(input: $input) { auditProgramEdge { node { id } } }
			}`,
			map[string]any{
				"input": map[string]any{
					"organizationId": owner.GetOrganizationID().String(),
					"frameworkId":    otherFrameworkID,
					"name":           "Program",
				},
			},
		)
		testutil.RequireErrorCode(t, err, "NOT_FOUND")
	})
}

func TestAuditProgram_Update_Framework(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	isoID := factory.NewFramework(owner).Create()
	privacyID := factory.NewFramework(owner).Create()

	var created struct {
		CreateAuditProgram struct {
			AuditProgramEdge struct {
				Node auditProgramNode `json:"node"`
			} `json:"auditProgramEdge"`
		} `json:"createAuditProgram"`
	}

	err := owner.Execute(
		`mutation($input: CreateAuditProgramInput!) {
			createAuditProgram(input: $input) { auditProgramEdge { node {`+auditProgramFields+`} } }
		}`,
		map[string]any{
			"input": map[string]any{
				"organizationId": owner.GetOrganizationID().String(),
				"frameworkId":    isoID,
				"name":           "Keep me",
				"validity":       map[string]any{"start": "2026-01-01T00:00:00Z", "end": "2029-01-01T00:00:00Z"},
			},
		},
		&created,
	)
	require.NoError(t, err)

	programID := created.CreateAuditProgram.AuditProgramEdge.Node.ID
	auditID, err := createProgramAudit(t, owner, map[string]any{
		"frameworkIds":   []string{isoID},
		"auditProgramId": programID,
	})
	require.NoError(t, err)

	t.Run("a framework a linked audit does not cover", func(t *testing.T) {
		err := updateAuditProgramFramework(owner, programID, privacyID)
		testutil.RequireErrorCode(t, err, "INVALID")

		program := getAuditProgram(t, owner, programID)
		assert.Equal(t, isoID, program.Framework.ID)
	})

	t.Run("framework of another organization", func(t *testing.T) {
		other := testutil.NewClient(t, testutil.RoleOwner)
		err := updateAuditProgramFramework(owner, programID, factory.NewFramework(other).Create())
		testutil.RequireErrorCode(t, err, "NOT_FOUND")
	})

	t.Run("a framework every linked audit covers", func(t *testing.T) {
		_, err := owner.Do(
			`mutation($input: CreateAuditFrameworkMappingInput!) {
				createAuditFrameworkMapping(input: $input) { frameworkEdge { node { id } } }
			}`,
			map[string]any{"input": map[string]any{"auditId": auditID, "frameworkId": privacyID}},
		)
		require.NoError(t, err)

		require.NoError(t, updateAuditProgramFramework(owner, programID, privacyID))

		program := getAuditProgram(t, owner, programID)
		assert.Equal(t, "Keep me", program.Name)
		require.NotNil(t, program.Validity)
		require.NotNil(t, program.Validity.Start)
		require.NotNil(t, program.Validity.End)
		assert.Contains(t, *program.Validity.Start, "2026-01-01")
		assert.Contains(t, *program.Validity.End, "2029-01-01")
		assert.Equal(t, privacyID, program.Framework.ID)
	})

	t.Run("name only leaves the framework", func(t *testing.T) {
		_, err := owner.Do(
			`mutation($input: UpdateAuditProgramInput!) {
				updateAuditProgram(input: $input) { auditProgram { id } }
			}`,
			map[string]any{"input": map[string]any{"id": programID, "name": "Renamed"}},
		)
		require.NoError(t, err)

		program := getAuditProgram(t, owner, programID)
		assert.Equal(t, "Renamed", program.Name)
		assert.Equal(t, privacyID, program.Framework.ID)
	})
}

func TestAuditProgram_Link(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	frameworkID := factory.NewFramework(owner).Create()
	firstProgramID := factory.NewAuditProgram(owner, frameworkID).WithName("First").Create()
	secondProgramID := factory.NewAuditProgram(owner, frameworkID).WithName("Second").Create()

	auditID := factory.NewAudit(owner, frameworkID).WithAuditProgramID(firstProgramID).Create()

	audit := getProgramAudit(t, owner, auditID)
	require.NotNil(t, audit.AuditProgram)
	assert.Equal(t, firstProgramID, audit.AuditProgram.ID)

	audits := listProgramAudits(t, owner, firstProgramID)
	require.Len(t, audits, 1)
	assert.Equal(t, auditID, audits[0].ID)

	require.NoError(t, setAuditProgram(owner, auditID, secondProgramID))

	audit = getProgramAudit(t, owner, auditID)
	require.NotNil(t, audit.AuditProgram)
	assert.Equal(t, secondProgramID, audit.AuditProgram.ID)
	assert.Empty(t, listProgramAudits(t, owner, firstProgramID))
	assert.Len(t, listProgramAudits(t, owner, secondProgramID), 1)

	require.NoError(t, setAuditProgram(owner, auditID, nil))

	audit = getProgramAudit(t, owner, auditID)
	assert.Equal(t, auditID, audit.ID)
	assert.Nil(t, audit.AuditProgram)
	assert.Empty(t, listProgramAudits(t, owner, secondProgramID))
}

func TestAuditProgram_Link_CoversFramework(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	isoID := factory.NewFramework(owner).Create()
	privacyID := factory.NewFramework(owner).Create()
	programID := factory.NewAuditProgram(owner, isoID).Create()

	isoAuditID := factory.NewAudit(owner, isoID).WithAuditProgramID(programID).Create()
	bothAuditID, err := createProgramAudit(t, owner, map[string]any{
		"frameworkIds":   []string{isoID, privacyID},
		"auditProgramId": programID,
	})
	require.NoError(t, err)

	audits := listProgramAudits(t, owner, programID)

	ids := make([]string, 0, len(audits))
	for _, audit := range audits {
		ids = append(ids, audit.ID)
	}

	assert.ElementsMatch(t, []string{isoAuditID, bothAuditID}, ids)

	_, err = createProgramAudit(t, owner, map[string]any{
		"frameworkIds":   []string{privacyID},
		"auditProgramId": programID,
	})
	testutil.RequireErrorCode(t, err, "INVALID")
}

func TestAuditProgram_Link_Validation(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	frameworkID := factory.NewFramework(owner).Create()
	otherFrameworkID := factory.NewFramework(owner).Create()
	programID := factory.NewAuditProgram(owner, frameworkID).Create()
	otherFrameworkProgramID := factory.NewAuditProgram(owner, otherFrameworkID).Create()

	t.Run("program of another organization", func(t *testing.T) {
		t.Parallel()

		other := testutil.NewClient(t, testutil.RoleOwner)
		otherOrgProgramID := factory.NewAuditProgram(other, factory.NewFramework(other).Create()).Create()

		_, err := createProgramAudit(t, owner, map[string]any{
			"frameworkIds":   []string{frameworkID},
			"auditProgramId": otherOrgProgramID,
		})
		testutil.RequireErrorCode(t, err, "NOT_FOUND")

		auditID := factory.NewAudit(owner, frameworkID).Create()
		err = setAuditProgram(owner, auditID, otherOrgProgramID)
		testutil.RequireErrorCode(t, err, "NOT_FOUND")
	})

	t.Run("program framework not on the audit", func(t *testing.T) {
		t.Parallel()

		_, err := createProgramAudit(t, owner, map[string]any{
			"frameworkIds":   []string{frameworkID},
			"auditProgramId": otherFrameworkProgramID,
		})
		testutil.RequireErrorCode(t, err, "INVALID")

		auditID := factory.NewAudit(owner, frameworkID).Create()
		err = setAuditProgram(owner, auditID, otherFrameworkProgramID)
		testutil.RequireErrorCode(t, err, "INVALID")
	})

	t.Run("dropping the program framework while linked", func(t *testing.T) {
		t.Parallel()

		auditID, err := createProgramAudit(t, owner, map[string]any{
			"frameworkIds":   []string{frameworkID, otherFrameworkID},
			"auditProgramId": programID,
		})
		require.NoError(t, err)

		const unlink = `
			mutation($input: DeleteAuditFrameworkMappingInput!) {
				deleteAuditFrameworkMapping(input: $input) { deletedFrameworkId }
			}
		`

		_, err = owner.Do(unlink, map[string]any{
			"input": map[string]any{"auditId": auditID, "frameworkId": frameworkID},
		})
		testutil.RequireErrorCode(t, err, "INVALID")

		_, err = owner.Do(unlink, map[string]any{
			"input": map[string]any{"auditId": auditID, "frameworkId": otherFrameworkID},
		})
		require.NoError(t, err)
	})
}

func TestAuditProgram_Delete_KeepsAudits(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	frameworkID := factory.NewFramework(owner).Create()
	programID := factory.NewAuditProgram(owner, frameworkID).Create()
	auditID := factory.NewAudit(owner, frameworkID).WithAuditProgramID(programID).Create()

	var result struct {
		DeleteAuditProgram struct {
			DeletedAuditProgramID string `json:"deletedAuditProgramId"`
		} `json:"deleteAuditProgram"`
	}

	err := owner.Execute(
		`mutation($input: DeleteAuditProgramInput!) {
			deleteAuditProgram(input: $input) { deletedAuditProgramId }
		}`,
		map[string]any{"input": map[string]any{"auditProgramId": programID}},
		&result,
	)
	require.NoError(t, err)
	assert.Equal(t, programID, result.DeleteAuditProgram.DeletedAuditProgramID)

	audit := getProgramAudit(t, owner, auditID)
	assert.Equal(t, auditID, audit.ID)
	assert.Nil(t, audit.AuditProgram)

	_, err = owner.Do(
		`mutation($input: DeleteAuditProgramInput!) {
			deleteAuditProgram(input: $input) { deletedAuditProgramId }
		}`,
		map[string]any{"input": map[string]any{"auditProgramId": programID}},
	)
	testutil.RequireErrorCode(t, err, "NOT_FOUND")
}

func TestAuditProgram_DeleteFramework_DeletesProgram(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	frameworkID := factory.NewFramework(owner).Create()
	otherFrameworkID := factory.NewFramework(owner).Create()
	programID := factory.NewAuditProgram(owner, frameworkID).Create()
	auditID, err := createProgramAudit(t, owner, map[string]any{
		"frameworkIds":     []string{frameworkID, otherFrameworkID},
		"auditProgramId":   programID,
		"auditProgramRole": "Surveillance 1",
	})
	require.NoError(t, err)

	_, err = owner.Do(
		`mutation($input: DeleteFrameworkInput!) {
			deleteFramework(input: $input) { deletedFrameworkId }
		}`,
		map[string]any{"input": map[string]any{"frameworkId": frameworkID}},
	)
	require.NoError(t, err)

	var result struct {
		Node struct {
			AuditPrograms struct {
				TotalCount int `json:"totalCount"`
			} `json:"auditPrograms"`
		} `json:"node"`
	}

	err = owner.Execute(
		`query($id: ID!) { node(id: $id) { ... on Organization { auditPrograms(first: 0) { totalCount } } } }`,
		map[string]any{"id": owner.GetOrganizationID().String()},
		&result,
	)
	require.NoError(t, err)
	assert.Equal(t, 0, result.Node.AuditPrograms.TotalCount)

	audit := getProgramAudit(t, owner, auditID)
	assert.Nil(t, audit.AuditProgram)
	assert.Nil(t, audit.AuditProgramRole)
}

func TestAuditProgram_List(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	frameworkID := factory.NewFramework(owner).Create()
	programID := factory.NewAuditProgram(owner, frameworkID).WithName("Listed Program").Create()

	var result struct {
		Node struct {
			AuditPrograms struct {
				TotalCount int `json:"totalCount"`
				Edges      []struct {
					Node auditProgramNode `json:"node"`
				} `json:"edges"`
			} `json:"auditPrograms"`
		} `json:"node"`
	}

	err := owner.Execute(
		`query($id: ID!) {
			node(id: $id) {
				... on Organization {
					auditPrograms(first: 50, orderBy: { field: NAME, direction: ASC }) {
						totalCount
						edges { node {`+auditProgramFields+`} }
					}
				}
			}
		}`,
		map[string]any{"id": owner.GetOrganizationID().String()},
		&result,
	)
	require.NoError(t, err)
	require.Equal(t, 1, result.Node.AuditPrograms.TotalCount)
	require.Len(t, result.Node.AuditPrograms.Edges, 1)
	assert.Equal(t, programID, result.Node.AuditPrograms.Edges[0].Node.ID)
	assert.Equal(t, "Listed Program", result.Node.AuditPrograms.Edges[0].Node.Name)
}

func TestAuditProgram_RBAC(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	viewer := testutil.NewClientInOrg(t, testutil.RoleViewer, owner)
	frameworkID := factory.NewFramework(owner).Create()
	programID := factory.NewAuditProgram(owner, frameworkID).WithName("Readable Program").Create()

	t.Run("viewer can get", func(t *testing.T) {
		t.Parallel()

		program := getAuditProgram(t, viewer, programID)
		assert.Equal(t, "Readable Program", program.Name)
	})

	t.Run("viewer can list", func(t *testing.T) {
		t.Parallel()

		var result struct {
			Node struct {
				AuditPrograms struct {
					TotalCount int `json:"totalCount"`
				} `json:"auditPrograms"`
			} `json:"node"`
		}

		err := viewer.Execute(
			`query($id: ID!) { node(id: $id) { ... on Organization { auditPrograms(first: 0) { totalCount } } } }`,
			map[string]any{"id": owner.GetOrganizationID().String()},
			&result,
		)
		require.NoError(t, err)
		assert.Equal(t, 1, result.Node.AuditPrograms.TotalCount)
	})

	t.Run("viewer cannot create", func(t *testing.T) {
		t.Parallel()

		_, err := viewer.Do(
			`mutation($input: CreateAuditProgramInput!) {
				createAuditProgram(input: $input) { auditProgramEdge { node { id } } }
			}`,
			map[string]any{
				"input": map[string]any{
					"organizationId": owner.GetOrganizationID().String(),
					"frameworkId":    frameworkID,
					"name":           "RBAC Program",
				},
			},
		)
		testutil.RequireForbiddenError(t, err)
	})

	t.Run("viewer cannot update", func(t *testing.T) {
		t.Parallel()

		_, err := viewer.Do(
			`mutation($input: UpdateAuditProgramInput!) {
				updateAuditProgram(input: $input) { auditProgram { id } }
			}`,
			map[string]any{"input": map[string]any{"id": programID, "name": "Renamed"}},
		)
		testutil.RequireForbiddenError(t, err)
	})

	t.Run("viewer cannot delete", func(t *testing.T) {
		t.Parallel()

		_, err := viewer.Do(
			`mutation($input: DeleteAuditProgramInput!) {
				deleteAuditProgram(input: $input) { deletedAuditProgramId }
			}`,
			map[string]any{"input": map[string]any{"auditProgramId": programID}},
		)
		testutil.RequireForbiddenError(t, err)
	})
}

func TestAuditProgram_TenantIsolation(t *testing.T) {
	t.Parallel()
	ownerA := testutil.NewClient(t, testutil.RoleOwner)
	ownerB := testutil.NewClient(t, testutil.RoleOwner)

	frameworkID := factory.NewFramework(ownerA).Create()
	programID := factory.NewAuditProgram(ownerA, frameworkID).Create()

	var result struct {
		Node *struct {
			ID string `json:"id"`
		} `json:"node"`
	}

	err := ownerB.Execute(
		`query($id: ID!) { node(id: $id) { ... on AuditProgram { id } } }`,
		map[string]any{"id": programID},
		&result,
	)
	testutil.AssertNodeNotAccessible(t, err, result.Node == nil, "audit program")
}

func TestAudit_FilterByAuditProgram(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)

	frameworkID := factory.NewFramework(owner).Create()
	programA := factory.NewAuditProgram(owner, frameworkID).WithName("Program A").Create()
	programB := factory.NewAuditProgram(owner, frameworkID).WithName("Program B").Create()

	auditA := factory.NewAudit(owner, frameworkID).WithName("Audit A").WithAuditProgramID(programA).Create()
	_ = factory.NewAudit(owner, frameworkID).WithName("Audit B").WithAuditProgramID(programB).Create()
	_ = factory.NewAudit(owner, frameworkID).WithName("Unlinked Audit").Create()

	const listQuery = `
		query($id: ID!, $filter: AuditFilter) {
			node(id: $id) {
				... on Organization {
					audits(first: 20, filter: $filter) {
						totalCount
						edges {
							node {
								id
							}
						}
					}
				}
			}
		}
	`

	var filtered struct {
		Node struct {
			Audits struct {
				TotalCount int `json:"totalCount"`
				Edges      []struct {
					Node struct {
						ID string `json:"id"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"audits"`
		} `json:"node"`
	}

	err := owner.Execute(
		listQuery,
		map[string]any{
			"id":     owner.GetOrganizationID().String(),
			"filter": map[string]any{"auditProgramId": programA},
		},
		&filtered,
	)
	require.NoError(t, err)
	assert.Equal(t, 1, filtered.Node.Audits.TotalCount)
	require.Len(t, filtered.Node.Audits.Edges, 1)
	assert.Equal(t, auditA, filtered.Node.Audits.Edges[0].Node.ID)

	var unfiltered struct {
		Node struct {
			Audits struct {
				TotalCount int `json:"totalCount"`
			} `json:"audits"`
		} `json:"node"`
	}

	err = owner.Execute(
		listQuery,
		map[string]any{
			"id": owner.GetOrganizationID().String(),
		},
		&unfiltered,
	)
	require.NoError(t, err)
	assert.Equal(t, 3, unfiltered.Node.Audits.TotalCount)
}
