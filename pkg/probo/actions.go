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

package probo

// Probo Service Actions
// Format: core:<entity>:<action>
const (
	// Organization actions
	ActionOrganizationGet                  = "core:organization:get"
	ActionOrganizationUpdate               = "core:organization:update"
	ActionOrganizationGetLogoUrl           = "core:organization:get-logo-url"
	ActionOrganizationGetHorizontalLogoUrl = "core:organization:get-horizontal-logo-url"

	// OrganizationContext actions
	ActionOrganizationContextGet    = "core:organization-context:get"
	ActionOrganizationContextUpdate = "core:organization-context:update"

	// ThirdParty actions
	ActionThirdPartyList    = "core:thirdParty:list"
	ActionThirdPartyGet     = "core:thirdParty:get"
	ActionThirdPartyCreate  = "core:thirdParty:create"
	ActionThirdPartyUpdate  = "core:thirdParty:update"
	ActionThirdPartyDelete  = "core:thirdParty:delete"
	ActionThirdPartyVet     = "core:thirdParty:vet"
	ActionThirdPartyPublish = "core:thirdParty:publish"

	// ThirdPartyRelation actions
	ActionThirdPartyRelationCreate = "core:thirdParty-relation:create"
	ActionThirdPartyRelationList   = "core:thirdParty-relation:list"

	// ThirdPartyContact actions
	ActionThirdPartyContactGet    = "core:thirdParty-contact:get"
	ActionThirdPartyContactList   = "core:thirdParty-contact:list"
	ActionThirdPartyContactCreate = "core:thirdParty-contact:create"
	ActionThirdPartyContactUpdate = "core:thirdParty-contact:update"
	ActionThirdPartyContactDelete = "core:thirdParty-contact:delete"

	// ThirdPartyService actions
	ActionThirdPartyServiceGet    = "core:thirdParty-service:get"
	ActionThirdPartyServiceList   = "core:thirdParty-service:list"
	ActionThirdPartyServiceCreate = "core:thirdParty-service:create"
	ActionThirdPartyServiceUpdate = "core:thirdParty-service:update"
	ActionThirdPartyServiceDelete = "core:thirdParty-service:delete"

	// ThirdPartyComplianceReport actions
	ActionThirdPartyComplianceReportGet    = "core:thirdParty-compliance-report:get"
	ActionThirdPartyComplianceReportList   = "core:thirdParty-compliance-report:list"
	ActionThirdPartyComplianceReportUpload = "core:thirdParty-compliance-report:upload"
	ActionThirdPartyComplianceReportDelete = "core:thirdParty-compliance-report:delete"

	// ThirdPartyAgreement actions
	ActionThirdPartyAgreementGet    = "core:thirdParty-agreement:get"
	ActionThirdPartyAgreementList   = "core:thirdParty-agreement:list"
	ActionThirdPartyAgreementUpload = "core:thirdParty-agreement:upload"
	ActionThirdPartyAgreementUpdate = "core:thirdParty-agreement:update"
	ActionThirdPartyAgreementDelete = "core:thirdParty-agreement:delete"

	// ThirdPartyRiskAssessment actions
	ActionThirdPartyRiskAssessmentCreate = "core:thirdParty-risk-assessment:create"
	ActionThirdPartyRiskAssessmentList   = "core:thirdParty-risk-assessment:list"

	// Framework actions
	ActionFrameworkGet    = "core:framework:get"
	ActionFrameworkList   = "core:framework:list"
	ActionFrameworkCreate = "core:framework:create"
	ActionFrameworkUpdate = "core:framework:update"
	ActionFrameworkDelete = "core:framework:delete"
	ActionFrameworkExport = "core:framework:export"
	ActionFrameworkImport = "core:framework:import"

	// Control actions
	ActionControlGet                          = "core:control:get"
	ActionControlList                         = "core:control:list"
	ActionControlCreate                       = "core:control:create"
	ActionControlUpdate                       = "core:control:update"
	ActionControlDelete                       = "core:control:delete"
	ActionControlInternalControlMappingCreate = "core:control:create-internal-control-mapping"
	ActionControlInternalControlMappingDelete = "core:control:delete-internal-control-mapping"
	ActionControlDocumentMappingCreate        = "core:control:create-document-mapping"
	ActionControlDocumentMappingDelete        = "core:control:delete-document-mapping"
	ActionControlAuditMappingCreate           = "core:control:create-audit-mapping"
	ActionControlAuditMappingDelete           = "core:control:delete-audit-mapping"
	ActionControlObligationMappingCreate      = "core:control:create-obligation-mapping"
	ActionControlObligationMappingDelete      = "core:control:delete-obligation-mapping"

	// Internal control actions
	ActionInternalControlGet                     = "core:internal-control:get"
	ActionInternalControlList                    = "core:internal-control:list"
	ActionInternalControlCreate                  = "core:internal-control:create"
	ActionInternalControlUpdate                  = "core:internal-control:update"
	ActionInternalControlDelete                  = "core:internal-control:delete"
	ActionInternalControlEvidenceUpload          = "core:internal-control:upload-evidence"
	ActionInternalControlImport                  = "core:internal-control:import"
	ActionInternalControlDocumentMappingCreate   = "core:internal-control:create-document-mapping"
	ActionInternalControlDocumentMappingDelete   = "core:internal-control:delete-document-mapping"
	ActionInternalControlThirdPartyMappingCreate = "core:internal-control:create-third-party-mapping"
	ActionInternalControlThirdPartyMappingDelete = "core:internal-control:delete-third-party-mapping"

	// Evidence actions
	ActionEvidenceList   = "core:evidence:list"
	ActionEvidenceDelete = "core:evidence:delete"

	// Document actions
	ActionDocumentGet       = "core:document:get"
	ActionDocumentList      = "core:document:list"
	ActionDocumentCreate    = "core:document:create"
	ActionDocumentUpdate    = "core:document:update"
	ActionDocumentDelete    = "core:document:delete"
	ActionDocumentArchive   = "core:document:archive"
	ActionDocumentUnarchive = "core:document:unarchive"
	// Document comment actions
	ActionDocumentComment        = "core:document:comment"
	ActionDocumentCommentUpdate  = "core:document:comment-update"
	ActionDocumentCommentDelete  = "core:document:comment-delete"
	ActionDocumentCommentResolve = "core:document:comment-resolve"

	// Document suggestion actions
	ActionDocumentSuggest       = "core:document:suggest"
	ActionDocumentSuggestAccept = "core:document:suggest-accept"
	ActionDocumentSuggestReject = "core:document:suggest-reject"

	// DocumentVersion actions
	ActionDocumentVersionGet          = "core:document-version:get"
	ActionDocumentVersionList         = "core:document-version:list"
	ActionDocumentVersionExportPDF    = "core:document-version:export-pdf"
	ActionDocumentVersionSign         = "core:document-version:sign"
	ActionDocumentVersionVoidApproval = "core:document-version:void-approval"
	ActionDocumentVersionApprove      = "core:document-version:approve"
	ActionDocumentVersionReject       = "core:document-version:reject"
	ActionDocumentVersionApprovalList = "core:document-version:approval-list"
	ActionDocumentVersionPublish      = "core:document-version:publish"

	// DocumentRevision actions
	ActionDocumentRevisionGet  = "core:document-revision:get"
	ActionDocumentRevisionList = "core:document-revision:list"

	// EmployeeDocument actions
	ActionEmployeeDocumentGet              = "core:employee-document:get"
	ActionEmployeeDocumentList             = "core:employee-document:list"
	ActionEmployeeDocumentVersionExportPDF = "core:employee-document-version:export-pdf"

	// DocumentVersionSignature actions
	ActionDocumentVersionSignatureRequest = "core:document-version-signature:request"
	ActionDocumentVersionCancelSignature  = "core:document-version-signature:cancel"
	ActionDocumentVersionSignatureGet     = "core:document-version-signature:get"
	ActionDocumentVersionSignatureList    = "core:document-version-signature:list"

	// Risk actions
	ActionRiskGet                          = "risk-management:risk:get"
	ActionRiskList                         = "risk-management:risk:list"
	ActionRiskCreate                       = "risk-management:risk:create"
	ActionRiskUpdate                       = "risk-management:risk:update"
	ActionRiskDelete                       = "risk-management:risk:delete"
	ActionRiskInternalControlMappingCreate = "risk-management:risk:create-internal-control-mapping"
	ActionRiskInternalControlMappingDelete = "risk-management:risk:delete-internal-control-mapping"
	ActionRiskDocumentMappingCreate        = "risk-management:risk:create-document-mapping"
	ActionRiskDocumentMappingDelete        = "risk-management:risk:delete-document-mapping"
	ActionRiskObligationMappingCreate      = "risk-management:risk:create-obligation-mapping"
	ActionRiskObligationMappingDelete      = "risk-management:risk:delete-obligation-mapping"
	ActionRiskPublish                      = "risk-management:risk:publish"

	// Asset actions
	ActionAssetGet     = "core:asset:get"
	ActionAssetList    = "core:asset:list"
	ActionAssetCreate  = "core:asset:create"
	ActionAssetUpdate  = "core:asset:update"
	ActionAssetDelete  = "core:asset:delete"
	ActionAssetPublish = "core:asset:publish"
	ActionAssetRefresh = "core:asset:refresh"

	// Datum actions
	ActionDatumGet     = "core:datum:get"
	ActionDatumList    = "core:datum:list"
	ActionDatumCreate  = "core:datum:create"
	ActionDatumUpdate  = "core:datum:update"
	ActionDatumDelete  = "core:datum:delete"
	ActionDatumPublish = "core:datum:publish"

	// Audit actions
	ActionAuditGet                    = "core:audit:get"
	ActionAuditList                   = "core:audit:list"
	ActionAuditCreate                 = "core:audit:create"
	ActionAuditUpdate                 = "core:audit:update"
	ActionAuditDelete                 = "core:audit:delete"
	ActionAuditReportUpload           = "core:audit:upload-report"
	ActionAuditReportDelete           = "core:audit:delete-report"
	ActionAuditFrameworkMappingCreate = "core:audit:create-framework-mapping"
	ActionAuditFrameworkMappingDelete = "core:audit:delete-framework-mapping"

	// Audit program actions
	ActionAuditProgramGet    = "core:audit-program:get"
	ActionAuditProgramList   = "core:audit-program:list"
	ActionAuditProgramCreate = "core:audit-program:create"
	ActionAuditProgramUpdate = "core:audit-program:update"
	ActionAuditProgramDelete = "core:audit-program:delete"

	// Report actions
	ActionReportGet            = "core:report:get"
	ActionReportGetReportUrl   = "core:report:get-report-url"
	ActionReportDownloadUrlGet = "core:report:get-download-url"

	// Finding actions
	ActionFindingGet                = "core:finding:get"
	ActionFindingList               = "core:finding:list"
	ActionFindingCreate             = "core:finding:create"
	ActionFindingUpdate             = "core:finding:update"
	ActionFindingDelete             = "core:finding:delete"
	ActionFindingAuditMappingCreate = "core:finding:create-audit-mapping"
	ActionFindingAuditMappingDelete = "core:finding:delete-audit-mapping"
	ActionFindingPublish            = "core:finding:publish"

	// TreatmentPlan actions
	ActionTreatmentPlanGet                  = "core:treatment-plan:get"
	ActionTreatmentPlanList                 = "core:treatment-plan:list"
	ActionTreatmentPlanCreate               = "core:treatment-plan:create"
	ActionTreatmentPlanUpdate               = "core:treatment-plan:update"
	ActionTreatmentPlanDelete               = "core:treatment-plan:delete"
	ActionTreatmentPlanFindingMappingCreate = "core:treatment-plan:create-finding-mapping"
	ActionTreatmentPlanFindingMappingDelete = "core:treatment-plan:delete-finding-mapping"
	ActionTreatmentPlanTaskMappingCreate    = "core:treatment-plan:create-task-mapping"
	ActionTreatmentPlanTaskMappingUpdate    = "core:treatment-plan:update-task-mapping"
	ActionTreatmentPlanTaskMappingDelete    = "core:treatment-plan:delete-task-mapping"
	ActionTreatmentPlanPublish              = "core:treatment-plan:publish"

	// Obligation actions
	ActionObligationGet     = "core:obligation:get"
	ActionObligationList    = "core:obligation:list"
	ActionObligationCreate  = "core:obligation:create"
	ActionObligationUpdate  = "core:obligation:update"
	ActionObligationDelete  = "core:obligation:delete"
	ActionObligationPublish = "core:obligation:publish"

	// BusinessFunction actions
	ActionBusinessFunctionGet     = "core:business-function:get"
	ActionBusinessFunctionList    = "core:business-function:list"
	ActionBusinessFunctionCreate  = "core:business-function:create"
	ActionBusinessFunctionUpdate  = "core:business-function:update"
	ActionBusinessFunctionDelete  = "core:business-function:delete"
	ActionBusinessFunctionPublish = "core:business-function:publish"

	// AiSystem actions
	ActionAiSystemGet     = "core:ai-system:get"
	ActionAiSystemList    = "core:ai-system:list"
	ActionAiSystemCreate  = "core:ai-system:create"
	ActionAiSystemUpdate  = "core:ai-system:update"
	ActionAiSystemDelete  = "core:ai-system:delete"
	ActionAiSystemPublish = "core:ai-system:publish"

	// ProcessingActivity actions
	ActionProcessingActivityList    = "core:processing-activity:list"
	ActionProcessingActivityGet     = "core:processing-activity:get"
	ActionProcessingActivityCreate  = "core:processing-activity:create"
	ActionProcessingActivityUpdate  = "core:processing-activity:update"
	ActionProcessingActivityDelete  = "core:processing-activity:delete"
	ActionProcessingActivityPublish = "core:processing-activity:publish"

	// File actions
	ActionFileGet    = "core:file:get"
	ActionFileUpload = "core:file:upload"

	// Connector actions
	ActionConnectorInitiate = "core:connector:initiate"

	// SlackConnection actions
	ActionSlackConnectionList = "core:slack-connection:list"

	// Connector actions (generic)
	ActionConnectorCreate   = "core:connector:create"
	ActionConnectorUpdate   = "core:connector:update"
	ActionConnectorGet      = "core:connector:get"
	ActionConnectorList     = "core:connector:list"
	ActionConnectorDelete   = "core:connector:delete"
	ActionConnectorDiscover = "core:connector:discover"

	// DataProtectionImpactAssessment actions
	ActionDataProtectionImpactAssessmentList    = "core:data-protection-impact-assessment:list"
	ActionDataProtectionImpactAssessmentGet     = "core:data-protection-impact-assessment:get"
	ActionDataProtectionImpactAssessmentCreate  = "core:data-protection-impact-assessment:create"
	ActionDataProtectionImpactAssessmentUpdate  = "core:data-protection-impact-assessment:update"
	ActionDataProtectionImpactAssessmentDelete  = "core:data-protection-impact-assessment:delete"
	ActionDataProtectionImpactAssessmentPublish = "core:data-protection-impact-assessment:publish"

	// TransferImpactAssessment actions
	ActionTransferImpactAssessmentList    = "core:transfer-impact-assessment:list"
	ActionTransferImpactAssessmentGet     = "core:transfer-impact-assessment:get"
	ActionTransferImpactAssessmentCreate  = "core:transfer-impact-assessment:create"
	ActionTransferImpactAssessmentUpdate  = "core:transfer-impact-assessment:update"
	ActionTransferImpactAssessmentDelete  = "core:transfer-impact-assessment:delete"
	ActionTransferImpactAssessmentPublish = "core:transfer-impact-assessment:publish"

	// RightsRequest actions
	ActionRightsRequestList   = "core:rights-request:list"
	ActionRightsRequestGet    = "core:rights-request:get"
	ActionRightsRequestCreate = "core:rights-request:create"
	ActionRightsRequestUpdate = "core:rights-request:update"
	ActionRightsRequestDelete = "core:rights-request:delete"

	// StatementOfApplicability actions
	ActionStatementOfApplicabilityList    = "core:statement-of-applicability:list"
	ActionStatementOfApplicabilityGet     = "core:statement-of-applicability:get"
	ActionStatementOfApplicabilityCreate  = "core:statement-of-applicability:create"
	ActionStatementOfApplicabilityUpdate  = "core:statement-of-applicability:update"
	ActionStatementOfApplicabilityDelete  = "core:statement-of-applicability:delete"
	ActionStatementOfApplicabilityPublish = "core:statement-of-applicability:publish"

	ActionApplicabilityStatementGet    = "core:applicability-statement:get"
	ActionApplicabilityStatementList   = "core:applicability-statement:list"
	ActionApplicabilityStatementCreate = "core:applicability-statement:create"
	ActionApplicabilityStatementUpdate = "core:applicability-statement:update"
	ActionApplicabilityStatementDelete = "core:applicability-statement:delete"

	// WebhookSubscription actions
	ActionWebhookSubscriptionList   = "core:webhook-subscription:list"
	ActionWebhookSubscriptionGet    = "core:webhook-subscription:get"
	ActionWebhookSubscriptionCreate = "core:webhook-subscription:create"
	ActionWebhookSubscriptionUpdate = "core:webhook-subscription:update"
	ActionWebhookSubscriptionDelete = "core:webhook-subscription:delete"

	// CookieBanner actions
	ActionCookieBannerGet        = "core:cookie-banner:get"
	ActionCookieBannerList       = "core:cookie-banner:list"
	ActionCookieBannerCreate     = "core:cookie-banner:create"
	ActionCookieBannerUpdate     = "core:cookie-banner:update"
	ActionCookieBannerDelete     = "core:cookie-banner:delete"
	ActionCookieBannerActivate   = "core:cookie-banner:activate"
	ActionCookieBannerDeactivate = "core:cookie-banner:deactivate"

	ActionCookieBannerRegeneratePolicy = "core:cookie-banner:regenerate-policy"

	// CookieBannerVersion actions
	ActionCookieBannerVersionGet     = "core:cookie-banner-version:get"
	ActionCookieBannerVersionList    = "core:cookie-banner-version:list"
	ActionCookieBannerVersionPublish = "core:cookie-banner-version:publish"

	// CookieCategory actions
	ActionCookieCategoryGet    = "core:cookie-category:get"
	ActionCookieCategoryList   = "core:cookie-category:list"
	ActionCookieCategoryCreate = "core:cookie-category:create"
	ActionCookieCategoryUpdate = "core:cookie-category:update"
	ActionCookieCategoryDelete = "core:cookie-category:delete"

	// Cookie actions
	ActionCookieGet    = "core:cookie:get"
	ActionCookieList   = "core:cookie:list"
	ActionCookieCreate = "core:cookie:create"
	ActionCookieUpdate = "core:cookie:update"
	ActionCookieDelete = "core:cookie:delete"

	// TrackerPattern actions
	ActionTrackerPatternGet    = "core:tracker-pattern:get"
	ActionTrackerPatternList   = "core:tracker-pattern:list"
	ActionTrackerPatternCreate = "core:tracker-pattern:create"
	ActionTrackerPatternUpdate = "core:tracker-pattern:update"
	ActionTrackerPatternDelete = "core:tracker-pattern:delete"

	// TrackerResource actions
	ActionTrackerResourceGet    = "core:tracker-resource:get"
	ActionTrackerResourceList   = "core:tracker-resource:list"
	ActionTrackerResourceCreate = "core:tracker-resource:create"
	ActionTrackerResourceUpdate = "core:tracker-resource:update"
	ActionTrackerResourceDelete = "core:tracker-resource:delete"

	// CookieConsentRecord actions
	ActionCookieConsentRecordList = "core:cookie-consent-record:list"

	// CommonThirdParty actions (global catalog, no organization scope).
	ActionCommonThirdPartyGet  = "core:common-third-party:get"
	ActionCommonThirdPartyList = "core:common-third-party:list"

	// CommonGVLVendor actions (global IAB GVL catalog, no organization scope).
	ActionCommonGVLVendorList = "core:common-gvl-vendor:list"

	// ElectronicSignature actions (tenant-scoped via the related document
	// version signature / compliance portal access).
	ActionElectronicSignatureGet = "core:electronic-signature:get"

	// DocumentSigningConfig actions.
	ActionDocumentSigningConfigGet      = "core:document-signing-config:get"
	ActionDocumentSigningConfigList     = "core:document-signing-config:list"
	ActionDocumentSigningConfigCreate   = "core:document-signing-config:create"
	ActionDocumentSigningConfigUpdate   = "core:document-signing-config:update"
	ActionDocumentSigningConfigActivate = "core:document-signing-config:activate"
	ActionDocumentSigningConfigArchive  = "core:document-signing-config:archive"

	// ClickwrapAcceptance actions.
	ActionClickwrapAcceptanceGet    = "core:clickwrap-acceptance:get"
	ActionClickwrapAcceptanceList   = "core:clickwrap-acceptance:list"
	ActionClickwrapAcceptanceRevoke = "core:clickwrap-acceptance:revoke"

	// ClickwrapSubject actions.
	ActionClickwrapSubjectGet  = "core:clickwrap-subject:get"
	ActionClickwrapSubjectList = "core:clickwrap-subject:list"

	// OrganizationSigningSecret actions.
	ActionOrganizationSigningSecretGet    = "core:organization-signing-secret:get"
	ActionOrganizationSigningSecretRotate = "core:organization-signing-secret:rotate"

	// DataPlaneRequestLog actions.
	ActionDataPlaneRequestLogGet = "core:data-plane-request-log:get"
)
