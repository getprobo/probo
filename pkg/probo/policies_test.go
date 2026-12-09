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

package probo_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/iam/policy"
	"go.probo.inc/probo/pkg/probo"
)

func TestAuditorPolicy_ProcessingActivityPageReadAccess(t *testing.T) {
	t.Parallel()

	organizationID := gid.New(gid.NewTenantID(), 1)
	evaluator := policy.NewEvaluator()
	conditionContext := policy.ConditionContext{
		Principal: map[string]string{
			"organization_id": organizationID.String(),
		},
		Resource: map[string]string{
			"organization_id": organizationID.String(),
		},
	}

	tests := []struct {
		name   string
		action string
	}{
		{
			name:   "list processing activities",
			action: probo.ActionProcessingActivityList,
		},
		{
			name:   "list data protection impact assessments",
			action: probo.ActionDataProtectionImpactAssessmentList,
		},
		{
			name:   "list transfer impact assessments",
			action: probo.ActionTransferImpactAssessmentList,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := evaluator.Evaluate(
				policy.AuthorizationRequest{
					Principal:        organizationID,
					Resource:         organizationID,
					Action:           tt.action,
					ConditionContext: conditionContext,
				},
				[]*policy.Policy{probo.AuditorPolicy},
			)

			assert.True(t, result.IsAllowed())
		})
	}
}

func TestAuditorPolicy_OrganizationContextReadAccess(t *testing.T) {
	t.Parallel()

	organizationID := gid.New(gid.NewTenantID(), 1)
	evaluator := policy.NewEvaluator()
	conditionContext := policy.ConditionContext{
		Principal: map[string]string{
			"organization_id": organizationID.String(),
		},
		Resource: map[string]string{
			"organization_id": organizationID.String(),
		},
	}

	result := evaluator.Evaluate(
		policy.AuthorizationRequest{
			Principal:        organizationID,
			Resource:         organizationID,
			Action:           probo.ActionOrganizationContextGet,
			ConditionContext: conditionContext,
		},
		[]*policy.Policy{probo.AuditorPolicy},
	)

	assert.True(t, result.IsAllowed())
}

func TestCompliancePortalPolicies_EmployeePolicySigning(t *testing.T) {
	t.Parallel()

	organizationID := gid.New(gid.NewTenantID(), 1)
	evaluator := policy.NewEvaluator()
	conditionContext := policy.ConditionContext{
		Principal: map[string]string{
			"organization_id": organizationID.String(),
		},
		Resource: map[string]string{
			"organization_id": organizationID.String(),
		},
	}

	actions := []string{
		probo.ActionEmployeeDocumentList,
		probo.ActionEmployeeDocumentGet,
		probo.ActionEmployeeDocumentVersionExportPDF,
		probo.ActionDocumentVersionSign,
	}

	policies := []*policy.Policy{
		probo.CompliancePortalManagerPolicy,
		probo.CompliancePortalAccessManagerPolicy,
	}

	for _, pol := range policies {
		t.Run(pol.Name, func(t *testing.T) {
			t.Parallel()

			for _, action := range actions {
				t.Run(action, func(t *testing.T) {
					t.Parallel()

					result := evaluator.Evaluate(
						policy.AuthorizationRequest{
							Principal:        organizationID,
							Resource:         organizationID,
							Action:           action,
							ConditionContext: conditionContext,
						},
						[]*policy.Policy{pol},
					)

					assert.True(t, result.IsAllowed())
				})
			}
		})
	}
}

func TestAssetActions_LeaveCoreScope(t *testing.T) {
	t.Parallel()

	organizationID := gid.New(gid.NewTenantID(), 1)
	otherOrganizationID := gid.New(gid.NewTenantID(), 1)
	evaluator := policy.NewEvaluator()
	sameOrganization := policy.ConditionContext{
		Principal: map[string]string{
			"organization_id": organizationID.String(),
		},
		Resource: map[string]string{
			"organization_id": organizationID.String(),
		},
	}
	otherOrganization := policy.ConditionContext{
		Principal: map[string]string{
			"organization_id": organizationID.String(),
		},
		Resource: map[string]string{
			"organization_id": otherOrganizationID.String(),
		},
	}
	coreOnly := policy.NewPolicy(
		"core-only",
		"Core only",
		policy.Allow("core:*").When(policy.Equals("principal.organization_id", "resource.organization_id")),
	)

	assetActions := []string{
		probo.ActionAssetGet,
		probo.ActionAssetList,
		probo.ActionAssetCreate,
		probo.ActionAssetUpdate,
		probo.ActionAssetDelete,
		probo.ActionAssetPublish,
		probo.ActionAssetRefresh,
	}

	t.Run("owner and admin allow asset actions", func(t *testing.T) {
		t.Parallel()

		for _, pol := range []*policy.Policy{probo.OwnerPolicy, probo.AdminPolicy} {
			t.Run(pol.Name, func(t *testing.T) {
				t.Parallel()

				for _, action := range assetActions {
					t.Run(action, func(t *testing.T) {
						t.Parallel()

						result := evaluator.Evaluate(
							policy.AuthorizationRequest{
								Principal:        organizationID,
								Resource:         organizationID,
								Action:           action,
								ConditionContext: sameOrganization,
							},
							[]*policy.Policy{pol},
						)

						assert.True(t, result.IsAllowed())
					})
				}
			})
		}
	})

	t.Run("core wildcard does not authorize assets", func(t *testing.T) {
		t.Parallel()

		for _, action := range assetActions {
			t.Run(action, func(t *testing.T) {
				t.Parallel()

				result := evaluator.Evaluate(
					policy.AuthorizationRequest{
						Principal:        organizationID,
						Resource:         organizationID,
						Action:           action,
						ConditionContext: sameOrganization,
					},
					[]*policy.Policy{coreOnly},
				)

				assert.False(t, result.IsAllowed())
			})
		}

		datum := evaluator.Evaluate(
			policy.AuthorizationRequest{
				Principal:        organizationID,
				Resource:         organizationID,
				Action:           probo.ActionDatumCreate,
				ConditionContext: sameOrganization,
			},
			[]*policy.Policy{coreOnly},
		)
		assert.True(t, datum.IsAllowed())
	})

	t.Run("owner asset access stays in the organization", func(t *testing.T) {
		t.Parallel()

		result := evaluator.Evaluate(
			policy.AuthorizationRequest{
				Principal:        organizationID,
				Resource:         otherOrganizationID,
				Action:           probo.ActionAssetUpdate,
				ConditionContext: otherOrganization,
			},
			[]*policy.Policy{probo.OwnerPolicy},
		)

		assert.False(t, result.IsAllowed())
	})

	t.Run("viewer and auditor keep asset reads", func(t *testing.T) {
		t.Parallel()

		for _, pol := range []*policy.Policy{probo.ViewerPolicy, probo.AuditorPolicy} {
			t.Run(pol.Name, func(t *testing.T) {
				t.Parallel()

				read := evaluator.Evaluate(
					policy.AuthorizationRequest{
						Principal:        organizationID,
						Resource:         organizationID,
						Action:           probo.ActionAssetList,
						ConditionContext: sameOrganization,
					},
					[]*policy.Policy{pol},
				)
				write := evaluator.Evaluate(
					policy.AuthorizationRequest{
						Principal:        organizationID,
						Resource:         organizationID,
						Action:           probo.ActionAssetRefresh,
						ConditionContext: sameOrganization,
					},
					[]*policy.Policy{pol},
				)

				assert.True(t, read.IsAllowed())
				assert.False(t, write.IsAllowed())
			})
		}
	})
}
