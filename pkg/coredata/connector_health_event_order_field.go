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

package coredata

import (
	"encoding"
	"fmt"

	"go.probo.inc/probo/pkg/page"
)

type ConnectorHealthEventOrderField string

const (
	ConnectorHealthEventOrderFieldObservedAt ConnectorHealthEventOrderField = "OBSERVED_AT"
)

var (
	_ page.OrderField          = ConnectorHealthEventOrderField("")
	_ page.NullableOrderField  = ConnectorHealthEventOrderField("")
	_ fmt.Stringer             = ConnectorHealthEventOrderField("")
	_ encoding.TextMarshaler   = ConnectorHealthEventOrderField("")
	_ encoding.TextUnmarshaler = (*ConnectorHealthEventOrderField)(nil)
)

func ConnectorHealthEventOrderFields() []ConnectorHealthEventOrderField {
	return []ConnectorHealthEventOrderField{
		ConnectorHealthEventOrderFieldObservedAt,
	}
}

func (v ConnectorHealthEventOrderField) IsValid() bool {
	return isValidOrderField(v, ConnectorHealthEventOrderFields())
}

func (v ConnectorHealthEventOrderField) String() string {
	return string(v)
}

func (v ConnectorHealthEventOrderField) MarshalText() ([]byte, error) {
	return []byte(v.String()), nil
}

func (v *ConnectorHealthEventOrderField) UnmarshalText(text []byte) error {
	return unmarshalOrderField(v, text, ConnectorHealthEventOrderFields())
}

func (p ConnectorHealthEventOrderField) Column() string {
	switch p {
	case ConnectorHealthEventOrderFieldObservedAt:
		return "observed_at"
	}

	panic(fmt.Sprintf("unsupported order by: %s", p))
}

func (p ConnectorHealthEventOrderField) Nullable() bool {
	switch p {
	case ConnectorHealthEventOrderFieldObservedAt:
		return false
	}

	return true
}
