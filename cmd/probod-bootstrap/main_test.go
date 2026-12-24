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

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const legacyConfig = `probod:
  encryption-key: AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=
`

func TestRunEncryption_ExportCalendarSecret(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	configPath := filepath.Join(dir, "probod.yml")
	secretPath := filepath.Join(dir, "secret")

	require.NoError(t, os.WriteFile(configPath, []byte(legacyConfig), 0600))
	args := []string{"export-calendar-secret", "-cfg-file", configPath, "-out", secretPath}

	var output bytes.Buffer
	require.NoError(t, runEncryption(t.Context(), args, &output))
	assert.Empty(t, output.String())

	data, err := os.ReadFile(secretPath)
	require.NoError(t, err)
	assert.Equal(t, "47bbb005a2ea75b2632f801ba4641df50c4a64ac349bebdf8984a29ca32733d1", string(data))

	info, err := os.Stat(secretPath)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0600), info.Mode().Perm())
	require.ErrorIs(t, runEncryption(t.Context(), args, &output), os.ErrExist)
}

func TestRunEncryption_RejectUnsafeInvocation(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "cfg")
	require.NoError(t, os.WriteFile(path, []byte(legacyConfig), 0600))

	var output bytes.Buffer
	for _, args := range [][]string{
		nil,
		{"unknown", "-cfg-file", path},
		{"migrate"},
		{"migrate", "-cfg-file", path},
		{"verify", "-cfg-file", path, "-out", path},
		{"export-calendar-secret", "-cfg-file", path},
	} {
		err := runEncryption(t.Context(), args, &output)
		require.Error(t, err)
		assert.NotContains(t, err.Error(), "AAAA")
	}

	assert.Empty(t, output.String())
}
