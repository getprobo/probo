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

package json

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMarshalJSONScalar(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		raw  json.RawMessage
		want string
	}{
		{name: "nil", raw: nil, want: "null"},
		{name: "json null", raw: json.RawMessage(`null`), want: "null"},
		{name: "object", raw: json.RawMessage(`{"name": "Acme"}`), want: `{"name": "Acme"}`},
		{name: "large integer", raw: json.RawMessage(`{"n": 9007199254740993}`), want: `{"n": 9007199254740993}`},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				var buf bytes.Buffer
				MarshalJSONScalar(tt.raw).MarshalGQL(&buf)

				assert.Equal(t, tt.want, buf.String())
			},
		)
	}
}

func TestUnmarshalJSONScalar(t *testing.T) {
	t.Parallel()

	raw, err := UnmarshalJSONScalar(map[string]any{"name": "Acme"})
	require.NoError(t, err)
	assert.JSONEq(t, `{"name":"Acme"}`, string(raw))
}
