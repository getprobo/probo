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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

func TestMCP_AuditLogChanges(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	mc := testutil.NewMCPClient(t, owner)
	name := factory.SafeName("MCPAudit")

	var created struct {
		ThirdParty struct {
			ID string `json:"id"`
		} `json:"thirdParty"`
	}

	mc.CallToolInto(
		"addThirdParty",
		map[string]any{
			"organization_id": owner.GetOrganizationID().String(),
			"name":            name,
		},
		&created,
	)

	var list struct {
		AuditLogEntries []struct {
			ID string `json:"id"`
		} `json:"audit_log_entries"`
	}

	mc.CallToolInto(
		"listAuditLogEntries",
		map[string]any{
			"organization_id": owner.GetOrganizationID().String(),
			"filter":          map[string]any{"action": "core:thirdParty:create"},
		},
		&list,
	)
	require.Len(t, list.AuditLogEntries, 1)

	var got struct {
		Changes []struct {
			ChangeType string         `json:"change_type"`
			ResourceID string         `json:"resource_id"`
			Before     map[string]any `json:"before"`
			After      map[string]any `json:"after"`
		} `json:"changes"`
	}

	mc.CallToolInto("getAuditLogEntry", map[string]any{"id": list.AuditLogEntries[0].ID}, &got)
	require.NotEmpty(t, got.Changes)
	assert.Equal(t, "CREATED", got.Changes[0].ChangeType)
	assert.Equal(t, created.ThirdParty.ID, got.Changes[0].ResourceID)
	assert.Nil(t, got.Changes[0].Before)
	assert.Equal(t, name, got.Changes[0].After["name"])
}
