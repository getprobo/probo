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

package probo_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/iam/oauth2scope"
	"go.probo.inc/probo/pkg/probo"
)

func assetScopeRegistry() *oauth2scope.Registry {
	return oauth2scope.NewRegistry().Register(probo.OAuth2ScopeMappings)
}

func TestOAuth2ScopeMappings_AssetTokens(t *testing.T) {
	t.Parallel()

	reg := assetScopeRegistry()

	t.Run("issued v1 asset scope still grants every asset action", func(t *testing.T) {
		t.Parallel()

		token := coredata.OAuth2Scopes{probo.ScopeV1Asset}
		actions := []string{
			probo.ActionAssetGet,
			probo.ActionAssetList,
			probo.ActionAssetCreate,
			probo.ActionAssetUpdate,
			probo.ActionAssetDelete,
			probo.ActionAssetPublish,
			probo.ActionAssetRefresh,
		}

		for _, action := range actions {
			assert.True(t, reg.Allows(token, action), action)
		}
	})

	t.Run("issued v1 asset read scope stays read only", func(t *testing.T) {
		t.Parallel()

		token := coredata.OAuth2Scopes{probo.ScopeV1AssetRead}

		assert.True(t, reg.Allows(token, probo.ActionAssetGet))
		assert.True(t, reg.Allows(token, probo.ActionAssetList))
		assert.False(t, reg.Allows(token, probo.ActionAssetCreate))
		assert.False(t, reg.Allows(token, probo.ActionAssetRefresh))
	})

	t.Run("core asset claims do not authorize v1 actions", func(t *testing.T) {
		t.Parallel()

		claims := []coredata.OAuth2Scope{
			"core:asset",
			"core:asset:*",
			"core:asset:read",
			"core:asset:get",
			"core:asset:list",
			"core:asset:create",
			"core:asset:update",
			"core:asset:delete",
			"core:asset:publish",
			"core:asset:refresh",
		}

		for _, claim := range claims {
			assert.False(t, reg.Allows(coredata.OAuth2Scopes{claim}, probo.ActionAssetGet), claim)
			assert.False(t, reg.Allows(coredata.OAuth2Scopes{claim}, probo.ActionAssetRefresh), claim)
		}
	})
}
