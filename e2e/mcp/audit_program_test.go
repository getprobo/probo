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
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

type mcpAuditProgram struct {
	ID          string `json:"id"`
	FrameworkID string `json:"framework_id"`
	Name        string `json:"name"`
	Validity    *struct {
		Start *string `json:"start"`
		End   *string `json:"end"`
	} `json:"validity"`
}

type mcpProgramAudit struct {
	ID               string  `json:"id"`
	AuditProgramID   *string `json:"audit_program_id"`
	AuditProgramRole *string `json:"audit_program_role"`
	Firm             *string `json:"firm"`
	State            string  `json:"state"`
}

func TestMCP_AuditProgram_CRUD(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	mc := testutil.NewMCPClient(t, owner)
	orgID := owner.GetOrganizationID().String()
	frameworkID := factory.CreateFramework(owner)
	secondFrameworkID := factory.CreateFramework(owner)

	var addResult struct {
		AuditProgram mcpAuditProgram `json:"audit_program"`
	}
	mc.CallToolInto("addAuditProgram", map[string]any{
		"organization_id": orgID,
		"framework_id":    secondFrameworkID,
		"name":            "ISO 27001 certification",
		"validity":        map[string]any{"start": "2026-01-01T00:00:00Z", "end": "2029-01-01T00:00:00Z"},
	}, &addResult)
	program := addResult.AuditProgram
	require.NotEmpty(t, program.ID)
	assert.Equal(t, secondFrameworkID, program.FrameworkID)

	var getResult struct {
		AuditProgram mcpAuditProgram `json:"audit_program"`
	}
	mc.CallToolInto("getAuditProgram", map[string]any{"id": program.ID}, &getResult)
	assert.Equal(t, "ISO 27001 certification", getResult.AuditProgram.Name)
	assert.Equal(t, secondFrameworkID, getResult.AuditProgram.FrameworkID)

	var updateResult struct {
		AuditProgram mcpAuditProgram `json:"audit_program"`
	}
	mc.CallToolInto("updateAuditProgram", map[string]any{
		"id":           program.ID,
		"framework_id": frameworkID,
	}, &updateResult)
	assert.Equal(t, "ISO 27001 certification", updateResult.AuditProgram.Name)
	assert.Equal(t, frameworkID, updateResult.AuditProgram.FrameworkID)
	require.NotNil(t, updateResult.AuditProgram.Validity)
	assert.Contains(t, *updateResult.AuditProgram.Validity.Start, "2026-01-01")

	mc.CallToolInto("updateAuditProgram", map[string]any{
		"id":   program.ID,
		"name": "Renamed program",
	}, &updateResult)
	assert.Equal(t, "Renamed program", updateResult.AuditProgram.Name)
	assert.Equal(t, frameworkID, updateResult.AuditProgram.FrameworkID)

	var listResult struct {
		AuditPrograms []mcpAuditProgram `json:"audit_programs"`
	}
	mc.CallToolInto("listAuditPrograms", map[string]any{"organization_id": orgID}, &listResult)
	require.Len(t, listResult.AuditPrograms, 1)
	assert.Equal(t, program.ID, listResult.AuditPrograms[0].ID)
	assert.Equal(t, frameworkID, listResult.AuditPrograms[0].FrameworkID)

	var addAuditResult struct {
		Audit mcpProgramAudit `json:"audit"`
	}
	mc.CallToolInto("addAudit", map[string]any{
		"organization_id":  orgID,
		"framework_ids":    []string{frameworkID},
		"audit_program_id": program.ID,
		"name":             factory.SafeName("LinkedAudit"),
	}, &addAuditResult)
	require.NotNil(t, addAuditResult.Audit.AuditProgramID)
	assert.Equal(t, program.ID, *addAuditResult.Audit.AuditProgramID)

	errText := mc.CallToolExpectToolError("updateAuditProgram", map[string]any{
		"id":           program.ID,
		"framework_id": secondFrameworkID,
	})
	assert.Contains(t, errText, "framework_id")

	var deleteResult struct {
		DeletedAuditProgramID string `json:"deleted_audit_program_id"`
	}
	mc.CallToolInto("deleteAuditProgram", map[string]any{"id": program.ID}, &deleteResult)
	assert.Equal(t, program.ID, deleteResult.DeletedAuditProgramID)

	var getAuditResult struct {
		Audit mcpProgramAudit `json:"audit"`
	}
	mc.CallToolInto("getAudit", map[string]any{"id": addAuditResult.Audit.ID}, &getAuditResult)
	assert.Equal(t, addAuditResult.Audit.ID, getAuditResult.Audit.ID)
	assert.Nil(t, getAuditResult.Audit.AuditProgramID)
}

