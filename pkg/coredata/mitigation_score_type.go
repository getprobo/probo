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
	MitigationScoreType string

	RiskAnalysisMatrixCell struct {
		Type       MitigationScoreType `db:"score_type"`
		Likelihood int                 `db:"likelihood"`
		Impact     int                 `db:"impact"`
		Count      int                 `db:"count"`
	}
)

const (
	MitigationScoreTypeInherent MitigationScoreType = "INHERENT"
	MitigationScoreTypeNet      MitigationScoreType = "NET"
	MitigationScoreTypeResidual MitigationScoreType = "RESIDUAL"
)

var (
	_ fmt.Stringer             = MitigationScoreType("")
	_ encoding.TextMarshaler   = MitigationScoreType("")
	_ encoding.TextUnmarshaler = (*MitigationScoreType)(nil)
)

func MitigationScoreTypes() []MitigationScoreType {
	return []MitigationScoreType{
		MitigationScoreTypeInherent,
		MitigationScoreTypeNet,
		MitigationScoreTypeResidual,
	}
}

func (v MitigationScoreType) IsValid() bool {
	switch v {
	case
		MitigationScoreTypeInherent,
		MitigationScoreTypeNet,
		MitigationScoreTypeResidual:
		return true
	}

	return false
}

func (v MitigationScoreType) String() string {
	return string(v)
}

func (v MitigationScoreType) MarshalText() ([]byte, error) {
	return []byte(v.String()), nil
}

func (v *MitigationScoreType) UnmarshalText(text []byte) error {
	val := MitigationScoreType(text)
	if !val.IsValid() {
		return fmt.Errorf("invalid MitigationScoreType value: %q", string(text))
	}

	*v = val

	return nil
}
