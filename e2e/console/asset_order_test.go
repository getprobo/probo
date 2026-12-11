// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

const listOrganizationAssetOrderQuery = `
	query($id: ID!, $first: Int, $after: CursorKey, $orderBy: [AssetOrder!]) {
		node(id: $id) {
			... on Organization {
				assets(first: $first, after: $after, orderBy: $orderBy) {
					edges {
						node {
							id
						}
					}
					pageInfo {
						hasNextPage
						endCursor
					}
				}
			}
		}
	}
`

type listAssetOrderResult struct {
	Node struct {
		Assets struct {
			Edges []struct {
				Node struct {
					ID string `json:"id"`
				} `json:"node"`
			} `json:"edges"`
			PageInfo struct {
				HasNextPage bool   `json:"hasNextPage"`
				EndCursor   string `json:"endCursor"`
			} `json:"pageInfo"`
		} `json:"assets"`
	} `json:"node"`
}

func TestAsset_ListMultiLevelOrder(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	profileID := factory.CreateUser(owner)

	olderShared := createAssetNamed(t, owner, profileID, "Shared")
	newerShared := createAssetNamed(t, owner, profileID, "Shared")
	alpha := createAssetNamed(t, owner, profileID, "Alpha")

	// Without a tie-break the rows that tie on name come back in id order. The
	// direction of the second order is chosen to differ from that order, so a
	// server that drops the second order fails on every run.
	fallback := listAssetIDs(t, owner, []any{orderEntry("NAME", "ASC")})
	tieOrder := make([]string, 0, 2)

	for _, id := range fallback {
		if id == olderShared || id == newerShared {
			tieOrder = append(tieOrder, id)
		}
	}

	require.Len(t, tieOrder, 2)
	require.Equal(t, alpha, fallback[0])

	secondDirection, wantTie := "DESC", []string{newerShared, olderShared}
	if tieOrder[0] == newerShared {
		secondDirection, wantTie = "ASC", []string{olderShared, newerShared}
	}

	want := append([]string{alpha}, wantTie...)
	orderBy := []any{orderEntry("NAME", "ASC"), orderEntry("CREATED_AT", secondDirection)}

	t.Run("an array breaks ties with the next entry", func(t *testing.T) {
		t.Parallel()

		assert.Equal(t, want, listAssetIDs(t, owner, orderBy))
	})

	t.Run("a single object is read as a one entry array", func(t *testing.T) {
		t.Parallel()

		got := listAssetIDsWithVariable(t, owner, orderEntry("NAME", "ASC"))
		assert.Equal(t, fallback, got)
	})

	t.Run("inline literals take an object or an array", func(t *testing.T) {
		t.Parallel()

		object := `{field: NAME, direction: ASC}`
		array := fmt.Sprintf(
			`[{field: NAME, direction: ASC}, {field: CREATED_AT, direction: %s}]`,
			secondDirection,
		)

		assert.Equal(t, fallback, listAssetIDsInline(t, owner, object))
		assert.Equal(t, want, listAssetIDsInline(t, owner, array))
	})

	t.Run("pages across a tie without skipping or repeating rows", func(t *testing.T) {
		t.Parallel()

		var (
			ids   []string
			after *string
		)

		for range 3 {
			var result listAssetOrderResult

			variables := map[string]any{"id": owner.GetOrganizationID().String(), "first": 1, "orderBy": orderBy}
			if after != nil {
				variables["after"] = *after
			}

			require.NoError(t, owner.Execute(listOrganizationAssetOrderQuery, variables, &result))
			require.Len(t, result.Node.Assets.Edges, 1)

			ids = append(ids, result.Node.Assets.Edges[0].Node.ID)

			if !result.Node.Assets.PageInfo.HasNextPage {
				break
			}

			cursor := result.Node.Assets.PageInfo.EndCursor
			after = &cursor
		}

		assert.Equal(t, want, ids)
	})

	t.Run("refuses a cursor issued for another order", func(t *testing.T) {
		t.Parallel()

		orgID := owner.GetOrganizationID().String()

		var first listAssetOrderResult

		require.NoError(t, owner.Execute(listOrganizationAssetOrderQuery, map[string]any{
			"id":      orgID,
			"first":   1,
			"orderBy": orderBy,
		}, &first))
		require.True(t, first.Node.Assets.PageInfo.HasNextPage)

		cursor := first.Node.Assets.PageInfo.EndCursor

		var same listAssetOrderResult

		require.NoError(t, owner.Execute(listOrganizationAssetOrderQuery, map[string]any{
			"id":      orgID,
			"first":   1,
			"after":   cursor,
			"orderBy": orderBy,
		}, &same))
		assert.Len(t, same.Node.Assets.Edges, 1)

		for _, other := range [][]any{
			{orderEntry("NAME", "ASC")},
			{orderEntry("NAME", "DESC"), orderEntry("CREATED_AT", secondDirection)},
			{orderEntry("CREATED_AT", secondDirection), orderEntry("NAME", "ASC")},
		} {
			_, err := owner.Do(listOrganizationAssetOrderQuery, map[string]any{
				"id":      orgID,
				"first":   1,
				"after":   cursor,
				"orderBy": other,
			})
			require.Error(t, err, "orderBy %v", other)
			assert.Contains(t, err.Error(), "different order")
		}
	})

	t.Run("refuses more entries than the server supports", func(t *testing.T) {
		t.Parallel()

		tooMany := make([]any, 0, 5)
		for range 5 {
			tooMany = append(tooMany, orderEntry("NAME", "ASC"))
		}

		var result listAssetOrderResult

		err := owner.Execute(listOrganizationAssetOrderQuery, map[string]any{
			"id":      owner.GetOrganizationID().String(),
			"first":   10,
			"orderBy": tooMany,
		}, &result)
		require.Error(t, err)
	})
}

