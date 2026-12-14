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

package cmdutil

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// SaveToStdout is the destination that writes to standard output instead of
// a file.
const SaveToStdout = "-"

// ResolveSavePath returns the path SaveFile writes for dest and name, and
// fails when a file already exists there. Call it before an expensive request
// to avoid doing the work for an export that cannot be saved.
//
// An empty dest saves name in the current directory, a directory dest saves
// name inside it, and any other dest is the file path.
func ResolveSavePath(dest, name string) (string, error) {
	if dest == SaveToStdout {
		return SaveToStdout, nil
	}

	path := name

	if dest != "" {
		info, err := os.Stat(dest)
		switch {
		case err == nil && info.IsDir():
			path = filepath.Join(dest, name)
		case err == nil || os.IsNotExist(err):
			path = dest
		default:
			return "", err
		}
	}

	if _, err := os.Lstat(path); err == nil {
		return "", fmt.Errorf("%s already exists", path)
	} else if !os.IsNotExist(err) {
		return "", err
	}

	return path, nil
}

// SaveFile copies body to the path ResolveSavePath returns, or to stdout when
// dest is SaveToStdout, and reports the path and the number of bytes written.
// It never replaces an existing file and removes a partial file on failure.
func SaveFile(dest, name string, body io.Reader, stdout io.Writer) (string, int64, error) {
	if dest == SaveToStdout {
		n, err := io.Copy(stdout, body)
		if err != nil {
			return "", 0, err
		}

		return SaveToStdout, n, nil
	}

	path, err := ResolveSavePath(dest, name)
	if err != nil {
		return "", 0, err
	}

	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return "", 0, fmt.Errorf("%s already exists", path)
		}

		return "", 0, err
	}

	remove := true

	defer func() {
		if remove {
			_ = os.Remove(path)
		}
	}()

	n, err := io.Copy(file, body)
	if err != nil {
		_ = file.Close()

		return "", 0, err
	}

	if err := file.Close(); err != nil {
		return "", 0, err
	}

	remove = false

	return path, n, nil
}
