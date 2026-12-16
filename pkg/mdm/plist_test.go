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
	"strings"
	"testing"

	"github.com/micromdm/nanodep/godep"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/crypto/cipher"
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
	assert.Len(t, code, 8)
	assert.True(t, challengeMatches(code, hashCode(code)))
	assert.False(t, challengeMatches("00000000", hashCode(code)))
}

func hashCode(code string) []byte {
	return challengeHash(code)
}
