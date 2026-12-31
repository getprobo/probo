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

type (
	AccessInventorySnapshotResourceOrderField string
)

const (
	AccessInventorySnapshotResourceOrderFieldCreatedAt AccessInventorySnapshotResourceOrderField = "CREATED_AT"
)

var (
	_ page.OrderField          = AccessInventorySnapshotResourceOrderField("")
	_ fmt.Stringer             = AccessInventorySnapshotResourceOrderField("")
	_ encoding.TextMarshaler   = AccessInventorySnapshotResourceOrderField("")
	_ encoding.TextUnmarshaler = (*AccessInventorySnapshotResourceOrderField)(nil)
)

func AccessInventorySnapshotResourceOrderFields() []AccessInventorySnapshotResourceOrderField {
	return []AccessInventorySnapshotResourceOrderField{
		AccessInventorySnapshotResourceOrderFieldCreatedAt,
	}
}

func (v AccessInventorySnapshotResourceOrderField) IsValid() bool {
	return isValidOrderField(v, AccessInventorySnapshotResourceOrderFields())
}

func (v AccessInventorySnapshotResourceOrderField) String() string {
	return string(v)
}

func (v AccessInventorySnapshotResourceOrderField) MarshalText() ([]byte, error) {
	return []byte(v.String()), nil
}

func (v *AccessInventorySnapshotResourceOrderField) UnmarshalText(text []byte) error {
	return unmarshalOrderField(v, text, AccessInventorySnapshotResourceOrderFields())
}

func (p AccessInventorySnapshotResourceOrderField) Column() string {
	switch p {
	case AccessInventorySnapshotResourceOrderFieldCreatedAt:
		return "created_at"
	}

	panic(fmt.Sprintf("unsupported order by: %s", p))
}
