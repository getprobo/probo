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
	"context"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/crypto/cipher"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/probodconfig"
)

var testTenant = gid.TenantID{1}

const (
	testARN      = "arn:aws:kms:eu-west-1:123456789012:key/12345678-1234-1234-1234-123456789012"
	testOtherARN = "arn:aws:kms:us-east-2:123456789012:key/12345678-1234-1234-1234-123456789013"
	testKey      = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	testOtherKey = "AQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQE="
)

func TestLoadEncryption_NamedLocalKeys(t *testing.T) {
	t.Parallel()

	var cfg probodconfig.Config

	data := []byte(`{
		"encryption": {
			"keys": {
				"v1": {"backend": "local", "key": "` + testKey + `"},
				"v2": {"backend": "local", "key": "` + testOtherKey + `"}
			},
			"write-key": "v2"
		}
	}`)
	require.NoError(t, json.Unmarshal(data, &cfg))

	backend, err := cfg.LoadEncryption(t.Context())
	require.NoError(t, err)
	assert.IsType(t, &cipher.Keyring{}, backend)

	plaintext := []byte("message")
	original, err := cipher.Encrypt(plaintext, cipher.EncryptionKey{})
	require.NoError(t, err)
	got, err := backend.Decrypt(t.Context(), testTenant, original)
	require.NoError(t, err)
	assert.Equal(t, plaintext, got)

	tagged, err := backend.Encrypt(t.Context(), testTenant, plaintext)
	require.NoError(t, err)
	delete(cfg.Encryption.Keys, "v1")
	backend, err = cfg.LoadEncryption(t.Context())
	require.NoError(t, err)
	got, err = backend.Decrypt(t.Context(), testTenant, tagged)
	require.NoError(t, err)
	assert.Equal(t, plaintext, got)
	_, err = backend.Decrypt(t.Context(), testTenant, original)
	require.Error(t, err)

	cfg.Encryption.Keys["original"] = probodconfig.KeyConfig{Backend: "local", Key: testKey}
	backend, err = cfg.LoadEncryption(t.Context())
	require.NoError(t, err)
	_, err = backend.Decrypt(t.Context(), testTenant, original)
	require.Error(t, err)
}

func TestEncryptionConfig_UnknownFields(t *testing.T) {
	t.Parallel()

	for _, raw := range []string{
		`{"encryption":{"private-field":"private-value"}}`,
		`{"encryption":{"keys":{"v1":{"private-field":"private-value"}}}}`,
		`{"encryption":{"keys":{"v1":{},"v1":{}}}}`,
		`{"encryption-backend":"private-value"}`,
		`{"kms-key-arn":"private-value"}`,
	} {
		var cfg probodconfig.Config

		err := json.Unmarshal([]byte(raw), &cfg)
		require.Error(t, err)
		assert.NotContains(t, err.Error(), "private")
	}
}

