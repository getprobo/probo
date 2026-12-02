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
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"errors"
)

const (
	// FTR: Amazon Trust Services root SPKI SHA-256 values. ACM rotates the
	// leaf key on renewal, so the pin is the trust anchor.
	amazonRootCA1SPKI              = "fbe3018031f9586bcbf41727e417b7d1c45c2f47f93be372a17b96b50757d5a2"
	amazonRootCA2SPKI              = "7f4296fc5b6a4e3b35d3c369623e364ab1af381d8fa7121533c9d6c633ea2461"
	amazonRootCA3SPKI              = "36abc32656acfc645c61b71613c4bf21c787f5cabbee48348d58597803d7abc9"
	amazonRootCA4SPKI              = "f7ecded5c66047d28ed6466b543c40e0743abe81d109254dcf845d4c2c7853c5"
	starfieldServicesRootG2SPKI    = "2b071c59a0a0ae76b0eadb2bad23bad4580b69c3601b630c2eaf0613afa83f92"
	amazonRSA2048RootEUM1SPKI      = "8d935558e6a3c896330148ffdf6a1ac0a5bfba1ab44545135a3b376c9a1a308d"
	amazonECDSA256RootEUM1SPKI     = "9565907725464be0bff44b1232f85ee862a9a0d99db971ba20344aaf41431d58"
	amazonECDSA384RootEUM1SPKI     = "798fe10957e8c5a0874201caf09d5ef4b2e2412c47bf991949566cb542d3af3f"
	amazonSFG2N2RSA2048RootM1SPKI  = "fbe7a714d604f75590c4bead9b2f0a004f466d3544883488684893d4f1e1b8fc"
	amazonSFG2N2RSA4096RootM1SPKI  = "435b82990dafe6377459b18b5cffe2b4c476a9582812e63417c971eba02ff48f"
	amazonSFG2N2ECDSA256RootM1SPKI = "173af0c653197e9c5a83acfac01507ae1c2db8b4ada0639f3e373d0a74eb33a3"
	amazonSFG2N2ECDSA384RootM1SPKI = "40a5b6e95b5a73ff4a2dcbfdad28e0da27e054fdcd3cb680b586b7283ed53932"
	amazonN2RSA2048RootM1SPKI      = "f0b765718aeb03921d9b15837f99420c35c70b221d42758ef640fac44067679f"
	amazonN2RSA4096RootM1SPKI      = "cafd534990884ccbb15d8255e46e9051a0287a5640ed3725d0202e087468b069"
	amazonN2ECDSA256RootM1SPKI     = "f8e8592e3cf7eaa78e9efd806f2eafea770b9f05a4803354032504dfbd7393b8"
	amazonN2ECDSA384RootM1SPKI     = "f766d2d90ff4cf85cffe91a408c9f862648157a3ccd576be30382eeea3da6c48"
)

var (
	amazonRootSPKIPins = mustSPKIPins(
		amazonRootCA1SPKI,
		amazonRootCA2SPKI,
		amazonRootCA3SPKI,
		amazonRootCA4SPKI,
		starfieldServicesRootG2SPKI,
		amazonRSA2048RootEUM1SPKI,
		amazonECDSA256RootEUM1SPKI,
		amazonECDSA384RootEUM1SPKI,
		amazonSFG2N2RSA2048RootM1SPKI,
		amazonSFG2N2RSA4096RootM1SPKI,
		amazonSFG2N2ECDSA256RootM1SPKI,
		amazonSFG2N2ECDSA384RootM1SPKI,
		amazonN2RSA2048RootM1SPKI,
		amazonN2RSA4096RootM1SPKI,
		amazonN2ECDSA256RootM1SPKI,
		amazonN2ECDSA384RootM1SPKI,
	)

	ErrProboCloudPinMismatch = errors.New("TLS certificate is not a pinned Probo key")
)

func proboCloudTLSConfig() *tls.Config {
	return &tls.Config{
		MinVersion:            tls.VersionTLS12,
		VerifyPeerCertificate: verifyProboCloudSPKI,
	}
}

func verifyProboCloudSPKI(_ [][]byte, verifiedChains [][]*x509.Certificate) error {
	return verifySPKIPins(verifiedChains, amazonRootSPKIPins)
}

func verifySPKIPins(verifiedChains [][]*x509.Certificate, pins [][32]byte) error {
	for _, chain := range verifiedChains {
		for _, cert := range chain {
			if spkiPinned(cert, pins) {
				return nil
			}
		}
	}

	return ErrProboCloudPinMismatch
}

func spkiPinned(cert *x509.Certificate, pins [][32]byte) bool {
	if cert == nil {
		return false
	}

	sum := sha256.Sum256(cert.RawSubjectPublicKeyInfo)
	matched := false

	for _, pin := range pins {
		if subtle.ConstantTimeCompare(sum[:], pin[:]) == 1 {
			matched = true
		}
	}

	return matched
}

func mustSPKIPins(hexes ...string) [][32]byte {
	pins := make([][32]byte, len(hexes))

	for i, raw := range hexes {
		decoded, err := hex.DecodeString(raw)
		if err != nil || len(decoded) != sha256.Size {
			panic("invalid Probo SPKI pin")
		}

		copy(pins[i][:], decoded)
	}

	return pins
}
