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

package mcp_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

func TestMCP_Asset_MultiLevelOrder(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	mc := testutil.NewMCPClient(t, owner)
	orgID := owner.GetOrganizationID().String()
	profileID := factory.CreateUser(owner)

	addAsset := func(amount int) string {
		var result struct {
			Asset struct {
				ID string `json:"id"`
			} `json:"asset"`
		}

		mc.CallToolInto("addAsset", map[string]any{
			"organization_id":   orgID,
			"name":              factory.SafeName("Asset"),
			"amount":            amount,
			"owner_id":          profileID,
			"asset_type":        "VIRTUAL",
			"data_types_stored": "PII",
		}, &result)
		require.NotEmpty(t, result.Asset.ID)

		return result.Asset.ID
	}

	olderTied := addAsset(5)
	newerTied := addAsset(5)
	smaller := addAsset(1)

	type listResult struct {
		Assets []struct {
			ID string `json:"id"`
		} `json:"assets"`
		NextCursor any `json:"next_cursor"`
	}

	list := func(args map[string]any) listResult {
		args["organization_id"] = orgID

		var result listResult
		mc.CallToolInto("listAssets", args, &result)

		return result
	}

	ids := func(result listResult) []string {
		out := make([]string, 0, len(result.Assets))
		for _, asset := range result.Assets {
			out = append(out, asset.ID)
		}

		return out
	}

	orderBy := []any{
		map[string]any{"field": "AMOUNT", "direction": "ASC"},
		map[string]any{"field": "CREATED_AT", "direction": "DESC"},
	}
	want := []string{smaller, newerTied, olderTied}

	t.Run("the second entry breaks ties on the first", func(t *testing.T) {
		t.Parallel()

		assert.Equal(t, want, ids(list(map[string]any{"order_by": orderBy})))
	})

	t.Run("pages across a tie without skipping or repeating rows", func(t *testing.T) {
		t.Parallel()

		var got []string

		var cursor any

		for range 3 {
			args := map[string]any{"order_by": orderBy, "size": 1}
			if cursor != nil {
				args["cursor"] = cursor
			}

			page := list(args)
			got = append(got, ids(page)...)
			cursor = page.NextCursor
		}

		assert.Equal(t, want, got)
	})

	t.Run("a single entry still orders the list", func(t *testing.T) {
		t.Parallel()

		got := ids(list(map[string]any{
			"order_by": []any{map[string]any{"field": "AMOUNT", "direction": "ASC"}},
		}))

		require.Len(t, got, 3)
		assert.Equal(t, smaller, got[0])
	})

	t.Run("a cursor issued for another order is refused", func(t *testing.T) {
		t.Parallel()

		first := list(map[string]any{"order_by": orderBy, "size": 1})
		require.NotNil(t, first.NextCursor)

		message := mc.CallToolExpectToolError("listAssets", map[string]any{
			"organization_id": orgID,
			"order_by":        []any{map[string]any{"field": "AMOUNT", "direction": "ASC"}},
			"cursor":          first.NextCursor,
		})

		assert.Contains(t, message, "different order")
	})

	t.Run("more than four entries are refused", func(t *testing.T) {
		t.Parallel()

		entry := map[string]any{"field": "AMOUNT", "direction": "ASC"}
		message := mc.CallToolExpectToolError("listAssets", map[string]any{
			"organization_id": orgID,
			"order_by":        []any{entry, entry, entry, entry, entry},
		})

		assert.Contains(t, message, "at most")
	})
}
