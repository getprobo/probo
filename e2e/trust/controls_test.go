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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

func TestCompliancePortal_Controls(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	compliancePortalID := lookupCompliancePortalID(t, owner)
	activateCompliancePortal(t, owner, compliancePortalID)
	setControlsCapability(t, owner, compliancePortalID, true)

	infraName := factory.SafeName("Encryption key access restricted")
	infraID := factory.CreateInternalControl(owner, factory.Attrs{
		"name":        infraName,
		"category":    "Infrastructure security",
		"description": "Production encryption keys are restricted to authorized personnel.",
	})
	infraLinkID := publishInternalControl(t, owner, compliancePortalID, infraID)

	productName := factory.SafeName("Penetration testing performed")
	productID := factory.CreateInternalControl(owner, factory.Attrs{
		"name":     productName,
		"category": "Product security",
	})
	publishInternalControl(t, owner, compliancePortalID, productID)

	// Unpublished control must never leak to the compliance portal.
	unpublishedName := factory.SafeName("Internal draft control")
	_ = factory.CreateInternalControl(owner, factory.Attrs{
		"name":     unpublishedName,
		"category": "Internal only",
	})

	t.Run("query published controls", func(t *testing.T) {
		t.Run("no filter returns only published controls, categories, and updated timestamp", func(t *testing.T) {
			t.Parallel()

			result := queryPortalControls(t, owner, compliancePortalID, nil)
			assert.Equal(t, 2, result.CurrentCompliancePortal.Controls.TotalCount)
			assert.Len(t, result.CurrentCompliancePortal.Controls.Edges, 2)
			assert.Equal(t, []string{"Infrastructure security", "Product security"}, result.CurrentCompliancePortal.ControlCategories)
			assert.NotNil(t, result.CurrentCompliancePortal.ControlsUpdatedAt)
		})

		t.Run("category filter narrows to one category", func(t *testing.T) {
			t.Parallel()

			result := queryPortalControls(t, owner, compliancePortalID, map[string]any{
				"category": "Infrastructure security",
			})
			require.Equal(t, 1, result.CurrentCompliancePortal.Controls.TotalCount)
			require.Len(t, result.CurrentCompliancePortal.Controls.Edges, 1)
			assert.Equal(t, infraName, result.CurrentCompliancePortal.Controls.Edges[0].Node.Name)
		})

		t.Run("query filter matches control name", func(t *testing.T) {
			t.Parallel()

			result := queryPortalControls(t, owner, compliancePortalID, map[string]any{
				"query": productName,
			})
			require.Equal(t, 1, result.CurrentCompliancePortal.Controls.TotalCount)
			require.Len(t, result.CurrentCompliancePortal.Controls.Edges, 1)
			assert.Equal(t, productName, result.CurrentCompliancePortal.Controls.Edges[0].Node.Name)
		})
	})

	t.Run("unpublishing removes control from portal", func(t *testing.T) {
		unpublishInternalControl(t, owner, infraLinkID)

		result := queryPortalControls(t, owner, compliancePortalID, nil)
		assert.Equal(t, 1, result.CurrentCompliancePortal.Controls.TotalCount)
		require.Len(t, result.CurrentCompliancePortal.Controls.Edges, 1)
		assert.Equal(t, productName, result.CurrentCompliancePortal.Controls.Edges[0].Node.Name)
		assert.Equal(t, []string{"Product security"}, result.CurrentCompliancePortal.ControlCategories)
	})

	t.Run("disabling controls capability hides controls on portal", func(t *testing.T) {
		setControlsCapability(t, owner, compliancePortalID, false)

		result := queryPortalControls(t, owner, compliancePortalID, nil)
		assert.Equal(t, 0, result.CurrentCompliancePortal.Controls.TotalCount)
		assert.Empty(t, result.CurrentCompliancePortal.Controls.Edges)
		assert.Empty(t, result.CurrentCompliancePortal.ControlCategories)
		assert.Nil(t, result.CurrentCompliancePortal.ControlsUpdatedAt)
	})
}

