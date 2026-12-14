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
	"database/sql"
	"encoding"
	"fmt"
)

type ComplianceFrameworkStatus string

const (
	ComplianceFrameworkStatusCompliant  ComplianceFrameworkStatus = "COMPLIANT"
	ComplianceFrameworkStatusInProgress ComplianceFrameworkStatus = "IN_PROGRESS"
)

var (
	_ fmt.Stringer             = ComplianceFrameworkStatus("")
	_ encoding.TextMarshaler   = ComplianceFrameworkStatus("")
	_ encoding.TextUnmarshaler = (*ComplianceFrameworkStatus)(nil)
	_ sql.Scanner              = (*ComplianceFrameworkStatus)(nil)
)

func ComplianceFrameworkStatuses() []ComplianceFrameworkStatus {
	return []ComplianceFrameworkStatus{
		ComplianceFrameworkStatusCompliant,
		ComplianceFrameworkStatusInProgress,
	}
}

func (s ComplianceFrameworkStatus) IsValid() bool {
	switch s {
	case
		ComplianceFrameworkStatusCompliant,
		ComplianceFrameworkStatusInProgress:
		return true
	}

	return false
}

func (s ComplianceFrameworkStatus) String() string {
	return string(s)
}

func (s ComplianceFrameworkStatus) MarshalText() ([]byte, error) {
	return []byte(s.String()), nil
}

func (s *ComplianceFrameworkStatus) UnmarshalText(text []byte) error {
	val := ComplianceFrameworkStatus(text)
	if !val.IsValid() {
		return fmt.Errorf("invalid ComplianceFrameworkStatus value: %q", string(text))
	}

	*s = val

	return nil
}

func (s *ComplianceFrameworkStatus) Scan(value any) error {
	if value == nil {
		*s = ""
		return nil
	}

	switch v := value.(type) {
	case string:
		*s = ComplianceFrameworkStatus(v)
	case []byte:
		*s = ComplianceFrameworkStatus(v)
	default:
		return fmt.Errorf("cannot scan %T into ComplianceFrameworkStatus", value)
	}

	return nil
}
