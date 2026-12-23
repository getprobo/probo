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

	return &KMS{client: client, keyARN: testARN}, stub
}

func TestKMS_DirectEncryption(t *testing.T) {
	t.Parallel()

	for _, size := range []int{0, 1, 4096, 4097, 8192, 1 << 20} {
		t.Run(
			fmt.Sprint(size),
			func(t *testing.T) {
				t.Parallel()
				backend, stub := newTestKMS(t)
				data := bytes.Repeat([]byte("0123456789"), size/10+1)[:size]
				sealed, err := backend.Encrypt(t.Context(), "test", data)
				require.NoError(t, err)
				assert.True(t, IsKMS(sealed))
				plain, err := backend.Decrypt(t.Context(), "test", sealed)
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

func TestKMS_RejectTampering(t *testing.T) {
	t.Parallel()
	backend, _ := newTestKMS(t)
	data := bytes.Repeat([]byte("ab"), 4096)
	sealed, err := backend.Encrypt(t.Context(), "a", data)
	require.NoError(t, err)
	other, err := backend.Encrypt(t.Context(), "a", data)
	require.NoError(t, err)
	_, err = backend.Decrypt(t.Context(), "b", sealed)
	require.Error(t, err)

	spliced := bytes.Clone(sealed)
	copy(spliced[len(sealed)-8:], other[len(other)-8:])
	duplicated := bytes.Clone(sealed)
	copy(duplicated[len(sealed)-8:], sealed[len(sealed)-18:len(sealed)-10])

	for _, invalid := range [][]byte{nil, sealed[:6], sealed[:len(sealed)-10], append(bytes.Clone(sealed), 0), spliced, duplicated} {
		plain, err := backend.Decrypt(t.Context(), "a", invalid)
		require.Error(t, err)
		assert.Nil(t, plain)
	}
}

func TestRolling_MigrateAndRollBack(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	local := EncryptionKey{1, 2, 3}
	remote, stub := newTestKMS(t)
	stage := NewRolling(local, remote, false)
	cutover := NewRolling(local, remote, true)
	plain := []byte("persisted secret")
	old, err := Encrypt(plain, local)
	require.NoError(t, err)

	for _, backend := range []Backend{stage, cutover} {
		got, err := backend.Decrypt(ctx, "test", old)
		require.NoError(t, err)
		assert.Equal(t, plain, got)
	}

	_, err = remote.Decrypt(ctx, "test", old)
	require.Error(t, err)
	current, err := cutover.Encrypt(ctx, "test", plain)
	require.NoError(t, err)
	assert.True(t, IsKMS(current))

	for _, backend := range []Backend{stage, cutover, remote} {
		got, err := backend.Decrypt(ctx, "test", current)
		require.NoError(t, err)
		assert.Equal(t, plain, got)
	}

	restored, err := stage.Encrypt(ctx, "test", plain)
	require.NoError(t, err)
	got, err := Decrypt(restored, local)
	require.NoError(t, err)
	assert.Equal(t, plain, got)

	stub.mu.Lock()
	stub.deny = true
	stub.mu.Unlock()

	got, err = cutover.Encrypt(ctx, "test", plain)
	require.Error(t, err)
	assert.Nil(t, got)
	assert.NotContains(t, err.Error(), "private-value")
	got, err = stage.Decrypt(ctx, "test", current)
	require.Error(t, err)
	assert.Nil(t, got)
	assert.NotContains(t, err.Error(), "private-value")

	canceled, cancel := context.WithCancel(ctx)
	cancel()

	_, err = cutover.Encrypt(canceled, "test", plain)
	assert.ErrorIs(t, err, context.Canceled)
	_, err = cutover.Encrypt(canceled, "test", make([]byte, 4097))
	assert.ErrorIs(t, err, context.Canceled)
}
