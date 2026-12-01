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

package docgen

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"html"
	"html/template"
	"io"
	"strings"
	"time"

	documentstyle "go.probo.inc/probo/packages/document-style"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/html2pdf"
	"go.probo.inc/probo/pkg/prosemirror"
	"go.probo.inc/probo/pkg/richtext"
)

// CSS pixels per millimeter: Chrome prints 96 CSS pixels per inch.
const pixelsPerMillimeter = 96 / 25.4

var (
	//go:embed template.html
	htmlTemplateContent string

	//go:embed signature_page_template.html
	signaturePageTemplateContent string

	templateFuncs = template.FuncMap{
		"now":                  func() time.Time { return time.Now() },
		"eq":                   func(a, b any) bool { return a == b },
		"add":                  func(a, b int) int { return a + b },
		"string":               func(v fmt.Stringer) string { return v.String() },
		"lower":                func(s string) string { return strings.ToLower(s) },
		"classificationString": func(c Classification) string { return string(c) },
		"boolToYesNo": func(b *bool) string {
			if b == nil {
				return ""
			}

			if *b {
				return "yes"
			}

			return "no"
		},
		"derefString": func(s *string) string {
			if s == nil {
				return ""
			}

			return *s
		},
		"boolToYesNoDash": func(b *bool) string {
			if b == nil {
				return "-"
			}

			if *b {
				return "Yes"
			}

			return "No"
		},
		"imgTag": func(src, alt, class string) template.HTML {
			return template.HTML(fmt.Sprintf(`<img src="%s" alt="%s" class="%s">`, html.EscapeString(src), html.EscapeString(alt), html.EscapeString(class)))
		},
		"formatLawfulBasis": func(basis coredata.ProcessingActivityLawfulBasis) string {
			switch basis {
			case coredata.ProcessingActivityLawfulBasisConsent:
				return "Consent"
			case coredata.ProcessingActivityLawfulBasisContractualNecessity:
				return "Contractual Necessity"
			case coredata.ProcessingActivityLawfulBasisLegalObligation:
				return "Legal Obligation"
			case coredata.ProcessingActivityLawfulBasisLegitimateInterest:
				return "Legitimate Interest"
			case coredata.ProcessingActivityLawfulBasisPublicTask:
				return "Public Task"
			case coredata.ProcessingActivityLawfulBasisVitalInterests:
				return "Vital Interests"
			default:
				return basis.String()
			}
		},
		"formatSpecialOrCriminalData": func(data coredata.ProcessingActivitySpecialOrCriminalDatum) string {
			switch data {
			case coredata.ProcessingActivitySpecialOrCriminalDatumYes:
				return "Yes"
			case coredata.ProcessingActivitySpecialOrCriminalDatumNo:
				return "No"
			case coredata.ProcessingActivitySpecialOrCriminalDatumPossible:
				return "Possible"
			default:
				return data.String()
			}
		},
		"formatTransferSafeguard": func(safeguard *coredata.ProcessingActivityTransferSafeguard) string {
			if safeguard == nil {
				return ""
			}

			switch *safeguard {
			case coredata.ProcessingActivityTransferSafeguardStandardContractualClauses:
				return "Standard Contractual Clauses"
			case coredata.ProcessingActivityTransferSafeguardBindingCorporateRules:
				return "Binding Corporate Rules"
			case coredata.ProcessingActivityTransferSafeguardAdequacyDecision:
				return "Adequacy Decision"
			case coredata.ProcessingActivityTransferSafeguardDerogations:
				return "Derogations"
			case coredata.ProcessingActivityTransferSafeguardCodesOfConduct:
				return "Codes of Conduct"
			case coredata.ProcessingActivityTransferSafeguardCertificationMechanisms:
				return "Certification Mechanisms"
			default:
				return safeguard.String()
			}
		},
		"formatDPIANeeded": func(needed coredata.ProcessingActivityDataProtectionImpactAssessment) string {
			switch needed {
			case coredata.ProcessingActivityDataProtectionImpactAssessmentNeeded:
				return "Yes"
			case coredata.ProcessingActivityDataProtectionImpactAssessmentNotNeeded:
				return "No"
			default:
				return needed.String()
			}
		},
		"formatTIANeeded": func(needed coredata.ProcessingActivityTransferImpactAssessment) string {
			switch needed {
			case coredata.ProcessingActivityTransferImpactAssessmentNeeded:
				return "Yes"
			case coredata.ProcessingActivityTransferImpactAssessmentNotNeeded:
				return "No"
			default:
				return needed.String()
			}
		},
		"formatRole": func(role coredata.ProcessingActivityRole) string {
			switch role {
			case coredata.ProcessingActivityRoleController:
				return "Controller"
			case coredata.ProcessingActivityRoleProcessor:
				return "Processor"
			default:
				return role.String()
			}
		},
		"formatResidualRisk": func(risk *coredata.DataProtectionImpactAssessmentResidualRisk) string {
			if risk == nil {
				return ""
			}

			switch *risk {
			case coredata.DataProtectionImpactAssessmentResidualRiskLow:
				return "Low"
			case coredata.DataProtectionImpactAssessmentResidualRiskMedium:
				return "Medium"
			case coredata.DataProtectionImpactAssessmentResidualRiskHigh:
				return "High"
			default:
				return risk.String()
			}
		},
	}

	documentTemplate = template.Must(template.New("document").Funcs(templateFuncs).Parse(htmlTemplateContent))

	signaturePageTemplate = template.Must(template.New("signaturePage").Funcs(templateFuncs).Parse(signaturePageTemplateContent))
)

