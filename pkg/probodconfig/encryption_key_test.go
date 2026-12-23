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
	"go.probo.inc/probo/pkg/probodconfig"
)

const testARN = "arn:aws:kms:eu-west-1:123456789012:key/12345678-1234-1234-1234-123456789012"

// Resolve credentials and endpoints in a child process so parallel tests do
// not depend on the developer's AWS configuration or change its environment.
func TestLoadEncryption_StartupProbe(t *testing.T) {
	t.Parallel()

	if mode := os.Getenv("PROBO_TEST_KMS_PROBE"); mode != "" {
		cfg := probodconfig.Config{
			EncryptionBackend:  "kms",
			KMSKeyARN:          testARN,
			CalendarFeedSecret: "47bbb005a2ea75b2632f801ba4641df50c4a64ac349bebdf8984a29ca32733d1",
		}

		backend, feed, err := cfg.LoadEncryption(t.Context())
		if mode == "success" {
			require.NoError(t, err)
			assert.IsType(t, &cipher.KMS{}, backend)
			assert.Equal(t, cfg.CalendarFeedSecret, feed)
		} else {
			require.Error(t, err)
			assert.Nil(t, backend)
			assert.Empty(t, feed)
			assert.NotContains(t, err.Error(), "private-response")
		}

		return
	}

	for _, mode := range []string{"success", "denied", "http"} {
		t.Run(
			mode,
			func(t *testing.T) {
				t.Parallel()

				var calls atomic.Int32

				handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					calls.Add(1)

					switch r.Header.Get("X-Amz-Target") {
					case "TrentService.Encrypt":
						_ = json.NewEncoder(w).Encode(map[string]any{"KeyId": testARN, "CiphertextBlob": []byte("probe")})
					case "TrentService.Decrypt":
						if mode == "denied" {
							http.Error(w, `{"__type":"AccessDeniedException","message":"private-response"}`, http.StatusBadRequest)
							return
						}

						_ = json.NewEncoder(w).Encode(map[string]any{"KeyId": testARN, "Plaintext": []byte("probod startup")})
					default:
						t.Errorf("unexpected KMS operation: %s", r.Header.Get("X-Amz-Target"))
					}
				})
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

				if mode == "http" {
					assert.Zero(t, calls.Load())
				} else {
					assert.Equal(t, int32(2), calls.Load())
				}
			},
		)
	}
}

func TestLoadEncryption_LegacyCalendarSecret(t *testing.T) {
	t.Parallel()

	const (
		key    = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
		secret = "47bbb005a2ea75b2632f801ba4641df50c4a64ac349bebdf8984a29ca32733d1"
	)

	cfg := probodconfig.Config{EncryptionKey: key}
	backend, feed, err := cfg.LoadEncryption(t.Context())
	require.NoError(t, err)
	assert.Equal(t, cipher.EncryptionKey{}, backend)
	assert.Equal(t, secret, feed)

	cfg.EncryptionBackend = "kms-write"
	cfg.KMSKeyARN = testARN
	cfg.CalendarFeedSecret = feed
	require.NoError(t, cfg.ValidateEncryption())
	cfg.EncryptionBackend = "kms"
	require.Error(t, cfg.ValidateEncryption())
	cfg.EncryptionKey = ""
	require.NoError(t, cfg.ValidateEncryption())
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	backend, _, err = cfg.LoadEncryption(ctx)
	require.ErrorIs(t, err, context.Canceled)
	assert.Nil(t, backend)
}
