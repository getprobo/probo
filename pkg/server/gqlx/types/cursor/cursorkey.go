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
	"errors"
	"io"
	"strconv"

	"github.com/99designs/gqlgen/graphql"
	"go.probo.inc/probo/pkg/page"
)

type CursorKeyScalar = page.CursorKey

// NewCursor returns the cursor for a connection's pagination arguments,
// ordered by order then by each of more. It refuses a cursor key issued for
// another order.
func NewCursor[O page.OrderField](
	first *int,
	after *page.CursorKey,
	last *int,
	before *page.CursorKey,
	order page.OrderBy[O],
	more ...page.OrderBy[O],
) (*page.Cursor[O], error) {
	// Relay's getOperationVariables keeps a fragment default when the
	// refetch passes null. A Previous click therefore arrives as
	// first=<default>, after=null, last=<page size>, before=<start cursor>.
	// before must win over that leaked first, or Previous reloads page one.
	// after likewise wins over a leaked last. With no cursor, first wins
	// over last, which is the precedence this helper had before.
	var c *page.Cursor[O]

	switch {
	case before != nil:
		c = page.NewCursor(cursorSize(last, first), before, page.Tail, order, more...)
	case after != nil:
		c = page.NewCursor(cursorSize(first, last), after, page.Head, order, more...)
	case first != nil:
		c = page.NewCursor(*first, nil, page.Head, order, more...)
	case last != nil:
		c = page.NewCursor(*last, nil, page.Tail, order, more...)
	default:
		c = page.NewCursor(0, nil, page.Head, order, more...)
	}

	if err := c.CheckKey(); err != nil {
		return nil, err
	}

	return c, nil
}

// NewOrderedCursor returns the cursor for a connection's pagination and
// orderBy arguments. def is the order used when the client sent none. It
// refuses more than MaxOrderLevels levels and a cursor key issued for
// another order.
func NewOrderedCursor[O page.OrderField](
	first *int,
	after *page.CursorKey,
	last *int,
	before *page.CursorKey,
	orderBy []*OrderBy[O],
	def page.OrderBy[O],
) (*page.Cursor[O], error) {
	levels, err := PageOrderBy(orderBy, def)
	if err != nil {
		return nil, err
	}

	return NewCursor(first, after, last, before, levels[0], levels[1:]...)
}

func cursorSize(preferred *int, fallback *int) int {
	if preferred != nil {
		return *preferred
	}

	if fallback != nil {
		return *fallback
	}

	return 0
}

func MarshalCursorKeyScalar(ck page.CursorKey) graphql.Marshaler {
	return graphql.WriterFunc(func(w io.Writer) {
		_, _ = w.Write([]byte(strconv.Quote(ck.String())))
	})
}

func UnmarshalCursorKeyScalar(v any) (page.CursorKey, error) {
	s, ok := v.(string)
	if !ok {
		return page.CursorKeyNil, errors.New("must be a string")
	}

	ck, err := page.ParseCursorKey(s)
	if err != nil {
		return page.CursorKeyNil, err
	}

	return ck, nil
}
