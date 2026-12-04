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
	"encoding/base64"
	"encoding/json"
	"errors"

	"go.probo.inc/probo/pkg/gid"
)

// CursorKey is the position of one row in a paginated scan. Values holds the
// row's sort value for each order level, most significant first. Order
// fingerprints the order the key was built for; Cursor.CheckKey compares it.
type CursorKey struct {
	ID     gid.GID
	Values []any
	Order  string
}

// cursorKeyWire is the encoded form of a CursorKey. Keys issued before
// order fingerprints are a JSON array [id, value, ...] and still decode.
type cursorKeyWire struct {
	ID     string `json:"i"`
	Values []any  `json:"v"`
	Order  string `json:"o,omitempty"`
}

// StringCursorKey is a cursor key for string IDs
type StringCursorKey struct {
	ID    string
	Value any
}

var (
	CursorKeyNil CursorKey

	ErrInvalidFormat = errors.New("invalid format")
)

func ParseCursorKey(s string) (CursorKey, error) {
	data, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return CursorKeyNil, ErrInvalidFormat
	}

	var ck CursorKey
	if err := ck.UnmarshalBinary(data); err != nil {
		return CursorKeyNil, ErrInvalidFormat
	}

	return ck, nil
}

// NewCursorKey returns the key of row id with value for the primary order
// level and each of more for the levels after it.
func NewCursorKey(id gid.GID, value any, more ...any) CursorKey {
	return CursorKey{
		ID:     id,
		Values: append([]any{value}, more...),
	}
}

func (ck CursorKey) Bytes() []byte {
	data, _ := ck.MarshalBinary()
	return data
}

func (ck CursorKey) String() string {
	data, err := ck.MarshalBinary()
	if err != nil {
		return ""
	}

	return base64.RawURLEncoding.EncodeToString(data)
}

// FieldValue returns the sort value of the primary order level.
func (ck CursorKey) FieldValue() any {
	if len(ck.Values) == 0 {
		return nil
	}

	return ck.Values[0]
}

func (ck CursorKey) MarshalText() ([]byte, error) {
	return []byte(ck.String()), nil
}

func (ck *CursorKey) UnmarshalText(data []byte) error {
	newCk, err := ParseCursorKey(string(data))
	if err != nil {
		return err
	}

	*ck = newCk

	return nil
}

func (ck CursorKey) MarshalBinary() ([]byte, error) {
	return json.Marshal(
		cursorKeyWire{
			ID:     ck.ID.String(),
			Values: ck.Values,
			Order:  ck.Order,
		},
	)
}

func (ck *CursorKey) UnmarshalBinary(data []byte) error {
	var wire cursorKeyWire
	if err := json.Unmarshal(data, &wire); err != nil {
		if err := unmarshalLegacyCursorKey(data, &wire); err != nil {
			return err
		}
	}

	if len(wire.Values) == 0 {
		return ErrInvalidFormat
	}

	id, err := gid.ParseGID(wire.ID)
	if err != nil {
		return ErrInvalidFormat
	}

	ck.ID = id
	ck.Values = wire.Values
	ck.Order = wire.Order

	return nil
}

func unmarshalLegacyCursorKey(data []byte, wire *cursorKeyWire) error {
	var arr []any
	if err := json.Unmarshal(data, &arr); err != nil {
		return err
	}

	if len(arr) < 2 {
		return ErrInvalidFormat
	}

	id, ok := arr[0].(string)
	if !ok {
		return ErrInvalidFormat
	}

	wire.ID = id
	wire.Values = arr[1:]

	return nil
}

func (ck CursorKey) MarshalJSON() ([]byte, error) {
	return json.Marshal(ck.String())
}

func (ck *CursorKey) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}

	parsed, err := ParseCursorKey(s)
	if err != nil {
		return err
	}

	*ck = parsed

	return nil
}
