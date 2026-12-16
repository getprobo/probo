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

package page

import (
	"context"
	"sort"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.probo.inc/probo/pkg/gid"
)

// multiRow carries one sort value per column, so a cursor over several order
// levels has something to tie on.
type multiRow struct {
	id     gid.GID
	name   any
	second any
	third  any
}

func (r multiRow) CursorKey(field testOrderField) CursorKey {
	switch field {
	case "name":
		return NewCursorKey(r.id, r.name)
	case "section_title":
		return NewCursorKey(r.id, r.second)
	case "_title", "sort_key_1(_title)":
		return NewCursorKey(r.id, r.third)
	}

	panic("unsupported order by: " + string(field))
}

func (r multiRow) label() string {
	return label(r.name) + "/" + label(r.second) + "/" + label(r.third) + "/" + r.id.String()[len(r.id.String())-2:]
}

func (r multiRow) value(field testOrderField) any {
	return r.CursorKey(field).FieldValue()
}

func label(v any) string {
	if v == nil {
		return "null"
	}

	return v.(string)
}

func TestCursorKey_MultiLevelRoundTrip(t *testing.T) {
	t.Parallel()

	id := newTestIDs(t, 1)[0]

	tests := []struct {
		name string
		key  CursorKey
	}{
		{name: "single level", key: NewCursorKey(id, "a")},
		{name: "two levels", key: NewCursorKey(id, "a", "b")},
		{name: "null levels", key: NewCursorKey(id, nil, nil, "c")},
		{name: "order fingerprint", key: CursorKey{ID: id, Values: []any{"a", "b"}, Order: "abc"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			parsed, err := ParseCursorKey(tt.key.String())
			require.NoError(t, err)
			assert.Equal(t, tt.key, parsed)
		})
	}

	t.Run("a key issued before fingerprints still decodes", func(t *testing.T) {
		t.Parallel()

		var ck CursorKey

		require.NoError(t, ck.UnmarshalBinary([]byte(`["`+id.String()+`","a","b"]`)))
		assert.Equal(t, NewCursorKey(id, "a", "b"), ck)
	})

	t.Run("a key without a value is rejected", func(t *testing.T) {
		t.Parallel()

		var ck CursorKey

		assert.ErrorIs(t, ck.UnmarshalBinary([]byte(`["`+id.String()+`"]`)), ErrInvalidFormat)
		assert.ErrorIs(t, ck.UnmarshalBinary([]byte(`{"i":"`+id.String()+`","v":[]}`)), ErrInvalidFormat)
	})
}

func TestKeyFor(t *testing.T) {
	t.Parallel()

	row := multiRow{id: newTestIDs(t, 1)[0], name: "n", second: "s", third: nil}
	orderBy := OrderBy[testOrderField]{Field: "name", Direction: OrderDirectionAsc}

	single := NewCursor(5, nil, Head, orderBy)
	singleKey := KeyFor(single, row)
	assert.Equal(t, []any{"n"}, singleKey.Values)
	assert.NotEmpty(t, singleKey.Order)

	multi := NewCursor(
		5,
		nil,
		Head,
		orderBy,
		OrderBy[testOrderField]{Field: "section_title"},
		OrderBy[testOrderField]{Field: "_title"},
	)
	multiKey := KeyFor(multi, row)
	assert.Equal(t, []any{"n", "s", nil}, multiKey.Values)
	assert.NotEqual(t, singleKey.Order, multiKey.Order)
}