func TestValidateEncryption_InvalidConfig(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		change func(*probodconfig.Config)
	}{
		{"mixed", func(c *probodconfig.Config) { c.EncryptionKey = testKey }},
		{"missing keys", func(c *probodconfig.Config) { c.Encryption.Keys = nil }},
		{"blank key id", func(c *probodconfig.Config) { c.Encryption.Keys[" "] = c.Encryption.Keys["v1"] }},
		{"invalid key id", func(c *probodconfig.Config) { c.Encryption.Keys["a/b"] = c.Encryption.Keys["v1"] }},
		{"missing writer", func(c *probodconfig.Config) { c.Encryption.WriteKey = "" }},
		{"unknown writer", func(c *probodconfig.Config) { c.Encryption.WriteKey = "v3" }},
		{"missing backend", func(c *probodconfig.Config) {
			c.Encryption.Keys["v3"] = probodconfig.KeyConfig{Key: testKey}
		}},
		{"unknown backend", func(c *probodconfig.Config) {
			c.Encryption.Keys["v3"] = probodconfig.KeyConfig{Backend: "private", Key: testKey}
		}},
		{"blank key", func(c *probodconfig.Config) {
			c.Encryption.Keys["v3"] = probodconfig.KeyConfig{Backend: "local", Key: " "}
		}},
		{"invalid base64", func(c *probodconfig.Config) {
			c.Encryption.Keys["v3"] = probodconfig.KeyConfig{Backend: "local", Key: "private!"}
		}},
		{"short local key", func(c *probodconfig.Config) {
			c.Encryption.Keys["v3"] = probodconfig.KeyConfig{Backend: "local", Key: "eA=="}
		}},
		{"missing kms key", func(c *probodconfig.Config) {
			c.Encryption.Keys["v3"] = probodconfig.KeyConfig{Backend: "aws-kms"}
		}},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				cfg := probodconfig.Config{
					Encryption: &probodconfig.EncryptionConfig{
						Keys: map[string]probodconfig.KeyConfig{
							"v1": {Backend: "local", Key: testKey},
							"v2": {Backend: "aws-kms", Key: testARN},
						},
						WriteKey: "v2",
					},
				}
				require.NoError(t, cfg.ValidateEncryption())
				tt.change(&cfg)
				err := cfg.ValidateEncryption()
				require.Error(t, err)
				assert.NotContains(t, err.Error(), "private")
				assert.NotContains(t, err.Error(), testKey)
				assert.NotContains(t, err.Error(), testARN)
			},
		)
	}
}

