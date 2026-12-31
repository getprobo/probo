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
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws/arn"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/kms"
	"go.gearno.de/kit/httpclient"
	"go.probo.inc/probo/pkg/crypto/cipher"
)

type (
	EncryptionConfig struct {
		Keys     map[string]KeyConfig `json:"keys"`
		WriteKey string               `json:"write-key"`
	}

	KeyConfig struct {
		Backend string `json:"backend"`
		Key     string `json:"key"`
	}
)

func (e *EncryptionConfig) UnmarshalJSON(data []byte) error {
	type plain EncryptionConfig

	if err := json.Unmarshal(data, (*plain)(e), json.RejectUnknownMembers(true)); err != nil {
		return errors.New("cannot decode encryption config: invalid or unknown field")
	}

	return nil
}

// ValidateEncryption checks both mounted and generated configurations offline.
func (c *Config) ValidateEncryption() error {
	if c.Encryption == nil {
		_, err := c.legacyEncryption()
		return err
	}

	_, err := c.parseKeyring()

	return err
}

func (c *Config) legacyEncryption() (cipher.Backend, error) {
	if c.EncryptionKey == "" {
		return nil, errors.New("PROBOD_ENCRYPTION_KEY or PROBOD_ENCRYPTION_KEYS is required")
	}

	var key cipher.EncryptionKey
	if err := key.UnmarshalText([]byte(c.EncryptionKey)); err != nil {
		return nil, fmt.Errorf("cannot parse PROBOD_ENCRYPTION_KEY: %w", err)
	}

	return key, nil
}

// Validate every descriptor before creating any AWS clients.
func (c *Config) parseKeyring() (map[string]cipher.Backend, error) {
	e := c.Encryption
	if c.EncryptionKey != "" {
		return nil, errors.New("PROBOD_ENCRYPTION_KEY cannot be combined with named encryption settings")
	}

	if len(e.Keys) == 0 {
		return nil, errors.New("PROBOD_ENCRYPTION_KEYS must contain at least one key")
	}

	if _, ok := e.Keys[e.WriteKey]; !ok {
		return nil, errors.New("PROBOD_ENCRYPTION_WRITE_KEY must name a configured key")
	}

	keys := make(map[string]cipher.Backend, len(e.Keys))
	for id, descriptor := range e.Keys {
		if !cipher.ValidKeyID(id) {
			return nil, errors.New("invalid key ID in PROBOD_ENCRYPTION_KEYS")
		}

		switch descriptor.Backend {
		case "local":
			var key cipher.EncryptionKey
			if err := key.UnmarshalText([]byte(descriptor.Key)); err != nil {
				return nil, fmt.Errorf("cannot parse local key in PROBOD_ENCRYPTION_KEYS: %w", err)
			}

			keys[id] = key
		case "aws-kms":
			if descriptor.Key == "" {
				return nil, errors.New("aws-kms key in PROBOD_ENCRYPTION_KEYS is required")
			}
		default:
			return nil, errors.New("backend in PROBOD_ENCRYPTION_KEYS must be local or aws-kms")
		}
	}

	return keys, nil
}

// LoadEncryption loads the configured application encryption backend.
func (c *Config) LoadEncryption(ctx context.Context) (cipher.Backend, error) {
	if c.Encryption == nil {
		return c.legacyEncryption()
	}

	keys, err := c.parseKeyring()
	if err != nil {
		return nil, fmt.Errorf("cannot validate encryption configuration: %w", err)
	}

	e := c.Encryption
	for id, descriptor := range e.Keys {
		if descriptor.Backend != "aws-kms" {
			continue
		}

		remote, err := newKMSBackend(ctx, descriptor.Key)
		if err != nil {
			return nil, fmt.Errorf("cannot configure AWS KMS: %w", err)
		}

		keys[id] = remote
	}

	keyring, err := cipher.NewKeyring(keys, e.WriteKey)
	if err != nil {
		return nil, fmt.Errorf("cannot configure encryption keyring: %w", err)
	}

	return keyring, nil
}

func newKMSBackend(ctx context.Context, keyARN string) (*cipher.KMS, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("cannot initialize AWS KMS: %w", err)
	}

	key, err := arn.Parse(keyARN)
	if err != nil || key.Region == "" {
		return nil, errors.New("cannot determine AWS KMS region from key ARN")
	}

	// Workload credential providers and VPC endpoints can be link-local or private.
	client := httpclient.DefaultPooledClient()
	client.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}

	cfg, err := config.LoadDefaultConfig(
		ctx,
		config.WithRegion(key.Region),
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

	remote := cipher.NewKMS(kmsClient, keyARN)
	if err := remote.Probe(ctx); err != nil {
		return nil, err
	}

	return remote, nil
}
