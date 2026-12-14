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

type MitigationOrderField string

const (
	MitigationOrderFieldCreatedAt         MitigationOrderField = "CREATED_AT"
	MitigationOrderFieldTreatment         MitigationOrderField = "TREATMENT"
	MitigationOrderFieldCategory          MitigationOrderField = "CATEGORY"
	MitigationOrderFieldInherentRiskScore MitigationOrderField = "INHERENT_RISK_SCORE"
	MitigationOrderFieldResidualRiskScore MitigationOrderField = "RESIDUAL_RISK_SCORE"
)

var (
	_ page.OrderField          = MitigationOrderField("")
	_ fmt.Stringer             = MitigationOrderField("")
	_ encoding.TextMarshaler   = MitigationOrderField("")
	_ encoding.TextUnmarshaler = (*MitigationOrderField)(nil)
)

func MitigationOrderFields() []MitigationOrderField {
	return []MitigationOrderField{
		MitigationOrderFieldCreatedAt,
		MitigationOrderFieldTreatment,
		MitigationOrderFieldCategory,
		MitigationOrderFieldInherentRiskScore,
		MitigationOrderFieldResidualRiskScore,
	}
}

func (v MitigationOrderField) IsValid() bool {
	return isValidOrderField(v, MitigationOrderFields())
}

func (v MitigationOrderField) String() string {
	return string(v)
}

func (v MitigationOrderField) MarshalText() ([]byte, error) {
	return []byte(v.String()), nil
}

func (v *MitigationOrderField) UnmarshalText(text []byte) error {
	return unmarshalOrderField(v, text, MitigationOrderFields())
}

func (p MitigationOrderField) Column() string {
	switch p {
	case MitigationOrderFieldCreatedAt:
		return "created_at"
	case MitigationOrderFieldTreatment:
		return "treatment"
	case MitigationOrderFieldCategory:
		return "category"
	case MitigationOrderFieldInherentRiskScore:
		return "inherent_risk_score"
	case MitigationOrderFieldResidualRiskScore:
		return "residual_risk_score"
	default:
		panic(fmt.Sprintf("unsupported order by: %s", p))
	}
}
