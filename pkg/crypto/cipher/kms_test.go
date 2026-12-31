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

package cipher

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/kms"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/gid"
)

const testARN = "arn:aws:kms:eu-west-1:123456789012:key/12345678-1234-1234-1234-123456789012"

type (
	kmsRequest struct {
		KeyID             string `json:"KeyId"`
		EncryptionContext map[string]string
		Plaintext         []byte
		CiphertextBlob    []byte
	}
	kmsStub struct {
		t        *testing.T
		mu       sync.Mutex
		records  map[string]kmsRequest
		decrypts int
		deny     bool
	}
)

func (s *kmsStub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req kmsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		// Rejecting one chunk cancels sibling requests, even mid-upload.
		if r.Context().Err() == nil {
			s.t.Errorf("cannot decode KMS request: %v", err)
		}

		return
	}

	assert.Equal(s.t, testARN, req.KeyID)
	assert.Equal(s.t, "probod-data", req.EncryptionContext["purpose"])

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.deny {
		http.Error(w, `{"__type":"AccessDeniedException","message":"private-value"}`, http.StatusBadRequest)
		return
	}

	switch r.Header.Get("X-Amz-Target") {
	case "TrentService.Encrypt":
		assert.NotEmpty(s.t, req.Plaintext)
		assert.LessOrEqual(s.t, len(req.Plaintext), 4096)
		id := fmt.Sprintf("%08d", len(s.records))
		s.records[id] = req
		_ = json.NewEncoder(w).Encode(kmsRequest{KeyID: testARN, CiphertextBlob: []byte(id)})
	case "TrentService.Decrypt":
		s.decrypts++

		stored, ok := s.records[string(req.CiphertextBlob)]
		if !ok || !maps.Equal(stored.EncryptionContext, req.EncryptionContext) {
			http.Error(w, `{"__type":"InvalidCiphertextException"}`, http.StatusBadRequest)
			return
		}

		_ = json.NewEncoder(w).Encode(kmsRequest{KeyID: testARN, Plaintext: stored.Plaintext})
	default:
		s.t.Errorf("unexpected KMS operation %q", r.Header.Get("X-Amz-Target"))
		w.WriteHeader(http.StatusBadRequest)
	}
}

func newTestKMS(t *testing.T) (*KMS, *kmsStub) {
	t.Helper()
	stub := &kmsStub{t: t, records: make(map[string]kmsRequest)}
	server := httptest.NewServer(stub)
	t.Cleanup(server.Close)
	client := kms.New(
		kms.Options{
			Region:           "eu-west-1",
			BaseEndpoint:     &server.URL,
			Credentials:      credentials.NewStaticCredentialsProvider("test", "test", ""),
			RetryMaxAttempts: 1,
		},
	)

	return NewKMS(client, testARN), stub
}

func requireDecryptFailure(t *testing.T, backend Backend, tenantID gid.TenantID, sealed []byte) {
	t.Helper()

	plain, err := backend.Decrypt(t.Context(), tenantID, sealed)
	require.Error(t, err)
	require.Nil(t, plain)
}

func requireDecryptWithContextFailure(t *testing.T, backend Backend, encryptionContext map[string]string, sealed []byte) {
	t.Helper()

	plain, err := backend.DecryptWithContext(t.Context(), encryptionContext, sealed)
	require.Error(t, err)
	require.Nil(t, plain)
}

var kmsTestTenant = gid.TenantID{1}

func TestKMS_DirectEncryption(t *testing.T) {
	t.Parallel()

	for _, size := range []int{0, 1, 4096, 4097, 8192, 1 << 20} {
		t.Run(
			fmt.Sprint(size),
			func(t *testing.T) {
				t.Parallel()
				backend, stub := newTestKMS(t)
				data := bytes.Repeat([]byte("0123456789"), size/10+1)[:size]
				sealed, err := backend.Encrypt(t.Context(), kmsTestTenant, data)
				require.NoError(t, err)
				assert.True(t, bytes.HasPrefix(sealed, []byte(kmsV1)))
				plain, err := backend.Decrypt(t.Context(), kmsTestTenant, sealed)
				require.NoError(t, err)
				assert.Equal(t, data, plain)
				stub.mu.Lock()
				defer stub.mu.Unlock()

				assert.Len(t, stub.records, max(1, (size+4095)/4096))
				assert.Equal(t, len(stub.records), stub.decrypts)

				if size > 0 && size <= 4096 {
					assert.Equal(t, data, stub.records["00000000"].Plaintext)
				}
			},
		)
	}
}

