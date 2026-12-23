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

package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/crypto/cipher"
	"go.probo.inc/probo/pkg/probodconfig"
)

const (
	keyARN     = "arn:aws:kms:eu-west-1:123456789012:key/12345678-1234-1234-1234-123456789012"
	legacyKey  = "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8="
	wrappedKey = "awskms:v1:" + keyARN + ":d3JhcHBlZA=="
)

func TestMain(m *testing.M) {
	if os.Getenv("TEST_PROBOD_BOOTSTRAP") == "1" {
		main()
		return
	}
	os.Exit(m.Run())
}

// Isolate the SDK's credential and endpoint environment without changing parallel tests.
func kmsCommand(t *testing.T, endpoint, value string, args ...string) *exec.Cmd {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), os.Args[0], args...)
	cmd.Env = []string{
		"AWS_ENDPOINT_URL_KMS=" + endpoint,
		"AWS_ACCESS_KEY_ID=test",
		"AWS_SECRET_ACCESS_KEY=test",
		"AWS_EC2_METADATA_DISABLED=true",
		"AWS_MAX_ATTEMPTS=1",
		"GOCOVERDIR=" + t.TempDir(),
		"PROBOD_ENCRYPTION_KEY=" + value,
	}
	if args[0] == "-wrap-encryption-key" {
		cmd.Env = append(cmd.Env, "TEST_PROBOD_BOOTSTRAP=1")
	} else {
		cmd.Env = append(cmd.Env, "TEST_LOAD_KEY=1")
	}
	return cmd
}

func TestWrapEncryptionKey_Migration(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				var req struct {
					KeyID             string `json:"KeyId"`
					EncryptionContext map[string]string
					Plaintext         string
					CiphertextBlob    string
				}
				assert.NoError(t, json.NewDecoder(r.Body).Decode(&req))
				assert.Equal(t, keyARN, req.KeyID)
				assert.Equal(t, map[string]string{"purpose": "probod-encryption-key"}, req.EncryptionContext)
				assert.Contains(t, r.Header.Get("Authorization"), "/eu-west-1/kms/")
				switch r.Header.Get("X-Amz-Target") {
				case "TrentService.Encrypt":
					assert.Equal(t, legacyKey, req.Plaintext)
					fmt.Fprintf(w, `{"KeyId":%q,"CiphertextBlob":"d3JhcHBlZA=="}`, keyARN)
				case "TrentService.Decrypt":
					assert.Equal(t, "d3JhcHBlZA==", req.CiphertextBlob)
					fmt.Fprintf(w, `{"KeyId":%q,"Plaintext":%q}`, keyARN, legacyKey)
				default:
					t.Errorf("unexpected KMS call: %s", r.Header.Get("X-Amz-Target"))
					w.WriteHeader(http.StatusBadRequest)
				}
			},
		),
	)
	defer server.Close()

	cmd := kmsCommand(t, server.URL, legacyKey, "-wrap-encryption-key", keyARN)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	output, err := cmd.Output()
	require.NoError(t, err, stderr.String())
	assert.NotContains(t, stderr.String(), legacyKey)
	require.Equal(t, wrappedKey+"\n", string(output))
	assert.EqualValues(t, 1, calls.Load())

	cmd = kmsCommand(t, server.URL, strings.TrimSpace(string(output)), "-test.run=^TestLoadEncryptionKey$")
	output, err = cmd.CombinedOutput()
	require.NoError(t, err, string(output))
	assert.EqualValues(t, 2, calls.Load())

	readOnly, err := os.Open(os.DevNull)
	require.NoError(t, err)
	defer readOnly.Close()
	cmd = kmsCommand(t, server.URL, legacyKey, "-wrap-encryption-key", keyARN)
	cmd.Stdout = readOnly
	stderr.Reset()
	cmd.Stderr = &stderr
	require.Error(t, cmd.Run())
	assert.Contains(t, stderr.String(), "cannot write wrapped encryption key")
}

