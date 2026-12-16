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
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/pem"
	"math/big"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/micromdm/nanodep/godep"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/baseurl"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/crypto/cipher"
	"go.probo.inc/probo/pkg/gid"
)

func TestDeviceLockPlistSetsPINAndHasNoUnlock(t *testing.T) {
	t.Parallel()

	command, err := DeviceLockPlist("042813", "Locked by Probo")
	require.NoError(t, err)
	require.NotNil(t, command)

	body := string(command.Raw)
	assert.True(t, strings.HasPrefix(body, "<?xml"))
	assert.Contains(t, body, "DeviceLock")
	assert.Contains(t, body, "042813")
	assert.Contains(t, body, "Locked by Probo")
	assert.NotContains(t, body, "DisableLostMode")
	assert.Equal(t, "DeviceLock", command.Command.RequestType)
}

func TestEraseDevicePlistOmitsPIN(t *testing.T) {
	t.Parallel()

	command, err := EraseDevicePlist()
	require.NoError(t, err)

	body := string(command.Raw)
	assert.True(t, strings.HasPrefix(body, "<?xml"))
	assert.Contains(t, body, "EraseDevice")
	assert.NotContains(t, body, "<key>PIN</key>")
	assert.Equal(t, "EraseDevice", command.Command.RequestType)
}

func TestIsCompanyMac(t *testing.T) {
	t.Parallel()

	assert.True(t, IsCompanyMac(godep.Device{SerialNumber: "C02", DeviceFamily: "Mac"}))
	assert.True(t, IsCompanyMac(godep.Device{SerialNumber: "C02"}))
	assert.False(t, IsCompanyMac(godep.Device{SerialNumber: "F9", DeviceFamily: "iPhone"}))
	assert.False(t, IsCompanyMac(godep.Device{SerialNumber: "F9", DeviceFamily: "iPad"}))
	assert.False(t, IsCompanyMac(godep.Device{SerialNumber: "C02", OpType: "deleted"}))
	assert.False(t, IsCompanyMac(godep.Device{DeviceFamily: "Mac"}))
}

func TestPINRoundTripAndChallengeHash(t *testing.T) {
	t.Parallel()

	var key cipher.EncryptionKey
	for i := range key {
		key[i] = byte(i + 1)
	}

	encrypted, err := encryptString("042813", key)
	require.NoError(t, err)
	assert.NotContains(t, string(encrypted), "042813")

	plain, err := decryptString(encrypted, key)
	require.NoError(t, err)
	assert.Equal(t, "042813", plain)

	code, err := numericCode(8)
	require.NoError(t, err)
	assert.Regexp(t, "^[0-9]{8}$", code)

	mac := hmac.New(sha256.New, key[:])
	_, _ = mac.Write([]byte(code))
	sum := mac.Sum(nil)
	assert.Equal(t, sum, challengeHash(code, key))
	assert.True(t, challengeMatches(code, sum, key))
	assert.False(t, challengeMatches(code+"0", sum, key))
}

func TestCheckinURLKeepsBasePath(t *testing.T) {
	t.Parallel()

	base := baseurl.MustParse("https://host/probo")
	organizationID := gid.New(gid.NewTenantID(), coredata.OrganizationEntityType)
	got, err := CheckinURL(base, organizationID)
	require.NoError(t, err)
	assert.Equal(t, "https://host/probo/mdm/"+organizationID.String(), got)

	parsed, err := OrganizationFromCheckinPath("/mdm/" + organizationID.String())
	require.NoError(t, err)
	assert.Equal(t, organizationID, parsed)

	_, err = OrganizationFromCheckinPath("/mdm/" + organizationID.String() + "/extra")
	assert.Error(t, err)
}

func TestPostgresDSNSSLMode(t *testing.T) {
	t.Parallel()

	cfg := PostgresConfig{
		Addr:     "db:5432",
		Username: "probo",
		Password: "secret",
		Database: "probo",
	}

	dsn, err := postgresDSN(cfg, false, "")
	require.NoError(t, err)

	parsed, err := url.Parse(dsn)
	require.NoError(t, err)
	assert.Equal(t, "disable", parsed.Query().Get("sslmode"))
	assert.Empty(t, parsed.Query().Get("search_path"))

	dsn, err = postgresDSN(cfg, true, "/tmp/ca.pem")
	require.NoError(t, err)

	parsed, err = url.Parse(dsn)
	require.NoError(t, err)
	assert.Equal(t, "verify-ca", parsed.Query().Get("sslmode"))
	assert.Equal(t, "/tmp/ca.pem", parsed.Query().Get("sslrootcert"))
	assert.Equal(t, "nanomdm", parsed.Query().Get("search_path"))
}

func TestValidateCertificatePEM(t *testing.T) {
	t.Parallel()

	expired := certificatePEM(t, time.Now().Add(-2*time.Hour), time.Now().Add(-time.Hour), true)
	require.Error(t, validateCertificatePEM(expired, true))

	leaf := certificatePEM(t, time.Now().Add(-time.Hour), time.Now().Add(time.Hour), false)
	require.Error(t, validateCertificatePEM(leaf, true))
	require.NoError(t, validateCertificatePEM(leaf, false))

	authority := certificatePEM(t, time.Now().Add(-time.Hour), time.Now().Add(time.Hour), true)
	require.NoError(t, validateCertificatePEM(authority, true))
}

func certificatePEM(t *testing.T, notBefore, notAfter time.Time, isCA bool) string {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)

	template := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		NotBefore:             notBefore,
		NotAfter:              notAfter,
		IsCA:                  isCA,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign,
	}

	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	require.NoError(t, err)

	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}
