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

package deviceagent

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	_ "embed"
	"encoding/hex"
	"encoding/pem"
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

//go:embed testdata/amazon-roots.bundle
var amazonRootBundle []byte

//go:embed testdata/retired-console-leaves.bundle
var retiredConsoleLeafBundle []byte

// FTR: Leaf SPKI SHA-256 values pinned before the trust anchor change.
var retiredConsoleLeafSPKIs = []string{
	"bc0eedef1d599ad6a77372303b8cc80b3e849c5142a94e8eaec21e369b07b370",
	"8df5e1fd2cf07827d75ad186510f5bb203b438617640ecbfc0543ef81c029dad",
	"9a3db12073a525ef2c6e907386fbe2f1c73953943215ad9630433ec0f91a7deb",
	"a66f441056d768b8bb8bbf941ea3a4e27ecb898fe1f493e30da2a72412991bc5",
}

func TestVerifySPKIPins(t *testing.T) {
	t.Parallel()

	ca, caCert := mustTestCA(t, "Amazon")
	leaf := mustLeafCert(t, ca, USConsoleHost)
	other := mustLeafCert(t, ca, USConsoleHost)
	pin := sha256.Sum256(leaf.RawSubjectPublicKeyInfo)
	chain := [][]*x509.Certificate{{leaf, caCert}}

	t.Run(
		"pinned leaf in verified chain",
		func(t *testing.T) {
			t.Parallel()

			err := verifySPKIPins(chain, [][32]byte{pin})
			require.NoError(t, err)
		},
	)

	t.Run(
		"unpinned leaf",
		func(t *testing.T) {
			t.Parallel()

			otherPin := sha256.Sum256(other.RawSubjectPublicKeyInfo)
			err := verifySPKIPins(chain, [][32]byte{otherPin})
			require.ErrorIs(t, err, ErrProboCloudPinMismatch)
		},
	)

	t.Run(
		"empty verified chains",
		func(t *testing.T) {
			t.Parallel()

			err := verifyProboCloudSPKI(nil, nil)
			require.ErrorIs(t, err, ErrProboCloudPinMismatch)
		},
	)
}

func TestProboCloudTLSConfig_KeepsChainVerification(t *testing.T) {
	t.Parallel()

	cfg := proboCloudTLSConfig()

	require.NotNil(t, cfg.VerifyPeerCertificate)
	assert.False(t, cfg.InsecureSkipVerify)
	assert.Equal(t, uint16(tls.VersionTLS12), cfg.MinVersion)
}

func TestVerifyProboCloudSPKI_AmazonRoots(t *testing.T) {
	t.Parallel()

	roots := loadAmazonRootCerts(t)
	pinned := spkiPinSet(t, amazonRootSPKIPins)

	require.Len(t, pinned, len(roots))

	ca, _ := mustTestCA(t, "Unrelated")
	leaf := mustLeafCert(t, ca, USConsoleHost)

	for _, root := range roots {
		t.Run(
			root.Subject.CommonName,
			func(t *testing.T) {
				t.Parallel()

				sum := sha256.Sum256(root.RawSubjectPublicKeyInfo)
				_, ok := pinned[sum]
				assert.True(t, ok)

				err := verifyProboCloudSPKI(nil, [][]*x509.Certificate{{leaf, root}})
				require.NoError(t, err)
			},
		)
	}

	t.Run(
		"chain ending at another root",
		func(t *testing.T) {
			t.Parallel()

			otherCA, otherCert := mustTestCA(t, "Other")
			otherLeaf := mustLeafCert(t, otherCA, USConsoleHost)

			err := verifyProboCloudSPKI(nil, [][]*x509.Certificate{{otherLeaf, otherCert}})
			require.ErrorIs(t, err, ErrProboCloudPinMismatch)
		},
	)
}

func TestVerifyProboCloudSPKI_RejectsRetiredLeaves(t *testing.T) {
	t.Parallel()

	leaves := loadPEMCerts(t, retiredConsoleLeafBundle)
	require.Len(t, leaves, len(retiredConsoleLeafSPKIs))

	want := make(map[[32]byte]struct{}, len(retiredConsoleLeafSPKIs))

	for _, raw := range retiredConsoleLeafSPKIs {
		decoded, err := hex.DecodeString(raw)
		require.NoError(t, err)
		require.Len(t, decoded, sha256.Size)

		var pin [32]byte
		copy(pin[:], decoded)
		want[pin] = struct{}{}
	}

	seen := make(map[[32]byte]struct{}, len(leaves))

	for _, leaf := range leaves {
		sum := sha256.Sum256(leaf.RawSubjectPublicKeyInfo)
		_, ok := want[sum]
		require.True(t, ok)

		seen[sum] = struct{}{}
		cert := leaf

		t.Run(
			cert.Subject.CommonName+" "+hex.EncodeToString(sum[:4]),
			func(t *testing.T) {
				t.Parallel()

				err := verifyProboCloudSPKI(nil, [][]*x509.Certificate{{cert}})
				require.ErrorIs(t, err, ErrProboCloudPinMismatch)
			},
		)
	}

	assert.Len(t, seen, len(want))
}

func loadAmazonRootCerts(t *testing.T) []*x509.Certificate {
	t.Helper()

	return loadPEMCerts(t, amazonRootBundle)
}

func loadPEMCerts(t *testing.T, bundle []byte) []*x509.Certificate {
	t.Helper()

	rest := bundle
	certs := make([]*x509.Certificate, 0)

	for len(rest) > 0 {
		var block *pem.Block

		block, rest = pem.Decode(rest)
		if block == nil {
			break
		}

		cert, err := x509.ParseCertificate(block.Bytes)
		require.NoError(t, err)

		certs = append(certs, cert)
	}

	require.NotEmpty(t, certs)

	return certs
}

func spkiPinSet(t *testing.T, pins [][32]byte) map[[32]byte]struct{} {
	t.Helper()

	set := make(map[[32]byte]struct{}, len(pins))

	for _, pin := range pins {
		set[pin] = struct{}{}
	}

	return set
}

type testCA struct {
	cert *x509.Certificate
	key  *ecdsa.PrivateKey
}

func mustTestCA(t *testing.T, org string) (*testCA, *x509.Certificate) {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)

	template := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{Organization: []string{org}, CommonName: org + " Test CA"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(24 * time.Hour),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
	}

	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	require.NoError(t, err)

	cert, err := x509.ParseCertificate(der)
	require.NoError(t, err)

	return &testCA{cert: cert, key: key}, cert
}

func mustLeafCert(t *testing.T, ca *testCA, dnsName string) *x509.Certificate {
	t.Helper()

	leafKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)

	template := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()),
		Subject:      pkix.Name{CommonName: dnsName},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		DNSNames:     []string{dnsName},
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}

	der, err := x509.CreateCertificate(rand.Reader, template, ca.cert, &leafKey.PublicKey, ca.key)
	require.NoError(t, err)

	cert, err := x509.ParseCertificate(der)
	require.NoError(t, err)

	return cert
}
