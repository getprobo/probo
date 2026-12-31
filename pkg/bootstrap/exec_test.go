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

package bootstrap

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFilterEnviron_DropsProbodVars(t *testing.T) {
	t.Parallel()

	filtered := FilterEnviron(
		[]string{
			"PATH=/bin",
			"PROBOD_ENCRYPTION_KEY=secret",
			"HOME=/tmp",
			"PROBOD_BASE_URL=http://localhost",
		},
	)

	assert.Equal(t, []string{"PATH=/bin", "HOME=/tmp"}, filtered)
}

func TestRejectChildConfigFlags(t *testing.T) {
	t.Parallel()

	require.NoError(t, RejectChildConfigFlags([]string{"-format", "pretty"}))
	require.Error(t, RejectChildConfigFlags([]string{"-cfg-file", "config.yml"}))
	require.Error(t, RejectChildConfigFlags([]string{"--cfg-file=config.yml"}))
	require.Error(t, RejectChildConfigFlags([]string{"-cfg-stdin"}))
	require.Error(t, RejectChildConfigFlags([]string{"--cfg-stdin"}))
}