type (
	Classification string

	DocumentData struct {
		Title                       string
		Content                     json.RawMessage // ProseMirror/Tiptap document JSON; use ProseMirrorJSONToHTML for HTML
		Major                       int
		Minor                       int
		Classification              Classification
		Approvers                   []string
		Description                 string
		PublishedAt                 *time.Time
		CompanyHorizontalLogoBase64 string
		Landscape                   bool
		BaseURL                     string
	}

	// pageLayout is the PageLayout of paginate.js, in CSS pixels.
	pageLayout struct {
		PageHeight   float64 `json:"pageHeight"`
		MarginTop    float64 `json:"marginTop"`
		MarginBottom float64 `json:"marginBottom"`
		Gap          float64 `json:"gap"`
	}

	SignatureData struct {
		SignedBy    string
		SignedAt    *time.Time
		State       coredata.DocumentVersionSignatureState
		RequestedAt time.Time
	}

	SignaturePageData struct {
		Signatures []SignatureData
		Landscape  bool
	}

	StatementOfApplicabilityData struct {
		Title            string
		OrganizationName string
		CreatedAt        time.Time
		TotalControls    int
		Rows             []SOARow
	}

	SOARow struct {
		FrameworkName        string
		ControlSection       string
		ControlName          string
		Applicability        string
		Justification        string
		MaturityLevel        string
		NotImplJustification string
		Regulatory           string
		Contractual          string
		BestPractice         string
		RiskAssessment       string
	}

	DataListData struct {
		Title            string
		OrganizationName string
		CreatedAt        time.Time
		TotalData        int
		Rows             []DataListRow
	}

	DataListRow struct {
		Name           string
		Classification string
		Owner          string
		ThirdParties   string
	}

	AssetListData struct {
		Title            string
		OrganizationName string
		CreatedAt        time.Time
		TotalAssets      int
		Rows             []AssetListRow
	}

	AssetListRow struct {
		Name            string
		AssetType       string
		Amount          int
		DataTypesStored string
		Owner           string
		ThirdParties    string
	}

	RiskListData struct {
		Title            string
		OrganizationName string
		CreatedAt        time.Time
		TotalRisks       int
		Rows             []RiskListRow
	}

	RiskListRow struct {
		Name        string
		Description string
		Category    string
		Note        string
	}

	RiskAnalysisData struct {
		Title            string
		OrganizationName string
		CreatedAt        time.Time
		Period           string
		Description      string
		Matrix           RiskAnalysisMatrix
		MaxScore         int
		ScoreBands       string
		TotalPlans       int
		Rows             []RiskAnalysisRow
		Diagrams         []RiskAnalysisDiagram
	}

	RiskAnalysisMatrix struct {
		Size   string
		Charts []RiskAnalysisMatrixChart
	}

	RiskAnalysisMatrixChart struct {
		Title string
		HTML  string
	}

	RiskAnalysisRow struct {
		ReferenceID        string
		Name               string
		Description        string
		Category           string
		Treatment          string
		Owner              string
		InherentLikelihood string
		InherentImpact     string
		InherentRiskScore  string
		ResidualLikelihood string
		ResidualImpact     string
		ResidualRiskScore  string
		InternalControls   []RiskAnalysisInternalControl
	}

	RiskAnalysisInternalControl struct {
		Name  string
		State string
	}

	RiskAnalysisDiagram struct {
		Name      string
		Mermaid   string
		Scenarios []RiskAnalysisScenario
	}

	RiskAnalysisScenario struct {
		Name        string
		Description string
		Risks       []string
		Threats     []string
	}

	FindingListData struct {
		Title            string
		OrganizationName string
		CreatedAt        time.Time
		TotalFindings    int
		Rows             []FindingListRow
	}

	FindingListRow struct {
		ReferenceID        string
		Title              string
		Kind               string
		Description        string
		Source             string
		IdentifiedOn       string
		RootCause          string
		CorrectiveAction   string
		EffectivenessCheck string
		Status             string
		Priority           string
		Owner              string
		DueDate            string
	}

	ObligationListData struct {
		Title            string
		OrganizationName string
		CreatedAt        time.Time
		TotalObligations int
		Rows             []ObligationListRow
	}

	ObligationListRow struct {
		Area                   string
		Source                 string
		Requirement            string
		ActionsToBeImplemented string
		Status                 string
		Type                   string
		Regulator              string
		Owner                  string
		DueDate                string
	}

	BusinessFunctionListData struct {
		Title                  string
		OrganizationName       string
		CreatedAt              time.Time
		TotalBusinessFunctions int
		Rows                   []BusinessFunctionListRow
	}

	BusinessFunctionListRow struct {
		ReferenceID     string
		Name            string
		Classification  string
		MTD             string
		RTO             string
		RPO             string
		ImpactTolerance string
		Notes           string
		Owner           string
		Assets          string
		ThirdParties    string
	}

	AiSystemListData struct {
		Title            string
		OrganizationName string
		CreatedAt        time.Time
		TotalAiSystems   int
		Rows             []AiSystemListRow
	}

	AiSystemListRow struct {
		Name                    string
		Version                 string
		CompanyRoles            string
		Status                  string
		Owner                   string
		Source                  string
		Purpose                 string
		IntendedUseCases        string
		AutonomyLevel           string
		HumanOversightMechanism string
		RiskClassification      string
		KeyStakeholders         string
		DataSourcesAndType      string
		DeploymentDate          string
		LastReviewDate          string
		NextReviewDate          string
		Notes                   string
	}

	ProcessingActivityListData struct {
		Title                     string
		OrganizationName          string
		CreatedAt                 time.Time
		TotalProcessingActivities int
		Rows                      []ProcessingActivityListRow
	}

	ProcessingActivityListRow struct {
		Name                                 string
		Purpose                              string
		Role                                 string
		DataSubjectCategory                  string
		PersonalDataCategory                 string
		SpecialOrCriminalData                string
		LawfulBasis                          string
		ConsentEvidenceLink                  string
		Recipients                           string
		Location                             string
		InternationalTransfers               string
		TransferSafeguards                   string
		RetentionPeriod                      string
		SecurityMeasures                     string
		DataProtectionImpactAssessmentNeeded string
		TransferImpactAssessmentNeeded       string
		LastReviewDate                       string
		NextReviewDate                       string
		DataProtectionOfficer                string
		ThirdParties                         string
	}

	DataProtectionImpactAssessmentListData struct {
		Title                                string
		OrganizationName                     string
		CreatedAt                            time.Time
		TotalDataProtectionImpactAssessments int
		Rows                                 []DataProtectionImpactAssessmentListRow
	}

	DataProtectionImpactAssessmentListRow struct {
		ProcessingActivityName      string
		Description                 string
		NecessityAndProportionality string
		PotentialRisk               string
		Mitigations                 string
		ResidualRisk                string
	}

	TransferImpactAssessmentListData struct {
		Title                          string
		OrganizationName               string
		CreatedAt                      time.Time
		TotalTransferImpactAssessments int
		Rows                           []TransferImpactAssessmentListRow
	}

	TransferImpactAssessmentListRow struct {
		ProcessingActivityName string
		DataSubjects           string
		Transfer               string
		LegalMechanism         string
		LocalLawRisk           string
		SupplementaryMeasures  string
	}

	ThirdPartyListData struct {
		Title             string
		OrganizationName  string
		CreatedAt         time.Time
		TotalThirdParties int
		Rows              []ThirdPartyListRow
	}

	ThirdPartyListRow struct {
		Name                          string
		LegalName                     string
		Description                   string
		Category                      string
		HeadquarterAddress            string
		WebsiteURL                    string
		PrivacyPolicyURL              string
		ServiceLevelAgreementURL      string
		DataProcessingAgreementURL    string
		BusinessAssociateAgreementURL string
		SubprocessorsListURL          string
		StatusPageURL                 string
		TermsOfServiceURL             string
		SecurityPageURL               string
		TrustPageURL                  string
		Certifications                string
		Countries                     string
		Administrators                string
		Services                      []ThirdPartyListService
		Contacts                      []ThirdPartyListContact
		RiskAnalyses                  []ThirdPartyListRiskAssessment
		ComplianceReports             []ThirdPartyListComplianceReport
		BusinessAssociateAgreement    *ThirdPartyListAgreement
		DataPrivacyAgreement          *ThirdPartyListAgreement
	}

	ThirdPartyListService struct {
		Name        string
		Description string
	}

	ThirdPartyListContact struct {
		FullName string
		Email    string
		Phone    string
		Role     string
	}

	ThirdPartyListRiskAssessment struct {
		AssessedAt      string
		ExpiresAt       string
		DataSensitivity string
		BusinessImpact  string
		Notes           string
		// NotesBlocks is a comma-separated sequence of ProseMirror block
		// nodes (no surrounding array brackets), ready to splice into the
		// third-party register JSON template after the "Notes:" label.
		// Populated by BuildThirdPartyListDocument from Notes markdown.
		NotesBlocks string
	}

	ThirdPartyListComplianceReport struct {
		ReportName string
		ReportDate string
		ValidUntil string
	}

	ThirdPartyListAgreement struct {
		ValidFrom  string
		ValidUntil string
	}

	TrackerPolicyData struct {
		OrganizationName  string
		WebsiteOrigin     string
		PrivacyPolicyURL  string
		ConsentExpiryDays int
		Categories        []TrackerPolicyCategory
		ThirdParties      []TrackerPolicyThirdParty
	}

	TrackerPolicyCategory struct {
		Name        string
		Description string
		Necessary   bool
		Trackers    []TrackerPolicyTracker
	}

	TrackerPolicyTracker struct {
		Name     string
		Type     string
		Purpose  string
		Duration string
	}

	TrackerPolicyThirdParty struct {
		Name             string
		Description      string
		PrivacyPolicyURL string
	}
)

