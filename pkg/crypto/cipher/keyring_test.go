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

package cipher_test

import (
	"bytes"
	"crypto/aes"
	stdcipher "crypto/cipher"
	"encoding/binary"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/crypto/cipher"
	"go.probo.inc/probo/pkg/gid"
)

var testTenant = gid.TenantID{1}

func TestValidKeyID(t *testing.T) {
	t.Parallel()

	for _, id := range []string{"a", "AZaz09_.-", strings.Repeat("x", 64)} {
		assert.True(t, cipher.ValidKeyID(id), "%q", id)
	}

	for _, id := range []string{"", "a/b", "a:b", "a b", "a\n", "a\x00", "é", strings.Repeat("x", 65)} {
		assert.False(t, cipher.ValidKeyID(id), "%q", id)
	}
}

func TestNewKeyring_InvalidConfiguration(t *testing.T) {
	t.Parallel()

	local := cipher.EncryptionKey{1}

	keys := map[string]cipher.Backend{"one": local}
	for _, tc := range []struct {
		name  string
		keys  map[string]cipher.Backend
		write string
	}{
		{"no keys", nil, "one"},
		{"missing writer", keys, ""},
		{"unknown writer", keys, "two"},
		{"invalid reader id", map[string]cipher.Backend{"one": local, "a:b": local}, "one"},
		{"nil backend", map[string]cipher.Backend{"one": local, "two": nil}, "one"},
		{"nil KMS key", map[string]cipher.Backend{"one": (*cipher.KMS)(nil)}, "one"},
		{"nil local key", map[string]cipher.Backend{"one": (*cipher.EncryptionKey)(nil)}, "one"},
	} {
		t.Run(
			tc.name,
			func(t *testing.T) {
				t.Parallel()

				ring, err := cipher.NewKeyring(tc.keys, tc.write)
				require.Error(t, err)
				assert.Nil(t, ring)
			},
		)
	}
}

func TestKeyring_LocalRotation(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	keys := map[string]cipher.Backend{"key": cipher.EncryptionKey{1}, "key-2": cipher.EncryptionKey{2}}
	before, err := cipher.NewKeyring(keys, "key")
	require.NoError(t, err)
	after, err := cipher.NewKeyring(keys, "key-2")
	require.NoError(t, err)
	clear(keys)
	assert.Equal(t, "key-2", after.WriteKey())

	for _, plain := range [][]byte{{}, []byte("secret")} {
		old, err := before.Encrypt(ctx, testTenant, plain)
		require.NoError(t, err)
		assert.True(t, before.IsCurrent(old))
		assert.False(t, after.IsCurrent(old))
		got, err := after.Decrypt(ctx, testTenant, old)
		require.NoError(t, err)
		assert.True(t, bytes.Equal(plain, got))

		current, err := after.Encrypt(ctx, testTenant, got)
		require.NoError(t, err)
		assert.True(t, after.IsCurrent(current))
		assert.False(t, before.IsCurrent(current))
		got, err = before.Decrypt(ctx, testTenant, current)
		require.NoError(t, err)
		assert.True(t, bytes.Equal(plain, got))
	}
}

func TestKeyring_FixedWidthHeader(t *testing.T) {
	t.Parallel()

	for _, id := range []string{"v", "v1", strings.Repeat("x", 64)} {
		t.Run(
			id,
			func(t *testing.T) {
				t.Parallel()

				local := cipher.EncryptionKey{1}
				ring, err := cipher.NewKeyring(map[string]cipher.Backend{id: local}, id)
				require.NoError(t, err)
				assert.Equal(t, id, ring.WriteKey())

				for _, plain := range [][]byte{{}, []byte("secret")} {
					sealed, err := ring.Encrypt(t.Context(), testTenant, plain)
					require.NoError(t, err)
					require.Len(t, sealed, 78+12+len(plain)+16)

					header := make([]byte, 78)
					copy(header, "ProboKeyring\x02\x01"+id)
					assert.Equal(t, header, sealed[:78])
					assert.True(t, ring.IsCurrent(sealed))

					got, err := ring.Decrypt(t.Context(), testTenant, sealed)
					require.NoError(t, err)
					assert.True(t, bytes.Equal(plain, got))
				}
			},
		)
	}
}