func TestCursor_CheckKey(t *testing.T) {
	t.Parallel()

	row := multiRow{id: newTestIDs(t, 1)[0], name: "n", second: "s"}
	byName := OrderBy[testOrderField]{Field: "name", Direction: OrderDirectionAsc}
	byNameDesc := OrderBy[testOrderField]{Field: "name", Direction: OrderDirectionDesc}
	bySecond := OrderBy[testOrderField]{Field: "section_title", Direction: OrderDirectionAsc}

	key := KeyFor(NewCursor(5, nil, Head, byName, bySecond), row)

	t.Run("the same order accepts the key", func(t *testing.T) {
		t.Parallel()

		assert.NoError(t, NewCursor(5, &key, Head, byName, bySecond).CheckKey())
		assert.NoError(t, NewCursor(5, &key, Tail, byName, bySecond).CheckKey())
	})

	t.Run("another order refuses the key", func(t *testing.T) {
		t.Parallel()

		for _, orderBy := range [][]OrderBy[testOrderField]{
			{byName},
			{bySecond, byName},
			{byNameDesc, bySecond},
			{byName, bySecond, byName},
		} {
			assert.ErrorIs(t, NewCursor(5, &key, Head, orderBy[0], orderBy[1:]...).CheckKey(), ErrCursorOrderMismatch)
		}
	})

	t.Run("a field key is accepted in either direction of its field only", func(t *testing.T) {
		t.Parallel()

		fieldKey := KeyForField(row, testOrderField("name"))

		assert.NoError(t, NewCursor(5, &fieldKey, Head, byName).CheckKey())
		assert.NoError(t, NewCursor(5, &fieldKey, Head, byNameDesc).CheckKey())
		assert.ErrorIs(t, NewCursor(5, &fieldKey, Head, bySecond).CheckKey(), ErrCursorOrderMismatch)
		assert.ErrorIs(t, NewCursor(5, &fieldKey, Head, byName, bySecond).CheckKey(), ErrCursorOrderMismatch)
	})

	t.Run("a key without a fingerprint and no key are accepted", func(t *testing.T) {
		t.Parallel()

		legacy := NewCursorKey(row.id, "n")

		assert.NoError(t, NewCursor(5, &legacy, Head, bySecond).CheckKey())
		assert.NoError(t, NewCursor(5, nil, Head, bySecond).CheckKey())
	})
}

func TestCursor_MultiLevelSQL(t *testing.T) {
	t.Parallel()

	id := newTestIDs(t, 1)[0]
	orderBy := []OrderBy[testOrderField]{
		{Field: "name", Direction: OrderDirectionAsc},
		{Field: "created_at", Direction: OrderDirectionDesc},
	}

	head := NewCursor(5, nil, Head, orderBy[0], orderBy[1:]...)
	assert.Equal(
		t,
		"TRUE ORDER BY name ASC NULLS LAST, created_at DESC NULLS LAST, id DESC LIMIT @cursor_limit",
		head.SQLFragment(),
	)

	tail := NewCursor(5, nil, Tail, orderBy[0], orderBy[1:]...)
	assert.Equal(
		t,
		"TRUE ORDER BY name DESC NULLS FIRST, created_at ASC NULLS FIRST, id ASC LIMIT @cursor_limit",
		tail.SQLFragment(),
	)

	key := NewCursorKey(id, "a", "b")
	resumed := NewCursor(5, &key, Head, orderBy[0], orderBy[1:]...)
	assert.Contains(t, resumed.SQLFragment(), "@cursor_field_value_1")
	assert.Equal(
		t,
		pgx.NamedArgs{
			"cursor_limit":         7,
			"cursor_id":            id,
			"cursor_field_value":   "a",
			"cursor_field_value_1": "b",
		},
		resumed.SQLArguments(),
	)

	nullKey := NewCursorKey(id, "a", nil)
	nullResumed := NewCursor(5, &nullKey, Head, orderBy[0], orderBy[1:]...)
	assert.NotContains(t, nullResumed.SQLArguments(), "cursor_field_value_1")
	assert.NotContains(t, nullResumed.SQLFragment(), "@cursor_field_value_1")
}

