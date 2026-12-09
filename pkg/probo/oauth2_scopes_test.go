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
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/iam/oauth2scope"
	"go.probo.inc/probo/pkg/probo"
)

func assetScopeRegistry() *oauth2scope.Registry {
	return oauth2scope.NewRegistry().
		Register(probo.OAuth2ScopeMappings).
		RegisterAlias(probo.LegacyAssetOAuth2ScopeMappings)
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

	t.Run("legacy core asset claims authorize the same v1 actions", func(t *testing.T) {
		t.Parallel()

		cases := []struct {
			scope  coredata.OAuth2Scope
			action string
			allow  bool
		}{
			{scope: "core:asset", action: probo.ActionAssetRefresh, allow: true},
			{scope: "core:asset:*", action: probo.ActionAssetDelete, allow: true},
			{scope: "core:asset:read", action: probo.ActionAssetList, allow: true},
			{scope: "core:asset:read", action: probo.ActionAssetUpdate, allow: false},
			{scope: "core:asset:get", action: probo.ActionAssetGet, allow: true},
			{scope: "core:asset:get", action: probo.ActionAssetList, allow: false},
			{scope: "core:asset:create", action: probo.ActionAssetCreate, allow: true},
			{scope: "core:asset:create", action: probo.ActionAssetDelete, allow: false},
			{scope: "core:asset:refresh", action: probo.ActionAssetRefresh, allow: true},
			{scope: "core:datum:get", action: probo.ActionAssetGet, allow: false},
		}

		for _, tt := range cases {
			t.Run(string(tt.scope)+" "+tt.action, func(t *testing.T) {
				t.Parallel()

				assert.Equal(t, tt.allow, reg.Allows(coredata.OAuth2Scopes{tt.scope}, tt.action))
			})
		}
	})

	t.Run("legacy claims stay off discovery and new requests", func(t *testing.T) {
		t.Parallel()

		assert.NotContains(t, reg.RegisteredScopes(), coredata.OAuth2Scope("core:asset"))
		assert.NotContains(t, reg.RegisteredScopes(), coredata.OAuth2Scope("core:asset:get"))
		assert.Contains(t, reg.RegisteredScopes(), probo.ScopeV1Asset)
		assert.Contains(t, reg.RegisteredScopes(), probo.ScopeV1AssetRead)

		assert.NotContains(t, reg.AllWriteScopes(), coredata.OAuth2Scope("core:asset"))
		assert.Contains(t, reg.AllWriteScopes(), probo.ScopeV1Asset)

		assert.NotContains(t, reg.ScopesForAction(probo.ActionAssetGet), coredata.OAuth2Scope("core:asset:get"))
		assert.Contains(t, reg.ScopesForAction(probo.ActionAssetGet), probo.ScopeV1Asset)
		assert.Contains(t, reg.ScopesForAction(probo.ActionAssetGet), probo.ScopeV1AssetRead)

		err := reg.ValidateScopes(coredata.OAuth2Scopes{"core:asset:get"})
		require.Error(t, err)

		require.NoError(t, reg.ValidateScopes(coredata.OAuth2Scopes{probo.ScopeV1Asset}))
	})
}
