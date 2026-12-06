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

type DocumentReviewOutcome string

const (
	DocumentReviewOutcomeNoChanges     DocumentReviewOutcome = "NO_CHANGES"
	DocumentReviewOutcomeUpdated       DocumentReviewOutcome = "UPDATED"
	DocumentReviewOutcomeChangesNeeded DocumentReviewOutcome = "CHANGES_NEEDED"
)

var (
	_ fmt.Stringer             = DocumentReviewOutcome("")
	_ encoding.TextMarshaler   = DocumentReviewOutcome("")
	_ encoding.TextUnmarshaler = (*DocumentReviewOutcome)(nil)
)

func DocumentReviewOutcomes() []DocumentReviewOutcome {
	return []DocumentReviewOutcome{
		DocumentReviewOutcomeNoChanges,
		DocumentReviewOutcomeUpdated,
		DocumentReviewOutcomeChangesNeeded,
	}
}

func (o DocumentReviewOutcome) IsValid() bool {
	switch o {
	case DocumentReviewOutcomeNoChanges,
		DocumentReviewOutcomeUpdated,
		DocumentReviewOutcomeChangesNeeded:
		return true
	}

	return false
}

func (o DocumentReviewOutcome) String() string {
	return string(o)
}

func (o DocumentReviewOutcome) MarshalText() ([]byte, error) {
	return []byte(o.String()), nil
}

func (o *DocumentReviewOutcome) UnmarshalText(text []byte) error {
	value := DocumentReviewOutcome(text)
	if !value.IsValid() {
		return fmt.Errorf("invalid DocumentReviewOutcome value: %q", string(text))
	}

	*o = value

	return nil
}
