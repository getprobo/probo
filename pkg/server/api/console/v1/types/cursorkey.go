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

func NewCursor[O page.OrderField](
	first *int,
	after *page.CursorKey,
	last *int,
	before *page.CursorKey,
	order page.OrderBy[O],
	more ...page.OrderBy[O],
) (*page.Cursor[O], error) {
	return cursor.NewCursor(first, after, last, before, order, more...)
}

// NewOrderedCursor returns the cursor for a connection's pagination and
// orderBy arguments, using def when the client sent no order.
func NewOrderedCursor[O page.OrderField](
	first *int,
	after *page.CursorKey,
	last *int,
	before *page.CursorKey,
	orderBy []*OrderBy[O],
	def page.OrderBy[O],
) (*page.Cursor[O], error) {
	return cursor.NewOrderedCursor(first, after, last, before, orderBy, def)
}