func TestKeyring_TenantBinding(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"local", "kms"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var backend Backend = EncryptionKey{1}
			if name == "kms" {
				backend, _ = newTestKMS(t)
			}

			ring, err := NewKeyring(map[string]Backend{"v1": backend}, "v1")
			require.NoError(t, err)

			tenant := gid.NewTenantID()
			plain := []byte("access token")
			sealed, err := ring.Encrypt(t.Context(), tenant, plain)
			require.NoError(t, err)
			got, err := ring.Decrypt(t.Context(), tenant, sealed)
			require.NoError(t, err)
			assert.Equal(t, plain, got)

			for _, wrong := range []gid.TenantID{gid.NewTenantID(), gid.NilTenant} {
				requireDecryptFailure(t, ring, wrong, sealed)
			}

			requireDecryptWithContextFailure(t, ring, map[string]string{"team": "T1", "user": "U1"}, sealed)

			_, err = ring.Encrypt(t.Context(), gid.NilTenant, plain)
			require.Error(t, err)
		})
	}
}

func TestKeyring_ContextBinding(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"local", "kms"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var (
				backend Backend = EncryptionKey{1}
				stub    *kmsStub
			)

			if name == "kms" {
				backend, stub = newTestKMS(t)
			}

			ring, err := NewKeyring(map[string]Backend{"v1": backend}, "v1")
			require.NoError(t, err)

			encCtx := map[string]string{"team": "ab", "user": "c"}
			plain := []byte("https://hooks.example.com/1/tok")
			sealed, err := ring.EncryptWithContext(t.Context(), encCtx, plain)
			require.NoError(t, err)
			got, err := ring.DecryptWithContext(t.Context(), encCtx, sealed)
			require.NoError(t, err)
			assert.Equal(t, plain, got)

			if stub != nil {
				header := make([]byte, 78)
				copy(header, "ProboKeyring\x02\x02v1")
				body, ok := bytes.CutPrefix(sealed, header)
				require.True(t, ok)

				stub.mu.Lock()
				require.Len(t, stub.records, 1)
				ctxMap := stub.records["00000000"].EncryptionContext
				stub.mu.Unlock()

				assert.Equal(
					t,
					map[string]string{
						"purpose": "probod-data",
						"keyring": hex.EncodeToString(header),
						"header":  hex.EncodeToString(body[:29]),
						"chunk":   "0",
						"team":    "ab",
						"user":    "c",
					},
					ctxMap,
				)
			}

			for _, wrong := range []map[string]string{
				nil,
				{},
				{"team": "", "user": ""},
				{"team": "ab", "user": ""},
				{"team": "", "user": "c"},
				{"team": "T-other", "user": "c"},
				{"team": "ab", "user": "U-other"},
				{"team": "a", "user": "bc"},
				{"team": "c", "user": "ab"},
				{"tenant": kmsTestTenant.String()},
			} {
				requireDecryptWithContextFailure(t, ring, wrong, sealed)
			}

			for _, tenant := range []gid.TenantID{kmsTestTenant, gid.NewTenantID(), gid.NilTenant} {
				requireDecryptFailure(t, ring, tenant, sealed)
			}

			for _, invalid := range []map[string]string{
				nil,
				{},
				{"team": "", "user": ""},
				{"team": "ab", "user": ""},
				{"team": "", "user": "c"},
				{"tenant": kmsTestTenant.String()},
				{"purpose": "probod-data"},
				{"probe": "startup"},
			} {
				_, err = ring.EncryptWithContext(t.Context(), invalid, plain)
				require.Error(t, err)
			}
		})
	}
}

