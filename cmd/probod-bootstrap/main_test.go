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
	"os/exec"
	"path/filepath"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/bootstrap"
	"sigs.k8s.io/yaml"
)

func TestRun_ExecMissingCommand(t *testing.T) {
	bin := bootstrapBinary(t)

	for _, args := range [][]string{
		{"exec"},
		{"exec", "--"},
		{"exec", "-format", "yaml"},
	} {
		cmd := exec.Command(bin, args...)
		out, err := cmd.CombinedOutput()
		require.Error(t, err)
		assert.Contains(t, string(out), "exec requires a command after --")
	}
}

func TestRun_ExecRejectsOutput(t *testing.T) {
	bin := bootstrapBinary(t)
	helper := cfgdumpBinary(t)

	cmd := exec.Command(bin, "exec", "-output", filepath.Join(t.TempDir(), "config.yml"), "--", helper)
	out, err := cmd.CombinedOutput()
	require.Error(t, err)
	assert.Contains(t, string(out), "-output cannot be used with exec")
}

func TestRun_ExecRejectsChildConfigFlags(t *testing.T) {
	bin := bootstrapBinary(t)
	helper := cfgdumpBinary(t)

	for _, args := range [][]string{
		{"exec", "--", helper, "-cfg-file", "config.yml"},
		{"exec", "--", helper, "-cfg-stdin"},
	} {
		cmd := exec.Command(bin, args...)
		out, err := cmd.CombinedOutput()
		require.Error(t, err)
		assert.Contains(t, string(out), "bootstrap injects -cfg-stdin")
	}
}

func TestRun_ExecPipesConfigAndLeavesNoFile(t *testing.T) {
	bin := bootstrapBinary(t)
	helper := cfgdumpBinary(t)
	workDir := t.TempDir()

	env := requiredCLIEnv(t)
	cmd := exec.Command(bin, "exec", "--", helper, "-format", "pretty")
	cmd.Dir = workDir
	cmd.Env = env

	var stdout bytes.Buffer

	var stderr bytes.Buffer

	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	require.NoError(t, cmd.Run(), stderr.String())

	var loaded map[string]any
	require.NoError(t, yaml.Unmarshal(stdout.Bytes(), &loaded))

	probod, ok := loaded["probod"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=", probod["encryption-key"])

	auth, ok := probod["auth"].(map[string]any)
	require.True(t, ok)
	cookie, ok := auth["cookie"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "test-cookie-secret-32-bytes-long!", cookie["secret"])

	entries, err := os.ReadDir(workDir)
	require.NoError(t, err)
	assert.Empty(t, entries)
}

func TestRun_WriteStillCreatesFile(t *testing.T) {
	bin := bootstrapBinary(t)
	output := filepath.Join(t.TempDir(), "config.yml")

	cmd := exec.Command(bin, "-output", output)
	cmd.Env = requiredCLIEnv(t)
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))

	_, err = os.Stat(output)
	require.NoError(t, err)
}

var (
	bootstrapOnce sync.Once
	bootstrapPath string
	bootstrapErr  error

	cfgdumpOnce sync.Once
	cfgdumpPath string
	cfgdumpErr  error
)

func bootstrapBinary(t *testing.T) string {
	t.Helper()

	bootstrapOnce.Do(
		func() {
			dir, err := os.MkdirTemp("", "probod-bootstrap-bin-")
			if err != nil {
				bootstrapErr = err
				return
			}

			bootstrapPath = filepath.Join(dir, "probod-bootstrap")
			cmd := exec.Command("go", "build", "-o", bootstrapPath, ".")

			out, err := cmd.CombinedOutput()
			if err != nil {
				bootstrapErr = err
				if len(out) > 0 {
					bootstrapErr = &cliBuildError{err: err, out: string(out)}
				}
			}
		},
	)
	require.NoError(t, bootstrapErr)

	return bootstrapPath
}

func cfgdumpBinary(t *testing.T) string {
	t.Helper()

	cfgdumpOnce.Do(
		func() {
			dir, err := os.MkdirTemp("", "probod-bootstrap-cfgdump-")
			if err != nil {
				cfgdumpErr = err
				return
			}

			cfgdumpPath = filepath.Join(dir, "cfgdump")
			cmd := exec.Command("go", "build", "-o", cfgdumpPath, "./testdata/cfgdump")

			out, err := cmd.CombinedOutput()
			if err != nil {
				cfgdumpErr = err
				if len(out) > 0 {
					cfgdumpErr = &cliBuildError{err: err, out: string(out)}
				}
			}
		},
	)
	require.NoError(t, cfgdumpErr)

	return cfgdumpPath
}

func requiredCLIEnv(t *testing.T) []string {
	t.Helper()

	key, err := bootstrap.GenerateOAuth2SigningKey()
	require.NoError(t, err)

	env := bootstrap.FilterEnviron(os.Environ())
	env = append(
		env,
		"PROBOD_ENCRYPTION_KEY=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
		"PROBOD_AUTH_COOKIE_SECRET=test-cookie-secret-32-bytes-long!",
		"PROBOD_AUTH_PASSWORD_PEPPER=test-password-pepper-32-bytes-lo",
		"PROBOD_OAUTH2_SERVER_SIGNING_KEY="+key,
	)

	return env
}

type cliBuildError struct {
	err error
	out string
}

func (e *cliBuildError) Error() string {
	return e.err.Error() + ": " + e.out
}

func (e *cliBuildError) Unwrap() error {
	return e.err
}
