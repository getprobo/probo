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
	"go.probo.inc/probo/pkg/coredata"
)

const (
	ScopeV1DocumentRead coredata.OAuth2Scope = "v1:document:read"
	ScopeV1Document     coredata.OAuth2Scope = "v1:document"

	// The following actions are defined in pkg/probo, which imports this
	// package, so they are repeated here. oauth2_scopes_test.go checks that
	// these strings match probo's constants.
	actionElectronicSignatureGet = "core:electronic-signature:get"
	actionFileGet                = "core:file:get"
	actionFileUpload             = "core:file:upload"
)

// OAuth2ScopeMappings maps OAuth2 scopes to document actions.
var OAuth2ScopeMappings = map[coredata.OAuth2Scope][]string{
	ScopeV1DocumentRead: append(
		append([]string{}, readActions...),
		actionElectronicSignatureGet,
		actionFileGet,
	),
	ScopeV1Document: append(
		append(append([]string{}, readActions...), writeActions...),
		actionElectronicSignatureGet,
		actionFileGet,
		actionFileUpload,
	),
}
