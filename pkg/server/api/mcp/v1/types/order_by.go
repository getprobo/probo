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

package types

import (
	"go.probo.inc/probo/pkg/page"
	"go.probo.inc/probo/pkg/server/gqlx/types/cursor"
)

// orderLevel matches the generated <Entity>OrderBy structs, whatever the
// entity, so one NewOrderedCursor serves every list tool.
type orderLevel[T page.OrderField] interface {
	~struct {
		Direction page.OrderDirection `json:"direction"`
		Field     T                   `json:"field"`
	}
}

// pageOrderBy returns the page order a tool's order_by selects, most
// significant entry first. An empty list keeps def.
func pageOrderBy[T page.OrderField, S orderLevel[T]](orderBy []*S, def page.OrderBy[T]) ([]page.OrderBy[T], error) {
	levels := make([]*cursor.OrderBy[T], len(orderBy))
	for i, level := range orderBy {
		converted := cursor.OrderBy[T](*level)
		levels[i] = &converted
	}

	return cursor.PageOrderBy(levels, def)
}

// NewOrderedCursor returns the cursor for a list tool's size, cursor and
// order_by inputs, using def when order_by is empty.
func NewOrderedCursor[T page.OrderField, S orderLevel[T]](
	size *int,
	after *page.CursorKey,
	orderBy []*S,
	def page.OrderBy[T],
) (*page.Cursor[T], error) {
	levels, err := pageOrderBy(orderBy, def)
	if err != nil {
		return nil, err
	}

	return NewCursor(size, after, levels[0], levels[1:]...)
}
