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

package jsonx

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDecodeBody(t *testing.T) {
	t.Parallel()

	// jsonOfSize returns a valid JSON object of exactly size bytes.
	jsonOfSize := func(size int) string {
		const wrapper = `{"name":""}`

		return `{"name":"` + strings.Repeat("x", size-len(wrapper)) + `"}`
	}

	tests := []struct {
		name         string
		body         string
		wantErr      bool
		wantTooLarge bool
	}{
		{name: "valid", body: `{"name":"probo"}`},
		{name: "valid with trailing newline", body: "{\"name\":\"probo\"}\n"},
		{name: "at the limit", body: jsonOfSize(MaxBodyBytes)},
		{name: "over the limit", body: jsonOfSize(MaxBodyBytes + 1), wantErr: true, wantTooLarge: true},
		{name: "padding over the limit", body: "{}" + strings.Repeat(" ", MaxBodyBytes), wantErr: true, wantTooLarge: true},
		{name: "empty", body: "", wantErr: true},
		{name: "not JSON", body: "not-json", wantErr: true},
		{name: "trailing data", body: `{"name":"probo"}{}`, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var dst struct {
				Name string `json:"name"`
			}

			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))

			err := DecodeBody(httptest.NewRecorder(), req, &dst)
			if !tt.wantErr {
				require.NoError(t, err)
				assert.NotEmpty(t, dst.Name)

				return
			}

			require.Error(t, err)

			_, tooLarge := errors.AsType[*http.MaxBytesError](err)
			assert.Equal(t, tt.wantTooLarge, tooLarge)
		})
	}
}
