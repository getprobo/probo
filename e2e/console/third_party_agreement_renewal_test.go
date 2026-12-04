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
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

func uploadThirdPartyAgreementWithTerms(
	t *testing.T,
	client *testutil.Client,
	thirdPartyID string,
	agreementType string,
	validUntil *string,
	terms map[string]any,
) (thirdPartyAgreementWireNode, error) {
	t.Helper()

	mutation := `
		mutation UploadThirdPartyAgreement($input: UploadThirdPartyAgreementInput!) {
			uploadThirdPartyAgreement(input: $input) {
				thirdPartyAgreementEdge {
					node {
						SELECTION
					}
				}
			}
		}
	`
	mutation = strings.ReplaceAll(mutation, "SELECTION", thirdPartyAgreementSelection(thirdPartyAgreementNodeSelection))

	input := map[string]any{
		"thirdPartyId": thirdPartyID,
		"title":        factory.SafeName("Agreement"),
		"type":         agreementType,
		"file":         nil,
	}
	if validUntil != nil {
		input["validity"] = map[string]any{"end": *validUntil}
	}

	maps.Copy(input, terms)

	var result struct {
		UploadThirdPartyAgreement struct {
			ThirdPartyAgreementEdge struct {
				Node thirdPartyAgreementWireNode `json:"node"`
			} `json:"thirdPartyAgreementEdge"`
		} `json:"uploadThirdPartyAgreement"`
	}

	err := client.ExecuteWithFile(
		mutation,
		map[string]any{"input": input},
		"input.file",
		thirdPartyAgreementUploadPDF("agreement.pdf"),
		&result,
	)
	if err != nil {
		return thirdPartyAgreementWireNode{}, err
	}

	return result.UploadThirdPartyAgreement.ThirdPartyAgreementEdge.Node, nil
}

func updateThirdPartyAgreementFields(
	client *testutil.Client,
	agreementID string,
	fields map[string]any,
) (thirdPartyAgreementWireNode, error) {
	mutation := `
		mutation UpdateThirdPartyAgreement($input: UpdateThirdPartyAgreementInput!) {
			updateThirdPartyAgreement(input: $input) {
				thirdPartyAgreement {
					SELECTION
				}
			}
		}
	`
	mutation = strings.ReplaceAll(mutation, "SELECTION", thirdPartyAgreementSelection(thirdPartyAgreementNodeSelection))

	input := map[string]any{"id": agreementID}
	maps.Copy(input, fields)

	var result struct {
		UpdateThirdPartyAgreement struct {
			ThirdPartyAgreement thirdPartyAgreementWireNode `json:"thirdPartyAgreement"`
		} `json:"updateThirdPartyAgreement"`
	}

	err := client.Execute(mutation, map[string]any{"input": input}, &result)
	if err != nil {
		return thirdPartyAgreementWireNode{}, err
	}

	return result.UpdateThirdPartyAgreement.ThirdPartyAgreement, nil
}

