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

package coredata

import (
	"encoding"
	"fmt"
)

// AuditProgramStatus is derived from the certificate window and the linked
// audits. It is never stored.
type AuditProgramStatus string

const (
	AuditProgramStatusNotCertified AuditProgramStatus = "NOT_CERTIFIED"
	AuditProgramStatusCertified    AuditProgramStatus = "CERTIFIED"
	AuditProgramStatusDueSoon      AuditProgramStatus = "DUE_SOON"
	AuditProgramStatusOverdue      AuditProgramStatus = "OVERDUE"
	AuditProgramStatusExpiring     AuditProgramStatus = "EXPIRING"
	AuditProgramStatusExpired      AuditProgramStatus = "EXPIRED"
)

var (
	_ fmt.Stringer             = AuditProgramStatus("")
	_ encoding.TextMarshaler   = AuditProgramStatus("")
	_ encoding.TextUnmarshaler = (*AuditProgramStatus)(nil)
)

func AuditProgramStatuses() []AuditProgramStatus {
	return []AuditProgramStatus{
		AuditProgramStatusNotCertified,
		AuditProgramStatusCertified,
		AuditProgramStatusDueSoon,
		AuditProgramStatusOverdue,
		AuditProgramStatusExpiring,
		AuditProgramStatusExpired,
	}
}

func (v AuditProgramStatus) IsValid() bool {
	switch v {
	case
		AuditProgramStatusNotCertified,
		AuditProgramStatusCertified,
		AuditProgramStatusDueSoon,
		AuditProgramStatusOverdue,
		AuditProgramStatusExpiring,
		AuditProgramStatusExpired:
		return true
	}

	return false
}

func (v AuditProgramStatus) String() string {
	return string(v)
}

func (v AuditProgramStatus) MarshalText() ([]byte, error) {
	return []byte(v.String()), nil
}

func (v *AuditProgramStatus) UnmarshalText(text []byte) error {
	val := AuditProgramStatus(text)
	if !val.IsValid() {
		return fmt.Errorf("invalid AuditProgramStatus value: %q", string(text))
	}

	*v = val

	return nil
}