func TestMCP_AuditProgram_Link(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	mc := testutil.NewMCPClient(t, owner)
	orgID := owner.GetOrganizationID().String()
	frameworkID := factory.CreateFramework(owner)
	otherFrameworkID := factory.CreateFramework(owner)
	firstProgramID := factory.NewAuditProgram(owner, frameworkID).Create()
	secondProgramID := factory.NewAuditProgram(owner, frameworkID).Create()
	otherFrameworkProgramID := factory.NewAuditProgram(owner, otherFrameworkID).Create()

	var addAuditResult struct {
		Audit mcpProgramAudit `json:"audit"`
	}
	mc.CallToolInto("addAudit", map[string]any{
		"organization_id":  orgID,
		"framework_ids":    []string{frameworkID},
		"audit_program_id": firstProgramID,
	}, &addAuditResult)
	auditID := addAuditResult.Audit.ID

	var updateResult struct {
		Audit mcpProgramAudit `json:"audit"`
	}
	mc.CallToolInto("updateAudit", map[string]any{
		"id":               auditID,
		"audit_program_id": secondProgramID,
	}, &updateResult)
	require.NotNil(t, updateResult.Audit.AuditProgramID)
	assert.Equal(t, secondProgramID, *updateResult.Audit.AuditProgramID)

	var clearResult struct {
		Audit mcpProgramAudit `json:"audit"`
	}
	mc.CallToolInto("updateAudit", map[string]any{
		"id":               auditID,
		"audit_program_id": nil,
	}, &clearResult)
	assert.Equal(t, auditID, clearResult.Audit.ID)
	assert.Nil(t, clearResult.Audit.AuditProgramID)

	errText := mc.CallToolExpectToolError("updateAudit", map[string]any{
		"id":               auditID,
		"audit_program_id": otherFrameworkProgramID,
	})
	assert.Contains(t, errText, "audit_program_id")

	other := testutil.NewClient(t, testutil.RoleOwner)
	otherOrgProgramID := factory.NewAuditProgram(other, factory.CreateFramework(other)).Create()

	errText = mc.CallToolExpectToolError("updateAudit", map[string]any{
		"id":               auditID,
		"audit_program_id": otherOrgProgramID,
	})
	assert.Contains(t, errText, "not found")
}

func TestMCP_AuditProgram_PlanNextAudit(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	mc := testutil.NewMCPClient(t, owner)
	orgID := owner.GetOrganizationID().String()
	frameworkID := factory.CreateFramework(owner)
	start := time.Now().UTC().AddDate(0, -6, 0)

	var addResult struct {
		AuditProgram struct {
			ID          string  `json:"id"`
			Status      string  `json:"status"`
			NextAuditAt *string `json:"next_audit_at"`
		} `json:"audit_program"`
	}
	mc.CallToolInto("addAuditProgram", map[string]any{
		"organization_id": orgID,
		"framework_id":    frameworkID,
		"name":            "ISO 27001 certification",
		"validity": map[string]any{
			"start": start.Format(time.RFC3339),
			"end":   start.AddDate(3, 0, 0).Format(time.RFC3339),
		},
	}, &addResult)
	program := addResult.AuditProgram
	assert.Equal(t, "CERTIFIED", program.Status)
	assert.NotNil(t, program.NextAuditAt)

	var addAuditResult struct {
		Audit mcpProgramAudit `json:"audit"`
	}
	mc.CallToolInto("addAudit", map[string]any{
		"organization_id":    orgID,
		"framework_ids":      []string{frameworkID},
		"audit_program_id":   program.ID,
		"audit_program_role": "Initial certification",
		"firm":               "Example Audit Firm",
		"state":              "COMPLETED",
		"audit_dates": map[string]any{
			"start": start.AddDate(0, -2, 0).Format(time.RFC3339),
			"end":   start.AddDate(0, -1, 0).Format(time.RFC3339),
		},
	}, &addAuditResult)
	require.NotNil(t, addAuditResult.Audit.AuditProgramRole)
	assert.Equal(t, "Initial certification", *addAuditResult.Audit.AuditProgramRole)

	var planResult struct {
		Audit mcpProgramAudit `json:"audit"`
	}
	mc.CallToolInto("planAuditProgramNextAudit", map[string]any{
		"id":                 program.ID,
		"audit_program_role": "Surveillance 1",
	}, &planResult)
	require.NotNil(t, planResult.Audit.AuditProgramID)
	assert.Equal(t, program.ID, *planResult.Audit.AuditProgramID)
	assert.Equal(t, "TO_BOOK", planResult.Audit.State)
	require.NotNil(t, planResult.Audit.AuditProgramRole)
	assert.Equal(t, "Surveillance 1", *planResult.Audit.AuditProgramRole)
	require.NotNil(t, planResult.Audit.Firm)
	assert.Equal(t, "Example Audit Firm", *planResult.Audit.Firm)

	errText := mc.CallToolExpectToolError("planAuditProgramNextAudit", map[string]any{"id": program.ID})
	assert.Contains(t, errText, "open audit")
}

func TestMCP_ListAudits_FilterByAuditProgram(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	mc := testutil.NewMCPClient(t, owner)
	orgID := owner.GetOrganizationID().String()
	frameworkID := factory.CreateFramework(owner)

	programA := factory.NewAuditProgram(owner, frameworkID).WithName("Program A").Create()
	programB := factory.NewAuditProgram(owner, frameworkID).WithName("Program B").Create()

	auditA := factory.NewAudit(owner, frameworkID).WithName("Audit A").WithAuditProgramID(programA).Create()
	_ = factory.NewAudit(owner, frameworkID).WithName("Audit B").WithAuditProgramID(programB).Create()
	_ = factory.NewAudit(owner, frameworkID).WithName("Unlinked Audit").Create()

	var filtered struct {
		Audits []mcpProgramAudit `json:"audits"`
	}
	mc.CallToolInto("listAudits", map[string]any{
		"organization_id": orgID,
		"filter": map[string]any{
			"audit_program_id": programA,
		},
	}, &filtered)
	require.Len(t, filtered.Audits, 1)
	assert.Equal(t, auditA, filtered.Audits[0].ID)

	var unfiltered struct {
		Audits []mcpProgramAudit `json:"audits"`
	}
	mc.CallToolInto("listAudits", map[string]any{
		"organization_id": orgID,
	}, &unfiltered)
	assert.Len(t, unfiltered.Audits, 3)
}