func TestKMS_RejectTampering(t *testing.T) {
	t.Parallel()
	backend, _ := newTestKMS(t)
	data := bytes.Repeat([]byte("ab"), 4096)
	sealed, err := backend.Encrypt(t.Context(), kmsTestTenant, data)
	require.NoError(t, err)
	other, err := backend.Encrypt(t.Context(), kmsTestTenant, data)
	require.NoError(t, err)
	requireDecryptFailure(t, backend, gid.NewTenantID(), sealed)
	requireDecryptWithContextFailure(t, backend, map[string]string{"team": "T1", "user": "U1"}, sealed)

	spliced := bytes.Clone(sealed)
	copy(spliced[len(sealed)-8:], other[len(other)-8:])
	duplicated := bytes.Clone(sealed)
	copy(duplicated[len(sealed)-8:], sealed[len(sealed)-18:len(sealed)-10])

	for _, invalid := range [][]byte{nil, sealed[:6], sealed[:len(sealed)-10], append(bytes.Clone(sealed), 0), spliced, duplicated} {
		requireDecryptFailure(t, backend, kmsTestTenant, invalid)
	}
}

func TestKeyring_MigrateAndRollBack(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	local := EncryptionKey{1, 2, 3}
	remote, stub := newTestKMS(t)
	keys := map[string]Backend{"v1": local, "remote": remote}
	stage, err := NewKeyring(keys, "v1")
	require.NoError(t, err)
	cutover, err := NewKeyring(keys, "remote")
	require.NoError(t, err)
	kmsOnly, err := NewKeyring(map[string]Backend{"remote": remote}, "remote")
	require.NoError(t, err)

	plain := []byte("persisted secret")
	old, err := Encrypt(plain, local)
	require.NoError(t, err)

	for _, ring := range []*Keyring{stage, cutover} {
		assert.False(t, ring.IsCurrent(old))
		got, err := ring.Decrypt(ctx, kmsTestTenant, old)
		require.NoError(t, err)
		assert.Equal(t, plain, got)
	}

	requireDecryptFailure(t, kmsOnly, kmsTestTenant, old)
	current, err := cutover.Encrypt(ctx, kmsTestTenant, plain)
	require.NoError(t, err)
	assert.True(t, cutover.IsCurrent(current))
	assert.False(t, stage.IsCurrent(current))

	for _, backend := range []Backend{stage, cutover, kmsOnly} {
		got, err := backend.Decrypt(ctx, kmsTestTenant, current)
		require.NoError(t, err)
		assert.Equal(t, plain, got)
	}

	restored, err := stage.Encrypt(ctx, kmsTestTenant, plain)
	require.NoError(t, err)
	assert.True(t, stage.IsCurrent(restored))
	got, err := cutover.Decrypt(ctx, kmsTestTenant, restored)
	require.NoError(t, err)
	assert.Equal(t, plain, got)

	encCtx := map[string]string{"team": "T1", "user": "U1"}

	for _, ring := range []*Keyring{stage, cutover} {
		got, err := ring.DecryptWithContext(ctx, encCtx, old)
		require.NoError(t, err)
		assert.Equal(t, plain, got)
	}

	requireDecryptWithContextFailure(t, kmsOnly, encCtx, old)
	currentCtx, err := cutover.EncryptWithContext(ctx, encCtx, plain)
	require.NoError(t, err)
	assert.True(t, cutover.IsCurrent(currentCtx))
	assert.False(t, stage.IsCurrent(currentCtx))

	for _, backend := range []Backend{stage, cutover, kmsOnly} {
		got, err := backend.DecryptWithContext(ctx, encCtx, currentCtx)
		require.NoError(t, err)
		assert.Equal(t, plain, got)
	}

	restoredCtx, err := stage.EncryptWithContext(ctx, encCtx, plain)
	require.NoError(t, err)
	assert.True(t, stage.IsCurrent(restoredCtx))
	got, err = cutover.DecryptWithContext(ctx, encCtx, restoredCtx)
	require.NoError(t, err)
	assert.Equal(t, plain, got)

	stub.mu.Lock()
	stub.deny = true
	stub.mu.Unlock()

	got, err = cutover.Encrypt(ctx, kmsTestTenant, plain)
	require.Error(t, err)
	assert.Nil(t, got)
	assert.NotContains(t, err.Error(), "private-value")
	got, err = stage.Decrypt(ctx, kmsTestTenant, current)
	require.Error(t, err)
	assert.Nil(t, got)
	assert.NotContains(t, err.Error(), "private-value")

	canceled, cancel := context.WithCancel(ctx)
	cancel()

	_, err = cutover.Encrypt(canceled, kmsTestTenant, plain)
	assert.ErrorIs(t, err, context.Canceled)
	_, err = cutover.Encrypt(canceled, kmsTestTenant, make([]byte, 4097))
	assert.ErrorIs(t, err, context.Canceled)
}