func TestCursor_QueryMultiLevel(t *testing.T) {
	t.Parallel()

	asc, desc := OrderDirectionAsc, OrderDirectionDesc

	tests := []struct {
		name   string
		levels []OrderBy[testOrderField]
	}{
		{
			name: "asc then asc",
			levels: []OrderBy[testOrderField]{
				{Field: "name", Direction: asc},
				{Field: "section_title", Direction: asc},
			},
		},
		{
			name: "asc then desc",
			levels: []OrderBy[testOrderField]{
				{Field: "name", Direction: asc},
				{Field: "section_title", Direction: desc},
			},
		},
		{
			name: "desc then asc",
			levels: []OrderBy[testOrderField]{
				{Field: "name", Direction: desc},
				{Field: "section_title", Direction: asc},
			},
		},
		{
			name: "desc then desc",
			levels: []OrderBy[testOrderField]{
				{Field: "name", Direction: desc},
				{Field: "section_title", Direction: desc},
			},
		},
		{
			name: "three levels",
			levels: []OrderBy[testOrderField]{
				{Field: "name", Direction: asc},
				{Field: "section_title", Direction: desc},
				{Field: "_title", Direction: asc},
			},
		},
		{
			name: "function column on the second level",
			levels: []OrderBy[testOrderField]{
				{Field: "name", Direction: desc},
				{Field: "sort_key_1(_title)", Direction: asc},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rows := multiRows(t)
			want := sortMultiRows(rows, tt.levels)

			withPageDB(t, func(ctx context.Context, tx pgx.Tx) {
				createSortFunction(t, ctx, tx, "sort_key_1")
				insertMultiRows(t, ctx, tx, rows)
				assertMultiLevelPages(t, ctx, tx, tt.levels, want)
			})
		})
	}
}

func assertMultiLevelPages(
	t *testing.T,
	ctx context.Context,
	tx pgx.Tx,
	orderBy []OrderBy[testOrderField],
	want []multiRow,
) {
	t.Helper()

	index := make(map[string]multiRow, len(want))
	for _, row := range want {
		index[row.id.String()] = row
	}

	load := func(cursor *Cursor[testOrderField]) []multiRow {
		t.Helper()

		statement := "SELECT id FROM page_rows WHERE " + cursor.SQLFragment()
		rows, err := tx.Query(ctx, statement, cursor.SQLArguments())
		require.NoError(t, err, statement)

		defer rows.Close()

		var got []multiRow

		for rows.Next() {
			var id string

			require.NoError(t, rows.Scan(&id))

			row, ok := index[id]
			require.True(t, ok, "query returned unknown id %s", id)

			got = append(got, row)
		}

		require.NoError(t, rows.Err())

		return got
	}

	// Keys go through their string form, as they do between two requests.
	keyOf := func(cursor *Cursor[testOrderField], row multiRow) *CursorKey {
		t.Helper()

		key, err := ParseCursorKey(KeyFor(cursor, row).String())
		require.NoError(t, err)

		return &key
	}

	labelsOf := func(rows []multiRow) []string {
		got := make([]string, len(rows))
		for i, row := range rows {
			got[i] = row.label()
		}

		return got
	}

	size := len(want)

	head := NewCursor(size, nil, Head, orderBy[0], orderBy[1:]...)
	assert.Equal(t, labelsOf(want), labelsOf(NewPage(load(head), head).Data), "full head page")

	tail := NewCursor(size, nil, Tail, orderBy[0], orderBy[1:]...)
	assert.Equal(t, labelsOf(want), labelsOf(NewPage(load(tail), tail).Data), "full tail page")

	for i, row := range want {
		forward := NewCursor(size, keyOf(head, row), Head, orderBy[0], orderBy[1:]...)
		forwardPage := NewPage(load(forward), forward)
		assert.Equal(t, labelsOf(want[i+1:]), labelsOf(forwardPage.Data), "head from %s", row.label())
		assert.True(t, forwardPage.Info.HasPrev, "head from %s", row.label())
		assert.False(t, forwardPage.Info.HasNext, "head from %s", row.label())

		backward := NewCursor(size, keyOf(tail, row), Tail, orderBy[0], orderBy[1:]...)
		backwardPage := NewPage(load(backward), backward)
		assert.Equal(t, labelsOf(want[:i]), labelsOf(backwardPage.Data), "tail from %s", row.label())
		assert.True(t, backwardPage.Info.HasNext, "tail from %s", row.label())
		assert.False(t, backwardPage.Info.HasPrev, "tail from %s", row.label())
	}

	for _, position := range []Position{Head, Tail} {
		var (
			key   *CursorKey
			pages [][]string
		)

		for range len(want) + 2 {
			cursor := NewCursor(3, key, position, orderBy[0], orderBy[1:]...)
			got := NewPage(load(cursor), cursor)
			pages = append(pages, labelsOf(got.Data))

			advance := got.Info.HasNext
			if position == Tail {
				advance = got.Info.HasPrev
			}

			if !advance {
				break
			}

			require.NotEmpty(t, got.Data)

			if position == Head {
				key = keyOf(cursor, got.Last())
			} else {
				key = keyOf(cursor, got.First())
			}
		}

		if position == Tail {
			for i, j := 0, len(pages)-1; i < j; i, j = i+1, j-1 {
				pages[i], pages[j] = pages[j], pages[i]
			}
		}

		assert.Equal(t, labelsOf(want), joinPages(pages), "%s walk by pages of 3", position)
	}
}