// Resolve credentials and endpoints in a child process so parallel tests do
// not depend on the developer's AWS configuration or change its environment.
func TestLoadEncryption_StartupProbe(t *testing.T) {
	t.Parallel()

	const missingARN = "arn:aws:kms:eu-west-1:123456789012:key/not-found"

	if mode := os.Getenv("PROBO_TEST_KMS_PROBE"); mode != "" {
		reader := testARN

		switch mode {
		case "malformed":
			reader = "not-an-arn"
		case "regionless":
			reader = "arn:aws:kms::123456789012:key/example"
		case "missing":
			reader = missingARN
		}

		cfg := probodconfig.Config{
			Encryption: &probodconfig.EncryptionConfig{
				Keys: map[string]probodconfig.KeyConfig{
					"previous": {Backend: "aws-kms", Key: reader},
					"v2":       {Backend: "aws-kms", Key: testOtherARN},
				},
				WriteKey: "v2",
			},
		}
		require.NoError(t, cfg.ValidateEncryption())

		backend, err := cfg.LoadEncryption(t.Context())
		if mode == "success" {
			require.NoError(t, err)
			assert.IsType(t, &cipher.Keyring{}, backend)
		} else {
			require.Error(t, err)
			assert.Nil(t, backend)
			assert.NotContains(t, err.Error(), "private-response")

			if mode == "malformed" || mode == "regionless" {
				assert.ErrorContains(t, err, "region")
			}
		}

		return
	}

	for _, mode := range []string{"success", "malformed", "regionless", "missing", "denied", "http"} {
		t.Run(
			mode,
			func(t *testing.T) {
				t.Parallel()

				var calls, otherCalls atomic.Int32

				handler := http.HandlerFunc(
					func(w http.ResponseWriter, r *http.Request) {
						var req struct {
							KeyID             string `json:"KeyId"`
							EncryptionContext map[string]string
						}
						if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
							t.Error(err)
							return
						}

						assert.Equal(t, "probod-data", req.EncryptionContext["purpose"])
						assert.Equal(t, "startup", req.EncryptionContext["probe"])
						assert.Equal(t, "0", req.EncryptionContext["chunk"])
						assert.Len(t, req.EncryptionContext["header"], 58)
						assert.Len(t, req.EncryptionContext, 4)

						switch req.KeyID {
						case missingARN:
							calls.Add(1)
							assert.Equal(t, "TrentService.Encrypt", r.Header.Get("X-Amz-Target"))
							http.Error(w, `{"__type":"NotFoundException","message":"private-response"}`, http.StatusBadRequest)

							return
						case testARN:
							calls.Add(1)
						case testOtherARN:
							otherCalls.Add(1)
						default:
							t.Error("unexpected KMS key")
						}

						switch r.Header.Get("X-Amz-Target") {
						case "TrentService.Encrypt":
							_ = json.NewEncoder(w).Encode(map[string]any{"KeyId": req.KeyID, "CiphertextBlob": []byte("probe")})
						case "TrentService.Decrypt":
							if mode == "denied" && req.KeyID == testARN {
								http.Error(w, `{"__type":"AccessDeniedException","message":"private-response"}`, http.StatusBadRequest)
								return
							}

							_ = json.NewEncoder(w).Encode(map[string]any{"KeyId": req.KeyID, "Plaintext": []byte("probod startup")})
						default:
							t.Errorf("unexpected KMS operation: %s", r.Header.Get("X-Amz-Target"))
						}
					},
				)
				dir := t.TempDir()
				ca := filepath.Join(dir, "ca.pem")

				server := httptest.NewUnstartedServer(handler)
				if mode == "http" {
					server.Start()
				} else {
					server.StartTLS()
					cert := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})
					require.NoError(t, os.WriteFile(ca, cert, 0600))
				}

				defer server.Close()

				cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestLoadEncryption_StartupProbe$")
				cmd.Env = []string{
					"PROBO_TEST_KMS_PROBE=" + mode, "SSL_CERT_FILE=" + ca, "GOCOVERDIR=" + dir,
					"AWS_ACCESS_KEY_ID=test", "AWS_SECRET_ACCESS_KEY=test", "AWS_EC2_METADATA_DISABLED=true",
					"AWS_ENDPOINT_URL_KMS=" + server.URL, "AWS_MAX_ATTEMPTS=1", "HOME=" + dir,
				}
				out, err := cmd.CombinedOutput()
				require.NoError(t, err, "%s", out)

				switch mode {
				case "http":
					assert.Zero(t, calls.Load())
					assert.Zero(t, otherCalls.Load())
				case "malformed", "regionless":
					assert.Zero(t, calls.Load())
				case "missing":
					assert.Equal(t, int32(1), calls.Load())
				default:
					assert.Equal(t, int32(2), calls.Load())

					if mode == "success" {
						assert.Equal(t, int32(2), otherCalls.Load())
					}
				}
			},
		)
	}
}

func TestLoadEncryption_LegacyWrites(t *testing.T) {
	t.Parallel()

	cfg := probodconfig.Config{EncryptionKey: testKey}
	backend, err := cfg.LoadEncryption(t.Context())
	require.NoError(t, err)
	assert.Equal(t, cipher.EncryptionKey{}, backend)
	sealed, err := backend.Encrypt(t.Context(), testTenant, []byte("legacy"))
	require.NoError(t, err)
	got, err := cipher.Decrypt(sealed, cipher.EncryptionKey{})
	require.NoError(t, err)
	assert.Equal(t, []byte("legacy"), got)
}

func TestLoadEncryption_CanceledKMSReader(t *testing.T) {
	t.Parallel()

	cfg := probodconfig.Config{
		Encryption: &probodconfig.EncryptionConfig{
			Keys: map[string]probodconfig.KeyConfig{
				"v1": {Backend: "local", Key: testKey},
				"v2": {Backend: "aws-kms", Key: "arn:aws-us-gov:kms:us-gov-west-1:123456789012:key/mrk-1234567890abcdef1234567890abcdef"},
			},
			WriteKey: "v1",
		},
	}
	require.NoError(t, cfg.ValidateEncryption())
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	backend, err := cfg.LoadEncryption(ctx)
	require.ErrorIs(t, err, context.Canceled)
	assert.Nil(t, backend)
}
