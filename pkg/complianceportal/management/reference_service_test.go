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

package management

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/filevalidation"
	"go.probo.inc/probo/pkg/validator"
)

func TestReferenceLogoValidationErrors_PreservesCause(t *testing.T) {
	t.Parallel()

	rejected := fmt.Errorf(
		"cannot upload logo file: %w",
		referenceLogoValidator.Validate("login.html", "text/html", 128),
	)

	errs, ok := referenceLogoValidationErrors(rejected)
	require.True(t, ok)
	require.Len(t, errs, 1)
	assert.Equal(t, "logo_file", errs[0].Field)
	assert.Equal(t, validator.ErrorCodeInvalidFormat, errs[0].Code)

	oversize := fmt.Errorf(
		"cannot upload logo file: %w",
		referenceLogoValidator.Validate("logo.png", "image/png", maxBrandFileSize+1),
	)

	errs, ok = referenceLogoValidationErrors(oversize)
	require.True(t, ok)
	require.Len(t, errs, 1)
	assert.Equal(t, "logo_file", errs[0].Field)
	assert.Equal(t, validator.ErrorCodeOutOfRange, errs[0].Code)

	_, ok = referenceLogoValidationErrors(errors.New("cannot upload logo file to S3"))
	assert.False(t, ok)
}

func TestReferenceLogoValidator(t *testing.T) {
	t.Parallel()

	t.Run(
		"accepts the default logo",
		func(t *testing.T) {
			t.Parallel()

			logo := defaultReferenceLogoFile()

			err := referenceLogoValidator.Validate(
				logo.Filename,
				filevalidation.ResolveContentType(logo.ContentType, logo.Filename),
				logo.Size,
			)
			require.NoError(t, err)
		},
	)

	t.Run(
		"accepts raster and svg images",
		func(t *testing.T) {
			t.Parallel()

			for _, filename := range []string{"logo.png", "logo.jpg", "logo.webp", "logo.svg"} {
				contentType := filevalidation.ContentTypeForFilename(filename)

				require.NoError(t, referenceLogoValidator.Validate(filename, contentType, 128), filename)
			}
		},
	)

	t.Run(
		"rejects non-image content types",
		func(t *testing.T) {
			t.Parallel()

			for _, tc := range []struct{ filename, contentType string }{
				{"login.html", "text/html"},
				{"logo.png", "text/html"},
				{"logo.png", "application/xhtml+xml"},
				{"report.pdf", "application/pdf"},
			} {
				require.Error(t, referenceLogoValidator.Validate(tc.filename, tc.contentType, 128), tc.filename+" "+tc.contentType)
			}
		},
	)

	t.Run(
		"rejects an octet-stream upload named like an html page",
		func(t *testing.T) {
			t.Parallel()

			contentType := filevalidation.ResolveContentType("application/octet-stream", "login.html")

			require.Error(t, referenceLogoValidator.Validate("login.html", contentType, 128))
		},
	)

	t.Run(
		"rejects files over the size limit",
		func(t *testing.T) {
			t.Parallel()

			require.Error(t, referenceLogoValidator.Validate("logo.png", "image/png", maxBrandFileSize+1))
		},
	)
}

func TestReferenceLogoFileForCreate(t *testing.T) {
	t.Parallel()

	t.Run(
		"zero file uses default logo",
		func(t *testing.T) {
			t.Parallel()

			got := referenceLogoFileForCreate(File{})

			require.NotNil(t, got.Content)
			assert.Equal(t, "reference-logo.png", got.Filename)
			assert.Equal(t, "image/png", got.ContentType)
			assert.Positive(t, got.Size)
		},
	)

	t.Run(
		"nil content with filename and size still uses default",
		func(t *testing.T) {
			t.Parallel()

			got := referenceLogoFileForCreate(File{
				Filename:    "client-logo.png",
				Size:        4096,
				ContentType: "image/png",
			})

			require.NotNil(t, got.Content)
			assert.Equal(t, "reference-logo.png", got.Filename)
			assert.Equal(t, "image/png", got.ContentType)
		},
	)

	t.Run(
		"non-nil content is preserved",
		func(t *testing.T) {
			t.Parallel()

			payload := []byte("not-a-real-png")
			input := File{
				Content:     bytes.NewReader(payload),
				Filename:    "upload.png",
				Size:        int64(len(payload)),
				ContentType: "image/png",
			}

			got := referenceLogoFileForCreate(input)

			assert.Equal(t, input.Filename, got.Filename)
			assert.Equal(t, input.Size, got.Size)
			assert.Equal(t, input.ContentType, got.ContentType)
			require.NotNil(t, got.Content)

			read, err := io.ReadAll(got.Content)
			require.NoError(t, err)
			assert.Equal(t, payload, read)
		},
	)
}
