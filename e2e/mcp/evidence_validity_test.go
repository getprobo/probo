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

func TestMCP_InternalControlEvidence_Validity(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	mc := testutil.NewMCPClient(t, owner)
	internalControlID := factory.CreateInternalControl(owner, factory.Attrs{"evidenceCadence": "P1M"})

	type evidenceOutput struct {
		Evidence struct {
			ID     string `json:"id"`
			Period *struct {
				Start *string `json:"start"`
				End   *string `json:"end"`
			} `json:"period"`
			ValidUntil *string `json:"valid_until"`
		} `json:"evidence"`
	}

	var created evidenceOutput
	mc.CallToolInto(
		"addInternalControlLinkEvidence",
		map[string]any{
			"internal_control_id": internalControlID,
			"url":                 "https://example.com/access-review",
			"name":                "Q1 access review",
		},
		&created,
	)
	require.NotEmpty(t, created.Evidence.ID)
	require.NotNil(t, created.Evidence.ValidUntil, "evidence on a control with a cadence gets a valid until date")

	var updated evidenceOutput
	mc.CallToolInto(
		"updateEvidence",
		map[string]any{
			"id":           created.Evidence.ID,
			"period_start": "2026-01-01T00:00:00Z",
			"period_end":   "2026-03-31T00:00:00Z",
			"valid_until":  nil,
		},
		&updated,
	)
	require.NotNil(t, updated.Evidence.Period)
	require.NotNil(t, updated.Evidence.Period.Start)
	require.NotNil(t, updated.Evidence.Period.End)
	assert.Contains(t, *updated.Evidence.Period.Start, "2026-01-01")
	assert.Contains(t, *updated.Evidence.Period.End, "2026-03-31")
	assert.Nil(t, updated.Evidence.ValidUntil)

	var listed struct {
		Evidences []struct {
			ID     string `json:"id"`
			Period *struct {
				Start *string `json:"start"`
			} `json:"period"`
		} `json:"evidences"`
	}
	mc.CallToolInto(
		"listInternalControlEvidences",
		map[string]any{"internal_control_id": internalControlID},
		&listed,
	)
	require.Len(t, listed.Evidences, 1)
	require.NotNil(t, listed.Evidences[0].Period)
	assert.Contains(t, *listed.Evidences[0].Period.Start, "2026-01-01")

	rejected := mc.CallToolExpectToolError(
		"updateEvidence",
		map[string]any{
			"id":           created.Evidence.ID,
			"period_start": "2026-04-01T00:00:00Z",
		},
	)
	assert.NotEmpty(t, rejected)
}
