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

package document

import (
	"go.probo.inc/probo/pkg/iam"
	"go.probo.inc/probo/pkg/iam/policy"
)

var organizationCondition = policy.Equals("principal.organization_id", "resource.organization_id")

var readActions = []string{
	ActionDocumentGet, ActionDocumentList,
	ActionDocumentComment, ActionDocumentCommentUpdate, ActionDocumentCommentDelete, ActionDocumentCommentResolve,
	ActionDocumentSuggest,
	ActionDocumentVersionGet, ActionDocumentVersionList, ActionDocumentVersionExportPDF,
	ActionDocumentVersionApprovalList,
	ActionDocumentRevisionGet, ActionDocumentRevisionList,
	ActionEmployeeDocumentGet, ActionEmployeeDocumentList, ActionEmployeeDocumentVersionExportPDF,
	ActionDocumentVersionSignatureGet, ActionDocumentVersionSignatureList,
}

var writeActions = []string{
	ActionDocumentCreate, ActionDocumentUpdate, ActionDocumentDelete,
	ActionDocumentArchive, ActionDocumentUnarchive,
	ActionDocumentSuggestAccept, ActionDocumentSuggestReject,
	ActionDocumentVersionSign, ActionDocumentVersionVoidApproval,
	ActionDocumentVersionApprove, ActionDocumentVersionReject, ActionDocumentVersionPublish,
	ActionDocumentVersionSignatureRequest, ActionDocumentVersionCancelSignature,
}

// FullAccessPolicy grants complete document access to organization owners and
// admins. Owner and admin already match core:* on the probo role policy;
// this set keeps document authorization next to the domain after extraction.
var FullAccessPolicy = policy.NewPolicy(
	"document:full-access",
	"Document Full Access",
	policy.Allow(append(append([]string{}, readActions...), writeActions...)...).
		WithSID("document-full-access").
		When(organizationCondition),
).WithDescription("Full document, version, approval, and signature access")

// ViewerPolicy grants read-only document access plus signing and approval to
// organization viewers.
var ViewerPolicy = policy.NewPolicy(
	"document:viewer",
	"Document Viewer",
	policy.Allow(
		ActionDocumentGet, ActionDocumentList, ActionDocumentComment,
		ActionDocumentCommentUpdate, ActionDocumentCommentDelete,
		ActionDocumentCommentResolve, ActionDocumentSuggest,
		ActionDocumentVersionGet, ActionDocumentVersionList,
		ActionDocumentRevisionGet, ActionDocumentRevisionList,
		ActionDocumentVersionSignatureGet, ActionDocumentVersionSignatureList,
		ActionDocumentVersionApprovalList,
	).WithSID("document-read-access").When(organizationCondition),
	policy.Allow(
		ActionDocumentVersionExportPDF, ActionDocumentVersionSign,
	).WithSID("document-signing").When(organizationCondition),
	policy.Allow(
		ActionDocumentVersionApprove, ActionDocumentVersionReject,
	).WithSID("document-approval").When(organizationCondition),
	policy.Allow(
		ActionEmployeeDocumentGet, ActionEmployeeDocumentList,
		ActionEmployeeDocumentVersionExportPDF,
	).WithSID("employee-document-access").When(organizationCondition),
).WithDescription("Read-only document access, signing, and approval for organization viewers")

// AuditorPolicy grants read-only document access and signing to auditors.
var AuditorPolicy = policy.NewPolicy(
	"document:auditor",
	"Document Auditor",
	policy.Allow(
		ActionDocumentGet, ActionDocumentList, ActionDocumentComment,
		ActionDocumentCommentUpdate, ActionDocumentCommentDelete,
		ActionDocumentCommentResolve, ActionDocumentSuggest,
		ActionDocumentVersionGet, ActionDocumentVersionList,
		ActionDocumentRevisionGet, ActionDocumentRevisionList,
		ActionDocumentVersionSignatureGet, ActionDocumentVersionSignatureList,
		ActionDocumentVersionApprovalList,
	).WithSID("document-read-access").When(organizationCondition),
	policy.Allow(
		ActionDocumentVersionExportPDF, ActionDocumentVersionSign,
	).WithSID("document-signing").When(organizationCondition),
	policy.Allow(
		ActionEmployeeDocumentGet, ActionEmployeeDocumentList,
		ActionEmployeeDocumentVersionExportPDF,
	).WithSID("employee-document-access").When(organizationCondition),
).WithDescription("Read-only document access and signing for auditors")

