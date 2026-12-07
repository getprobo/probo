// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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

package testutil

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/stretchr/testify/require"
)

const pdfDataURLPrefix = "data:application/pdf;base64,"

// DecodePDFDataURL returns the bytes of a base64 PDF data URL and fails the
// test when the payload is not a PDF.
func DecodePDFDataURL(t testing.TB, dataURL string) []byte {
	t.Helper()

	encoded, ok := strings.CutPrefix(dataURL, pdfDataURLPrefix)
	require.True(t, ok, "payload is not a PDF data URL")

	pdf, err := base64.StdEncoding.DecodeString(encoded)
	require.NoError(t, err)

	RequirePDF(t, pdf)

	return pdf
}

// RequirePDF fails the test when data does not start with the PDF header.
func RequirePDF(t testing.TB, data []byte) {
	t.Helper()

	require.True(t, bytes.HasPrefix(data, []byte("%PDF")), "output is not a PDF")
}

// PDFHasWatermark reports whether the PDF carries a watermark stamped by
// pdfcpu. The watermark is an image, so its text cannot be read back.
func PDFHasWatermark(t testing.TB, pdf []byte) bool {
	t.Helper()

	has, err := api.HasWatermarks(t.Context(), bytes.NewReader(pdf), nil)
	require.NoError(t, err)

	return has
}

// PDFPageCount returns the number of pages in the PDF.
func PDFPageCount(t testing.TB, pdf []byte) int {
	t.Helper()

	count, err := api.PageCount(t.Context(), bytes.NewReader(pdf), nil)
	require.NoError(t, err)

	return count
}
