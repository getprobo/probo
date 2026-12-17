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

type (
	MDMCommandKind  string
	MDMCommandState string
)

const (
	MDMCommandKindLock  MDMCommandKind = "LOCK"
	MDMCommandKindErase MDMCommandKind = "ERASE"

	MDMCommandStateAwaitingEmail MDMCommandState = "AWAITING_EMAIL"
	MDMCommandStateQueued        MDMCommandState = "QUEUED"
	MDMCommandStateAcknowledged  MDMCommandState = "ACKNOWLEDGED"
	MDMCommandStateFailed        MDMCommandState = "FAILED"
	MDMCommandStateExpired       MDMCommandState = "EXPIRED"
)

var (
	_ fmt.Stringer             = MDMCommandKind("")
	_ encoding.TextMarshaler   = MDMCommandKind("")
	_ encoding.TextUnmarshaler = (*MDMCommandKind)(nil)
	_ fmt.Stringer             = MDMCommandState("")
	_ encoding.TextMarshaler   = MDMCommandState("")
	_ encoding.TextUnmarshaler = (*MDMCommandState)(nil)
)

func (v MDMCommandKind) IsValid() bool {
	switch v {
	case MDMCommandKindLock, MDMCommandKindErase:
		return true
	}

	return false
}

func (v MDMCommandKind) String() string {
	return string(v)
}

func (v MDMCommandKind) MarshalText() ([]byte, error) {
	return []byte(v.String()), nil
}

func (v *MDMCommandKind) UnmarshalText(text []byte) error {
	val := MDMCommandKind(text)
	if !val.IsValid() {
		return fmt.Errorf("invalid MDMCommandKind value: %q", string(text))
	}

	*v = val

	return nil
}

func (v MDMCommandState) IsValid() bool {
	switch v {
	case MDMCommandStateAwaitingEmail,
		MDMCommandStateQueued,
		MDMCommandStateAcknowledged,
		MDMCommandStateFailed,
		MDMCommandStateExpired:
		return true
	}

	return false
}

func (v MDMCommandState) String() string {
	return string(v)
}

func (v MDMCommandState) MarshalText() ([]byte, error) {
	return []byte(v.String()), nil
}

func (v *MDMCommandState) UnmarshalText(text []byte) error {
	val := MDMCommandState(text)
	if !val.IsValid() {
		return fmt.Errorf("invalid MDMCommandState value: %q", string(text))
	}

	*v = val

	return nil
}
