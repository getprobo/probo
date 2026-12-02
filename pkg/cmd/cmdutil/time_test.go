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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/cmd/cmdutil"
)

func TestNormalizeDay(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value string
		want  string
	}{
		{name: "calendar day", value: "2027-06-30", want: "2027-06-30T00:00:00Z"},
		{name: "timestamp", value: "2027-06-30T09:30:00Z", want: "2027-06-30T00:00:00Z"},
		{name: "timestamp east of UTC", value: "2027-06-30T00:30:00+02:00", want: "2027-06-30T00:00:00Z"},
		{name: "timestamp west of UTC", value: "2027-06-30T23:30:00-05:00", want: "2027-06-30T00:00:00Z"},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				got, err := cmdutil.NormalizeDay(tt.value)

				require.NoError(t, err)
				assert.Equal(t, tt.want, got)
			},
		)
	}

	t.Run(
		"invalid date",
		func(t *testing.T) {
			t.Parallel()

			_, err := cmdutil.NormalizeDay("30/06/2027")

			require.Error(t, err)
			assert.ErrorContains(t, err, "use YYYY-MM-DD or RFC3339")
		},
	)
}
