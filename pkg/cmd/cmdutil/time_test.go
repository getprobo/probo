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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseDateFlag(t *testing.T) {
	t.Parallel()

	t.Run("date only", func(t *testing.T) {
		t.Parallel()

		value, err := ParseDateFlag("valid-from", "2026-01-01")
		require.NoError(t, err)
		assert.Equal(t, "2026-01-01T00:00:00Z", value)
	})

	t.Run("rfc3339", func(t *testing.T) {
		t.Parallel()

		value, err := ParseDateFlag("valid-from", "2026-01-01T10:00:00+02:00")
		require.NoError(t, err)
		assert.Equal(t, "2026-01-01T10:00:00+02:00", value)
	})

	t.Run("empty", func(t *testing.T) {
		t.Parallel()

		value, err := ParseDateFlag("valid-from", "")
		require.NoError(t, err)
		assert.Nil(t, value)
	})

	t.Run("invalid", func(t *testing.T) {
		t.Parallel()

		_, err := ParseDateFlag("valid-from", "01/01/2026")
		require.ErrorContains(t, err, "--valid-from")
	})
}
