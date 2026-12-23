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

package probodconfig

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"time"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/kms"
	"go.gearno.de/kit/httpclient"
	"go.probo.inc/probo/pkg/crypto/cipher"
)

const (
	EncryptionLocal      = "local"
	EncryptionLocalWrite = "local-write"
	EncryptionKMSWrite   = "kms-write"
	EncryptionKMS        = "kms"
)

var (
	kmsKeyARN  = regexp.MustCompile(`^arn:aws[a-z0-9-]*:kms:([a-z0-9-]+):[0-9]{12}:key/[a-zA-Z0-9-]+$`)
	feedSecret = regexp.MustCompile(`^[a-f0-9]{64}$`)
)

// ValidateEncryption checks both mounted and generated configurations offline.
func (c *Config) ValidateEncryption() error {
	_, _, err := c.parseEncryption()
	return err
}

// parseEncryption returns no local encryption key in KMS-only mode.
func (c *Config) parseEncryption() (*cipher.EncryptionKey, string, error) {
	switch c.EncryptionBackend {
	case "", EncryptionLocal:
		if c.KMSKeyARN != "" {
			return nil, "", errors.New("PROBOD_KMS_KEY_ARN is not allowed in local mode")
		}
	case EncryptionLocalWrite, EncryptionKMSWrite, EncryptionKMS:
		if !kmsKeyARN.MatchString(c.KMSKeyARN) {
			return nil, "", errors.New("PROBOD_KMS_KEY_ARN must be a full AWS KMS key ARN")
		}
	default:
		return nil, "", errors.New("invalid PROBOD_ENCRYPTION_BACKEND: expected local, local-write, kms-write or kms")
	}

	if c.EncryptionBackend == EncryptionKMS {
		if c.EncryptionKey != "" {
			return nil, "", errors.New("PROBOD_ENCRYPTION_KEY is not allowed in kms mode")
		}

		if !feedSecret.MatchString(c.CalendarFeedSecret) {
			return nil, "", errors.New("PROBOD_CALENDAR_FEED_SECRET must be a 64-character lowercase hex secret")
		}

		return nil, c.CalendarFeedSecret, nil
	}

	if c.EncryptionKey == "" {
		return nil, "", errors.New("PROBOD_ENCRYPTION_KEY is required for local and rolling backends")
	}

	var key cipher.EncryptionKey
	if err := key.UnmarshalText([]byte(c.EncryptionKey)); err != nil {
		return nil, "", fmt.Errorf("cannot parse PROBOD_ENCRYPTION_KEY: %w", err)
	}

	// Calendar tokens predate independent signing secrets. Preserve their
	// exact signing key while allowing removal of the legacy AES key.
	sum := sha256.Sum256(append([]byte("audit-program-calendar-feed:"), key[:]...))

	secret := hex.EncodeToString(sum[:])
	if c.CalendarFeedSecret != "" && c.CalendarFeedSecret != secret {
		return nil, "", errors.New("PROBOD_CALENDAR_FEED_SECRET does not match the legacy signing secret")
	}

	return &key, secret, nil
}

// LoadEncryption returns an application backend and a separate calendar signing secret.
func (c *Config) LoadEncryption(ctx context.Context) (cipher.Backend, string, error) {
	key, secret, err := c.parseEncryption()
	if err != nil {
		return nil, "", fmt.Errorf("cannot validate encryption configuration: %w", err)
	}

	if c.EncryptionBackend == "" || c.EncryptionBackend == EncryptionLocal {
		return *key, secret, nil
	}

	remote, err := newKMSBackend(ctx, c.KMSKeyARN)
	if err != nil {
		return nil, "", fmt.Errorf("cannot configure AWS KMS: %w", err)
	}

	if key == nil {
		return remote, secret, nil
	}

	return cipher.NewRolling(*key, remote, c.EncryptionBackend == EncryptionKMSWrite), secret, nil
}

func newKMSBackend(ctx context.Context, arn string) (*cipher.KMS, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("cannot initialize AWS KMS: %w", err)
	}

	// Workload credential providers and VPC endpoints can be link-local or private.
	client := httpclient.DefaultPooledClient()
	client.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}

	cfg, err := config.LoadDefaultConfig(
		ctx,
		config.WithRegion(kmsKeyARN.FindStringSubmatch(arn)[1]),
		config.WithHTTPClient(client),
		config.WithClientLogMode(0),
	)
	if err != nil {
		return nil, errors.New("cannot load AWS configuration")
	}

	kmsClient := kms.NewFromConfig(cfg)
	if endpoint := kmsClient.Options().BaseEndpoint; endpoint != nil {
		u, err := url.Parse(*endpoint)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
			return nil, errors.New("AWS KMS endpoint must use HTTPS")
		}
	}

	remote := cipher.NewKMS(kmsClient, arn)
	probe := []byte("probod startup")

	ciphertext, err := remote.Encrypt(ctx, "startup", probe)
	if err != nil {
		return nil, fmt.Errorf("cannot verify KMS encryption access: %w", err)
	}

	got, err := remote.Decrypt(ctx, "startup", ciphertext)
	if err != nil {
		return nil, fmt.Errorf("cannot verify KMS decryption access: %w", err)
	}

	if !bytes.Equal(got, probe) {
		return nil, errors.New("unexpected KMS startup probe response")
	}

	return remote, nil
}
