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

package itam_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/iam/policy"
	"go.probo.inc/probo/pkg/itam"
)

func TestITAMPolicySet_DeviceOwnerCanListOwnPostures(t *testing.T) {
	t.Parallel()

	tenantID := gid.NewTenantID()
	organizationID := gid.New(tenantID, 1)
	otherOrganizationID := gid.New(gid.NewTenantID(), 1)
	identityID := gid.New(tenantID, 2)
	otherIdentityID := gid.New(tenantID, 3)
	evaluator := policy.NewEvaluator()

	roles := []string{
		"EMPLOYEE",
		"COMPLIANCE_PORTAL_MANAGER",
		"COMPLIANCE_PORTAL_ACCESS_MANAGER",
	}

	for _, role := range roles {
		t.Run(role, func(t *testing.T) {
			t.Parallel()

			policies := itam.ITAMPolicySet().RolePolicies[role]

			t.Run("own device", func(t *testing.T) {
				t.Parallel()

				result := evaluator.Evaluate(
					policy.AuthorizationRequest{
						Principal: identityID,
						Resource:  organizationID,
						Action:    itam.ActionDevicePostureList,
						ConditionContext: policy.ConditionContext{
							Principal: map[string]string{
								"id":              identityID.String(),
								"organization_id": organizationID.String(),
							},
							Resource: map[string]string{
								"organization_id": organizationID.String(),
								"owner_id":        identityID.String(),
							},
						},
					},
					policies,
				)

				assert.True(t, result.IsAllowed())
			})

			t.Run("another owner", func(t *testing.T) {
				t.Parallel()

				result := evaluator.Evaluate(
					policy.AuthorizationRequest{
						Principal: identityID,
						Resource:  organizationID,
						Action:    itam.ActionDevicePostureList,
						ConditionContext: policy.ConditionContext{
							Principal: map[string]string{
								"id":              identityID.String(),
								"organization_id": organizationID.String(),
							},
							Resource: map[string]string{
								"organization_id": organizationID.String(),
								"owner_id":        otherIdentityID.String(),
							},
						},
					},
					policies,
				)

				assert.False(t, result.IsAllowed())
			})

			t.Run("other organization", func(t *testing.T) {
				t.Parallel()

				result := evaluator.Evaluate(
					policy.AuthorizationRequest{
						Principal: identityID,
						Resource:  otherOrganizationID,
						Action:    itam.ActionDevicePostureList,
						ConditionContext: policy.ConditionContext{
							Principal: map[string]string{
								"id":              identityID.String(),
								"organization_id": organizationID.String(),
							},
							Resource: map[string]string{
								"organization_id": otherOrganizationID.String(),
								"owner_id":        identityID.String(),
							},
						},
					},
					policies,
				)

				assert.False(t, result.IsAllowed())
			})
		})
	}
}

func TestITAMPolicySet_CompliancePortalRolesCanListEmployeeDevices(t *testing.T) {
	t.Parallel()

	organizationID := gid.New(gid.NewTenantID(), 1)
	otherOrganizationID := gid.New(gid.NewTenantID(), 1)
	evaluator := policy.NewEvaluator()

	roles := []string{
		"COMPLIANCE_PORTAL_MANAGER",
		"COMPLIANCE_PORTAL_ACCESS_MANAGER",
	}

	for _, role := range roles {
		t.Run(role, func(t *testing.T) {
			t.Parallel()

			policies := itam.ITAMPolicySet().RolePolicies[role]

			t.Run("same organization", func(t *testing.T) {
				t.Parallel()

				result := evaluator.Evaluate(
					policy.AuthorizationRequest{
						Principal: organizationID,
						Resource:  organizationID,
						Action:    itam.ActionEmployeeDeviceList,
						ConditionContext: policy.ConditionContext{
							Principal: map[string]string{
								"organization_id": organizationID.String(),
							},
							Resource: map[string]string{
								"organization_id": organizationID.String(),
							},
						},
					},
					policies,
				)

				assert.True(t, result.IsAllowed())
			})

			t.Run("other organization", func(t *testing.T) {
				t.Parallel()

				result := evaluator.Evaluate(
					policy.AuthorizationRequest{
						Principal: organizationID,
						Resource:  otherOrganizationID,
						Action:    itam.ActionEmployeeDeviceList,
						ConditionContext: policy.ConditionContext{
							Principal: map[string]string{
								"organization_id": organizationID.String(),
							},
							Resource: map[string]string{
								"organization_id": otherOrganizationID.String(),
							},
						},
					},
					policies,
				)

				assert.False(t, result.IsAllowed())
			})
		})
	}
}

func TestITAMPolicySet_DeviceManagerHasFullAccess(t *testing.T) {
	t.Parallel()

	organizationID := gid.New(gid.NewTenantID(), 1)
	otherOrganizationID := gid.New(gid.NewTenantID(), 1)
	evaluator := policy.NewEvaluator()
	policies := itam.ITAMPolicySet().RolePolicies["DEVICE_MANAGER"]

	t.Run("device list is allowed", func(t *testing.T) {
		t.Parallel()

		result := evaluator.Evaluate(
			policy.AuthorizationRequest{
				Principal: organizationID,
				Resource:  organizationID,
				Action:    itam.ActionDeviceList,
				ConditionContext: policy.ConditionContext{
					Principal: map[string]string{
						"organization_id": organizationID.String(),
					},
					Resource: map[string]string{
						"organization_id": organizationID.String(),
					},
				},
			},
			policies,
		)

		assert.True(t, result.IsAllowed())
	})

	t.Run("device create is allowed", func(t *testing.T) {
		t.Parallel()

		result := evaluator.Evaluate(
			policy.AuthorizationRequest{
				Principal: organizationID,
				Resource:  organizationID,
				Action:    itam.ActionDeviceCreate,
				ConditionContext: policy.ConditionContext{
					Principal: map[string]string{
						"organization_id": organizationID.String(),
					},
					Resource: map[string]string{
						"organization_id": organizationID.String(),
					},
				},
			},
			policies,
		)

		assert.True(t, result.IsAllowed())
	})

	t.Run("other organization is denied", func(t *testing.T) {
		t.Parallel()

		result := evaluator.Evaluate(
			policy.AuthorizationRequest{
				Principal: organizationID,
				Resource:  otherOrganizationID,
				Action:    itam.ActionDeviceList,
				ConditionContext: policy.ConditionContext{
					Principal: map[string]string{
						"organization_id": organizationID.String(),
					},
					Resource: map[string]string{
						"organization_id": otherOrganizationID.String(),
					},
				},
			},
			policies,
		)

		assert.False(t, result.IsAllowed())
	})
}
