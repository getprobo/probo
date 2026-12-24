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

package sign

import (
	"go.probo.inc/probo/pkg/iam"
	"go.probo.inc/probo/pkg/iam/policy"
)

var organizationCondition = policy.Equals("principal.organization_id", "resource.organization_id")

// FullAccessPolicy grants complete Sign / Agreement access to owners and admins.
var FullAccessPolicy = policy.NewPolicy(
	"sign:full-access",
	"Sign Full Access",
	policy.Allow(
		ActionAgreementGet, ActionAgreementList, ActionAgreementCreate,
		ActionAgreementUpdate, ActionAgreementActivate, ActionAgreementArchive,
		ActionAgreementAcceptanceGet, ActionAgreementAcceptanceList,
		ActionAgreementAcceptanceRevoke,
		ActionAgreementSubjectGet, ActionAgreementSubjectList,
		ActionOrganizationSigningSecretGet, ActionOrganizationSigningSecretRotate,
		ActionRequestLogGet,
	).WithSID("sign-full-access").When(organizationCondition),
).WithDescription("Full Sign access including agreement management and signing secrets")

// ReadAccessPolicy grants read-only Sign / Agreement access to viewers and auditors.
var ReadAccessPolicy = policy.NewPolicy(
	"sign:read-access",
	"Sign Read Access",
	policy.Allow(
		ActionAgreementGet, ActionAgreementList,
		ActionAgreementAcceptanceGet, ActionAgreementAcceptanceList,
		ActionAgreementSubjectGet, ActionAgreementSubjectList,
		ActionOrganizationSigningSecretGet,
		ActionRequestLogGet,
	).WithSID("sign-read-access").When(organizationCondition),
).WithDescription("Read-only Sign access")

// PolicySet returns the PolicySet for the Sign service. It is owned by this
// package and registered into the authorizer at composition time so Sign
// authorization rules live alongside the Sign domain logic instead of in the
// core probo policy set.
func PolicySet() *iam.PolicySet {
	return iam.NewPolicySet().
		AddRolePolicy("OWNER", FullAccessPolicy).
		AddRolePolicy("ADMIN", FullAccessPolicy).
		AddRolePolicy("VIEWER", ReadAccessPolicy).
		AddRolePolicy("AUDITOR", ReadAccessPolicy)
}
