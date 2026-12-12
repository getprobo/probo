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

export function agreementListPath(organizationId: string) {
  return `/organizations/${encodeURIComponent(organizationId)}/governance/agreements`;
}

export function agreementNewPath(organizationId: string) {
  return `${agreementListPath(organizationId)}/new`;
}

export function agreementSigningSecretPath(organizationId: string) {
  return `${agreementListPath(organizationId)}/signing-secret`;
}

export function agreementDetailsPath(organizationId: string, agreementId: string) {
  return `${agreementListPath(organizationId)}/${encodeURIComponent(agreementId)}`;
}

export function agreementAcceptancesPath(organizationId: string, agreementId: string) {
  return `${agreementDetailsPath(organizationId, agreementId)}/acceptances`;
}

export function agreementDocumentPath(organizationId: string, documentId: string) {
  return `/organizations/${encodeURIComponent(organizationId)}/governance/documents/${encodeURIComponent(documentId)}`;
}
