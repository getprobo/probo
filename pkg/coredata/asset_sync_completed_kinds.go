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
	"database/sql/driver"
	"encoding/binary"
	"fmt"
	"strings"
)

// AssetSyncCompletedKinds is the text[] column completed_kinds. The
// values are free strings, not a Postgres enum. A nil or empty list
// is written as "{}", because a finished sync stores an empty array,
// not NULL.
type AssetSyncCompletedKinds []string

var _ driver.Valuer = AssetSyncCompletedKinds(nil)

func (kinds AssetSyncCompletedKinds) Value() (driver.Value, error) {
	if len(kinds) == 0 {
		return "{}", nil
	}

	var result strings.Builder
	result.WriteString("{")

	for i, kind := range kinds {
		if i > 0 {
			result.WriteString(",")
		}

		fmt.Fprintf(&result, "%q", kind)
	}

	result.WriteString("}")

	return result.String(), nil
}

func (kinds *AssetSyncCompletedKinds) Scan(value any) error {
	switch v := value.(type) {
	case nil:
		*kinds = AssetSyncCompletedKinds{}

		return nil
	case string:
		return kinds.scanFromString(v)
	case []byte:
		if len(v) == 0 || v[0] == '{' {
			return kinds.scanFromString(string(v))
		}

		return kinds.scanFromBinary(v)
	default:
		return fmt.Errorf("unsupported type for AssetSyncCompletedKinds: %T", value)
	}
}

// FTR: scanFromBinary reads the PostgreSQL binary array layout. text[] is
// delivered in that layout, while a text-format value uses braces.
func (kinds *AssetSyncCompletedKinds) scanFromBinary(src []byte) error {
	if len(src) < 12 {
		return fmt.Errorf("completed_kinds array is too short")
	}

	dimensions := int(binary.BigEndian.Uint32(src[0:4]))
	if dimensions > 1 {
		return fmt.Errorf("completed_kinds array has %d dimensions", dimensions)
	}

	offset := 12
	count := 0

	if dimensions == 1 {
		if len(src) < offset+8 {
			return fmt.Errorf("completed_kinds array header is too short")
		}

		count = int(int32(binary.BigEndian.Uint32(src[offset : offset+4])))
		offset += 8

		if count < 0 || count > (len(src)-offset)/4 {
			return fmt.Errorf("completed_kinds array claims %d elements", count)
		}
	}

	result := make(AssetSyncCompletedKinds, 0, count)

	for i := range count {
		if len(src) < offset+4 {
			return fmt.Errorf("completed_kinds element %d length is missing", i)
		}

		n := int(int32(binary.BigEndian.Uint32(src[offset : offset+4])))
		offset += 4

		if n < 0 {
			return fmt.Errorf("completed_kinds element %d is null", i)
		}

		if len(src) < offset+n {
			return fmt.Errorf("completed_kinds element %d is truncated", i)
		}

		result = append(result, string(src[offset:offset+n]))
		offset += n
	}

	*kinds = result

	return nil
}

func (kinds *AssetSyncCompletedKinds) scanFromString(str string) error {
	str = strings.TrimSpace(str)
	if str == "{}" || str == "" {
		*kinds = AssetSyncCompletedKinds{}

		return nil
	}

	if strings.HasPrefix(str, "{") && strings.HasSuffix(str, "}") {
		str = str[1 : len(str)-1]
	}

	parts := strings.Split(str, ",")
	result := make(AssetSyncCompletedKinds, len(parts))

	for i, part := range parts {
		part = strings.TrimSpace(part)

		if strings.HasPrefix(part, `"`) && strings.HasSuffix(part, `"`) {
			part = part[1 : len(part)-1]
		}

		result[i] = part
	}

	*kinds = result

	return nil
}
