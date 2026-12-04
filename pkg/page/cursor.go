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
	"errors"
	"hash/fnv"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

type (
	// Cursor is one page request. OrderBy lists the order levels, most
	// significant first; each later level breaks ties in the ones before it.
	Cursor[T OrderField] struct {
		Size     int
		Position Position
		Key      *CursorKey
		OrderBy  []OrderBy[T]
	}

	Position string

	OrderBy[T OrderField] struct {
		Field     T
		Direction OrderDirection
	}
)

const (
	DefaultCursorSize = 25
	MaxCursorSize     = 500

	Tail Position = "TAIL"
	Head Position = "HEAD"
)

var ErrCursorOrderMismatch = errors.New("cursor was issued for a different order")

// NewCursor returns a cursor ordered by order, then by each of more as a
// tie-breaker, most significant first.
func NewCursor[T OrderField](size int, from *CursorKey, pos Position, order OrderBy[T], more ...OrderBy[T]) *Cursor[T] {
	if size <= 0 {
		size = DefaultCursorSize
	} else if size > MaxCursorSize {
		size = MaxCursorSize
	}

	return &Cursor[T]{
		Size:     size,
		Key:      from,
		Position: pos,
		OrderBy:  append([]OrderBy[T]{order}, more...),
	}
}

// CheckKey returns ErrCursorOrderMismatch when the cursor key was built for
// another order than c's, since resuming it would land on the wrong row. A
// key built by KeyForField only pins its fields, so either direction of
// them accepts it. A key without an order fingerprint predates fingerprints
// and is accepted.
func (c *Cursor[T]) CheckKey() error {
	if c.Key == nil || c.Key.Order == "" {
		return nil
	}

	if len(c.Key.Values) != len(c.OrderBy) {
		return ErrCursorOrderMismatch
	}

	if c.Key.Order != orderFingerprint(c.OrderBy) && c.Key.Order != fieldsFingerprint(c.OrderBy) {
		return ErrCursorOrderMismatch
	}

	return nil
}

func orderFingerprint[T OrderField](orderBy []OrderBy[T]) string {
	h := fnv.New32a()
	for _, level := range orderBy {
		_, _ = h.Write([]byte(level.Field.String()))
		_, _ = h.Write([]byte{':'})
		_, _ = h.Write([]byte(level.Direction))
		_, _ = h.Write([]byte{','})
	}

	return strconv.FormatUint(uint64(h.Sum32()), 36)
}

func fieldsFingerprint[T OrderField](orderBy []OrderBy[T]) string {
	fields := make([]OrderBy[T], len(orderBy))
	for i, level := range orderBy {
		fields[i] = OrderBy[T]{Field: level.Field}
	}

	return orderFingerprint(fields)
}

func (c *Cursor[T]) SQLFragment() string {
	levels := c.OrderBy
	// NULLs sort after every real value. A reverse page flips that with the scan.
	nullsLast := c.Position != Tail

	tieBreak := "id"
	tieDirection := c.sqlDirection(levels[len(levels)-1].Direction)

	nulls := " NULLS FIRST"
	if nullsLast {
		nulls = " NULLS LAST"
	}

	terms := make([]string, 0, len(levels)+1)
	for _, level := range levels {
		terms = append(terms, level.Field.Column()+" "+c.sqlDirection(level.Direction)+nulls)
	}

	terms = append(terms, tieBreak+" "+tieDirection)

	where := "TRUE"
	if c.Key != nil {
		where = c.keysetWhere(levels, tieBreak, tieDirection, nullsLast)
	}

	return where + " ORDER BY " + strings.Join(terms, ", ") + " LIMIT @cursor_limit"
}

func (c *Cursor[T]) SQLArguments() pgx.NamedArgs {
	var size = c.Size
	if c.Key == nil {
		size += 1
	} else {
		size += 2
	}

	arguments := pgx.NamedArgs{
		"cursor_limit": size,
	}

	if c.Key == nil {
		return arguments
	}

	arguments["cursor_id"] = c.Key.ID

	for i, value := range c.keyValues(len(c.OrderBy)) {
		if value != nil {
			arguments[cursorValueParam(i)] = value
		}
	}

	return arguments
}

// keyValues returns the sort values the key carries for the first levels
// order levels. A key from a shorter order resumes on the levels it has.
func (c *Cursor[T]) keyValues(levels int) []any {
	values := c.Key.Values
	if len(values) > levels {
		values = values[:levels]
	}

	return values
}

