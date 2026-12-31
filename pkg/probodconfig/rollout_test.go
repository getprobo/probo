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

package probodconfig_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/crypto/cipher"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/probodconfig"
)

func TestLoadEncryption_RollingReaderPreparation(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	cfg := probodconfig.Config{EncryptionKey: "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="}
	upgraded, err := cfg.LoadEncryption(ctx)
	require.NoError(t, err)

	plain := []byte("oauth")
	original, err := upgraded.Encrypt(ctx, testTenant, plain)
	require.NoError(t, err)
	// Old binaries must still be able to read the first rollout's output.
	got, err := cipher.Decrypt(original, cipher.EncryptionKey{})
	require.NoError(t, err)
	assert.Equal(t, plain, got)

	// During the second rollout, upgraded legacy-config and named-config
	// replicas coexist and must each accept writes from the other.
	prepared := probodconfig.Config{
		Encryption: &probodconfig.EncryptionConfig{
			Keys: map[string]probodconfig.KeyConfig{
				"v1": {Backend: "local", Key: cfg.EncryptionKey},
			},
			WriteKey: "v1",
		},
	}
	ring, err := prepared.LoadEncryption(ctx)
	require.NoError(t, err)
	got, err = ring.Decrypt(ctx, testTenant, original)
	require.NoError(t, err)
	assert.Equal(t, plain, got)
	tagged, err := ring.Encrypt(ctx, testTenant, plain)
	require.NoError(t, err)
	got, err = upgraded.Decrypt(ctx, testTenant, tagged)
	require.NoError(t, err)
	assert.Equal(t, plain, got)

	_, err = upgraded.Decrypt(ctx, gid.NewTenantID(), tagged)
	assert.Error(t, err)
}