func BoolLabel(v bool) string {
	if v {
		return "Yes"
	}

	return "No"
}

func MaturityLabel(l coredata.ControlMaturityLevel) string {
	switch l {
	case coredata.ControlMaturityLevelNone:
		return "0 - None"
	case coredata.ControlMaturityLevelInitial:
		return "1 - Initial"
	case coredata.ControlMaturityLevelManaged:
		return "2 - Managed"
	case coredata.ControlMaturityLevelDefined:
		return "3 - Defined"
	case coredata.ControlMaturityLevelQuantitativelyManaged:
		return "4 - Quantitatively Managed"
	case coredata.ControlMaturityLevelOptimizing:
		return "5 - Optimizing"
	}

	return "Not set"
}

const (
	ClassificationPublic       Classification = "PUBLIC"
	ClassificationInternal     Classification = "INTERNAL"
	ClassificationConfidential Classification = "CONFIDENTIAL"
	ClassificationSecret       Classification = "SECRET"
)

// ProseMirrorJSONToHTML converts ProseMirror/Tiptap document JSON to the HTML
// fragment of a printed document, in the document editor's markup.
// On parse or render failure it returns a single escaped paragraph with the raw input.
func ProseMirrorJSONToHTML(content json.RawMessage) template.HTML {
	s := strings.TrimSpace(string(content))
	if s == "" {
		return template.HTML("")
	}

	node, err := prosemirror.Parse(s)
	if err != nil {
		return template.HTML(fmt.Sprintf("<p>%s</p>", html.EscapeString(s)))
	}

	htmlStr, err := richtext.DocumentPrintHTML.Render(node)
	if err != nil {
		return template.HTML(fmt.Sprintf("<p>%s</p>", html.EscapeString(s)))
	}

	return template.HTML(htmlStr)
}

