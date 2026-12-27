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

const (
	// Document actions
	ActionDocumentGet       = "core:document:get"
	ActionDocumentList      = "core:document:list"
	ActionDocumentCreate    = "core:document:create"
	ActionDocumentUpdate    = "core:document:update"
	ActionDocumentDelete    = "core:document:delete"
	ActionDocumentArchive   = "core:document:archive"
	ActionDocumentUnarchive = "core:document:unarchive"

	// Document comment actions
	ActionDocumentComment        = "core:document:comment"
	ActionDocumentCommentUpdate  = "core:document:comment-update"
	ActionDocumentCommentDelete  = "core:document:comment-delete"
	ActionDocumentCommentResolve = "core:document:comment-resolve"

	// Document suggestion actions
	ActionDocumentSuggest       = "core:document:suggest"
	ActionDocumentSuggestAccept = "core:document:suggest-accept"
	ActionDocumentSuggestReject = "core:document:suggest-reject"

	// DocumentVersion actions
	ActionDocumentVersionGet          = "core:document-version:get"
	ActionDocumentVersionList         = "core:document-version:list"
	ActionDocumentVersionExportPDF    = "core:document-version:export-pdf"
	ActionDocumentVersionSign         = "core:document-version:sign"
	ActionDocumentVersionVoidApproval = "core:document-version:void-approval"
	ActionDocumentVersionApprove      = "core:document-version:approve"
	ActionDocumentVersionReject       = "core:document-version:reject"
	ActionDocumentVersionApprovalList = "core:document-version:approval-list"
	ActionDocumentVersionPublish      = "core:document-version:publish"

	// DocumentRevision actions
	ActionDocumentRevisionGet  = "core:document-revision:get"
	ActionDocumentRevisionList = "core:document-revision:list"

	// EmployeeDocument actions
	ActionEmployeeDocumentGet              = "core:employee-document:get"
	ActionEmployeeDocumentList             = "core:employee-document:list"
	ActionEmployeeDocumentVersionExportPDF = "core:employee-document-version:export-pdf"

	// DocumentVersionSignature actions
	ActionDocumentVersionSignatureRequest = "core:document-version-signature:request"
	ActionDocumentVersionCancelSignature  = "core:document-version-signature:cancel"
	ActionDocumentVersionSignatureGet     = "core:document-version-signature:get"
	ActionDocumentVersionSignatureList    = "core:document-version-signature:list"
)
