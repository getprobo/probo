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
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"

	"go.probo.inc/probo/pkg/gid"
)

const (
	keyringMagic      = "ProboKeyring"
	keyringVersion    = 0x02
	keyringAESGCM     = 0x01
	keyringKMS        = 0x02
	keyringIDOffset   = len(keyringMagic) + 2
	keyringIDSize     = 64
	keyringHeaderSize = keyringIDOffset + keyringIDSize
	contextAADPrefix  = "context\x00"
)

var (
	keyIDPattern = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)
	// Only the local v1 entry corresponds to the original single-key format.
	originalLocalHeader = newKeyringHeader("v1", keyringAESGCM)
)

// ValidKeyID reports whether id can appear in a keyring ciphertext header.
func ValidKeyID(id string) bool {
	return len(id) <= keyringIDSize && keyIDPattern.MatchString(id)
}

type (
	// Binary format: [12B magic][1B version][1B algorithm][64B zero-padded key ID][ciphertext].
	// The marker distinguishes named values from the random nonce of legacy AES-GCM.
	keyringHeader [keyringHeaderSize]byte

	// Keyring indexes readers by the entire canonical header. Unknown versions,
	// mismatched algorithms and nonzero padding cannot match a configured key.
	Keyring struct {
		keys   map[keyringHeader]Backend
		writer keyringHeader
	}
)

func newKeyringHeader(id string, algorithm byte) keyringHeader {
	var header keyringHeader
	copy(header[:], keyringMagic)
	header[len(keyringMagic)] = keyringVersion
	header[len(keyringMagic)+1] = algorithm
	copy(header[keyringIDOffset:], id)

	return header
}

// NewKeyring snapshots keys. Every reader must authenticate the complete
// keyring header as well as the expected tenant.
func NewKeyring(keys map[string]Backend, writeKey string) (*Keyring, error) {
	k := &Keyring{keys: make(map[keyringHeader]Backend, len(keys))}
	for id, backend := range keys {
		if !ValidKeyID(id) {
			return nil, errors.New("invalid key ID")
		}

		if backend == nil || backend == (*EncryptionKey)(nil) || backend == (*KMS)(nil) {
			return nil, fmt.Errorf("missing backend for key %q", id)
		}

		var header keyringHeader

		switch key := backend.(type) {
		case EncryptionKey:
			header = newKeyringHeader(id, keyringAESGCM)
		case *EncryptionKey:
			header = newKeyringHeader(id, keyringAESGCM)
			backend = *key
		case *KMS:
			// One KMS client can serve multiple names. Bind a private copy
			// to this specific header, including the logical key ID.
			header = newKeyringHeader(id, keyringKMS)
			remote := *key
			remote.keyring = header
			backend = &remote
		default:
			return nil, fmt.Errorf("unsupported backend for key %q", id)
		}

		k.keys[header] = backend
		if id == writeKey {
			k.writer = header
		}
	}

	if k.keys[k.writer] == nil {
		return nil, errors.New("unknown write key")
	}

	return k, nil
}

// WriteKey returns the ID used for new values.
func (k *Keyring) WriteKey() string {
	return string(bytes.TrimRight(k.writer[keyringIDOffset:], "\x00"))
}

// IsCurrent checks only the header for migration. Decrypt authenticates it.
func (k *Keyring) IsCurrent(data []byte) bool {
	return len(data) > keyringHeaderSize && bytes.HasPrefix(data, k.writer[:])
}

func tenantAAD(header keyringHeader, tenantID gid.TenantID) []byte {
	aad := make([]byte, 0, len(header)+len(tenantID))
	aad = append(aad, header[:]...)
	aad = append(aad, tenantID[:]...)

	return aad
}