func TestKeyring_KMSRotation(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	remote, stub := newTestKMS(t)
	keys := map[string]Backend{"one": remote, "two": remote}
	before, err := NewKeyring(keys, "one")
	require.NoError(t, err)
	after, err := NewKeyring(keys, "two")
	require.NoError(t, err)

	plain := bytes.Repeat([]byte("x"), 4097)
	sealed, err := before.Encrypt(ctx, kmsTestTenant, plain)
	require.NoError(t, err)

	header := make([]byte, 78)
	copy(header, "ProboKeyring\x02\x02one")
	body, ok := bytes.CutPrefix(sealed, header)
	require.True(t, ok)
	require.Len(t, body, 29+2*(2+8))
	assert.Equal(t, "ProboKMS\x01", string(body[:9]))
	assert.Equal(t, uint32(len(plain)), binary.BigEndian.Uint32(body[25:29]))
	assert.Equal(t, uint16(8), binary.BigEndian.Uint16(body[29:31]))
	assert.Equal(t, uint16(8), binary.BigEndian.Uint16(body[39:41]))
	assert.False(t, after.IsCurrent(sealed))
	got, err := after.Decrypt(ctx, kmsTestTenant, sealed)
	require.NoError(t, err)
	assert.Equal(t, plain, got)

	var chunks []string

	stub.mu.Lock()
	for _, req := range stub.records {
		assert.Len(t, req.EncryptionContext, 5)
		assert.Equal(t, kmsTestTenant.String(), req.EncryptionContext["tenant"])
		assert.Equal(t, hex.EncodeToString(header), req.EncryptionContext["keyring"])
		assert.Equal(t, hex.EncodeToString(body[:29]), req.EncryptionContext["header"])
		chunks = append(chunks, req.EncryptionContext["chunk"])
	}

	stub.mu.Unlock()
	assert.ElementsMatch(t, []string{"0", "1"}, chunks)

	current, err := after.Encrypt(ctx, kmsTestTenant, got)
	require.NoError(t, err)
	assert.True(t, after.IsCurrent(current))
	got, err = before.Decrypt(ctx, kmsTestTenant, current)
	require.NoError(t, err)
	assert.Equal(t, plain, got)

	requireDecryptFailure(t, after, gid.NewTenantID(), sealed)
	requireDecryptFailure(t, after, kmsTestTenant, bytes.Replace(sealed, []byte("one"), []byte("two"), 1))
	requireDecryptFailure(t, after, kmsTestTenant, body)
}

func TestKeyring_RejectInvalidTagsWithoutFallback(t *testing.T) {
	t.Parallel()

	backend, stub := newTestKMS(t)
	ring, err := NewKeyring(map[string]Backend{"one": backend}, "one")
	require.NoError(t, err)

	header := make([]byte, 78)
	copy(header, "ProboKeyring\x02\x02one")

	valid, err := ring.Encrypt(t.Context(), kmsTestTenant, []byte("payload"))
	require.NoError(t, err)
	require.True(t, bytes.HasPrefix(valid, header))

	invalid := [][]byte{append([]byte("ProboKeyring:1:one:"), make([]byte, 80)...)}

	for n := len("ProboKeyring"); n <= len(header); n++ {
		invalid = append(invalid, valid[:n])
	}

	for _, index := range []int{12, 13, 14, 15, 17, 77} {
		corrupt := bytes.Clone(valid)
		corrupt[index] ^= 0xff
		invalid = append(invalid, corrupt)
	}

	for _, data := range invalid {
		assert.False(t, ring.IsCurrent(data))
		requireDecryptFailure(t, ring, kmsTestTenant, data)
	}

	assert.Zero(t, stub.decrypts)

	got, err := ring.Decrypt(t.Context(), kmsTestTenant, valid)
	require.NoError(t, err)
	assert.Equal(t, []byte("payload"), got)
	assert.Equal(t, 1, stub.decrypts)
}

func TestKeyring_UntaggedDataNeverUsesRemoteKey(t *testing.T) {
	t.Parallel()

	remote, stub := newTestKMS(t)
	ring, err := NewKeyring(map[string]Backend{"v1": remote}, "v1")
	require.NoError(t, err)
	requireDecryptFailure(t, ring, kmsTestTenant, []byte("untagged"))
	assert.Zero(t, stub.decrypts)
}