func TestKeyring_AuthenticateLocalHeaderAndTenant(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	local := cipher.EncryptionKey{1}
	keys := map[string]cipher.Backend{"one": local, "two": &local}
	ring, err := cipher.NewKeyring(keys, "one")
	require.NoError(t, err)

	_, err = ring.Encrypt(ctx, gid.NilTenant, []byte("secret"))
	require.Error(t, err)

	sealed, err := ring.Encrypt(ctx, testTenant, []byte("secret"))
	require.NoError(t, err)

	header := make([]byte, 78)
	copy(header, "ProboKeyring\x02\x01one")
	body, ok := bytes.CutPrefix(sealed, header)
	require.True(t, ok)

	block, err := aes.NewCipher(local[:])
	require.NoError(t, err)
	gcm, err := stdcipher.NewGCM(block)
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(body), gcm.NonceSize())
	got, err := gcm.Open(
		nil,
		body[:gcm.NonceSize()],
		body[gcm.NonceSize():],
		append(header, testTenant[:]...),
	)
	require.NoError(t, err)
	assert.Equal(t, []byte("secret"), got)

	_, err = ring.Decrypt(ctx, gid.NewTenantID(), sealed)
	require.Error(t, err)
	_, err = ring.DecryptWithContext(ctx, map[string]string{"team": "T1", "user": "U1"}, sealed)
	require.Error(t, err)
	_, err = cipher.Decrypt(body, local)
	require.Error(t, err)
	legacy, err := cipher.Encrypt([]byte("secret"), local)
	require.NoError(t, err)

	for _, invalid := range [][]byte{
		bytes.Replace(sealed, []byte("one"), []byte("two"), 1),
		append(header, legacy...),
		sealed[:len(sealed)-1],
	} {
		got, err := ring.Decrypt(ctx, testTenant, invalid)
		require.Error(t, err)
		assert.Nil(t, got)
	}
}

func TestKeyring_AuthenticateLocalContext(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	local := cipher.EncryptionKey{1}
	ring, err := cipher.NewKeyring(map[string]cipher.Backend{"one": local, "two": &local}, "one")
	require.NoError(t, err)

	for _, invalid := range []map[string]string{
		nil,
		{},
		{"": "val"},
		{"key": ""},
		{"tenant": testTenant.String()},
		{"purpose": "probod-data"},
		{"header": "00"},
		{"chunk": "0"},
		{"keyring": "00"},
		{"probe": "startup"},
		{"team": "T1", "tenant": testTenant.String()},
	} {
		_, err = ring.EncryptWithContext(ctx, invalid, []byte("url"))
		require.Error(t, err)
		_, err = local.EncryptWithContext(ctx, invalid, []byte("url"))
		require.Error(t, err)
	}

	encCtx := map[string]string{"team": "ab", "user": "c"}
	sealed, err := ring.EncryptWithContext(ctx, encCtx, []byte("https://hooks.example.com/1/tok"))
	require.NoError(t, err)

	header := make([]byte, 78)
	copy(header, "ProboKeyring\x02\x01one")
	body, ok := bytes.CutPrefix(sealed, header)
	require.True(t, ok)

	aad := append(bytes.Clone(header), "context\x00"...)
	aad = binary.BigEndian.AppendUint32(aad, 4)
	aad = append(aad, "team"...)
	aad = binary.BigEndian.AppendUint32(aad, 2)
	aad = append(aad, "ab"...)
	aad = binary.BigEndian.AppendUint32(aad, 4)
	aad = append(aad, "user"...)
	aad = binary.BigEndian.AppendUint32(aad, 1)
	aad = append(aad, "c"...)

	block, err := aes.NewCipher(local[:])
	require.NoError(t, err)
	gcm, err := stdcipher.NewGCM(block)
	require.NoError(t, err)
	got, err := gcm.Open(nil, body[:gcm.NonceSize()], body[gcm.NonceSize():], aad)
	require.NoError(t, err)
	assert.Equal(t, []byte("https://hooks.example.com/1/tok"), got)

	got, err = ring.DecryptWithContext(ctx, encCtx, sealed)
	require.NoError(t, err)
	assert.Equal(t, []byte("https://hooks.example.com/1/tok"), got)

	for _, wrong := range []map[string]string{
		nil,
		{},
		{"team": "", "user": "c"},
		{"team": "ab", "user": ""},
		{"team": "other", "user": "c"},
		{"team": "ab", "user": "other"},
		{"team": "a", "user": "bc"},
		{"team": "c", "user": "ab"},
		{"team": "ab"},
		{"team": "ab", "user": "c", "extra": "1"},
		{"tenant": testTenant.String()},
	} {
		got, err = ring.DecryptWithContext(ctx, wrong, sealed)
		require.Error(t, err)
		assert.Nil(t, got)
	}

	for _, tenant := range []gid.TenantID{testTenant, gid.NewTenantID(), gid.NilTenant} {
		got, err = ring.Decrypt(ctx, tenant, sealed)
		require.Error(t, err)
		assert.Nil(t, got)
	}

	got, err = ring.DecryptWithContext(ctx, encCtx, bytes.Replace(sealed, []byte("one"), []byte("two"), 1))
	require.Error(t, err)
	assert.Nil(t, got)
}

