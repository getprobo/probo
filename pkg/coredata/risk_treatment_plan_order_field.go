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

type RiskTreatmentPlanOrderField string

const (
	RiskTreatmentPlanOrderFieldCreatedAt         RiskTreatmentPlanOrderField = "CREATED_AT"
	RiskTreatmentPlanOrderFieldTreatment         RiskTreatmentPlanOrderField = "TREATMENT"
	RiskTreatmentPlanOrderFieldCategory          RiskTreatmentPlanOrderField = "CATEGORY"
	RiskTreatmentPlanOrderFieldInherentRiskScore RiskTreatmentPlanOrderField = "INHERENT_RISK_SCORE"
	RiskTreatmentPlanOrderFieldResidualRiskScore RiskTreatmentPlanOrderField = "RESIDUAL_RISK_SCORE"
)

var (
	_ page.OrderField          = RiskTreatmentPlanOrderField("")
	_ fmt.Stringer             = RiskTreatmentPlanOrderField("")
	_ encoding.TextMarshaler   = RiskTreatmentPlanOrderField("")
	_ encoding.TextUnmarshaler = (*RiskTreatmentPlanOrderField)(nil)
)

func RiskTreatmentPlanOrderFields() []RiskTreatmentPlanOrderField {
	return []RiskTreatmentPlanOrderField{
		RiskTreatmentPlanOrderFieldCreatedAt,
		RiskTreatmentPlanOrderFieldTreatment,
		RiskTreatmentPlanOrderFieldCategory,
		RiskTreatmentPlanOrderFieldInherentRiskScore,
		RiskTreatmentPlanOrderFieldResidualRiskScore,
	}
}

func (v RiskTreatmentPlanOrderField) IsValid() bool {
	return isValidOrderField(v, RiskTreatmentPlanOrderFields())
}

func (v RiskTreatmentPlanOrderField) String() string {
	return string(v)
}

func (v RiskTreatmentPlanOrderField) MarshalText() ([]byte, error) {
	return []byte(v.String()), nil
}

func (v *RiskTreatmentPlanOrderField) UnmarshalText(text []byte) error {
	return unmarshalOrderField(v, text, RiskTreatmentPlanOrderFields())
}

func (p RiskTreatmentPlanOrderField) Column() string {
	switch p {
	case RiskTreatmentPlanOrderFieldCreatedAt:
		return "created_at"
	case RiskTreatmentPlanOrderFieldTreatment:
		return "treatment"
	case RiskTreatmentPlanOrderFieldCategory:
		return "category"
	case RiskTreatmentPlanOrderFieldInherentRiskScore:
		return "inherent_risk_score"
	case RiskTreatmentPlanOrderFieldResidualRiskScore:
		return "residual_risk_score"
	default:
		panic(fmt.Sprintf("unsupported order by: %s", p))
	}
}
