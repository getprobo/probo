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

package trust_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

func TestCompliancePortal_Controls(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	portalID := lookupCompliancePortalID(t, owner)
	host := lookupTrustHost(t, owner, portalID)
	siblingID := lookupCompliancePortalID(t, owner)
	siblingHost := lookupTrustHost(t, owner, siblingID)

	frameworkID := factory.CreateFramework(owner, factory.Attrs{"name": "SOC 2"})
	controlID := factory.CreateControl(owner, frameworkID, factory.Attrs{
		"name": "Private control name", "sectionTitle": "CC6.1", "description": "Private operating instructions",
	})
	factory.CreateControl(owner, frameworkID, factory.Attrs{"sectionTitle": "CC6.2"})
	factory.CreateInternalControl(owner, factory.Attrs{"name": "Private procedure"})
	setControlsCapability(t, owner, portalID, true)
	setControlsCapability(t, owner, siblingID, true)
	testutil.WaitForCompliancePortalHTTPSWithin(t, host, 3*time.Minute)
	testutil.WaitForCompliancePortalHTTPSWithin(t, siblingHost, 3*time.Minute)

	checkEmpty := func(host string) {
		t.Helper()
		result := queryPortalControls(t, owner, host, nil)
		assert.Zero(t, result.CurrentCompliancePortal.Controls.TotalCount)
		assert.Empty(t, result.CurrentCompliancePortal.Controls.Edges)
		assert.Empty(t, result.CurrentCompliancePortal.ControlCategories)
		assert.Nil(t, result.CurrentCompliancePortal.ControlsUpdatedAt)
	}
	checkEmpty(host)

	checkDescription := func(host string, want *string) {
		t.Helper()
		result := queryPortalControls(t, owner, host, map[string]any{"category": "SOC 2"})
		require.Equal(t, 1, result.CurrentCompliancePortal.Controls.TotalCount)
		require.Len(t, result.CurrentCompliancePortal.Controls.Edges, 1)
		node := result.CurrentCompliancePortal.Controls.Edges[0].Node
		assert.Equal(t, "CC6.1", node.Name)
		assert.Equal(t, "SOC 2", node.Category)
		assert.Equal(t, want, node.Description)
		assert.Equal(t, []string{"SOC 2"}, result.CurrentCompliancePortal.ControlCategories)
		assert.NotNil(t, result.CurrentCompliancePortal.ControlsUpdatedAt)

		var direct struct {
			Node struct {
				ID          string  `json:"id"`
				Description *string `json:"description"`
			} `json:"node"`
		}
		err := owner.ExecuteTrust(host, `
			query($id: ID!) {
				node(id: $id) { ... on Control { id description } }
			}
		`, map[string]any{"id": controlID}, &direct)
		require.NoError(t, err)
		require.Equal(t, controlID, direct.Node.ID)
		assert.Equal(t, want, direct.Node.Description)
	}

	linkID := publishControl(t, owner, portalID, controlID, nil)
	checkDescription(host, nil)
	checkEmpty(siblingHost)
	description := "Access safeguards limit access to authorized users."
	assert.Equal(t, linkID, publishControl(t, owner, portalID, controlID, &description))
	checkDescription(host, &description)
	publishControl(t, owner, portalID, controlID, nil)
	checkDescription(host, &description)
	other := "Different wording"
	publishControl(t, owner, siblingID, controlID, &other)
	checkDescription(siblingHost, &other)
	checkDescription(host, &description)

	for query, count := range map[string]int{"private": 0, "CC6.1": 1, "authorized": 1, "different": 0, "CC6.2": 0} {
		result := queryPortalControls(t, owner, host, map[string]any{"query": query})
		assert.Equal(t, count, result.CurrentCompliancePortal.Controls.TotalCount, query)
		assert.Len(t, result.CurrentCompliancePortal.Controls.Edges, count, query)
	}

	empty := ""
	publishControl(t, owner, portalID, controlID, &empty)
	checkDescription(host, nil)
	setControlsCapability(t, owner, portalID, false)
	checkEmpty(host)
	setControlsCapability(t, owner, portalID, true)
	checkDescription(host, nil)
	unpublishControl(t, owner, linkID)
	checkEmpty(host)
	checkDescription(siblingHost, &other)
}

func setControlsCapability(
	t *testing.T,
	owner *testutil.Client,
	compliancePortalID string,
	enabled bool,
) {
	t.Helper()

	const mutation = `
		mutation($input: UpdateCompliancePortalInput!) {
			updateCompliancePortal(input: $input) {
				compliancePortal {
					id
					capabilities { controls }
				}
			}
		}
	`

	err := owner.Execute(mutation, map[string]any{
		"input": map[string]any{
			"compliancePortalId": compliancePortalID,
			"capabilities": map[string]any{
				"controls": enabled,
			},
		},
	}, nil)
	require.NoError(t, err)
}

type portalControlsResult struct {
	CurrentCompliancePortal struct {
		ControlCategories []string `json:"controlCategories"`
		ControlsUpdatedAt *string  `json:"controlsUpdatedAt"`
		Controls          struct {
			TotalCount int `json:"totalCount"`
			Edges      []struct {
				Node struct {
					ID          string  `json:"id"`
					Name        string  `json:"name"`
					Category    string  `json:"category"`
					Description *string `json:"description"`
				} `json:"node"`
			} `json:"edges"`
		} `json:"controls"`
	} `json:"currentCompliancePortal"`
}

func queryPortalControls(
	t *testing.T,
	owner *testutil.Client,
	host string,
	filter map[string]any,
) portalControlsResult {
	t.Helper()

	const query = `
		query($filter: ControlFilter) {
			currentCompliancePortal {
				controlCategories
				controlsUpdatedAt
				controls(first: 50, filter: $filter) {
					totalCount
					edges {
						node {
							id
							name
							category
							description
						}
					}
				}
			}
		}
	`

	var result portalControlsResult

	err := owner.ExecuteTrust(host, query, map[string]any{"filter": filter}, &result)
	require.NoError(t, err)

	return result
}

func publishControl(
	t *testing.T,
	owner *testutil.Client,
	compliancePortalID string,
	controlID string,
	publicDescription *string,
) string {
	t.Helper()

	const publishMutation = `
		mutation($input: UpdateCompliancePortalControlPublishedInput!) {
			updateCompliancePortalControlPublished(input: $input) {
				catalogControl {
					id
					control { id }
				}
			}
		}
	`

	var result struct {
		UpdateCompliancePortalControlPublished struct {
			CatalogControl struct {
				ID string `json:"id"`
			} `json:"catalogControl"`
		} `json:"updateCompliancePortalControlPublished"`
	}

	input := map[string]any{
		"compliancePortalId": compliancePortalID,
		"controlId":          controlID,
		"published":          true,
	}
	if publicDescription != nil {
		input["publicDescription"] = *publicDescription
	}
	err := owner.Execute(publishMutation, map[string]any{"input": input}, &result)
	require.NoError(t, err)

	return result.UpdateCompliancePortalControlPublished.CatalogControl.ID
}

func unpublishControl(
	t *testing.T,
	owner *testutil.Client,
	catalogControlID string,
) {
	t.Helper()

	const deleteMutation = `
		mutation($input: DeleteCompliancePortalControlInput!) {
			deleteCompliancePortalControl(input: $input) {
				deletedCompliancePortalControlId
			}
		}
	`

	err := owner.Execute(deleteMutation, map[string]any{
		"input": map[string]any{
			"id": catalogControlID,
		},
	}, nil)
	require.NoError(t, err)
}