func TestKeyring_LegacyLocalCompatibility(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	local := cipher.EncryptionKey{1}
	plain := []byte("legacy secret")
	sealed, err := local.Encrypt(ctx, testTenant, plain)
	require.NoError(t, err)
	got, err := cipher.Decrypt(sealed, local)
	require.NoError(t, err)
	assert.Equal(t, plain, got)

	keys := map[string]cipher.Backend{"current": local, "v1": cipher.EncryptionKey{2}}
	ring, err := cipher.NewKeyring(keys, "current")
	require.NoError(t, err)
	got, err = ring.Decrypt(ctx, testTenant, sealed)
	require.Error(t, err)
	assert.Nil(t, got)

	keys["v1"] = local
	ring, err = cipher.NewKeyring(keys, "current")
	require.NoError(t, err)
	assert.False(t, ring.IsCurrent(sealed))
	got, err = ring.Decrypt(ctx, testTenant, sealed)
	require.NoError(t, err)
	assert.Equal(t, plain, got)

	encCtx := map[string]string{"team": "T1", "user": "U1"}
	got, err = ring.DecryptWithContext(ctx, encCtx, sealed)
	require.NoError(t, err)
	assert.Equal(t, plain, got)

	for _, reader := range []cipher.Backend{local, ring} {
		_, err = reader.Decrypt(ctx, gid.NilTenant, sealed)
		require.Error(t, err)

		for _, invalid := range []map[string]string{
			nil,
			{},
			{"team": "", "user": "U1"},
			{"team": "T1", "user": ""},
			{"tenant": testTenant.String()},
		} {
			_, err = reader.DecryptWithContext(ctx, invalid, sealed)
			require.Error(t, err)
		}
	}

	named, err := cipher.NewKeyring(keys, "v1")
	require.NoError(t, err)
	current, err := named.Encrypt(ctx, testTenant, plain)
	require.NoError(t, err)
	got, err = local.Decrypt(ctx, testTenant, current)
	require.NoError(t, err)
	assert.Equal(t, plain, got)

	namedContext, err := named.EncryptWithContext(ctx, encCtx, plain)
	require.NoError(t, err)
	got, err = local.DecryptWithContext(ctx, encCtx, namedContext)
	require.NoError(t, err)
	assert.Equal(t, plain, got)

	_, err = local.DecryptWithContext(ctx, map[string]string{"team": "T1", "user": "U2"}, namedContext)
	require.Error(t, err)

	_, err = local.Decrypt(ctx, testTenant, namedContext)
	require.Error(t, err)

	// The single-key reader has no named writer, but still needs a full header.
	for n := len("ProboKeyring"); n <= 78; n++ {
		got, err = local.Decrypt(ctx, testTenant, current[:n])
		require.Error(t, err)
		assert.Nil(t, got)
	}

	_, err = local.Decrypt(ctx, gid.NewTenantID(), current)
	require.Error(t, err)

	// The unreleased previous named format did not authenticate a tenant.
	current[len("ProboKeyring")] = 1
	assert.False(t, named.IsCurrent(current))

	for _, reader := range []cipher.Backend{local, named} {
		_, err = reader.Decrypt(ctx, testTenant, current)
		require.Error(t, err)
	}
}

func TestKeyring_ReleasedAESFormat(t *testing.T) {
	t.Parallel()

	// Fixed AES-256-GCM vector in the released nonce || ciphertext || tag format.
	data, err := hex.DecodeString("000000000000000000000000cea7403d4d606b6e074ec5d3baf39d18d0d1c8a799996bf0265b98b5d48ab919")
	require.NoError(t, err)

	key := cipher.EncryptionKey{}
	ring, err := cipher.NewKeyring(map[string]cipher.Backend{"v1": key}, "v1")
	require.NoError(t, err)
	assert.False(t, ring.IsCurrent(data))
	got, err := ring.Decrypt(t.Context(), testTenant, data)
	require.NoError(t, err)
	assert.Equal(t, make([]byte, 16), got)
}
