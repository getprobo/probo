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
)

type AccessInventorySnapshotCaptureStatus string

const (
	AccessInventorySnapshotCaptureStatusQueued  AccessInventorySnapshotCaptureStatus = "QUEUED"
	AccessInventorySnapshotCaptureStatusRunning AccessInventorySnapshotCaptureStatus = "RUNNING"
	AccessInventorySnapshotCaptureStatusSuccess AccessInventorySnapshotCaptureStatus = "SUCCESS"
	AccessInventorySnapshotCaptureStatusFailed  AccessInventorySnapshotCaptureStatus = "FAILED"
)

var (
	_ fmt.Stringer             = AccessInventorySnapshotCaptureStatus("")
	_ encoding.TextMarshaler   = AccessInventorySnapshotCaptureStatus("")
	_ encoding.TextUnmarshaler = (*AccessInventorySnapshotCaptureStatus)(nil)
)

func AccessInventorySnapshotCaptureStatuses() []AccessInventorySnapshotCaptureStatus {
	return []AccessInventorySnapshotCaptureStatus{
		AccessInventorySnapshotCaptureStatusQueued,
		AccessInventorySnapshotCaptureStatusRunning,
		AccessInventorySnapshotCaptureStatusSuccess,
		AccessInventorySnapshotCaptureStatusFailed,
	}
}

func (v AccessInventorySnapshotCaptureStatus) IsValid() bool {
	switch v {
	case
		AccessInventorySnapshotCaptureStatusQueued,
		AccessInventorySnapshotCaptureStatusRunning,
		AccessInventorySnapshotCaptureStatusSuccess,
		AccessInventorySnapshotCaptureStatusFailed:
		return true
	}

	return false
}

func (v AccessInventorySnapshotCaptureStatus) String() string {
	return string(v)
}

func (v AccessInventorySnapshotCaptureStatus) MarshalText() ([]byte, error) {
	return []byte(v.String()), nil
}

func (v *AccessInventorySnapshotCaptureStatus) UnmarshalText(text []byte) error {
	val := AccessInventorySnapshotCaptureStatus(text)
	if !val.IsValid() {
		return fmt.Errorf("invalid AccessInventorySnapshotCaptureStatus value: %q", string(text))
	}

	*v = val

	return nil
}

func (s AccessInventorySnapshotCaptureStatus) IsTerminal() bool {
	return s == AccessInventorySnapshotCaptureStatusSuccess ||
		s == AccessInventorySnapshotCaptureStatusFailed
}