// pageSizeMm returns the printed page size for an orientation.
func pageSizeMm(landscape bool) (width, height float64) {
	geometry := documentstyle.PageGeometry
	if landscape {
		return geometry.PageHeightMm, geometry.PageWidthMm
	}

	return geometry.PageWidthMm, geometry.PageHeightMm
}

func RenderHTML(data DocumentData) ([]byte, error) {
	body := ProseMirrorJSONToHTML(data.Content)
	width, height := pageSizeMm(data.Landscape)
	margin := documentstyle.PageGeometry.MarginMm
	// Mermaid weighs megabytes; only documents with a diagram load it.
	hasMermaid := strings.Contains(string(body), `class="mermaid-preview mermaid"`)

	page := struct {
		DocumentData
		BodyHTML        template.HTML
		FontsCSS        template.CSS
		ContentCSS      template.CSS
		PrintCSS        template.CSS
		PaginateJS      template.JS
		MermaidConfigJS template.JS
		MermaidJS       template.JS
		HasMermaid      bool
		PageWidthMm     float64
		PageMarginMm    float64
		PageLayout      pageLayout
	}{
		DocumentData:    data,
		BodyHTML:        body,
		FontsCSS:        template.CSS(documentstyle.FontsCSS),
		ContentCSS:      template.CSS(documentstyle.ContentCSS),
		PrintCSS:        template.CSS(documentstyle.PrintCSS),
		PaginateJS:      template.JS(documentstyle.PaginateJS),
		MermaidConfigJS: template.JS(documentstyle.MermaidConfigJS),
		HasMermaid:      hasMermaid,
		PageWidthMm:     width,
		PageMarginMm:    margin,
		PageLayout: pageLayout{
			PageHeight:   height * pixelsPerMillimeter,
			MarginTop:    margin * pixelsPerMillimeter,
			MarginBottom: margin * pixelsPerMillimeter,
		},
	}

	if hasMermaid {
		page.MermaidJS = template.JS(documentstyle.MermaidJS)
	}

	var buf bytes.Buffer
	if err := documentTemplate.Execute(&buf, page); err != nil {
		return nil, fmt.Errorf("cannot execute template: %w", err)
	}

	return buf.Bytes(), nil
}