func listThirdPartyAgreementIDs(
	t *testing.T,
	client *testutil.Client,
	thirdPartyID string,
	field string,
	direction string,
) []string {
	t.Helper()

	const query = `
		query ListThirdPartyAgreements($id: ID!, $after: CursorKey, $orderBy: ThirdPartyAgreementOrder) {
			node(id: $id) {
				... on ThirdParty {
					agreements(first: 1, after: $after, orderBy: $orderBy) {
						edges {
							node { id }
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

	var (
		ids   []string
		after *string
	)

	for range 10 {
		var result struct {
			Node struct {
				Agreements struct {
					Edges []struct {
						Node struct {
							ID string `json:"id"`
						} `json:"node"`
					} `json:"edges"`
					PageInfo struct {
						HasNextPage bool    `json:"hasNextPage"`
						EndCursor   *string `json:"endCursor"`
					} `json:"pageInfo"`
				} `json:"agreements"`
			} `json:"node"`
		}

		err := client.Execute(
			query,
			map[string]any{
				"id":      thirdPartyID,
				"after":   after,
				"orderBy": map[string]any{"field": field, "direction": direction},
			},
			&result,
		)
		require.NoError(t, err)

		for _, edge := range result.Node.Agreements.Edges {
			ids = append(ids, edge.Node.ID)
		}

		if !result.Node.Agreements.PageInfo.HasNextPage {
			return ids
		}

		after = result.Node.Agreements.PageInfo.EndCursor
	}

	t.Fatal("agreement pages did not end")

	return nil
}

func TestThirdPartyAgreement_RenewalTerms(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)

	t.Run(
		"upload stores renewal terms and derives the notice deadline",
		func(t *testing.T) {
			t.Parallel()

			client := owner.ForTest(t)
			thirdPartyID := factory.NewThirdParty(client).
				WithName(factory.SafeName("Agreement renewal upload")).
				Create()

			uploaded, err := uploadThirdPartyAgreementWithTerms(
				t,
				client,
				thirdPartyID,
				"ORDER_FORM",
				new("2027-03-31T00:00:00Z"),
				map[string]any{"autoRenew": true, "noticePeriodDays": 60},
			)
			require.NoError(t, err)

			assert.Equal(t, "ORDER_FORM", uploaded.Type)
			assert.True(t, uploaded.AutoRenew)
			require.NotNil(t, uploaded.NoticePeriodDays)
			assert.Equal(t, 60, *uploaded.NoticePeriodDays)
			require.NotNil(t, uploaded.NoticeDeadline)
			assert.Equal(t, requireParseRFC3339Time(t, "2027-01-30T00:00:00Z"), *uploaded.NoticeDeadline)

			listed := listThirdPartyAgreements(t, client, thirdPartyID)
			require.Len(t, listed, 1)
			assert.True(t, listed[0].AutoRenew)
			require.NotNil(t, listed[0].NoticeDeadline)
			assert.Equal(t, *uploaded.NoticeDeadline, *listed[0].NoticeDeadline)
		},
	)

	t.Run(
		"upload without renewal terms",
		func(t *testing.T) {
			t.Parallel()

			client := owner.ForTest(t)
			thirdPartyID := factory.NewThirdParty(client).
				WithName(factory.SafeName("Agreement without renewal")).
				Create()

			uploaded, err := uploadThirdPartyAgreementWithTerms(
				t,
				client,
				thirdPartyID,
				"MASTER_SERVICE",
				new("2027-03-31T00:00:00Z"),
				nil,
			)
			require.NoError(t, err)

			assert.False(t, uploaded.AutoRenew)
			assert.Nil(t, uploaded.NoticePeriodDays)
			assert.Nil(t, uploaded.NoticeDeadline)
		},
	)

	t.Run(
		"notice deadline follows the end of the validity period",
		func(t *testing.T) {
			t.Parallel()

			client := owner.ForTest(t)
			thirdPartyID := factory.NewThirdParty(client).
				WithName(factory.SafeName("Agreement without end date")).
				Create()

			uploaded, err := uploadThirdPartyAgreementWithTerms(
				t,
				client,
				thirdPartyID,
				"SERVICE_LEVEL",
				nil,
				map[string]any{"noticePeriodDays": 30},
			)
			require.NoError(t, err)

			require.NotNil(t, uploaded.NoticePeriodDays)
			assert.Equal(t, 30, *uploaded.NoticePeriodDays)
			assert.Nil(t, uploaded.NoticeDeadline)

			updated, err := updateThirdPartyAgreementFields(
				client,
				uploaded.ID,
				map[string]any{"validity": map[string]any{"end": "2027-12-31T00:00:00Z"}},
			)
			require.NoError(t, err)

			require.NotNil(t, updated.NoticeDeadline)
			assert.Equal(t, requireParseRFC3339Time(t, "2027-12-01T00:00:00Z"), *updated.NoticeDeadline)
		},
	)

	t.Run(
		"update changes and clears renewal terms",
		func(t *testing.T) {
			t.Parallel()

			client := owner.ForTest(t)
			thirdPartyID := factory.NewThirdParty(client).
				WithName(factory.SafeName("Agreement renewal update")).
				Create()

			uploaded, err := uploadThirdPartyAgreementWithTerms(
				t,
				client,
				thirdPartyID,
				"MASTER_SERVICE",
				new("2027-06-30T00:00:00Z"),
				nil,
			)
			require.NoError(t, err)

			updated, err := updateThirdPartyAgreementFields(
				client,
				uploaded.ID,
				map[string]any{"autoRenew": true, "noticePeriodDays": 90},
			)
			require.NoError(t, err)

			assert.True(t, updated.AutoRenew)
			require.NotNil(t, updated.NoticePeriodDays)
			assert.Equal(t, 90, *updated.NoticePeriodDays)
			require.NotNil(t, updated.NoticeDeadline)
			assert.Equal(t, requireParseRFC3339Time(t, "2027-04-01T00:00:00Z"), *updated.NoticeDeadline)

			retitled, err := updateThirdPartyAgreementFields(
				client,
				uploaded.ID,
				map[string]any{"title": "Master service agreement"},
			)
			require.NoError(t, err)

			assert.True(t, retitled.AutoRenew)
			require.NotNil(t, retitled.NoticePeriodDays)
			assert.Equal(t, 90, *retitled.NoticePeriodDays)

			cleared, err := updateThirdPartyAgreementFields(
				client,
				uploaded.ID,
				map[string]any{"noticePeriodDays": nil},
			)
			require.NoError(t, err)

			assert.True(t, cleared.AutoRenew)
			assert.Nil(t, cleared.NoticePeriodDays)
			assert.Nil(t, cleared.NoticeDeadline)

			stopped, err := updateThirdPartyAgreementFields(
				client,
				uploaded.ID,
				map[string]any{"autoRenew": false},
			)
			require.NoError(t, err)

			assert.False(t, stopped.AutoRenew)
		},
	)

	t.Run(
		"accepts the added agreement types",
		func(t *testing.T) {
			t.Parallel()

			client := owner.ForTest(t)
			thirdPartyID := factory.NewThirdParty(client).
				WithName(factory.SafeName("Agreement types")).
				Create()

			for _, agreementType := range []string{"NON_DISCLOSURE", "ORDER_FORM", "SERVICE_LEVEL", "STATEMENT_OF_WORK"} {
				uploaded, err := uploadThirdPartyAgreementWithTerms(t, client, thirdPartyID, agreementType, nil, nil)
				require.NoError(t, err)
				assert.Equal(t, agreementType, uploaded.Type)
			}
		},
	)
}

func TestThirdPartyAgreement_NoticePeriodValidation(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	thirdPartyID := factory.NewThirdParty(owner).
		WithName(factory.SafeName("Agreement notice period validation")).
		Create()

	existing, err := uploadThirdPartyAgreementWithTerms(t, owner, thirdPartyID, "OTHER", nil, nil)
	require.NoError(t, err)

	tests := []struct {
		name    string
		days    int
		wantErr bool
	}{
		{name: "negative", days: -1, wantErr: true},
		{name: "above ten years", days: 3651, wantErr: true},
		{name: "zero", days: 0, wantErr: false},
		{name: "ten years", days: 3650, wantErr: false},
	}

	for _, tt := range tests {
		t.Run(
			"upload "+tt.name,
			func(t *testing.T) {
				t.Parallel()

				_, err := uploadThirdPartyAgreementWithTerms(
					t,
					owner.ForTest(t),
					thirdPartyID,
					"OTHER",
					nil,
					map[string]any{"noticePeriodDays": tt.days},
				)
				if tt.wantErr {
					testutil.RequireErrorCode(t, err, "INVALID")
					assert.Contains(t, err.Error(), "notice_period_days")
				} else {
					assert.NoError(t, err)
				}
			},
		)

		t.Run(
			"update "+tt.name,
			func(t *testing.T) {
				t.Parallel()

				_, err := updateThirdPartyAgreementFields(
					owner.ForTest(t),
					existing.ID,
					map[string]any{"noticePeriodDays": tt.days},
				)
				if tt.wantErr {
					testutil.RequireErrorCode(t, err, "INVALID")
					assert.Contains(t, err.Error(), "notice_period_days")
				} else {
					assert.NoError(t, err)
				}
			},
		)
	}
}

func TestThirdPartyAgreement_OrderByRenewalDates(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	thirdPartyID := factory.NewThirdParty(owner).
		WithName(factory.SafeName("Agreement ordering")).
		Create()

	upload := func(validUntil *string, terms map[string]any) string {
		uploaded, err := uploadThirdPartyAgreementWithTerms(t, owner, thirdPartyID, "OTHER", validUntil, terms)
		require.NoError(t, err)

		return uploaded.ID
	}

	early := upload(new("2027-03-31T00:00:00Z"), map[string]any{"noticePeriodDays": 90})
	late := upload(new("2027-06-30T00:00:00Z"), map[string]any{"noticePeriodDays": 10})
	withoutNotice := upload(new("2027-01-31T00:00:00Z"), nil)
	withoutEnd := upload(nil, map[string]any{"noticePeriodDays": 30})

	t.Run(
		"by valid until",
		func(t *testing.T) {
			t.Parallel()

			client := owner.ForTest(t)

			assert.Equal(
				t,
				[]string{withoutNotice, early, late, withoutEnd},
				listThirdPartyAgreementIDs(t, client, thirdPartyID, "VALID_UNTIL", "ASC"),
			)
			assert.Equal(
				t,
				[]string{late, early, withoutNotice, withoutEnd},
				listThirdPartyAgreementIDs(t, client, thirdPartyID, "VALID_UNTIL", "DESC"),
			)
		},
	)

	t.Run(
		"by notice deadline",
		func(t *testing.T) {
			t.Parallel()

			client := owner.ForTest(t)

			ascending := listThirdPartyAgreementIDs(t, client, thirdPartyID, "NOTICE_DEADLINE", "ASC")
			require.Len(t, ascending, 4)
			assert.Equal(t, []string{early, late}, ascending[:2])
			assert.ElementsMatch(t, []string{withoutNotice, withoutEnd}, ascending[2:])

			descending := listThirdPartyAgreementIDs(t, client, thirdPartyID, "NOTICE_DEADLINE", "DESC")
			require.Len(t, descending, 4)
			assert.Equal(t, []string{late, early}, descending[:2])
			assert.ElementsMatch(t, []string{withoutNotice, withoutEnd}, descending[2:])
		},
	)
}
