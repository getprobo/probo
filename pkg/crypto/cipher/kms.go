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
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/kms"
	"golang.org/x/sync/errgroup"
)

const (
	kmsMagic        = "ProboKMS"
	kmsV1           = kmsMagic + "\x01"
	kmsHeaderSize   = len(kmsV1) + 16 + 4
	kmsChunkSize    = 4096
	kmsMaxBlobSize  = 6144
	kmsMaxValueSize = 16 << 20
	kmsConcurrency  = 4
	kmsTimeout      = 30 * time.Second
)

// KMS sends values directly to AWS KMS. No data key is generated or exported.
type KMS struct {
	client *kms.Client
	keyARN string
}

func NewKMS(client *kms.Client, keyARN string) *KMS {
	return &KMS{client: client, keyARN: keyARN}
}

// IsKMS also recognizes unknown versions so a malformed or newer KMS value
// can never trigger a retry with the local key.
func IsKMS(data []byte) bool {
	return bytes.HasPrefix(data, []byte(kmsMagic))
}

// The authenticated header binds every chunk to its version, random message
// ID and total plaintext length. The context is public in CloudTrail.
func kmsContext(purpose string, header []byte, index int) map[string]string {
	return map[string]string{
		"purpose": "probod-data",
		"field":   purpose,
		"header":  hex.EncodeToString(header),
		"chunk":   strconv.Itoa(index),
	}
}

func runChunks(ctx context.Context, count int, fn func(context.Context, int) error) error {
	ctx, cancel := context.WithTimeout(ctx, kmsTimeout)
	defer cancel()

	if count == 1 {
		return fn(ctx, 0)
	}

	group, groupCtx := errgroup.WithContext(ctx)
	group.SetLimit(kmsConcurrency)

	for i := range count {
		if groupCtx.Err() != nil {
			break
		}

		group.Go(
			func() error {
				return fn(groupCtx, i)
			},
		)
	}

	if err := group.Wait(); err != nil {
		return fmt.Errorf("cannot process KMS chunks: %w", err)
	}

	return ctx.Err()
}

func (k *KMS) Encrypt(ctx context.Context, purpose string, data []byte) ([]byte, error) {
	if len(data) > kmsMaxValueSize || purpose == "" {
		return nil, errors.New("invalid KMS plaintext length or purpose")
	}

	header := make([]byte, kmsHeaderSize)
	copy(header, kmsV1)
	rand.Read(header[len(kmsV1) : kmsHeaderSize-4])
	binary.BigEndian.PutUint32(header[kmsHeaderSize-4:], uint32(len(data)))

	// Legacy AES-GCM accepts empty values, while KMS requires at least one
	// byte. The authenticated original length distinguishes this from {0}.
	if len(data) == 0 {
		data = []byte{0}
	}

	blobs := make([][]byte, (len(data)+kmsChunkSize-1)/kmsChunkSize)

	err := runChunks(
		ctx,
		len(blobs),
		func(ctx context.Context, i int) error {
			start := i * kmsChunkSize

			out, err := k.client.Encrypt(
				ctx,
				&kms.EncryptInput{
					KeyId:             &k.keyARN,
					Plaintext:         data[start:min(start+kmsChunkSize, len(data))],
					EncryptionContext: kmsContext(purpose, header, i),
				},
			)
			if err != nil {
				return kmsError(ctx, "Encrypt")
			}

			if aws.ToString(out.KeyId) != k.keyARN || len(out.CiphertextBlob) == 0 || len(out.CiphertextBlob) > kmsMaxBlobSize {
				return errors.New("invalid AWS KMS Encrypt response")
			}

			blobs[i] = out.CiphertextBlob

			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot encrypt value: %w", err)
	}

	sealed := header
	for _, blob := range blobs {
		sealed = binary.BigEndian.AppendUint16(sealed, uint16(len(blob)))
		sealed = append(sealed, blob...)
	}

	return sealed, nil
}

func (k *KMS) Decrypt(ctx context.Context, purpose string, data []byte) ([]byte, error) {
	if len(data) < kmsHeaderSize || !bytes.HasPrefix(data, []byte(kmsV1)) || purpose == "" {
		return nil, errors.New("invalid KMS ciphertext header or purpose")
	}

	header, remaining := data[:kmsHeaderSize], data[kmsHeaderSize:]

	size := binary.BigEndian.Uint32(header[kmsHeaderSize-4:])
	if size > kmsMaxValueSize {
		return nil, errors.New("invalid KMS value size")
	}

	paddedSize := max(1, int(size))

	blobs := make([][]byte, (paddedSize+kmsChunkSize-1)/kmsChunkSize)
	for i := range blobs {
		if len(remaining) < 2 {
			return nil, errors.New("missing KMS ciphertext chunk")
		}

		n := int(binary.BigEndian.Uint16(remaining))
		if n == 0 || n > kmsMaxBlobSize || len(remaining) < n+2 {
			return nil, errors.New("invalid KMS ciphertext chunk length")
		}

		blobs[i], remaining = remaining[2:n+2], remaining[n+2:]
	}

	if len(remaining) != 0 {
		return nil, errors.New("unexpected trailing KMS ciphertext")
	}

	plaintext := make([]byte, paddedSize)

	err := runChunks(
		ctx,
		len(blobs),
		func(ctx context.Context, i int) error {
			out, err := k.client.Decrypt(
				ctx,
				&kms.DecryptInput{
					KeyId:             &k.keyARN,
					CiphertextBlob:    blobs[i],
					EncryptionContext: kmsContext(purpose, header, i),
				},
			)
			if err != nil {
				return kmsError(ctx, "Decrypt")
			}
			defer clear(out.Plaintext)

			start := i * kmsChunkSize
			if aws.ToString(out.KeyId) != k.keyARN || len(out.Plaintext) != min(kmsChunkSize, len(plaintext)-start) {
				return errors.New("invalid AWS KMS Decrypt response")
			}

			copy(plaintext[start:], out.Plaintext)

			return nil
		},
	)
	if err != nil {
		clear(plaintext)
		return nil, fmt.Errorf("cannot decrypt value: %w", err)
	}

	return plaintext[:size], nil
}

// Do not include SDK response bodies in application logs or traces.
func kmsError(ctx context.Context, operation string) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("cannot call KMS %s: %w", operation, err)
	}

	return fmt.Errorf("cannot call KMS %s: check credentials, key access, ciphertext and KMS availability", operation)
}
