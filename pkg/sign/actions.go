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

// Sign service actions.
// Format: sign:<entity>:<action>
const (
	// Agreement actions.
	ActionAgreementGet      = "sign:agreement:get"
	ActionAgreementList     = "sign:agreement:list"
	ActionAgreementCreate   = "sign:agreement:create"
	ActionAgreementUpdate   = "sign:agreement:update"
	ActionAgreementActivate = "sign:agreement:activate"
	ActionAgreementArchive  = "sign:agreement:archive"

	// AgreementAcceptance actions.
	ActionAgreementAcceptanceGet    = "sign:agreement-acceptance:get"
	ActionAgreementAcceptanceList   = "sign:agreement-acceptance:list"
	ActionAgreementAcceptanceRevoke = "sign:agreement-acceptance:revoke"

	// AgreementSubject actions.
	ActionAgreementSubjectGet  = "sign:agreement-subject:get"
	ActionAgreementSubjectList = "sign:agreement-subject:list"

	// OrganizationSigningSecret actions.
	ActionOrganizationSigningSecretGet    = "sign:organization-signing-secret:get"
	ActionOrganizationSigningSecretRotate = "sign:organization-signing-secret:rotate"

	// Request log actions (public API rejection / health metrics).
	ActionRequestLogGet = "sign:request-log:get"
)
