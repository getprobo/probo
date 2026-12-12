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

package cmdutil_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

func TestSaveFile_WritesIntoDirectory(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	path, size, err := cmdutil.SaveFile(dir, "evidence.pdf", bytes.NewBufferString("pdf-bytes"), nil)
	require.NoError(t, err)
	assert.Equal(t, int64(len("pdf-bytes")), size)
	assert.Equal(t, filepath.Join(dir, "evidence.pdf"), path)

	payload, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "pdf-bytes", string(payload))
}

func TestSaveFile_RefusesToReplaceExistingFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	dest := filepath.Join(dir, "evidence.pdf")
	require.NoError(t, os.WriteFile(dest, []byte("keep"), 0o644))

	_, _, err := cmdutil.SaveFile(dest, "other.pdf", bytes.NewBufferString("new"), nil)
	require.ErrorContains(t, err, "already exists")

	payload, err := os.ReadFile(dest)
	require.NoError(t, err)
	assert.Equal(t, "keep", string(payload))
}

func TestSaveFile_WritesStdout(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer

	path, size, err := cmdutil.SaveFile(cmdutil.SaveToStdout, "evidence.pdf", bytes.NewBufferString("pdf-bytes"), &out)
	require.NoError(t, err)
	assert.Equal(t, cmdutil.SaveToStdout, path)
	assert.Equal(t, int64(len("pdf-bytes")), size)
	assert.Equal(t, "pdf-bytes", out.String())
}

func TestResolveSavePath(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	existing := filepath.Join(dir, "taken.pdf")
	require.NoError(t, os.WriteFile(existing, []byte("keep"), 0o644))

	t.Run("directory receives the default name", func(t *testing.T) {
		t.Parallel()

		path, err := cmdutil.ResolveSavePath(dir, "doc.pdf")
		require.NoError(t, err)
		assert.Equal(t, filepath.Join(dir, "doc.pdf"), path)
	})

	t.Run("new file path is used as is", func(t *testing.T) {
		t.Parallel()

		want := filepath.Join(dir, "new.pdf")

		path, err := cmdutil.ResolveSavePath(want, "doc.pdf")
		require.NoError(t, err)
		assert.Equal(t, want, path)
	})

	t.Run("existing file is refused", func(t *testing.T) {
		t.Parallel()

		_, err := cmdutil.ResolveSavePath(existing, "doc.pdf")
		require.ErrorContains(t, err, "already exists")
	})

	t.Run("existing file inside a directory is refused", func(t *testing.T) {
		t.Parallel()

		_, err := cmdutil.ResolveSavePath(dir, "taken.pdf")
		require.ErrorContains(t, err, "already exists")
	})

	t.Run("stdout is never refused", func(t *testing.T) {
		t.Parallel()

		path, err := cmdutil.ResolveSavePath(cmdutil.SaveToStdout, "doc.pdf")
		require.NoError(t, err)
		assert.Equal(t, cmdutil.SaveToStdout, path)
	})
}
