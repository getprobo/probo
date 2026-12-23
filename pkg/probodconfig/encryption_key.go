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
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/kms"
	"go.gearno.de/kit/httpclient"
	"go.probo.inc/probo/pkg/crypto/cipher"
)

const (
	kmsPrefix             = "awskms:v1:"
	kmsTimeout            = 30 * time.Second
	kmsMaxCiphertextBytes = 6144
)

var kmsKeyARN = regexp.MustCompile(`^arn:aws[a-z0-9-]*:kms:([a-z0-9-]+):[0-9]{12}:key/[a-zA-Z0-9-]+$`)

type wrappedKey struct {
	arn  string
	blob []byte
}

func parseWrappedKey(value string) (*wrappedKey, error) {
	if !strings.HasPrefix(value, "awskms:") {
		return nil, nil
	}
	payload, ok := strings.CutPrefix(value, kmsPrefix)
	i := strings.LastIndexByte(payload, ':')
	if !ok || i < 0 || !kmsKeyARN.MatchString(payload[:i]) {
		return nil, errors.New("invalid AWS KMS envelope: expected awskms:v1:<key ARN>:<base64 ciphertext>")
	}
	encoded := payload[i+1:]
	blob, err := base64.StdEncoding.Strict().DecodeString(encoded)
	if err != nil || len(blob) == 0 || len(blob) > kmsMaxCiphertextBytes || strings.ContainsAny(encoded, "\r\n") {
		return nil, errors.New("invalid AWS KMS ciphertext")
	}
	return &wrappedKey{arn: payload[:i], blob: blob}, nil
}

// ValidateWrappedKey checks the envelope offline without unwrapping the key in bootstrap.
func (c *Config) ValidateWrappedKey() error {
	_, err := parseWrappedKey(c.EncryptionKey)
	return err
}

func newKMSClient(ctx context.Context, keyARN string) (*kms.Client, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("cannot initialize AWS KMS client: %w", err)
	}
	match := kmsKeyARN.FindStringSubmatch(keyARN)
	if match == nil {
		return nil, errors.New("expected an AWS KMS key ARN")
	}
	// The SDK must reach private KMS endpoints and link-local workload credential providers.
	client := httpclient.DefaultClient()
	client.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(match[1]), config.WithHTTPClient(client))
	if err != nil {
		return nil, errors.New("cannot load AWS configuration for KMS")
	}
	return kms.NewFromConfig(cfg), nil
}

func kmsContext() map[string]string {
	return map[string]string{"purpose": "probod-encryption-key"}
}

// WrapEncryptionKey wraps the raw bytes of an existing base64 application key.
func WrapEncryptionKey(ctx context.Context, value, keyARN string) (string, error) {
	var key cipher.EncryptionKey
	if err := key.UnmarshalText([]byte(value)); err != nil {
		return "", fmt.Errorf("cannot parse existing encryption key: %w", err)
	}
	defer clear(key[:])

	ctx, cancel := context.WithTimeout(ctx, kmsTimeout)
	defer cancel()
	client, err := newKMSClient(ctx, keyARN)
	if err != nil {
		return "", fmt.Errorf("cannot initialize KMS for wrapping: %w", err)
	}
	out, err := client.Encrypt(
		ctx,
		&kms.EncryptInput{
			KeyId:             &keyARN,
			Plaintext:         key[:],
			EncryptionContext: kmsContext(),
		},
	)
	// SDK errors can contain arbitrary response bodies. Do not forward them to logs or spans.
	if err != nil {
		return "", errors.New("cannot wrap encryption key with AWS KMS: check credentials, kms:Encrypt and key availability")
	}
	if aws.ToString(out.KeyId) != keyARN || len(out.CiphertextBlob) == 0 || len(out.CiphertextBlob) > kmsMaxCiphertextBytes {
		return "", errors.New("cannot wrap encryption key: unexpected AWS KMS response")
	}
	return kmsPrefix + keyARN + ":" + base64.StdEncoding.EncodeToString(out.CiphertextBlob), nil
}

// LoadEncryptionKey resolves the configured key once before starting any services.
func (c *Config) LoadEncryptionKey(ctx context.Context) (cipher.EncryptionKey, error) {
	var key cipher.EncryptionKey
	wrapped, err := parseWrappedKey(c.EncryptionKey)
	if err != nil {
		return key, fmt.Errorf("cannot parse wrapped encryption key: %w", err)
	}
	if wrapped == nil {
		if err := key.UnmarshalText([]byte(c.EncryptionKey)); err != nil {
			return key, fmt.Errorf("cannot parse encryption key: %w", err)
		}
		return key, nil
	}

	ctx, cancel := context.WithTimeout(ctx, kmsTimeout)
	defer cancel()
	client, err := newKMSClient(ctx, wrapped.arn)
	if err != nil {
		return key, fmt.Errorf("cannot initialize KMS for unwrapping: %w", err)
	}
	out, err := client.Decrypt(
		ctx,
		&kms.DecryptInput{
			KeyId:             &wrapped.arn,
			CiphertextBlob:    wrapped.blob,
			EncryptionContext: kmsContext(),
		},
	)
	if err != nil {
		return key, errors.New("cannot unwrap encryption key with AWS KMS: check credentials, kms:Decrypt and key availability")
	}
	defer clear(out.Plaintext)
	if aws.ToString(out.KeyId) != wrapped.arn || len(out.Plaintext) != len(key) {
		return key, errors.New("cannot unwrap encryption key: unexpected AWS KMS response")
	}
	copy(key[:], out.Plaintext)
	return key, nil
}
