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
	"fmt"

	"go.probo.inc/probo/pkg/page"
)

// MaxOrderLevels bounds a client order. Every level adds terms to the keyset
// condition, so an unbounded list would make the query grow quadratically.
const MaxOrderLevels = 4

type (
	// OrderBy is one field and direction of a client order. A client sends one
	// or more of them, most significant first. Order inputs used with
	// NewOrderedCursor must be aliases of this type, not defined types, so
	// the resolver's list is the type NewOrderedCursor infers. The field order matches
	// the structs mcpgen generates so those convert to it.
	OrderBy[T page.OrderField] struct {
		Direction page.OrderDirection
		Field     T
	}
)

var ErrTooManyOrderLevels = fmt.Errorf("order supports at most %d levels", MaxOrderLevels)

// PageOrderBy returns the page order a client order selects. The first element
// is the primary level and each following one breaks ties on the levels before
// it. A nil or empty list keeps def.
func PageOrderBy[T page.OrderField](orderBy []*OrderBy[T], def page.OrderBy[T]) ([]page.OrderBy[T], error) {
	if len(orderBy) == 0 {
		return []page.OrderBy[T]{def}, nil
	}

	if len(orderBy) > MaxOrderLevels {
		return nil, ErrTooManyOrderLevels
	}

	levels := make([]page.OrderBy[T], len(orderBy))
	for i, level := range orderBy {
		levels[i] = page.OrderBy[T]{Field: level.Field, Direction: level.Direction}
	}

	return levels, nil
}
