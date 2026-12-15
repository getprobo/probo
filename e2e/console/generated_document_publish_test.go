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
	"maps"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

func generatedDocumentOrganizationInput(owner *testutil.Client) map[string]any {
	return map[string]any{"organizationId": owner.GetOrganizationID().String()}
}

func TestGeneratedDocument_PublishWhileVersionPendingApproval(t *testing.T) {
	t.Parallel()

	tests := []struct {
		mutation string
		input    func(owner *testutil.Client) map[string]any
	}{
		{mutation: "publishDataList", input: generatedDocumentOrganizationInput},
		{mutation: "publishAssetList", input: generatedDocumentOrganizationInput},
		{mutation: "publishFindingList", input: generatedDocumentOrganizationInput},
		{mutation: "publishBusinessFunctionList", input: generatedDocumentOrganizationInput},
		{mutation: "publishAiSystemList", input: generatedDocumentOrganizationInput},
		{mutation: "publishObligationList", input: generatedDocumentOrganizationInput},
		{mutation: "publishProcessingActivityList", input: generatedDocumentOrganizationInput},
		{mutation: "publishDataProtectionImpactAssessmentList", input: generatedDocumentOrganizationInput},
		{mutation: "publishTransferImpactAssessmentList", input: generatedDocumentOrganizationInput},
		{mutation: "publishThirdPartyList", input: generatedDocumentOrganizationInput},
		{mutation: "publishRiskList", input: generatedDocumentOrganizationInput},
		{
			mutation: "publishStatementOfApplicability",
			input: func(owner *testutil.Client) map[string]any {
				return map[string]any{
					"statementOfApplicabilityId": factory.NewStatementOfApplicability(owner).Create(),
				}
			},
		},
		{
			mutation: "publishRiskAnalysis",
			input: func(owner *testutil.Client) map[string]any {
				return map[string]any{"riskAnalysisId": factory.CreateRiskAnalysis(owner)}
			},
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.mutation,
			func(t *testing.T) {
				t.Parallel()

				owner := testutil.NewClient(t, testutil.RoleOwner)
				subject := tt.input(owner)
				query := fmt.Sprintf(
					`
						mutation($input: %sInput!) {
							%s(input: $input) {
								documentVersionEdge { node { status } }
							}
						}
					`,
					strings.ToUpper(tt.mutation[:1])+tt.mutation[1:],
					tt.mutation,
				)

				variables := func(fields map[string]any) map[string]any {
					input := maps.Clone(subject)
					maps.Copy(input, fields)

					return map[string]any{"input": input}
				}

				requestApproval := map[string]any{
					"minor":       false,
					"approverIds": []string{owner.GetProfileID().String()},
				}

				var requested map[string]struct {
					DocumentVersionEdge struct {
						Node struct {
							Status string `json:"status"`
						} `json:"node"`
					} `json:"documentVersionEdge"`
				}

				err := owner.Execute(query, variables(requestApproval), &requested)
				require.NoError(t, err)
				require.Equal(t, "PENDING_APPROVAL", requested[tt.mutation].DocumentVersionEdge.Node.Status)

				for _, fields := range []map[string]any{
					requestApproval,
					{"minor": false},
					{"minor": true},
				} {
					_, err := owner.Do(query, variables(fields))
					testutil.RequireErrorCode(t, err, "CONFLICT")
					assert.ErrorContains(t, err, "pending approval")
				}
			},
		)
	}
}
