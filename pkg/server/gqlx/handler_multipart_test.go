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

package gqlx_test

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHandler_MultipartRefusesFormSubmissions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		fetchMode  string
		wantStatus int
	}{
		{
			name:       "form submission is refused",
			fetchMode:  "navigate",
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "cross-origin capable fetch is accepted",
			fetchMode:  "cors",
			wantStatus: http.StatusOK,
		},
		{
			name:       "same-origin fetch is accepted",
			fetchMode:  "same-origin",
			wantStatus: http.StatusOK,
		},
		{
			name:       "client without fetch metadata is accepted",
			wantStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				gate := make(chan struct{})
				close(gate)

				server := httptest.NewServer(newStreamingHandler(gate, io.Discard))
				t.Cleanup(server.Close)

				var body bytes.Buffer

				writer := multipart.NewWriter(&body)
				require.NoError(t, writer.WriteField("operations", `{"query":"mutation { name }"}`))
				require.NoError(t, writer.WriteField("map", `{}`))
				require.NoError(t, writer.Close())

				req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, server.URL, &body)
				require.NoError(t, err)
				req.Header.Set("Content-Type", writer.FormDataContentType())

				req.Header.Set("Cookie", "SSID=session")

				if tt.fetchMode != "" {
					req.Header.Set("Sec-Fetch-Mode", tt.fetchMode)
				}

				resp, err := http.DefaultClient.Do(req)
				require.NoError(t, err)
				t.Cleanup(func() { _ = resp.Body.Close() })

				respBody, err := io.ReadAll(resp.Body)
				require.NoError(t, err)

				assert.Equal(t, tt.wantStatus, resp.StatusCode)

				if tt.wantStatus == http.StatusOK {
					assert.Contains(t, string(respBody), `"ready"`)
				} else {
					assert.NotContains(t, string(respBody), `"ready"`)
					assert.Contains(t, string(respBody), "cannot be sent by a form")
				}
			},
		)
	}
}
