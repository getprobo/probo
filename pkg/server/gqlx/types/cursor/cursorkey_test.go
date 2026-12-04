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

package cursor

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
)

type testOrderField string

func (f testOrderField) Column() string { return string(f) }
func (f testOrderField) String() string { return string(f) }

func TestNewCursor_BeforeWinsOverLeakedFirst(t *testing.T) {
	t.Parallel()

	first := 15
	last := 15
	before := page.NewCursorKey(gid.New(gid.NewTenantID(), 1), "cursor")
	orderBy := page.OrderBy[testOrderField]{
		Field:     "created_at",
		Direction: page.OrderDirectionDesc,
	}

	cursor, err := NewCursor(&first, nil, &last, &before, orderBy)
	require.NoError(t, err)

	require.NotNil(t, cursor.Key)
	assert.Equal(t, page.Tail, cursor.Position)
	assert.Equal(t, before.String(), cursor.Key.String())
	assert.Equal(t, last, cursor.Size)
}

func TestNewCursor_AfterWinsOverLeakedLast(t *testing.T) {
	t.Parallel()

	first := 15
	last := 15
	after := page.NewCursorKey(gid.New(gid.NewTenantID(), 1), "cursor")
	orderBy := page.OrderBy[testOrderField]{
		Field:     "created_at",
		Direction: page.OrderDirectionDesc,
	}

	cursor, err := NewCursor(&first, &after, &last, nil, orderBy)
	require.NoError(t, err)

	require.NotNil(t, cursor.Key)
	assert.Equal(t, page.Head, cursor.Position)
	assert.Equal(t, after.String(), cursor.Key.String())
	assert.Equal(t, first, cursor.Size)
}

func TestNewCursor_FirstWinsOverLastWithoutCursor(t *testing.T) {
	t.Parallel()

	first := 15
	last := 15
	orderBy := page.OrderBy[testOrderField]{
		Field:     "created_at",
		Direction: page.OrderDirectionDesc,
	}

	cursor, err := NewCursor(&first, nil, &last, nil, orderBy)
	require.NoError(t, err)

	assert.Nil(t, cursor.Key)
	assert.Equal(t, page.Head, cursor.Position)
	assert.Equal(t, first, cursor.Size)
}

func TestNewCursor_FirstPageIgnoresEmptyCursors(t *testing.T) {
	t.Parallel()

	first := 15
	orderBy := page.OrderBy[testOrderField]{
		Field:     "created_at",
		Direction: page.OrderDirectionDesc,
	}

	cursor, err := NewCursor(&first, nil, nil, nil, orderBy)
	require.NoError(t, err)

	assert.Nil(t, cursor.Key)
	assert.Equal(t, page.Head, cursor.Position)
	assert.Equal(t, first, cursor.Size)
}

func TestNewCursor_RefusesKeyFromAnotherOrder(t *testing.T) {
	t.Parallel()

	first := 10
	byCreatedAt := page.OrderBy[testOrderField]{Field: "created_at", Direction: page.OrderDirectionDesc}
	byName := page.OrderBy[testOrderField]{Field: "name", Direction: page.OrderDirectionAsc}

	issued, err := NewCursor(&first, nil, nil, nil, byName, byCreatedAt)
	require.NoError(t, err)

	key := page.NewCursorKey(gid.New(gid.NewTenantID(), 1), "a", "b")
	key.Order = page.KeyFor(issued, keyedRow{key: key}).Order

	_, err = NewCursor(&first, &key, nil, nil, byName, byCreatedAt)
	require.NoError(t, err)

	_, err = NewCursor(&first, &key, nil, nil, byCreatedAt)
	assert.ErrorIs(t, err, page.ErrCursorOrderMismatch)

	_, err = NewCursor(nil, nil, &first, &key, byCreatedAt, byName)
	assert.ErrorIs(t, err, page.ErrCursorOrderMismatch)
}

type keyedRow struct {
	key page.CursorKey
}

func (r keyedRow) CursorKey(field testOrderField) page.CursorKey {
	return r.key
}

func TestNewOrderedCursor(t *testing.T) {
	t.Parallel()

	first := 10
	def := page.OrderBy[testOrderField]{Field: "created_at", Direction: page.OrderDirectionDesc}
	byName := &OrderBy[testOrderField]{Field: "name", Direction: page.OrderDirectionAsc}
	byCreatedAt := &OrderBy[testOrderField]{Field: "created_at", Direction: page.OrderDirectionAsc}

	t.Run("no order uses the default", func(t *testing.T) {
		t.Parallel()

		c, err := NewOrderedCursor(&first, nil, nil, nil, nil, def)
		require.NoError(t, err)
		assert.Equal(t, []page.OrderBy[testOrderField]{def}, c.OrderBy)
		assert.Equal(t, first, c.Size)
	})

	t.Run("the client order becomes the levels", func(t *testing.T) {
		t.Parallel()

		c, err := NewOrderedCursor(&first, nil, nil, nil, []*OrderBy[testOrderField]{byName, byCreatedAt}, def)
		require.NoError(t, err)
		assert.Equal(
			t,
			[]page.OrderBy[testOrderField]{
				{Field: "name", Direction: page.OrderDirectionAsc},
				{Field: "created_at", Direction: page.OrderDirectionAsc},
			},
			c.OrderBy,
		)
	})

	t.Run("too many levels are refused", func(t *testing.T) {
		t.Parallel()

		orderBy := make([]*OrderBy[testOrderField], MaxOrderLevels+1)
		for i := range orderBy {
			orderBy[i] = byName
		}

		_, err := NewOrderedCursor(&first, nil, nil, nil, orderBy, def)
		assert.ErrorIs(t, err, ErrTooManyOrderLevels)
	})

	t.Run("a cursor from another order is refused", func(t *testing.T) {
		t.Parallel()

		issued, err := NewOrderedCursor(&first, nil, nil, nil, []*OrderBy[testOrderField]{byName}, def)
		require.NoError(t, err)

		key := page.NewCursorKey(gid.New(gid.NewTenantID(), 1), "a")
		key.Order = page.KeyFor(issued, keyedRow{key: key}).Order

		_, err = NewOrderedCursor(&first, &key, nil, nil, []*OrderBy[testOrderField]{byName}, def)
		require.NoError(t, err)

		_, err = NewOrderedCursor(&first, &key, nil, nil, nil, def)
		assert.ErrorIs(t, err, page.ErrCursorOrderMismatch)
	})
}