func contextAAD(header keyringHeader, encryptionContext map[string]string) []byte {
	aad := make([]byte, 0, len(header)+len(contextAADPrefix))
	aad = append(aad, header[:]...)
	aad = append(aad, contextAADPrefix...)

	for _, key := range slices.Sorted(maps.Keys(encryptionContext)) {
		value := encryptionContext[key]
		aad = binary.BigEndian.AppendUint32(aad, uint32(len(key)))
		aad = append(aad, key...)
		aad = binary.BigEndian.AppendUint32(aad, uint32(len(value)))
		aad = append(aad, value...)
	}

	return aad
}

func (k *Keyring) Encrypt(ctx context.Context, tenantID gid.TenantID, data []byte) ([]byte, error) {
	if !tenantID.IsValid() {
		return nil, errMissingTenant
	}

	backend := k.keys[k.writer]

	var (
		sealed []byte
		err    error
	)
	if local, ok := backend.(EncryptionKey); ok {
		sealed, err = encrypt(data, local, tenantAAD(k.writer, tenantID))
	} else {
		sealed, err = backend.Encrypt(ctx, tenantID, data)
	}

	if err != nil {
		return nil, fmt.Errorf("cannot encrypt keyring value: %w", err)
	}

	return append(k.writer[:], sealed...), nil
}

func (k *Keyring) Decrypt(ctx context.Context, tenantID gid.TenantID, data []byte) ([]byte, error) {
	if !tenantID.IsValid() {
		return nil, errMissingTenant
	}

	if !bytes.HasPrefix(data, []byte(keyringMagic)) {
		local, ok := k.keys[originalLocalHeader].(EncryptionKey)
		if !ok {
			return nil, errors.New("untagged ciphertext requires a local v1 key")
		}

		return Decrypt(data, local)
	}

	if len(data) <= keyringHeaderSize {
		return nil, errors.New("invalid keyring header")
	}

	header := keyringHeader(data)

	backend := k.keys[header]
	if backend == nil {
		return nil, errors.New("unknown keyring key or invalid header")
	}

	sealed := data[keyringHeaderSize:]
	if local, ok := backend.(EncryptionKey); ok {
		return decrypt(sealed, local, tenantAAD(header, tenantID))
	}

	return backend.Decrypt(ctx, tenantID, sealed)
}

func (k *Keyring) EncryptWithContext(ctx context.Context, encryptionContext map[string]string, data []byte) ([]byte, error) {
	if err := validateEncryptionContext(encryptionContext); err != nil {
		return nil, err
	}

	backend := k.keys[k.writer]

	var (
		sealed []byte
		err    error
	)
	if local, ok := backend.(EncryptionKey); ok {
		sealed, err = encrypt(data, local, contextAAD(k.writer, encryptionContext))
	} else {
		sealed, err = backend.EncryptWithContext(ctx, encryptionContext, data)
	}

	if err != nil {
		return nil, fmt.Errorf("cannot encrypt keyring value: %w", err)
	}

	return append(k.writer[:], sealed...), nil
}

func (k *Keyring) DecryptWithContext(ctx context.Context, encryptionContext map[string]string, data []byte) ([]byte, error) {
	if err := validateEncryptionContext(encryptionContext); err != nil {
		return nil, err
	}

	if !bytes.HasPrefix(data, []byte(keyringMagic)) {
		local, ok := k.keys[originalLocalHeader].(EncryptionKey)
		if !ok {
			return nil, errors.New("untagged ciphertext requires a local v1 key")
		}

		return Decrypt(data, local)
	}

	if len(data) <= keyringHeaderSize {
		return nil, errors.New("invalid keyring header")
	}

	header := keyringHeader(data)

	backend := k.keys[header]
	if backend == nil {
		return nil, errors.New("unknown keyring key or invalid header")
	}

	sealed := data[keyringHeaderSize:]
	if local, ok := backend.(EncryptionKey); ok {
		return decrypt(sealed, local, contextAAD(header, encryptionContext))
	}

	return backend.DecryptWithContext(ctx, encryptionContext, sealed)
}