func TestLoadEncryptionKey(t *testing.T) {
	t.Parallel()
	legacy := probodconfig.Config{EncryptionKey: legacyKey}
	before, err := legacy.LoadEncryptionKey(t.Context())
	require.NoError(t, err)
	assert.Equal(t, legacyKey, base64.StdEncoding.EncodeToString(before[:]))
	if os.Getenv("TEST_LOAD_KEY") != "1" {
		return
	}
	require.NotEmpty(t, os.Getenv("AWS_ENDPOINT_URL_KMS"))
	message := []byte("existing value")
	oldCiphertext, err := cipher.Encrypt(message, before)
	require.NoError(t, err)

	cfg := probodconfig.Config{EncryptionKey: os.Getenv("PROBOD_ENCRYPTION_KEY")}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err = cfg.LoadEncryptionKey(ctx)
	require.ErrorIs(t, err, context.Canceled)

	after, err := cfg.LoadEncryptionKey(t.Context())
	if os.Getenv("TEST_KMS_FAILURE") == "1" {
		require.Error(t, err)
		assert.NotContains(t, err.Error(), legacyKey)
		assert.NotContains(t, err.Error(), wrappedKey)
		assert.Zero(t, after)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, wrappedKey, cfg.EncryptionKey)
	plaintext, err := cipher.Decrypt(oldCiphertext, after)
	require.NoError(t, err)
	assert.Equal(t, message, plaintext)
	newCiphertext, err := cipher.Encrypt(message, after)
	require.NoError(t, err)
	plaintext, err = cipher.Decrypt(newCiphertext, before)
	require.NoError(t, err)
	assert.Equal(t, message, plaintext)
}

func TestWrapEncryptionKey_InvalidInput(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				t.Error("invalid input must not reach KMS")
				w.WriteHeader(http.StatusBadRequest)
			},
		),
	)
	defer server.Close()
	for _, value := range []string{"", "invalid!", "AQ==", wrappedKey} {
		cmd := kmsCommand(t, server.URL, value, "-wrap-encryption-key", keyARN)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		output, err := cmd.Output()
		require.Error(t, err)
		assert.Empty(t, output)
		assert.Contains(t, stderr.String(), "cannot parse existing encryption key")
		if value != "" {
			assert.NotContains(t, stderr.String(), value)
		}
	}
}

func TestWrapEncryptionKey_FailClosed(t *testing.T) {
	t.Parallel()

	for name, response := range map[string]string{
		"denied":         `{"__type":"AccessDeniedException","message":"` + legacyKey + `"}`,
		"unavailable":    `{"__type":"KMSInternalException","message":"` + wrappedKey + `"}`,
		"empty result":   `{}`,
		"invalid length": `{"KeyId":"` + keyARN + `","Plaintext":"AQ==","CiphertextBlob":""}`,
		"wrong key":      `{"KeyId":"wrong","Plaintext":"` + legacyKey + `","CiphertextBlob":"AQ=="}`,
	} {
		t.Run(
			name,
			func(t *testing.T) {
				t.Parallel()
				server := httptest.NewServer(
					http.HandlerFunc(
						func(w http.ResponseWriter, r *http.Request) {
							switch name {
							case "denied":
								w.WriteHeader(http.StatusBadRequest)
							case "unavailable":
								w.WriteHeader(http.StatusServiceUnavailable)
							}
							fmt.Fprint(w, response)
						},
					),
				)
				defer server.Close()

				cmd := kmsCommand(t, server.URL, legacyKey, "-wrap-encryption-key", keyARN)
				var stderr bytes.Buffer
				cmd.Stderr = &stderr
				output, err := cmd.Output()
				require.Error(t, err)
				assert.Empty(t, output)
				assert.NotContains(t, stderr.String(), legacyKey)
				assert.NotContains(t, stderr.String(), wrappedKey)

				cmd = kmsCommand(t, server.URL, wrappedKey, "-test.run=^TestLoadEncryptionKey$")
				cmd.Env = append(cmd.Env, "TEST_KMS_FAILURE=1")
				output, err = cmd.CombinedOutput()
				require.NoError(t, err, string(output))
			},
		)
	}
}