func multiRows(t *testing.T) []multiRow {
	t.Helper()

	names := []any{"a", "b", nil}
	seconds := []any{"x", "y", nil}
	thirds := []any{"A.10", "A.2"}

	var specs [][3]any

	for _, name := range names {
		for _, second := range seconds {
			specs = append(specs, [3]any{name, second, thirds[len(specs)%len(thirds)]})
		}
	}

	// Rows that tie on every sort value are ordered by id alone.
	specs = append(specs,
		[3]any{"a", "x", "A.10"},
		[3]any{"a", "x", "A.10"},
		[3]any{nil, nil, nil},
		[3]any{nil, nil, nil},
	)

	ids := newTestIDs(t, len(specs))
	rows := make([]multiRow, len(specs))

	for i, spec := range specs {
		rows[i] = multiRow{id: ids[i], name: spec[0], second: spec[1], third: spec[2]}
	}

	return rows
}

func insertMultiRows(t *testing.T, ctx context.Context, tx pgx.Tx, rows []multiRow) {
	t.Helper()

	for _, row := range rows {
		_, err := tx.Exec(
			ctx,
			`INSERT INTO page_rows (id, name, section_title, _title) VALUES ($1, $2, $3, $4)`,
			row.id,
			row.name,
			row.second,
			row.third,
		)
		require.NoError(t, err)
	}
}

// sortMultiRows is the order a head scan returns. NULLs sort after every real
// value on each level whatever its direction, and the id follows the direction
// of the last level. Rows are sorted on the raw value, except a function level
// that pads digit runs, which the A.2 / A.10 rows exercise.
func sortMultiRows(rows []multiRow, levels []OrderBy[testOrderField]) []multiRow {
	want := append([]multiRow{}, rows...)

	sort.SliceStable(want, func(i, j int) bool {
		for _, level := range levels {
			a, b := want[i].value(level.Field), want[j].value(level.Field)

			if a == nil && b == nil {
				continue
			}

			if a == nil || b == nil {
				return b == nil
			}

			x, y := sortKey(level.Field, a.(string)), sortKey(level.Field, b.(string))
			if x == y {
				continue
			}

			if level.Direction == OrderDirectionDesc {
				return x > y
			}

			return x < y
		}

		if levels[len(levels)-1].Direction == OrderDirectionDesc {
			return want[i].id.String() > want[j].id.String()
		}

		return want[i].id.String() < want[j].id.String()
	})

	return want
}

func sortKey(field testOrderField, value string) string {
	if field != "sort_key_1(_title)" {
		return value
	}

	switch value {
	case "A.2":
		return "A.0000000002"
	case "A.10":
		return "A.0000000010"
	}

	return value
}
