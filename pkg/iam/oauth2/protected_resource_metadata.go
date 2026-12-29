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

package oauth2

import (
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/uri"
)

// MCPProtectedResourceMetadataPath is where the metadata for MCPResource is
// published: the well-known suffix followed by the resource path, as RFC 9728
// section 3.1 derives it. Every challenge the MCP endpoint emits (401, or a
// 403 insufficient_scope) must point here so clients discover the same
// resource as RFC 9728 path-based lookup.
const MCPProtectedResourceMetadataPath = "/.well-known/oauth-protected-resource/api/mcp/v1"

// ProtectedResourceMetadata represents the RFC 9728 protected resource metadata
// document published at /.well-known/oauth-protected-resource.
type ProtectedResourceMetadata struct {
	Resource               uri.URI                `json:"resource"`
	AuthorizationServers   []uri.URI              `json:"authorization_servers"`
	BearerMethodsSupported []string               `json:"bearer_methods_supported"`
	ScopesSupported        []coredata.OAuth2Scope `json:"scopes_supported"`
}

func NewProtectedResourceMetadata(
	resource uri.URI,
	authorizationServer uri.URI,
	writeScopes []coredata.OAuth2Scope,
) *ProtectedResourceMetadata {
	return &ProtectedResourceMetadata{
		Resource:             resource,
		AuthorizationServers: []uri.URI{authorizationServer},
		BearerMethodsSupported: []string{
			"header",
		},
		ScopesSupported: protectedResourceScopes(writeScopes),
	}
}