// EmployeePolicy grants employee document access, signing, and approval.
var EmployeePolicy = policy.NewPolicy(
	"document:employee",
	"Document Employee",
	policy.Allow(
		ActionEmployeeDocumentGet, ActionEmployeeDocumentList,
	).WithSID("employee-document-access").When(organizationCondition),
	policy.Allow(
		ActionDocumentVersionSign,
		ActionEmployeeDocumentVersionExportPDF,
	).WithSID("document-version-signing").When(organizationCondition),
	policy.Allow(
		ActionDocumentVersionApprovalList,
		ActionDocumentVersionApprove,
		ActionDocumentVersionReject,
	).WithSID("document-version-approval").When(organizationCondition),
).WithDescription("Employees can view employee documents, sign documents, and approve documents")

// CompliancePortalManagerPolicy grants document visibility management and
// employee signing to compliance portal managers.
var CompliancePortalManagerPolicy = policy.NewPolicy(
	"document:compliance-portal-manager",
	"Document Compliance Portal Manager",
	policy.Allow(
		ActionDocumentGet, ActionDocumentList, ActionDocumentUpdate,
		ActionDocumentVersionGet, ActionDocumentVersionList,
	).WithSID("compliance-portal-document-access").When(organizationCondition),
	policy.Allow(
		ActionEmployeeDocumentGet, ActionEmployeeDocumentList,
		ActionEmployeeDocumentVersionExportPDF,
	).WithSID("employee-document-access").When(organizationCondition),
	policy.Allow(
		ActionDocumentVersionSign,
	).WithSID("document-version-signing").When(organizationCondition),
).WithDescription("Document access for compliance portal managers")

// CompliancePortalAccessManagerPolicy grants read access to documents
// referenced by portal access requests plus employee signing.
//
// Related document reads are intentionally organization-scoped: access requests
// reference documents by ID, and the authorizer has no request-entitlement
// condition yet. Callers still only load the IDs attached to requests they can
// list.
var CompliancePortalAccessManagerPolicy = policy.NewPolicy(
	"document:compliance-portal-access-manager",
	"Document Compliance Portal Access Manager",
	policy.Allow(
		ActionDocumentGet,
		ActionDocumentVersionGet, ActionDocumentVersionList,
	).WithSID("compliance-portal-access-document-read").When(organizationCondition),
	policy.Allow(
		ActionEmployeeDocumentGet, ActionEmployeeDocumentList,
		ActionEmployeeDocumentVersionExportPDF,
	).WithSID("employee-document-access").When(organizationCondition),
	policy.Allow(
		ActionDocumentVersionSign,
	).WithSID("document-version-signing").When(organizationCondition),
).WithDescription("Document read access for compliance portal access managers")

// PolicySet returns the PolicySet for the document service.
func PolicySet() *iam.PolicySet {
	return iam.NewPolicySet().
		AddRolePolicy("OWNER", FullAccessPolicy).
		AddRolePolicy("ADMIN", FullAccessPolicy).
		AddRolePolicy("VIEWER", ViewerPolicy).
		AddRolePolicy("AUDITOR", AuditorPolicy).
		AddRolePolicy("EMPLOYEE", EmployeePolicy).
		AddRolePolicy("COMPLIANCE_PORTAL_MANAGER", CompliancePortalManagerPolicy).
		AddRolePolicy("COMPLIANCE_PORTAL_ACCESS_MANAGER", CompliancePortalAccessManagerPolicy)
}
