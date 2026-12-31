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

package coredata

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/crypto/cipher"
	"go.probo.inc/probo/pkg/gid"
)

func TestSlackbotInstallation_CredentialsTenantIsolation(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	ring, err := cipher.NewKeyring(map[string]cipher.Backend{"v1": cipher.EncryptionKey{1}}, "v1")
	require.NoError(t, err)

	want := SlackbotInstallationCredentials{AccessToken: "access", RefreshToken: new("refresh")}
	tenant := gid.NewTenantID()
	scope := NewScope(tenant, gid.Nil)
	installation := NewSlackbotInstallation(scope, gid.New(tenant, OrganizationEntityType))
	access, refresh, err := installation.encryptCredentials(ctx, scope, ring, want)
	require.NoError(t, err)

	for _, tc := range []struct {
		sealed []byte
		want   string
	}{
		{access, want.AccessToken},
		{refresh, *want.RefreshToken},
	} {
		plain, err := ring.Decrypt(ctx, tenant, tc.sealed)
		require.NoError(t, err)
		assert.Equal(t, []byte(tc.want), plain)
	}

	installation.EncryptedAccessToken = access
	installation.EncryptedRefreshToken = refresh
	got, err := installation.DecryptCredentials(ctx, scope, ring)
	require.NoError(t, err)
	assert.Equal(t, want, got)

	nilScope := NewScope(gid.NilTenant, gid.Nil)
	_, err = installation.DecryptCredentials(ctx, nilScope, ring)
	assert.Error(t, err)

	_, _, err = installation.encryptCredentials(ctx, nilScope, ring, want)
	assert.Error(t, err)

	other := gid.NewTenantID()
	foreign := NewSlackbotInstallation(NewScope(other, gid.Nil), gid.New(other, OrganizationEntityType))
	foreign.EncryptedAccessToken = access
	_, err = foreign.DecryptCredentials(ctx, NewScope(other, gid.Nil), ring)
	assert.Error(t, err)
}

func TestSlackbotInstallation_RollingCredentialUpgrade(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	tenant := gid.NewTenantID()
	scope := NewScope(tenant, gid.Nil)
	installation := NewSlackbotInstallation(scope, gid.New(tenant, OrganizationEntityType))
	key := cipher.EncryptionKey{1}
	ring, err := cipher.NewKeyring(map[string]cipher.Backend{"v1": key}, "v1")
	require.NoError(t, err)

	want := SlackbotInstallationCredentials{AccessToken: "opaque-token", RefreshToken: new("refresh")}
	access, refresh, err := installation.encryptCredentials(ctx, scope, key, want)
	require.NoError(t, err)

	plain, err := cipher.Decrypt(access, key)
	require.NoError(t, err)
	assert.Equal(t, []byte(want.AccessToken), plain)

	installation.EncryptedAccessToken = access
	installation.EncryptedRefreshToken = refresh
	got, err := installation.DecryptCredentials(ctx, scope, ring)
	require.NoError(t, err)
	assert.Equal(t, want, got)

	access, refresh, err = installation.encryptCredentials(ctx, scope, ring, got)
	require.NoError(t, err)

	installation.EncryptedAccessToken = access
	installation.EncryptedRefreshToken = refresh
	got, err = installation.DecryptCredentials(ctx, scope, key)
	require.NoError(t, err)
	assert.Equal(t, want, got)
}
