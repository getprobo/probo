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

	"go.probo.inc/probo/e2e/internal/testutil"
)

// TestOrganization_ConnectionsAcceptOrderList checks that connections other
// than assets take orderBy as a list of entries, and still as a single
// object. The lists are empty, so this covers the argument shape and the
// generated ORDER BY, not the row order, which asset_order_test.go covers.
func TestOrganization_ConnectionsAcceptOrderList(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)

	connections := []struct {
		field  string
		input  string
		first  string
		second string
	}{
		{"documents", "DocumentOrder", "TITLE", "CREATED_AT"},
		{"thirdParties", "ThirdPartyOrder", "CREATED_AT", "UPDATED_AT"},
		{"risks", "RiskOrder", "REFERENCE_ID", "CREATED_AT"},
		{"audits", "AuditOrder", "VALID_FROM", "CREATED_AT"},
		{"obligations", "ObligationOrder", "DUE_DATE", "CREATED_AT"},
		{"tasks", "TaskOrder", "PRIORITY_RANK", "CREATED_AT"},
	}

	for _, c := range connections {
		t.Run(c.field, func(t *testing.T) {
			t.Parallel()

			query := fmt.Sprintf(`
				query($id: ID!, $orderBy: [%s!]) {
					node(id: $id) {
						... on Organization {
							%s(first: 10, orderBy: $orderBy) {
								edges {
									node {
										id
									}
								}
							}
						}
					}
				}
			`, c.input, c.field)

			run := func(orderBy any) error {
				var result map[string]any

				return owner.Execute(query, map[string]any{
					"id":      owner.GetOrganizationID().String(),
					"orderBy": orderBy,
				}, &result)
			}

			assert.NoError(t, run(nil), "no order")
			assert.NoError(t, run(orderEntry(c.first, "ASC")), "single object")
			assert.NoError(t, run([]any{orderEntry(c.first, "ASC")}), "one entry")
			assert.NoError(t, run([]any{
				orderEntry(c.first, "ASC"),
				orderEntry(c.second, "DESC"),
			}), "two entries")
			assert.NoError(t, run([]any{
				orderEntry(c.first, "DESC"),
				orderEntry(c.second, "ASC"),
				orderEntry(c.first, "ASC"),
			}), "three entries")

			err := run([]any{
				orderEntry(c.first, "ASC"),
				orderEntry(c.second, "ASC"),
				orderEntry(c.first, "DESC"),
				orderEntry(c.second, "DESC"),
				orderEntry(c.first, "ASC"),
			})
			require.Error(t, err, "five entries")
			assert.Contains(t, err.Error(), "at most")
		})
	}
}
