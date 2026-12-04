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

package cursor

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/page"
)

type assetOrderBy = OrderBy[coredata.AssetOrderField]

func TestPageOrderBy(t *testing.T) {
	t.Parallel()

	def := page.OrderBy[coredata.AssetOrderField]{
		Field:     coredata.AssetOrderFieldCreatedAt,
		Direction: page.OrderDirectionDesc,
	}

	name := &assetOrderBy{Field: coredata.AssetOrderFieldName, Direction: page.OrderDirectionAsc}
	createdAt := &assetOrderBy{Field: coredata.AssetOrderFieldCreatedAt, Direction: page.OrderDirectionDesc}
	amount := &assetOrderBy{Field: coredata.AssetOrderFieldAmount, Direction: page.OrderDirectionAsc}

	t.Run("nil list keeps the default", func(t *testing.T) {
		t.Parallel()

		got, err := PageOrderBy[coredata.AssetOrderField](nil, def)
		require.NoError(t, err)
		assert.Equal(t, []page.OrderBy[coredata.AssetOrderField]{def}, got)
	})

	t.Run("empty list keeps the default", func(t *testing.T) {
		t.Parallel()

		got, err := PageOrderBy([]*assetOrderBy{}, def)
		require.NoError(t, err)
		assert.Equal(t, []page.OrderBy[coredata.AssetOrderField]{def}, got)
	})

	t.Run("single entry has one level", func(t *testing.T) {
		t.Parallel()

		got, err := PageOrderBy([]*assetOrderBy{name}, def)
		require.NoError(t, err)
		assert.Equal(t, []page.OrderBy[coredata.AssetOrderField]{
			{Field: coredata.AssetOrderFieldName, Direction: page.OrderDirectionAsc},
		}, got)
	})

	t.Run("entries become levels in order", func(t *testing.T) {
		t.Parallel()

		got, err := PageOrderBy([]*assetOrderBy{name, createdAt, amount}, def)
		require.NoError(t, err)

		assert.Equal(t, []page.OrderBy[coredata.AssetOrderField]{
			{Field: coredata.AssetOrderFieldName, Direction: page.OrderDirectionAsc},
			{Field: coredata.AssetOrderFieldCreatedAt, Direction: page.OrderDirectionDesc},
			{Field: coredata.AssetOrderFieldAmount, Direction: page.OrderDirectionAsc},
		}, got)
	})

	t.Run("the maximum number of entries is accepted and one more is refused", func(t *testing.T) {
		t.Parallel()

		orderBy := make([]*assetOrderBy, MaxOrderLevels)
		for i := range orderBy {
			orderBy[i] = name
		}

		_, err := PageOrderBy(orderBy, def)
		require.NoError(t, err)

		_, err = PageOrderBy(append(orderBy, name), def)
		assert.ErrorIs(t, err, ErrTooManyOrderLevels)
	})
}
