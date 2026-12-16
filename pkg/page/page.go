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

type (
	Paginable[T OrderField] interface {
		CursorKey(orderBy T) CursorKey
	}

	PageInfo struct {
		HasNext bool
		HasPrev bool
	}

	Page[T Paginable[U], U OrderField] struct {
		Info   *PageInfo
		Cursor *Cursor[U]
		Data   []T
	}
)

func (p *Page[T, U]) First() T {
	if len(p.Data) == 0 {
		var zero T
		return zero
	}

	return p.Data[0]
}

func (p *Page[T, U]) Last() T {
	if len(p.Data) == 0 {
		var zero T
		return zero
	}

	return p.Data[len(p.Data)-1]
}

// KeyFor returns the cursor key of item for the order of c. It carries one
// sort value per order level, so a page resumes correctly when rows tie on
// the primary field.
func KeyFor[T Paginable[U], U OrderField](c *Cursor[U], item T) CursorKey {
	key := item.CursorKey(c.OrderBy[0].Field)
	for _, level := range c.OrderBy[1:] {
		key.Values = append(key.Values, item.CursorKey(level.Field).FieldValue())
	}

	key.Order = orderFingerprint(c.OrderBy)

	return key
}

// KeyForField returns the cursor key of item for a single-level order on
// field, in either direction. Use it for an edge built outside a page, such
// as a mutation payload, where the client's sort direction is unknown.
func KeyForField[T Paginable[U], U OrderField](item T, field U) CursorKey {
	key := item.CursorKey(field)
	key.Order = fieldsFingerprint([]OrderBy[U]{{Field: field}})

	return key
}

// samePosition reports whether a and b point at the same row and sort
// values, whatever order fingerprint they carry.
func samePosition(a CursorKey, b CursorKey) bool {
	a.Order = ""
	b.Order = ""

	return a.String() == b.String()
}

func NewPage[T Paginable[U], U OrderField](data []T, c *Cursor[U]) *Page[T, U] {
	pi := &PageInfo{}

	if len(data) == 0 {
		return &Page[T, U]{
			Info: pi,
			Data: data,
		}
	}

	edges := data
	firstFromData := data[0]

	switch c.Position {
	case Head:
		if c.Key != nil {
			if len(edges) == c.Size+2 {
				edges = edges[1 : len(edges)-1]
			} else {
				edges = edges[1:]
			}
		} else if c.Key == nil && len(edges) == c.Size+1 {
			edges = edges[0 : len(edges)-1]
		}

		if c.Key != nil && samePosition(*c.Key, KeyFor(c, firstFromData)) {
			pi.HasPrev = true
		}

		if c.Key != nil && c.Size+2 == len(data) {
			pi.HasNext = true
		} else if c.Key == nil && c.Size+1 == len(data) {
			pi.HasNext = true
		}
	case Tail:
		for i, j := 0, len(edges)-1; i < j; i, j = i+1, j-1 {
			edges[i], edges[j] = edges[j], edges[i]
		}

		if c.Key != nil {
			if len(edges) == c.Size+2 {
				edges = edges[1 : len(edges)-1]
			} else {
				edges = edges[0 : len(edges)-1]
			}
		} else if c.Key == nil && len(edges) == c.Size+1 {
			edges = edges[1:]
		}

		if c.Key != nil && samePosition(*c.Key, KeyFor(c, firstFromData)) {
			pi.HasNext = true
		}

		if c.Key != nil && c.Size+2 == len(data) {
			pi.HasPrev = true
		} else if c.Key == nil && c.Size+1 == len(data) {
			pi.HasPrev = true
		}
	}

	return &Page[T, U]{
		Info:   pi,
		Cursor: c,
		Data:   edges,
	}
}