func (c *Cursor[T]) keysetWhere(levels []OrderBy[T], tieBreak string, tieDirection string, nullsLast bool) string {
	values := c.keyValues(len(levels))

	if len(levels) == 1 {
		field := levels[0].Field.Column()

		return cursorWhere(
			field,
			cursorValue(field, cursorValueParam(0)),
			tieBreak,
			tieDirection,
			nullsLast,
			values[0] == nil,
		)
	}

	keyLevels := make([]keyLevel, len(values))
	for i, value := range values {
		column := levels[i].Field.Column()
		keyLevels[i] = keyLevel{
			column:    column,
			value:     cursorValue(column, cursorValueParam(i)),
			direction: c.sqlDirection(levels[i].Direction),
			valueNull: value == nil,
		}
	}

	return multiLevelWhere(keyLevels, tieBreak, tieDirection, nullsLast)
}

func cursorValueParam(level int) string {
	if level == 0 {
		return "cursor_field_value"
	}

	return "cursor_field_value_" + strconv.Itoa(level)
}

// cursorValue keeps the cursor key's raw value. When Column is a single-argument
// call such as section_title_sort_key(section_title), the comparison applies
// that same function to the bound value.
func cursorValue(column string, param string) string {
	name, arg, ok := sqlCall(column)
	if !ok || !sqlIdent(name) || !sqlIdent(arg) {
		return "@" + param
	}

	return name + "(@" + param + ")"
}

func sqlCall(column string) (string, string, bool) {
	open := strings.IndexByte(column, '(')
	if open <= 0 || !strings.HasSuffix(column, ")") || strings.Contains(column[open+1:], "(") {
		return "", "", false
	}

	return column[:open], column[open+1 : len(column)-1], true
}

func sqlIdent(s string) bool {
	if s == "" {
		return false
	}

	for i, r := range s {
		letter := r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')

		digit := r >= '0' && r <= '9'
		if !letter && (i == 0 || !digit) {
			return false
		}
	}

	return true
}

func (c *Cursor[T]) sqlDirection(direction OrderDirection) string {
	switch {
	case direction == OrderDirectionAsc && c.Position == Head:
		return "ASC"
	case direction == OrderDirectionDesc && c.Position == Head:
		return "DESC"
	case direction == OrderDirectionAsc && c.Position == Tail:
		return "DESC"
	case direction == OrderDirectionDesc && c.Position == Tail:
		return "ASC"
	default:
		return ""
	}
}

func cursorWhere(field string, value string, tieBreak string, direction string, nullsLast bool, valueNull bool) string {
	cmp := ">="
	idExclude := tieBreak + " < @cursor_id"

	if direction == "DESC" {
		cmp = "<="
		idExclude = tieBreak + " > @cursor_id"
	}

	matched := "(" + field + " " + cmp + " " + value + ") AND NOT (" + field + " = " + value + " AND " + idExclude + ")"

	if !nullsLast {
		if valueNull {
			return "NOT (" + field + " IS NULL AND " + idExclude + ")"
		}

		return matched
	}

	if valueNull {
		return field + " IS NULL AND NOT (" + idExclude + ")"
	}

	return "(" + field + " IS NULL OR (" + matched + "))"
}

// keyLevel is one order level of a multi-level keyset comparison. direction
// is the SQL direction of the scan, already flipped for a Tail cursor.
type keyLevel struct {
	column    string
	value     string
	direction string
	valueNull bool
}

func (l keyLevel) equal() string {
	if l.valueNull {
		return l.column + " IS NULL"
	}

	return l.column + " = " + l.value
}

// after is the condition for a row to sort strictly after the key on this
// level alone. It is empty when no row can.
func (l keyLevel) after(nullsLast bool) string {
	cmp := ">"
	if l.direction == "DESC" {
		cmp = "<"
	}

	switch {
	case nullsLast && l.valueNull:
		return ""
	case nullsLast:
		return "(" + l.column + " " + cmp + " " + l.value + " OR " + l.column + " IS NULL)"
	case l.valueNull:
		return l.column + " IS NOT NULL"
	default:
		return l.column + " " + cmp + " " + l.value
	}
}

// multiLevelWhere keeps the key row and every row after it in scan order. A
// row is after the key when it ties on the first levels and sorts after on the
// next one, or ties on every level and sorts at or after on the id.
func multiLevelWhere(levels []keyLevel, tieBreak string, tieDirection string, nullsLast bool) string {
	var (
		branches []string
		ties     []string
	)

	branch := func(last string) string {
		parts := append(append([]string{}, ties...), last)

		return "(" + strings.Join(parts, " AND ") + ")"
	}

	for _, level := range levels {
		if after := level.after(nullsLast); after != "" {
			branches = append(branches, branch(after))
		}

		ties = append(ties, level.equal())
	}

	cmp := ">="
	if tieDirection == "DESC" {
		cmp = "<="
	}

	branches = append(branches, branch(tieBreak+" "+cmp+" @cursor_id"))

	return "(" + strings.Join(branches, " OR ") + ")"
}
