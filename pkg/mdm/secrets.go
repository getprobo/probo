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
	"crypto/ecdsa"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"math/big"
	"strings"
	"time"

	"go.probo.inc/probo/pkg/crypto/cipher"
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

func challengeHash(code string, key cipher.EncryptionKey) []byte {
	mac := hmac.New(sha256.New, key[:])
	_, _ = mac.Write([]byte(strings.TrimSpace(code)))

	return mac.Sum(nil)
}

func challengeMatches(code string, stored []byte, key cipher.EncryptionKey) bool {
	sum := challengeHash(code, key)
	if len(stored) != len(sum) {
		return false
	}

	return subtle.ConstantTimeCompare(sum, stored) == 1
}

func invalidInput(message string) error {
	return fmt.Errorf("%w: %s", ErrInvalidInput, message)
}

func validateCertificatePEM(value string, requireCA bool) error {
	rest := []byte(value)
	found := false
	now := time.Now()

	for len(rest) > 0 {
		var block *pem.Block

		block, rest = pem.Decode(rest)
		if block == nil {
			break
		}

		if block.Type != "CERTIFICATE" {
			continue
		}

		certificate, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return invalidInput("certificate must be PEM")
		}

		if now.After(certificate.NotAfter) {
			return invalidInput("certificate is expired")
		}

		if requireCA && !certificate.IsCA {
			return invalidInput("identity CA must be a certificate authority")
		}

		found = true
	}

	if !found {
		return invalidInput("certificate must be PEM")
	}

	return nil
}

func validatePrivateKeyPEM(value string) error {
	block, _ := pem.Decode([]byte(value))
	if block == nil {
		return invalidInput("private key must be PEM")
	}

	var err error

	switch block.Type {
	case "RSA PRIVATE KEY":
		_, err = x509.ParsePKCS1PrivateKey(block.Bytes)
	case "EC PRIVATE KEY":
		_, err = x509.ParseECPrivateKey(block.Bytes)
	case "PRIVATE KEY":
		_, err = x509.ParsePKCS8PrivateKey(block.Bytes)
	default:
		return invalidInput("private key must be PEM")
	}

	if err != nil {
		return invalidInput("private key must be PEM")
	}

	return nil
}

func validateAPNsPair(certificatePEM, privateKeyPEM string) error {
	pair, err := tls.X509KeyPair([]byte(certificatePEM), []byte(privateKeyPEM))
	if err != nil || len(pair.Certificate) == 0 {
		return invalidInput("APNs certificate and private key do not match")
	}

	leaf, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil {
		return invalidInput("APNs certificate and private key do not match")
	}

	switch publicKey := leaf.PublicKey.(type) {
	case *rsa.PublicKey:
		privateKey, ok := pair.PrivateKey.(*rsa.PrivateKey)
		if !ok || publicKey.N.Cmp(privateKey.N) != 0 {
			return invalidInput("APNs certificate and private key do not match")
		}
	case *ecdsa.PublicKey:
		privateKey, ok := pair.PrivateKey.(*ecdsa.PrivateKey)
		if !ok || publicKey.X.Cmp(privateKey.X) != 0 || publicKey.Y.Cmp(privateKey.Y) != 0 {
			return invalidInput("APNs certificate and private key do not match")
		}
	default:
		return invalidInput("APNs certificate and private key do not match")
	}

	return nil
}