func TestCompliancePortal_Controls_AutoPublishImplemented(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	compliancePortalID := lookupCompliancePortalID(t, owner)
	activateCompliancePortal(t, owner, compliancePortalID)

	implementedName := factory.SafeName("Database encryption enforced")
	_ = factory.CreateInternalControl(owner, factory.Attrs{
		"name":                 implementedName,
		"category":             "Infrastructure security",
		"implementationStatus": "IMPLEMENTED",
	})

	operatingName := factory.SafeName("Continuous vulnerability scanning")
	_ = factory.CreateInternalControl(owner, factory.Attrs{
		"name":                 operatingName,
		"category":             "Internal security procedures",
		"implementationStatus": "OPERATING",
	})

	notImplementedName := factory.SafeName("Unfinished internal draft")
	_ = factory.CreateInternalControl(owner, factory.Attrs{
		"name":                 notImplementedName,
		"category":             "Internal only",
		"implementationStatus": "NOT_IMPLEMENTED",
	})

	// Enabling capabilities.controls auto-publishes IMPLEMENTED and OPERATING
	// controls without requiring explicit per-control publish mutations.
	setControlsCapability(t, owner, compliancePortalID, true)

	result := queryPortalControls(t, owner, compliancePortalID, nil)
	assert.Equal(t, 2, result.CurrentCompliancePortal.Controls.TotalCount)
	require.Len(t, result.CurrentCompliancePortal.Controls.Edges, 2)

	names := []string{
		result.CurrentCompliancePortal.Controls.Edges[0].Node.Name,
		result.CurrentCompliancePortal.Controls.Edges[1].Node.Name,
	}
	assert.ElementsMatch(t, []string{implementedName, operatingName}, names)
	assert.Equal(
		t,
		[]string{"Infrastructure security", "Internal security procedures"},
		result.CurrentCompliancePortal.ControlCategories,
	)
	assert.NotNil(t, result.CurrentCompliancePortal.ControlsUpdatedAt)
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
					ID                   string  `json:"id"`
					Name                 string  `json:"name"`
					Category             string  `json:"category"`
					Description          *string `json:"description"`
					ImplementationStatus string  `json:"implementationStatus"`
				} `json:"node"`
			} `json:"edges"`
		} `json:"controls"`
	} `json:"currentCompliancePortal"`
}

func queryPortalControls(
	t *testing.T,
	owner *testutil.Client,
	compliancePortalID string,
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
							implementationStatus
						}
					}
				}
			}
		}
	`

	var result portalControlsResult

	err := owner.ExecuteTrust(compliancePortalID, query, map[string]any{"filter": filter}, &result)
	require.NoError(t, err)

	return result
}

func publishInternalControl(
	t *testing.T,
	owner *testutil.Client,
	compliancePortalID string,
	internalControlID string,
) string {
	t.Helper()

	const publishMutation = `
		mutation($input: UpdateCompliancePortalInternalControlPublishedInput!) {
			updateCompliancePortalInternalControlPublished(input: $input) {
				catalogInternalControl {
					id
					internalControl { id }
				}
			}
		}
	`

	var result struct {
		UpdateCompliancePortalInternalControlPublished struct {
			CatalogInternalControl struct {
				ID string `json:"id"`
			} `json:"catalogInternalControl"`
		} `json:"updateCompliancePortalInternalControlPublished"`
	}

	err := owner.Execute(publishMutation, map[string]any{
		"input": map[string]any{
			"compliancePortalId": compliancePortalID,
			"internalControlId":  internalControlID,
			"published":          true,
		},
	}, &result)
	require.NoError(t, err)

	return result.UpdateCompliancePortalInternalControlPublished.CatalogInternalControl.ID
}

func unpublishInternalControl(
	t *testing.T,
	owner *testutil.Client,
	catalogInternalControlID string,
) {
	t.Helper()

	const deleteMutation = `
		mutation($input: DeleteCompliancePortalInternalControlInput!) {
			deleteCompliancePortalInternalControl(input: $input) {
				deletedCompliancePortalInternalControlId
			}
		}
	`

	err := owner.Execute(deleteMutation, map[string]any{
		"input": map[string]any{
			"id": catalogInternalControlID,
		},
	}, nil)
	require.NoError(t, err)
}
