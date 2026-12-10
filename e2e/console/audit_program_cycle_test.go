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
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

type auditProgramCycleNode struct {
	NextAuditDueAt *string `json:"nextAuditDueAt"`
}

func datetime(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

func getAuditProgramCycle(t *testing.T, c *testutil.Client, id string) auditProgramCycleNode {
	t.Helper()

	var result struct {
		Node struct {
			Cycle auditProgramCycleNode `json:"cycle"`
		} `json:"node"`
	}

	err := c.Execute(
		`query($id: ID!) {
			node(id: $id) {
				... on AuditProgram {
					cycle { nextAuditDueAt }
				}
			}
		}`,
		map[string]any{"id": id},
		&result,
	)
	require.NoError(t, err)

	return result.Node.Cycle
}

func planNextAudit(c *testutil.Client, programID string, role *string) (programAuditNode, error) {
	var result struct {
		PlanNextAudit struct {
			AuditEdge struct {
				Node programAuditNode `json:"node"`
			} `json:"auditEdge"`
		} `json:"planNextAudit"`
	}

	err := c.Execute(
		`mutation($input: PlanNextAuditInput!) {
			planNextAudit(input: $input) { auditEdge { node {`+programAuditFields+`} } }
		}`,
		map[string]any{"input": map[string]any{"auditProgramId": programID, "auditProgramRole": role}},
		&result,
	)

	return result.PlanNextAudit.AuditEdge.Node, err
}

func updateAuditProgramRole(c *testutil.Client, auditID string, role any) (programAuditNode, error) {
	var result struct {
		UpdateAudit struct {
			Audit programAuditNode `json:"audit"`
		} `json:"updateAudit"`
	}

	err := c.Execute(
		`mutation($input: UpdateAuditInput!) {
			updateAudit(input: $input) { audit {`+programAuditFields+`} }
		}`,
		map[string]any{"input": map[string]any{"id": auditID, "auditProgramRole": role}},
		&result,
	)

	return result.UpdateAudit.Audit, err
}

func assertSameDay(t *testing.T, expected time.Time, actual *string) {
	t.Helper()

	require.NotNil(t, actual)
	parsed, err := time.Parse(time.RFC3339, *actual)
	require.NoError(t, err)
	assert.Equal(t, expected.UTC().Format(time.DateOnly), parsed.UTC().Format(time.DateOnly))
}

func TestAuditProgram_Role(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	frameworkID := factory.NewFramework(owner).Create()
	programID := factory.NewAuditProgram(owner, frameworkID).Create()

	t.Run("set on create and update, cleared on unlink", func(t *testing.T) {
		t.Parallel()

		auditID := factory.NewAudit(owner, frameworkID).
			WithAuditProgramID(programID).
			WithAuditProgramRole("  Surveillance 1  ").
			Create()

		audit := getProgramAudit(t, owner, auditID)
		require.NotNil(t, audit.AuditProgramRole)
		assert.Equal(t, "Surveillance 1", *audit.AuditProgramRole)

		audit, err := updateAuditProgramRole(owner, auditID, "Recertification")
		require.NoError(t, err)
		require.NotNil(t, audit.AuditProgramRole)
		assert.Equal(t, "Recertification", *audit.AuditProgramRole)

		audit, err = updateAuditProgramRole(owner, auditID, "")
		require.NoError(t, err)
		assert.Nil(t, audit.AuditProgramRole)

		_, err = updateAuditProgramRole(owner, auditID, "Surveillance 2")
		require.NoError(t, err)

		require.NoError(t, setAuditProgram(owner, auditID, nil))
		audit = getProgramAudit(t, owner, auditID)
		assert.Nil(t, audit.AuditProgram)
		assert.Nil(t, audit.AuditProgramRole)
	})

	t.Run("rejected on create without a program", func(t *testing.T) {
		t.Parallel()

		_, err := createProgramAudit(t, owner, map[string]any{
			"frameworkIds":     []string{frameworkID},
			"auditProgramRole": "Surveillance 1",
		})
		testutil.RequireErrorCode(t, err, "INVALID")
	})

	t.Run("rejected on update without a program", func(t *testing.T) {
		t.Parallel()

		auditID := factory.NewAudit(owner, frameworkID).Create()

		_, err := updateAuditProgramRole(owner, auditID, "Surveillance 1")
		testutil.RequireErrorCode(t, err, "INVALID")
	})

	t.Run("cleared when the program is deleted", func(t *testing.T) {
		t.Parallel()

		deletedProgramID := factory.NewAuditProgram(owner, frameworkID).Create()
		auditID := factory.NewAudit(owner, frameworkID).
			WithAuditProgramID(deletedProgramID).
			WithAuditProgramRole("Surveillance 1").
			Create()

		_, err := owner.Do(
			`mutation($input: DeleteAuditProgramInput!) {
				deleteAuditProgram(input: $input) { deletedAuditProgramId }
			}`,
			map[string]any{"input": map[string]any{"auditProgramId": deletedProgramID}},
		)
		require.NoError(t, err)

		audit := getProgramAudit(t, owner, auditID)
		assert.Nil(t, audit.AuditProgram)
		assert.Nil(t, audit.AuditProgramRole)
	})
}

func TestAuditProgram_Cycle(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	frameworkID := factory.NewFramework(owner).Create()
	now := time.Now().UTC()

	t.Run("no audits", func(t *testing.T) {
		t.Parallel()

		programID := factory.NewAuditProgram(owner, frameworkID).Create()

		cycle := getAuditProgramCycle(t, owner, programID)
		assert.Nil(t, cycle.NextAuditDueAt)
	})

	t.Run("upcoming audit returns its start date", func(t *testing.T) {
		t.Parallel()

		programID := factory.NewAuditProgram(owner, frameworkID).Create()
		auditStart := now.AddDate(0, 2, 0)
		_, err := createProgramAudit(t, owner, map[string]any{
			"frameworkIds":   []string{frameworkID},
			"auditProgramId": programID,
			"state":          "AUDIT_BOOKED",
			"auditDates": map[string]any{
				"start": datetime(auditStart),
				"end":   datetime(auditStart.AddDate(0, 0, 10)),
			},
		})
		require.NoError(t, err)

		cycle := getAuditProgramCycle(t, owner, programID)
		assertSameDay(t, auditStart, cycle.NextAuditDueAt)
	})

	t.Run("ongoing audit stays until its end date passes", func(t *testing.T) {
		t.Parallel()

		programID := factory.NewAuditProgram(owner, frameworkID).Create()
		auditStart := now.AddDate(0, 0, -5)
		_, err := createProgramAudit(t, owner, map[string]any{
			"frameworkIds":   []string{frameworkID},
			"auditProgramId": programID,
			"state":          "IN_PROGRESS",
			"auditDates": map[string]any{
				"start": datetime(auditStart),
				"end":   datetime(now.AddDate(0, 0, 5)),
			},
		})
		require.NoError(t, err)

		cycle := getAuditProgramCycle(t, owner, programID)
		assertSameDay(t, auditStart, cycle.NextAuditDueAt)
	})

	t.Run("ended audit is ignored", func(t *testing.T) {
		t.Parallel()

		programID := factory.NewAuditProgram(owner, frameworkID).Create()
		_, err := createProgramAudit(t, owner, map[string]any{
			"frameworkIds":   []string{frameworkID},
			"auditProgramId": programID,
			"state":          "IN_PROGRESS",
			"auditDates": map[string]any{
				"start": datetime(now.AddDate(0, 0, -10)),
				"end":   datetime(now.AddDate(0, 0, -1)),
			},
		})
		require.NoError(t, err)

		cycle := getAuditProgramCycle(t, owner, programID)
		assert.Nil(t, cycle.NextAuditDueAt)
	})
}

func TestAuditProgram_PlanNextAudit(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	frameworkID := factory.NewFramework(owner).Create()
	now := time.Now().UTC()
	start := now.AddDate(0, -6, 0)
	programID := factory.NewAuditProgram(owner, frameworkID).
		WithName("ISO certification").
		WithValidity(datetime(start), datetime(start.AddDate(3, 0, 0))).
		Create()
	previousAuditID, err := createProgramAudit(t, owner, map[string]any{
		"frameworkIds":   []string{frameworkID},
		"auditProgramId": programID,
		"firm":           "Example Audit Firm",
		"state":          "COMPLETED",
		"auditDates": map[string]any{
			"start": datetime(start.AddDate(0, -2, 0)),
			"end":   datetime(start.AddDate(0, -1, 0)),
		},
	})
	require.NoError(t, err)

	audit, err := planNextAudit(owner, programID, new("  Surveillance 1  "))
	require.NoError(t, err)
	assert.NotEqual(t, previousAuditID, audit.ID)
	require.NotNil(t, audit.AuditProgram)
	assert.Equal(t, programID, audit.AuditProgram.ID)
	assert.Equal(t, "TO_BOOK", audit.State)
	require.NotNil(t, audit.AuditProgramRole)
	assert.Equal(t, "Surveillance 1", *audit.AuditProgramRole)
	require.NotNil(t, audit.Firm)
	assert.Equal(t, "Example Audit Firm", *audit.Firm)
	require.NotNil(t, audit.Name)
	assert.Contains(t, *audit.Name, "ISO certification")
	assert.Contains(t, *audit.Name, "Surveillance 1")

	frameworkIDs := make([]string, 0, len(audit.Frameworks.Edges))
	for _, edge := range audit.Frameworks.Edges {
		frameworkIDs = append(frameworkIDs, edge.Node.ID)
	}

	assert.Equal(t, []string{frameworkID}, frameworkIDs)

	_, err = planNextAudit(owner, programID, nil)
	testutil.RequireErrorCode(t, err, "INVALID")

	assert.Len(t, listProgramAudits(t, owner, programID), 2)
}

func TestAuditProgram_PlanNextAudit_WithoutRole(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	frameworkID := factory.NewFramework(owner).Create()
	now := time.Now().UTC()
	start := now.AddDate(0, -6, 0)
	programID := factory.NewAuditProgram(owner, frameworkID).
		WithName("ISO certification").
		WithValidity(datetime(start), datetime(start.AddDate(3, 0, 0))).
		Create()

	audit, err := planNextAudit(owner, programID, new("   "))
	require.NoError(t, err)
	assert.Nil(t, audit.AuditProgramRole)
	require.NotNil(t, audit.Name)
	assert.Equal(t, fmt.Sprintf("ISO certification %d", now.Year()), *audit.Name)
}

func TestAuditProgram_PlanNextAudit_RBAC(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	viewer := testutil.NewClientInOrg(t, testutil.RoleViewer, owner)
	frameworkID := factory.NewFramework(owner).Create()
	programID := factory.NewAuditProgram(owner, frameworkID).Create()

	t.Run("viewer can read the cycle", func(t *testing.T) {
		t.Parallel()

		cycle := getAuditProgramCycle(t, viewer, programID)
		assert.Nil(t, cycle.NextAuditDueAt)
	})

	t.Run("viewer cannot plan", func(t *testing.T) {
		t.Parallel()

		_, err := planNextAudit(viewer, programID, nil)
		testutil.RequireForbiddenError(t, err)
	})
}