func orderEntry(field string, direction string) map[string]any {
	return map[string]any{"field": field, "direction": direction}
}

func createAssetNamed(t *testing.T, owner *testutil.Client, profileID string, name string) string {
	t.Helper()

	const query = `
		mutation($input: CreateAssetInput!) {
			createAsset(input: $input) {
				assetEdge {
					node {
						id
					}
				}
			}
		}
	`

	var result struct {
		CreateAsset struct {
			AssetEdge struct {
				Node struct {
					ID string `json:"id"`
				} `json:"node"`
			} `json:"assetEdge"`
		} `json:"createAsset"`
	}

	err := owner.Execute(query, map[string]any{
		"input": map[string]any{
			"organizationId":  owner.GetOrganizationID().String(),
			"name":            name,
			"amount":          1,
			"ownerId":         profileID,
			"assetType":       "VIRTUAL",
			"dataTypesStored": "Test data",
		},
	}, &result)
	require.NoError(t, err, "cannot create asset %q", name)

	return result.CreateAsset.AssetEdge.Node.ID
}

func listAssetIDs(t *testing.T, owner *testutil.Client, orderBy []any) []string {
	t.Helper()

	return listAssetIDsWithVariable(t, owner, orderBy)
}

// listAssetIDsWithVariable sends orderBy as the $orderBy variable. The variable
// is declared as a list, so a single object is accepted and read as a one entry
// list.
func listAssetIDsWithVariable(t *testing.T, owner *testutil.Client, orderBy any) []string {
	t.Helper()

	var result listAssetOrderResult

	require.NoError(t, owner.Execute(listOrganizationAssetOrderQuery, map[string]any{
		"id":      owner.GetOrganizationID().String(),
		"first":   10,
		"orderBy": orderBy,
	}, &result))

	return assetOrderIDs(result)
}

func listAssetIDsInline(t *testing.T, owner *testutil.Client, orderBy string) []string {
	t.Helper()

	query := `
		query($id: ID!) {
			node(id: $id) {
				... on Organization {
					assets(first: 10, orderBy: ` + orderBy + `) {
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

	var result listAssetOrderResult

	require.NoError(t, owner.Execute(query, map[string]any{"id": owner.GetOrganizationID().String()}, &result))

	return assetOrderIDs(result)
}

func assetOrderIDs(result listAssetOrderResult) []string {
	ids := make([]string, 0, len(result.Node.Assets.Edges))
	for _, edge := range result.Node.Assets.Edges {
		ids = append(ids, edge.Node.ID)
	}

	return ids
}