// RenderDocumentPDF prints a document on pages that match the document
// editor's: same page geometry, stylesheet, fonts and page break algorithm.
func RenderDocumentPDF(
	ctx context.Context,
	converter *html2pdf.Converter,
	data DocumentData,
) ([]byte, error) {
	htmlContent, err := RenderHTML(data)
	if err != nil {
		return nil, fmt.Errorf("cannot render document HTML: %w", err)
	}

	orientation := html2pdf.OrientationPortrait
	if data.Landscape {
		orientation = html2pdf.OrientationLandscape
	}

	margin := html2pdf.NewMarginMillimeters(documentstyle.PageGeometry.MarginMm)

	pdfReader, err := converter.GeneratePDF(
		ctx,
		htmlContent,
		html2pdf.RenderConfig{
			PageFormat:        html2pdf.PageFormatA4,
			Orientation:       orientation,
			MarginTop:         margin,
			MarginBottom:      margin,
			MarginLeft:        margin,
			MarginRight:       margin,
			PrintBackground:   true,
			Scale:             1.0,
			WaitForExpression: "window.__documentReady === true",
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot generate document PDF: %w", err)
	}

	pdfData, err := io.ReadAll(pdfReader)
	if err != nil {
		return nil, fmt.Errorf("cannot read document PDF: %w", err)
	}

	return pdfData, nil
}

func RenderSignaturePageHTML(data SignaturePageData) ([]byte, error) {
	var buf bytes.Buffer
	if err := signaturePageTemplate.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("cannot execute signature page template: %w", err)
	}

	return buf.Bytes(), nil
}
