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

package iam_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/iam"
	"go.probo.inc/probo/pkg/iam/policy"
)

func TestIAMPolicySet_AuditLogIsLimitedToOwnersAndAdmins(t *testing.T) {
	t.Parallel()

	organizationID := gid.New(gid.NewTenantID(), coredata.OrganizationEntityType)
	evaluator := policy.NewEvaluator()
	policySet := iam.IAMPolicySet()

	allowedRoles := map[string]bool{
		"OWNER": true,
		"ADMIN": true,
	}

	actions := []string{
		iam.ActionAuditLogEntryGet,
		iam.ActionAuditLogEntryList,
		iam.ActionAuditLogExport,
	}

	for role, rolePolicies := range policySet.RolePolicies {
		// Identity-scoped policies apply to every role, so a grant there
		// would open the audit log too.
		policies := append(
			append([]*policy.Policy{}, rolePolicies...),
			policySet.IdentityScopedPolicies...,
		)

		for _, action := range actions {
			t.Run(role+" "+action, func(t *testing.T) {
				t.Parallel()

				result := evaluator.Evaluate(
					policy.AuthorizationRequest{
						Principal: organizationID,
						Resource:  organizationID,
						Action:    action,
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

				assert.Equal(t, allowedRoles[role], result.IsAllowed())
			})
		}
	}
}
