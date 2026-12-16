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

package mdm

import (
	"crypto/rand"
	"crypto/subtle"
	"fmt"
	"math/big"
	"strings"

	"go.probo.inc/probo/pkg/crypto/cipher"
	"go.probo.inc/probo/pkg/crypto/hash"
)

func encryptString(value string, key cipher.EncryptionKey) ([]byte, error) {
	if value == "" {
		return nil, nil
	}

	encrypted, err := cipher.Encrypt([]byte(value), key)
	if err != nil {
		return nil, fmt.Errorf("cannot encrypt MDM secret: %w", err)
	}

	return encrypted, nil
}

func decryptString(ciphertext []byte, key cipher.EncryptionKey) (string, error) {
	if len(ciphertext) == 0 {
		return "", nil
	}

	plain, err := cipher.Decrypt(ciphertext, key)
	if err != nil {
		return "", fmt.Errorf("cannot decrypt MDM secret: %w", err)
	}

	return string(plain), nil
}

func numericCode(digits int) (string, error) {
	if digits < 1 || digits > 12 {
		return "", fmt.Errorf("invalid numeric code length")
	}

	limit := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(digits)), nil)

	n, err := rand.Int(rand.Reader, limit)
	if err != nil {
		return "", fmt.Errorf("cannot generate numeric code: %w", err)
	}

	return fmt.Sprintf("%0*d", digits, n.Int64()), nil
}

func challengeHash(code string) []byte {
	return hash.SHA256String(strings.TrimSpace(code))
}

func challengeMatches(code string, stored []byte) bool {
	sum := challengeHash(code)
	if len(stored) != len(sum) {
		return false
	}

	return subtle.ConstantTimeCompare(sum, stored) == 1
}

func validateCertificatePEM(value string) error {
	if !strings.Contains(value, "-----BEGIN CERTIFICATE-----") {
		return fmt.Errorf("certificate must be PEM")
	}

	return nil
}

func validatePrivateKeyPEM(value string) error {
	if !strings.Contains(value, "-----BEGIN ") || !strings.Contains(value, "PRIVATE KEY-----") {
		return fmt.Errorf("private key must be PEM")
	}

	return nil
}
