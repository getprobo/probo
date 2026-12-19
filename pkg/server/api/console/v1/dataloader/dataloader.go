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

package dataloader

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"time"

	"github.com/vikstrous/dataloadgen"
	"go.probo.inc/probo/pkg/accessreview"
	"go.probo.inc/probo/pkg/complianceportal/management"
	"go.probo.inc/probo/pkg/cookiebanner"
	"go.probo.inc/probo/pkg/coredata"
	employeeportalmgmt "go.probo.inc/probo/pkg/employeeportal/management"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/iam"
	"go.probo.inc/probo/pkg/iam/policy"
	"go.probo.inc/probo/pkg/page"
	"go.probo.inc/probo/pkg/probo"
	"go.probo.inc/probo/pkg/riskmanagement"
	"go.probo.inc/probo/pkg/server/api/authn"
	"go.probo.inc/probo/pkg/server/api/authz"
	"go.probo.inc/probo/pkg/server/gqlx"
	"go.probo.inc/probo/pkg/task"
	"go.probo.inc/probo/pkg/thirdparty"
)

type (
	ctxKey struct{ name string }

	// AuthorizeKey identifies an authorize call. ResourceAttributes is the
	// canonical (sorted-key) JSON encoding of the attributes passed via
	// authz.WithAttr, so calls with the same logical inputs share a key and
	// batch together.
	AuthorizeKey struct {
		ResourceID          gid.GID
		Action              iam.Action
		ResourceAttributes  string
		DryRun              bool
		SkipAssumptionCheck bool
	}

	AuthorizeResult struct {
		Scope *coredata.Scope
	}

	CompliancePortalDocumentKey struct {
		// TenantID (not *Scope) so keys group and cache by tenant identity
		// across authorize calls that allocate distinct Scope pointers.
		TenantID           gid.TenantID
		CompliancePortalID gid.GID
		DocumentID         gid.GID
	}

	EmployeePortalDocumentKey struct {
		TenantID         gid.TenantID
		EmployeePortalID gid.GID
		DocumentID       gid.GID
	}

	CompliancePortalAuditKey struct {
		TenantID           gid.TenantID
		CompliancePortalID gid.GID
		AuditID            gid.GID
	}

	CompliancePortalThirdPartyKey struct {
		TenantID           gid.TenantID
		CompliancePortalID gid.GID
		ThirdPartyID       gid.GID
	}

	CompliancePortalInternalControlKey struct {
		TenantID           gid.TenantID
		CompliancePortalID gid.GID
		InternalControlID  gid.GID
	}

	// OrganizationConnectorKey identifies a connector inside one organization.
	// The organization is part of the key so a same-tenant connector from
	// another organization is not returned for this load.
	OrganizationConnectorKey struct {
		OrganizationID gid.GID
		ConnectorID    gid.GID
	}

	CompliancePortalDocumentAccessByDocumentKey struct {
		TenantID                 gid.TenantID
		CompliancePortalAccessID gid.GID
		DocumentID               gid.GID
	}

	CompliancePortalDocumentAccessByReportFileKey struct {
		TenantID                 gid.TenantID
		CompliancePortalAccessID gid.GID
		ReportFileID             gid.GID
	}

	CompliancePortalDocumentAccessByFileKey struct {
		TenantID                 gid.TenantID
		CompliancePortalAccessID gid.GID
		CompliancePortalFileID   gid.GID
	}

	PageLoadsKey struct {
		CookieBannerID gid.GID
		Days           int
	}

	DailyHitsKey struct {
		PatternID gid.GID
		Days      int
	}

	Loaders struct {
		Organization                               *dataloadgen.Loader[gid.GID, *coredata.Organization]
		Framework                                  *dataloadgen.Loader[gid.GID, *coredata.Framework]
		Control                                    *dataloadgen.Loader[gid.GID, *coredata.Control]
		ConnectorAccount                           *dataloadgen.Loader[gid.GID, *coredata.ConnectorAccount]
		OrganizationConnector                      *dataloadgen.Loader[OrganizationConnectorKey, *coredata.Connector]
		ConnectorUsedBySCIMBridge                  *dataloadgen.Loader[gid.GID, bool]
		ConnectorLatestHealthEvent                 *dataloadgen.Loader[gid.GID, *coredata.ConnectorHealthEvent]
		ThirdParty                                 *dataloadgen.Loader[gid.GID, *coredata.ThirdParty]
		Document                                   *dataloadgen.Loader[gid.GID, *coredata.Document]
		Profile                                    *dataloadgen.Loader[gid.GID, *coredata.MembershipProfile]
		Identity                                   *dataloadgen.Loader[gid.GID, *coredata.Identity]
		Risk                                       *dataloadgen.Loader[gid.GID, *coredata.Risk]
		TreatmentProgress                          *dataloadgen.Loader[gid.GID, riskmanagement.TreatmentProgress]
		InternalControl                            *dataloadgen.Loader[gid.GID, *coredata.InternalControl]
		Task                                       *dataloadgen.Loader[gid.GID, *coredata.Task]
		TaskComment                                *dataloadgen.Loader[gid.GID, *coredata.TaskComment]
		TaskExternalLink                           *dataloadgen.Loader[gid.GID, *coredata.TaskExternalLink]
		File                                       *dataloadgen.Loader[gid.GID, *coredata.File]
		CookieBanner                               *dataloadgen.Loader[gid.GID, *coredata.CookieBanner]
		CookieCategory                             *dataloadgen.Loader[gid.GID, *coredata.CookieCategory]
		DailyPageLoads                             *dataloadgen.Loader[PageLoadsKey, []cookiebanner.DailyPageLoads]
		DailyHits                                  *dataloadgen.Loader[DailyHitsKey, []cookiebanner.DailyHits]
		TrackerPatternObservers                    *dataloadgen.Loader[gid.GID, []coredata.DetectedTrackerObserver]
		CommonTrackerPattern                       *dataloadgen.Loader[gid.GID, *coredata.CommonTrackerPattern]
		CommonThirdParty                           *dataloadgen.Loader[gid.GID, *coredata.CommonThirdParty]
		ThirdPartyAdministratorIDs                 *dataloadgen.Loader[gid.GID, []gid.GID]
		CompliancePortalDocument                   *dataloadgen.Loader[CompliancePortalDocumentKey, *coredata.CompliancePortalDocument]
		EmployeePortalByOrganization               *dataloadgen.Loader[gid.GID, *coredata.EmployeePortal]
		EmployeePortalDocument                     *dataloadgen.Loader[EmployeePortalDocumentKey, *coredata.EmployeePortalDocument]
		CurrentPublishedDocumentVersion            *dataloadgen.Loader[gid.GID, *coredata.DocumentVersion]
		CompliancePortalAudit                      *dataloadgen.Loader[CompliancePortalAuditKey, *coredata.CompliancePortalAudit]
		CompliancePortalDocumentByID               *dataloadgen.Loader[gid.GID, *coredata.CompliancePortalDocument]
		CompliancePortalAuditByID                  *dataloadgen.Loader[gid.GID, *coredata.CompliancePortalAudit]
		CompliancePortalDocumentAccess             *dataloadgen.Loader[gid.GID, *coredata.CompliancePortalDocumentAccess]
		CompliancePortalThirdParty                 *dataloadgen.Loader[CompliancePortalThirdPartyKey, *coredata.CompliancePortalThirdParty]
		CompliancePortalInternalControl            *dataloadgen.Loader[CompliancePortalInternalControlKey, *coredata.CompliancePortalInternalControl]
		CompliancePortalDocumentAccessByDocument   *dataloadgen.Loader[CompliancePortalDocumentAccessByDocumentKey, *coredata.CompliancePortalDocumentAccess]
		CompliancePortalDocumentAccessByReportFile *dataloadgen.Loader[CompliancePortalDocumentAccessByReportFileKey, *coredata.CompliancePortalDocumentAccess]
		CompliancePortalDocumentAccessByFile       *dataloadgen.Loader[CompliancePortalDocumentAccessByFileKey, *coredata.CompliancePortalDocumentAccess]
		Audit                                      *dataloadgen.Loader[gid.GID, *coredata.Audit]
		AuditProgram                               *dataloadgen.Loader[gid.GID, *coredata.AuditProgram]
		AuditProgramNextAuditAt                    *dataloadgen.Loader[gid.GID, *time.Time]
		Authorize                                  *dataloadgen.Loader[AuthorizeKey, AuthorizeResult]
		DocumentCommentsByThread                   *dataloadgen.Loader[gid.GID, []*coredata.DocumentComment]
		DocumentSuggestion                         *dataloadgen.Loader[gid.GID, *coredata.DocumentSuggestion]
		DocumentCommentThreadBySuggestion          *dataloadgen.Loader[gid.GID, *coredata.DocumentCommentThread]
		LatestAccessSourceSyncRun                  *dataloadgen.Loader[gid.GID, *coredata.AccessSourceSyncRun]
	}

	batchFetcher struct {
		probo            *probo.Service
		iam              *iam.Service
		cookieBanner     *cookiebanner.Service
		thirdParty       *thirdparty.Service
		compliancePortal *management.Service
		employeePortal   *employeeportalmgmt.Service
		riskManagement   *riskmanagement.Service
		task             *task.Service
		accessReview     *accessreview.Service
	}
)

var loadersKey = &ctxKey{name: "dataloaders"}

func FromContext(ctx context.Context) *Loaders {
	return ctx.Value(loadersKey).(*Loaders)
}

func NewMiddleware(
	proboSvc *probo.Service,
	iamSvc *iam.Service,
	cookieBannerSvc *cookiebanner.Service,
	thirdPartySvc *thirdparty.Service,
	compliancePortalSvc *management.Service,
	riskManagementSvc *riskmanagement.Service,
	taskSvc *task.Service,
	employeePortalSvc *employeeportalmgmt.Service,
	accessReviewSvc *accessreview.Service,
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				f := &batchFetcher{
					probo:            proboSvc,
					iam:              iamSvc,
					cookieBanner:     cookieBannerSvc,
					thirdParty:       thirdPartySvc,
					compliancePortal: compliancePortalSvc,
					employeePortal:   employeePortalSvc,
					riskManagement:   riskManagementSvc,
					task:             taskSvc,
					accessReview:     accessReviewSvc,
				}
				loaders := f.newLoaders()
				ctx := context.WithValue(r.Context(), loadersKey, loaders)
				next.ServeHTTP(w, r.WithContext(ctx))
			},
		)
	}
}

func (f *batchFetcher) newLoaders() *Loaders {
	return &Loaders{
		Organization:                             dataloadgen.NewMappedLoader(f.fetchOrganizations),
		Framework:                                dataloadgen.NewMappedLoader(f.fetchFrameworks),
		Control:                                  dataloadgen.NewMappedLoader(f.fetchControls),
		ConnectorAccount:                         dataloadgen.NewMappedLoader(f.fetchConnectorAccounts),
		OrganizationConnector:                    dataloadgen.NewMappedLoader(f.fetchOrganizationConnectors),
		ConnectorUsedBySCIMBridge:                dataloadgen.NewMappedLoader(f.fetchConnectorUsedBySCIMBridge),
		ConnectorLatestHealthEvent:               dataloadgen.NewMappedLoader(f.fetchConnectorLatestHealthEvents),
		ThirdParty:                               dataloadgen.NewMappedLoader(f.fetchThirdParties),
		Document:                                 dataloadgen.NewMappedLoader(f.fetchDocuments),
		Profile:                                  dataloadgen.NewMappedLoader(f.fetchProfiles),
		Identity:                                 dataloadgen.NewMappedLoader(f.fetchIdentities),
		Risk:                                     dataloadgen.NewMappedLoader(f.fetchRisks),
		TreatmentProgress:                        dataloadgen.NewMappedLoader(f.fetchTreatmentProgress),
		InternalControl:                          dataloadgen.NewMappedLoader(f.fetchInternalControls),
		Task:                                     dataloadgen.NewMappedLoader(f.fetchTasks),
		TaskComment:                              dataloadgen.NewMappedLoader(f.fetchTaskComments),
		TaskExternalLink:                         dataloadgen.NewMappedLoader(f.fetchTaskExternalLinks),
		File:                                     dataloadgen.NewMappedLoader(f.fetchFiles),
		CookieBanner:                             dataloadgen.NewMappedLoader(f.fetchCookieBanners),
		CookieCategory:                           dataloadgen.NewMappedLoader(f.fetchCookieCategories),
		DailyPageLoads:                           dataloadgen.NewMappedLoader(f.fetchDailyPageLoads),
		DailyHits:                                dataloadgen.NewMappedLoader(f.fetchDailyHits),
		TrackerPatternObservers:                  dataloadgen.NewMappedLoader(f.fetchTrackerPatternObservers),
		CommonTrackerPattern:                     dataloadgen.NewMappedLoader(f.fetchCommonTrackerPatterns),
		CommonThirdParty:                         dataloadgen.NewMappedLoader(f.fetchCommonThirdParties),
		ThirdPartyAdministratorIDs:               dataloadgen.NewMappedLoader(f.fetchThirdPartyAdministratorIDs),
		CompliancePortalDocument:                 dataloadgen.NewMappedLoader(f.fetchCompliancePortalDocuments),
		EmployeePortalByOrganization:             dataloadgen.NewMappedLoader(f.fetchEmployeePortalsByOrganization),
		EmployeePortalDocument:                   dataloadgen.NewMappedLoader(f.fetchEmployeePortalDocuments),
		CurrentPublishedDocumentVersion:          dataloadgen.NewMappedLoader(f.fetchCurrentPublishedDocumentVersions),
		CompliancePortalAudit:                    dataloadgen.NewMappedLoader(f.fetchCompliancePortalAudits),
		CompliancePortalDocumentByID:             dataloadgen.NewMappedLoader(f.fetchCompliancePortalDocumentsByID),
		CompliancePortalAuditByID:                dataloadgen.NewMappedLoader(f.fetchCompliancePortalAuditsByID),
		CompliancePortalDocumentAccess:           dataloadgen.NewMappedLoader(f.fetchCompliancePortalDocumentAccesses),
		CompliancePortalThirdParty:               dataloadgen.NewMappedLoader(f.fetchCompliancePortalThirdParties),
		CompliancePortalInternalControl:          dataloadgen.NewMappedLoader(f.fetchCompliancePortalInternalControls),
		CompliancePortalDocumentAccessByDocument: dataloadgen.NewMappedLoader(f.fetchCompliancePortalDocumentAccessesByDocument),
		CompliancePortalDocumentAccessByReportFile: dataloadgen.NewMappedLoader(f.fetchCompliancePortalDocumentAccessesByReportFile),
		CompliancePortalDocumentAccessByFile:       dataloadgen.NewMappedLoader(f.fetchCompliancePortalDocumentAccessesByFile),
		Audit:                                      dataloadgen.NewMappedLoader(f.fetchAudits),
		AuditProgram:                               dataloadgen.NewMappedLoader(f.fetchAuditPrograms),
		AuditProgramNextAuditAt:                    dataloadgen.NewMappedLoader(f.fetchAuditProgramNextAuditAts),
		Authorize: dataloadgen.NewMappedLoader(
			f.fetchAuthorizes,
			dataloadgen.WithoutCache(),
		),
		DocumentCommentsByThread:          dataloadgen.NewMappedLoader(f.fetchDocumentCommentsByThread),
		DocumentSuggestion:                dataloadgen.NewMappedLoader(f.fetchDocumentSuggestions),
		DocumentCommentThreadBySuggestion: dataloadgen.NewMappedLoader(f.fetchDocumentCommentThreadsBySuggestion),
		LatestAccessSourceSyncRun:         dataloadgen.NewMappedLoader(f.fetchLatestAccessSourceSyncRuns),
	}
}

func (f *batchFetcher) fetchLatestAccessSourceSyncRuns(
	ctx context.Context,
	sourceIDs []gid.GID,
) (map[gid.GID]*coredata.AccessSourceSyncRun, error) {
	result := make(map[gid.GID]*coredata.AccessSourceSyncRun, len(sourceIDs))

	for tenantID, ids := range gidKeysByTenant(sourceIDs) {
		bySourceID, err := f.accessReview.GetLatestAccessSourceSyncRunsBySourceIDs(
			ctx,
			scopeFromContext(ctx, tenantID),
			ids,
		)
		if err != nil {
			return nil, fmt.Errorf("cannot batch load latest access source sync runs: %w", err)
		}

		maps.Copy(result, bySourceID)
	}

	return result, nil
}

func (f *batchFetcher) fetchEmployeePortalsByOrganization(
	ctx context.Context,
	organizationIDs []gid.GID,
) (map[gid.GID]*coredata.EmployeePortal, error) {
	result := make(map[gid.GID]*coredata.EmployeePortal, len(organizationIDs))

	for tenantID, ids := range gidKeysByTenant(organizationIDs) {
		portals, err := f.employeePortal.OldestByOrganizationIDs(
			ctx,
			scopeFromContext(ctx, tenantID),
			ids,
		)
		if err != nil {
			return nil, fmt.Errorf("cannot batch load employee portals: %w", err)
		}

		for _, portal := range portals {
			result[portal.OrganizationID] = portal
		}
	}

	return result, nil
}

func (f *batchFetcher) fetchEmployeePortalDocuments(
	ctx context.Context,
	keys []EmployeePortalDocumentKey,
) (map[EmployeePortalDocumentKey]*coredata.EmployeePortalDocument, error) {
	type groupKey struct {
		tenantID         gid.TenantID
		employeePortalID gid.GID
	}

	documentIDsByGroup := make(map[groupKey][]gid.GID)

	for _, key := range keys {
		group := groupKey{
			tenantID:         key.TenantID,
			employeePortalID: key.EmployeePortalID,
		}
		documentIDsByGroup[group] = append(documentIDsByGroup[group], key.DocumentID)
	}

	result := make(map[EmployeePortalDocumentKey]*coredata.EmployeePortalDocument, len(keys))

	for group, documentIDs := range documentIDsByGroup {
		links, err := f.employeePortal.GetDocumentLinks(
			ctx,
			scopeFromContext(ctx, group.tenantID),
			group.employeePortalID,
			documentIDs,
		)
		if err != nil {
			return nil, fmt.Errorf("cannot batch load employee portal documents: %w", err)
		}

		for _, link := range links {
			result[EmployeePortalDocumentKey{
				TenantID:         group.tenantID,
				EmployeePortalID: group.employeePortalID,
				DocumentID:       link.DocumentID,
			}] = link
		}
	}

	return result, nil
}

func (f *batchFetcher) fetchCurrentPublishedDocumentVersions(
	ctx context.Context,
	documentIDs []gid.GID,
) (map[gid.GID]*coredata.DocumentVersion, error) {
	result := make(map[gid.GID]*coredata.DocumentVersion, len(documentIDs))

	for tenantID, ids := range gidKeysByTenant(documentIDs) {
		versions, err := f.employeePortal.CurrentPublishedVersions(
			ctx,
			scopeFromContext(ctx, tenantID),
			ids,
		)
		if err != nil {
			return nil, fmt.Errorf("cannot batch load published document versions: %w", err)
		}

		for _, version := range versions {
			result[version.DocumentID] = version
		}
	}

	return result, nil
}

func (f *batchFetcher) fetchDocumentCommentsByThread(
	ctx context.Context,
	keys []gid.GID,
) (map[gid.GID][]*coredata.DocumentComment, error) {
	result := make(map[gid.GID][]*coredata.DocumentComment, len(keys))
	for _, key := range keys {
		result[key] = []*coredata.DocumentComment{}
	}

	for tenantID, threadIDs := range gidKeysByTenant(keys) {
		comments, err := f.probo.Documents.LoadCommentsByThreadIDs(
			ctx,
			scopeFromContext(ctx, tenantID),
			threadIDs,
		)
		if err != nil {
			return nil, fmt.Errorf("cannot batch load document comments: %w", err)
		}

		// The default Comments resolver serves at most one unpaginated page
		// (MaxCursorSize) plus a look-ahead row from this batch, so cap each
		// thread to that bound and drop the rest to avoid materializing an
		// unbounded per-thread slice for large documents.
		for _, comment := range comments {
			if len(result[comment.ThreadID]) >= page.MaxCursorSize+1 {
				continue
			}

			result[comment.ThreadID] = append(result[comment.ThreadID], comment)
		}
	}

	return result, nil
}

func (f *batchFetcher) fetchDocumentSuggestions(
	ctx context.Context,
	keys []gid.GID,
) (map[gid.GID]*coredata.DocumentSuggestion, error) {
	result := make(map[gid.GID]*coredata.DocumentSuggestion, len(keys))

	for tenantID, suggestionIDs := range gidKeysByTenant(keys) {
		suggestions, err := f.probo.Documents.LoadSuggestionsByIDs(
			ctx,
			scopeFromContext(ctx, tenantID),
			suggestionIDs,
		)
		if err != nil {
			return nil, fmt.Errorf("cannot batch load document suggestions: %w", err)
		}

		for _, suggestion := range suggestions {
			result[suggestion.ID] = suggestion
		}
	}

	return result, nil
}

func (f *batchFetcher) fetchDocumentCommentThreadsBySuggestion(
	ctx context.Context,
	keys []gid.GID,
) (map[gid.GID]*coredata.DocumentCommentThread, error) {
	result := make(map[gid.GID]*coredata.DocumentCommentThread, len(keys))

	for tenantID, suggestionIDs := range gidKeysByTenant(keys) {
		threads, err := f.probo.Documents.LoadCommentThreadsBySuggestionIDs(
			ctx,
			scopeFromContext(ctx, tenantID),
			suggestionIDs,
		)
		if err != nil {
			return nil, fmt.Errorf("cannot batch load document comment threads: %w", err)
		}

		for _, thread := range threads {
			result[*thread.SuggestionID] = thread
		}
	}

	return result, nil
}

func (f *batchFetcher) fetchCompliancePortalDocuments(
	ctx context.Context,
	keys []CompliancePortalDocumentKey,
) (map[CompliancePortalDocumentKey]*coredata.CompliancePortalDocument, error) {
	type groupKey struct {
		tenantID           gid.TenantID
		compliancePortalID gid.GID
	}

	documentIDsByGroup := make(map[groupKey][]gid.GID)

	for _, key := range keys {
		group := groupKey{
			tenantID:           key.TenantID,
			compliancePortalID: key.CompliancePortalID,
		}
		documentIDsByGroup[group] = append(documentIDsByGroup[group], key.DocumentID)
	}

	result := make(map[CompliancePortalDocumentKey]*coredata.CompliancePortalDocument, len(keys))

	for group, documentIDs := range documentIDsByGroup {
		links, err := f.compliancePortal.GetDocumentLinks(
			ctx,
			scopeFromContext(ctx, group.tenantID),
			group.compliancePortalID,
			documentIDs,
		)
		if err != nil {
			return nil, fmt.Errorf("cannot batch load compliance portal documents: %w", err)
		}

		// Return every link. Presence of a row is the console's
		// linked-vs-unlinked signal; callers filter displayed rows.
		for _, link := range links {
			result[CompliancePortalDocumentKey{
				TenantID:           group.tenantID,
				CompliancePortalID: group.compliancePortalID,
				DocumentID:         link.DocumentID,
			}] = link
		}
	}

	return result, nil
}

func (f *batchFetcher) fetchCompliancePortalAudits(
	ctx context.Context,
	keys []CompliancePortalAuditKey,
) (map[CompliancePortalAuditKey]*coredata.CompliancePortalAudit, error) {
	type groupKey struct {
		tenantID           gid.TenantID
		compliancePortalID gid.GID
	}

	auditIDsByGroup := make(map[groupKey][]gid.GID)

	for _, key := range keys {
		group := groupKey{
			tenantID:           key.TenantID,
			compliancePortalID: key.CompliancePortalID,
		}
		auditIDsByGroup[group] = append(auditIDsByGroup[group], key.AuditID)
	}

	result := make(map[CompliancePortalAuditKey]*coredata.CompliancePortalAudit, len(keys))

	for group, auditIDs := range auditIDsByGroup {
		links, err := f.compliancePortal.GetAuditLinks(
			ctx,
			scopeFromContext(ctx, group.tenantID),
			group.compliancePortalID,
			auditIDs,
		)
		if err != nil {
			return nil, fmt.Errorf("cannot batch load compliance portal audits: %w", err)
		}

		// Return every link. Presence of a row is the console's
		// linked-vs-unlinked signal; callers filter displayed rows.
		for _, link := range links {
			result[CompliancePortalAuditKey{
				TenantID:           group.tenantID,
				CompliancePortalID: group.compliancePortalID,
				AuditID:            link.AuditID,
			}] = link
		}
	}

	return result, nil
}

func (f *batchFetcher) fetchCompliancePortalDocumentsByID(
	ctx context.Context,
	keys []gid.GID,
) (map[gid.GID]*coredata.CompliancePortalDocument, error) {
	result := make(map[gid.GID]*coredata.CompliancePortalDocument, len(keys))

	for tenantID, documentLinkIDs := range gidKeysByTenant(keys) {
		links, err := f.compliancePortal.GetDocumentLinksByIDs(
			ctx,
			scopeFromContext(ctx, tenantID),
			documentLinkIDs,
		)
		if err != nil {
			return nil, fmt.Errorf("cannot batch load compliance portal documents: %w", err)
		}

		for _, link := range links {
			result[link.ID] = link
		}
	}

	return result, nil
}

func (f *batchFetcher) fetchCompliancePortalAuditsByID(
	ctx context.Context,
	keys []gid.GID,
) (map[gid.GID]*coredata.CompliancePortalAudit, error) {
	result := make(map[gid.GID]*coredata.CompliancePortalAudit, len(keys))

	for tenantID, auditLinkIDs := range gidKeysByTenant(keys) {
		links, err := f.compliancePortal.GetAuditLinksByIDs(
			ctx,
			scopeFromContext(ctx, tenantID),
			auditLinkIDs,
		)
		if err != nil {
			return nil, fmt.Errorf("cannot batch load compliance portal audits: %w", err)
		}

		for _, link := range links {
			result[link.ID] = link
		}
	}

	return result, nil
}

func (f *batchFetcher) fetchCompliancePortalDocumentAccesses(
	ctx context.Context,
	keys []gid.GID,
) (map[gid.GID]*coredata.CompliancePortalDocumentAccess, error) {
	result := make(map[gid.GID]*coredata.CompliancePortalDocumentAccess, len(keys))

	for tenantID, accessIDs := range gidKeysByTenant(keys) {
		accesses, err := f.compliancePortal.GetDocumentAccessesByIDs(
			ctx,
			scopeFromContext(ctx, tenantID),
			accessIDs,
		)
		if err != nil {
			return nil, fmt.Errorf("cannot batch load compliance portal document accesses: %w", err)
		}

		for _, access := range accesses {
			result[access.ID] = access
		}
	}

	return result, nil
}

func (f *batchFetcher) fetchAudits(ctx context.Context, keys []gid.GID) (map[gid.GID]*coredata.Audit, error) {
	result := make(map[gid.GID]*coredata.Audit, len(keys))

	for tenantID, auditIDs := range gidKeysByTenant(keys) {
		audits, err := f.probo.Audits.GetByIDs(ctx, scopeFromContext(ctx, tenantID), auditIDs...)
		if err != nil {
			return nil, fmt.Errorf("cannot batch load audits: %w", err)
		}

		for _, audit := range audits {
			result[audit.ID] = audit
		}
	}

	return result, nil
}

func (f *batchFetcher) fetchAuditPrograms(ctx context.Context, keys []gid.GID) (map[gid.GID]*coredata.AuditProgram, error) {
	result := make(map[gid.GID]*coredata.AuditProgram, len(keys))

	for tenantID, auditProgramIDs := range gidKeysByTenant(keys) {
		auditPrograms, err := f.probo.AuditPrograms.GetByIDs(ctx, scopeFromContext(ctx, tenantID), auditProgramIDs...)
		if err != nil {
			return nil, fmt.Errorf("cannot batch load audit programs: %w", err)
		}

		for _, auditProgram := range auditPrograms {
			result[auditProgram.ID] = auditProgram
		}
	}

	return result, nil
}

func (f *batchFetcher) fetchAuditProgramNextAuditAts(ctx context.Context, keys []gid.GID) (map[gid.GID]*time.Time, error) {
	result := make(map[gid.GID]*time.Time, len(keys))

	for tenantID, auditProgramIDs := range gidKeysByTenant(keys) {
		scope := scopeFromContext(ctx, tenantID)

		auditPrograms, err := f.probo.AuditPrograms.GetByIDs(ctx, scope, auditProgramIDs...)
		if err != nil {
			return nil, fmt.Errorf("cannot batch load audit programs: %w", err)
		}

		nextAuditAts, err := f.probo.AuditPrograms.NextAuditAtByAuditPrograms(ctx, scope, auditPrograms)
		if err != nil {
			return nil, fmt.Errorf("cannot batch compute audit program next audit dates: %w", err)
		}

		maps.Copy(result, nextAuditAts)
	}

	return result, nil
}

func (f *batchFetcher) fetchCompliancePortalThirdParties(
	ctx context.Context,
	keys []CompliancePortalThirdPartyKey,
) (map[CompliancePortalThirdPartyKey]*coredata.CompliancePortalThirdParty, error) {
	type groupKey struct {
		tenantID           gid.TenantID
		compliancePortalID gid.GID
	}

	thirdPartyIDsByGroup := make(map[groupKey][]gid.GID)

	for _, key := range keys {
		group := groupKey{
			tenantID:           key.TenantID,
			compliancePortalID: key.CompliancePortalID,
		}
		thirdPartyIDsByGroup[group] = append(thirdPartyIDsByGroup[group], key.ThirdPartyID)
	}

	result := make(map[CompliancePortalThirdPartyKey]*coredata.CompliancePortalThirdParty, len(keys))

	for group, thirdPartyIDs := range thirdPartyIDsByGroup {
		links, err := f.compliancePortal.GetThirdPartyLinks(
			ctx,
			scopeFromContext(ctx, group.tenantID),
			group.compliancePortalID,
			thirdPartyIDs,
		)
		if err != nil {
			return nil, fmt.Errorf("cannot batch load compliance portal third parties: %w", err)
		}

		for _, link := range links {
			result[CompliancePortalThirdPartyKey{
				TenantID:           group.tenantID,
				CompliancePortalID: group.compliancePortalID,
				ThirdPartyID:       link.ThirdPartyID,
			}] = link
		}
	}

	return result, nil
}

func (f *batchFetcher) fetchCompliancePortalInternalControls(
	ctx context.Context,
	keys []CompliancePortalInternalControlKey,
) (map[CompliancePortalInternalControlKey]*coredata.CompliancePortalInternalControl, error) {
	type groupKey struct {
		tenantID           gid.TenantID
		compliancePortalID gid.GID
	}

	internalControlIDsByGroup := make(map[groupKey][]gid.GID)

	for _, key := range keys {
		group := groupKey{
			tenantID:           key.TenantID,
			compliancePortalID: key.CompliancePortalID,
		}
		internalControlIDsByGroup[group] = append(internalControlIDsByGroup[group], key.InternalControlID)
	}

	result := make(map[CompliancePortalInternalControlKey]*coredata.CompliancePortalInternalControl, len(keys))

	for group, internalControlIDs := range internalControlIDsByGroup {
		links, err := f.compliancePortal.GetInternalControlLinks(
			ctx,
			scopeFromContext(ctx, group.tenantID),
			group.compliancePortalID,
			internalControlIDs,
		)
		if err != nil {
			return nil, fmt.Errorf("cannot batch load compliance portal internal controls: %w", err)
		}

		for _, link := range links {
			result[CompliancePortalInternalControlKey{
				TenantID:           group.tenantID,
				CompliancePortalID: group.compliancePortalID,
				InternalControlID:  link.InternalControlID,
			}] = link
		}
	}

	return result, nil
}

func (f *batchFetcher) fetchCompliancePortalDocumentAccessesByDocument(
	ctx context.Context,
	keys []CompliancePortalDocumentAccessByDocumentKey,
) (map[CompliancePortalDocumentAccessByDocumentKey]*coredata.CompliancePortalDocumentAccess, error) {
	type groupKey struct {
		tenantID                 gid.TenantID
		compliancePortalAccessID gid.GID
	}

	documentIDsByGroup := make(map[groupKey][]gid.GID)

	for _, key := range keys {
		group := groupKey{
			tenantID:                 key.TenantID,
			compliancePortalAccessID: key.CompliancePortalAccessID,
		}
		documentIDsByGroup[group] = append(documentIDsByGroup[group], key.DocumentID)
	}

	result := make(map[CompliancePortalDocumentAccessByDocumentKey]*coredata.CompliancePortalDocumentAccess, len(keys))

	for group, documentIDs := range documentIDsByGroup {
		scope := scopeFromContext(ctx, group.tenantID)

		access, err := f.compliancePortal.GetAccess(ctx, scope, group.compliancePortalAccessID)
		if err != nil {
			return nil, fmt.Errorf("cannot load compliance portal access: %w", err)
		}

		links, err := f.compliancePortal.GetDocumentLinks(
			ctx,
			scope,
			access.CompliancePortalID,
			documentIDs,
		)
		if err != nil {
			return nil, fmt.Errorf("cannot load compliance portal documents: %w", err)
		}

		catalogIDs := make([]gid.GID, 0, len(links))

		documentIDByCatalogID := make(map[gid.GID]gid.GID, len(links))
		for _, link := range links {
			catalogIDs = append(catalogIDs, link.ID)
			documentIDByCatalogID[link.ID] = link.DocumentID
		}

		accesses, err := f.compliancePortal.GetDocumentAccessesByCompliancePortalDocumentIDs(
			ctx,
			scope,
			group.compliancePortalAccessID,
			catalogIDs,
		)
		if err != nil {
			return nil, fmt.Errorf("cannot batch load document accesses: %w", err)
		}

		for _, documentAccess := range accesses {
			if documentAccess.CompliancePortalDocumentID == nil {
				continue
			}

			documentID, ok := documentIDByCatalogID[*documentAccess.CompliancePortalDocumentID]
			if !ok {
				continue
			}

			result[CompliancePortalDocumentAccessByDocumentKey{
				TenantID:                 group.tenantID,
				CompliancePortalAccessID: group.compliancePortalAccessID,
				DocumentID:               documentID,
			}] = documentAccess
		}
	}

	return result, nil
}

func (f *batchFetcher) fetchCompliancePortalDocumentAccessesByReportFile(
	ctx context.Context,
	keys []CompliancePortalDocumentAccessByReportFileKey,
) (map[CompliancePortalDocumentAccessByReportFileKey]*coredata.CompliancePortalDocumentAccess, error) {
	type groupKey struct {
		tenantID                 gid.TenantID
		compliancePortalAccessID gid.GID
	}

	reportFileIDsByGroup := make(map[groupKey][]gid.GID)

	for _, key := range keys {
		group := groupKey{
			tenantID:                 key.TenantID,
			compliancePortalAccessID: key.CompliancePortalAccessID,
		}
		reportFileIDsByGroup[group] = append(reportFileIDsByGroup[group], key.ReportFileID)
	}

	result := make(map[CompliancePortalDocumentAccessByReportFileKey]*coredata.CompliancePortalDocumentAccess, len(keys))

	for group, reportFileIDs := range reportFileIDsByGroup {
		scope := scopeFromContext(ctx, group.tenantID)

		access, err := f.compliancePortal.GetAccess(ctx, scope, group.compliancePortalAccessID)
		if err != nil {
			return nil, fmt.Errorf("cannot load compliance portal access: %w", err)
		}

		linksByReportFileID, err := f.compliancePortal.GetAuditLinksByReportFileIDs(
			ctx,
			scope,
			access.CompliancePortalID,
			reportFileIDs,
		)
		if err != nil {
			return nil, fmt.Errorf("cannot load compliance portal audits: %w", err)
		}

		catalogIDs := make([]gid.GID, 0, len(linksByReportFileID))

		reportFileIDByCatalogID := make(map[gid.GID]gid.GID, len(linksByReportFileID))
		for reportFileID, links := range linksByReportFileID {
			for _, link := range links {
				catalogIDs = append(catalogIDs, link.ID)
				reportFileIDByCatalogID[link.ID] = reportFileID
			}
		}

		accesses, err := f.compliancePortal.GetDocumentAccessesByCompliancePortalAuditIDs(
			ctx,
			scope,
			group.compliancePortalAccessID,
			catalogIDs,
		)
		if err != nil {
			return nil, fmt.Errorf("cannot batch load report file accesses: %w", err)
		}

		for _, documentAccess := range accesses {
			if documentAccess.CompliancePortalAuditID == nil {
				continue
			}

			reportFileID, ok := reportFileIDByCatalogID[*documentAccess.CompliancePortalAuditID]
			if !ok {
				continue
			}

			result[CompliancePortalDocumentAccessByReportFileKey{
				TenantID:                 group.tenantID,
				CompliancePortalAccessID: group.compliancePortalAccessID,
				ReportFileID:             reportFileID,
			}] = documentAccess
		}
	}

	return result, nil
}

func (f *batchFetcher) fetchCompliancePortalDocumentAccessesByFile(
	ctx context.Context,
	keys []CompliancePortalDocumentAccessByFileKey,
) (map[CompliancePortalDocumentAccessByFileKey]*coredata.CompliancePortalDocumentAccess, error) {
	type groupKey struct {
		tenantID                 gid.TenantID
		compliancePortalAccessID gid.GID
	}

	fileIDsByGroup := make(map[groupKey][]gid.GID)

	for _, key := range keys {
		group := groupKey{
			tenantID:                 key.TenantID,
			compliancePortalAccessID: key.CompliancePortalAccessID,
		}
		fileIDsByGroup[group] = append(fileIDsByGroup[group], key.CompliancePortalFileID)
	}

	result := make(map[CompliancePortalDocumentAccessByFileKey]*coredata.CompliancePortalDocumentAccess, len(keys))

	for group, fileIDs := range fileIDsByGroup {
		accesses, err := f.compliancePortal.GetDocumentAccessesByCompliancePortalFileIDs(
			ctx,
			scopeFromContext(ctx, group.tenantID),
			group.compliancePortalAccessID,
			fileIDs,
		)
		if err != nil {
			return nil, fmt.Errorf("cannot batch load compliance portal file accesses: %w", err)
		}

		for _, access := range accesses {
			if access.CompliancePortalFileID == nil {
				continue
			}

			result[CompliancePortalDocumentAccessByFileKey{
				TenantID:                 group.tenantID,
				CompliancePortalAccessID: group.compliancePortalAccessID,
				CompliancePortalFileID:   *access.CompliancePortalFileID,
			}] = access
		}
	}

	return result, nil
}

func (f *batchFetcher) fetchConnectorUsedBySCIMBridge(
	ctx context.Context,
	keys []gid.GID,
) (map[gid.GID]bool, error) {
	result := make(map[gid.GID]bool, len(keys))

	for tenantID, connectorIDs := range gidKeysByTenant(keys) {
		held, err := f.probo.Connectors.UsedBySCIMBridgeByConnectorIDs(
			ctx,
			scopeFromContext(ctx, tenantID),
			connectorIDs,
		)
		if err != nil {
			return nil, fmt.Errorf("cannot batch load SCIM-held connector ids: %w", err)
		}

		maps.Copy(result, held)
	}

	return result, nil
}

func (f *batchFetcher) fetchConnectorLatestHealthEvents(
	ctx context.Context,
	keys []gid.GID,
) (map[gid.GID]*coredata.ConnectorHealthEvent, error) {
	result := make(map[gid.GID]*coredata.ConnectorHealthEvent, len(keys))

	for tenantID, connectorIDs := range gidKeysByTenant(keys) {
		events, err := f.probo.Connectors.LatestHealthEventsByConnectorIDs(
			ctx,
			scopeFromContext(ctx, tenantID),
			connectorIDs,
		)
		if err != nil {
			return nil, fmt.Errorf("cannot batch load connector health events: %w", err)
		}

		maps.Copy(result, events)
	}

	return result, nil
}

func (f *batchFetcher) fetchOrganizationConnectors(
	ctx context.Context,
	keys []OrganizationConnectorKey,
) (map[OrganizationConnectorKey]*coredata.Connector, error) {
	type groupKey struct {
		tenantID       gid.TenantID
		organizationID gid.GID
	}

	idsByGroup := make(map[groupKey][]gid.GID)

	for _, key := range keys {
		group := groupKey{
			tenantID:       key.OrganizationID.TenantID(),
			organizationID: key.OrganizationID,
		}
		idsByGroup[group] = append(idsByGroup[group], key.ConnectorID)
	}

	result := make(map[OrganizationConnectorKey]*coredata.Connector, len(keys))

	for group, connectorIDs := range idsByGroup {
		connectors, err := f.probo.Connectors.GetMetadataByIDsForOrganization(
			ctx,
			scopeFromContext(ctx, group.tenantID),
			group.organizationID,
			connectorIDs,
		)
		if err != nil {
			return nil, fmt.Errorf("cannot batch load organization connectors: %w", err)
		}

		for _, connector := range connectors {
			result[OrganizationConnectorKey{
				OrganizationID: connector.OrganizationID,
				ConnectorID:    connector.ID,
			}] = connector
		}
	}

	return result, nil
}

func (f *batchFetcher) fetchConnectorAccounts(ctx context.Context, keys []gid.GID) (map[gid.GID]*coredata.ConnectorAccount, error) {
	scope := scopeFromContext(ctx, keys[0].TenantID())

	accounts, err := f.probo.Connectors.GetAccountsByIDs(ctx, scope, keys...)
	if err != nil {
		return nil, fmt.Errorf("cannot batch load connector accounts: %w", err)
	}

	result := make(map[gid.GID]*coredata.ConnectorAccount, len(accounts))
	for _, account := range accounts {
		result[account.ID] = account
	}

	return result, nil
}

func (f *batchFetcher) fetchOrganizations(ctx context.Context, keys []gid.GID) (map[gid.GID]*coredata.Organization, error) {
	scope := scopeFromContext(ctx, keys[0].TenantID())

	orgs, err := f.probo.Organizations.GetByIDs(ctx, scope, keys...)
	if err != nil {
		return nil, fmt.Errorf("cannot batch load organizations: %w", err)
	}

	result := make(map[gid.GID]*coredata.Organization, len(orgs))
	for _, org := range orgs {
		result[org.ID] = org
	}

	return result, nil
}

func (f *batchFetcher) fetchFrameworks(ctx context.Context, keys []gid.GID) (map[gid.GID]*coredata.Framework, error) {
	scope := scopeFromContext(ctx, keys[0].TenantID())

	frameworks, err := f.probo.Frameworks.GetByIDs(ctx, scope, keys...)
	if err != nil {
		return nil, fmt.Errorf("cannot batch load frameworks: %w", err)
	}

	result := make(map[gid.GID]*coredata.Framework, len(frameworks))
	for _, v := range frameworks {
		result[v.ID] = v
	}

	return result, nil
}

func (f *batchFetcher) fetchControls(ctx context.Context, keys []gid.GID) (map[gid.GID]*coredata.Control, error) {
	scope := scopeFromContext(ctx, keys[0].TenantID())

	controls, err := f.probo.Controls.GetByIDs(ctx, scope, keys...)
	if err != nil {
		return nil, fmt.Errorf("cannot batch load controls: %w", err)
	}

	result := make(map[gid.GID]*coredata.Control, len(controls))
	for _, v := range controls {
		result[v.ID] = v
	}

	return result, nil
}

func (f *batchFetcher) fetchThirdParties(ctx context.Context, keys []gid.GID) (map[gid.GID]*coredata.ThirdParty, error) {
	scope := scopeFromContext(ctx, keys[0].TenantID())

	thirdParties, err := f.probo.ThirdParties.GetByIDs(ctx, scope, keys...)
	if err != nil {
		return nil, fmt.Errorf("cannot batch load thirdParties: %w", err)
	}

	result := make(map[gid.GID]*coredata.ThirdParty, len(thirdParties))
	for _, v := range thirdParties {
		result[v.ID] = v
	}

	return result, nil
}

func (f *batchFetcher) fetchDocuments(ctx context.Context, keys []gid.GID) (map[gid.GID]*coredata.Document, error) {
	result := make(map[gid.GID]*coredata.Document, len(keys))

	for tenantID, documentIDs := range gidKeysByTenant(keys) {
		documents, err := f.probo.Documents.GetByIDs(
			ctx,
			scopeFromContext(ctx, tenantID),
			documentIDs...,
		)
		if err != nil {
			return nil, fmt.Errorf("cannot batch load documents: %w", err)
		}

		for _, document := range documents {
			result[document.ID] = document
		}
	}

	return result, nil
}

func (f *batchFetcher) fetchProfiles(ctx context.Context, keys []gid.GID) (map[gid.GID]*coredata.MembershipProfile, error) {
	result := make(map[gid.GID]*coredata.MembershipProfile, len(keys))

	for tenantID, profileIDs := range gidKeysByTenant(keys) {
		profiles, err := f.iam.OrganizationService.GetProfilesByIDs(
			ctx,
			scopeFromContext(ctx, tenantID),
			profileIDs...,
		)
		if err != nil {
			return nil, fmt.Errorf("cannot batch load profiles: %w", err)
		}

		for _, profile := range profiles {
			result[profile.ID] = profile
		}
	}

	return result, nil
}

func (f *batchFetcher) fetchIdentities(
	ctx context.Context,
	keys []gid.GID,
) (map[gid.GID]*coredata.Identity, error) {
	identities, err := f.iam.AccountService.GetIdentitiesByIDs(ctx, keys)
	if err != nil {
		return nil, fmt.Errorf("cannot batch load identities: %w", err)
	}

	result := make(map[gid.GID]*coredata.Identity, len(identities))
	for _, identity := range identities {
		result[identity.ID] = identity
	}

	return result, nil
}

func (f *batchFetcher) fetchRisks(ctx context.Context, keys []gid.GID) (map[gid.GID]*coredata.Risk, error) {
	scope := scopeFromContext(ctx, keys[0].TenantID())

	risks, err := f.probo.Risks.GetByIDs(ctx, scope, keys...)
	if err != nil {
		return nil, fmt.Errorf("cannot batch load risks: %w", err)
	}

	result := make(map[gid.GID]*coredata.Risk, len(risks))
	for _, v := range risks {
		result[v.ID] = v
	}

	return result, nil
}

func (f *batchFetcher) fetchTreatmentProgress(
	ctx context.Context,
	keys []gid.GID,
) (map[gid.GID]riskmanagement.TreatmentProgress, error) {
	scope := scopeFromContext(ctx, keys[0].TenantID())

	progress, err := f.riskManagement.GetTreatmentProgressByIDs(ctx, scope, keys)
	if err != nil {
		return nil, fmt.Errorf("cannot batch load treatment progress: %w", err)
	}

	return progress, nil
}

func (f *batchFetcher) fetchInternalControls(ctx context.Context, keys []gid.GID) (map[gid.GID]*coredata.InternalControl, error) {
	scope := scopeFromContext(ctx, keys[0].TenantID())

	internalControls, err := f.probo.InternalControls.GetByIDs(ctx, scope, keys...)
	if err != nil {
		return nil, fmt.Errorf("cannot batch load internalControls: %w", err)
	}

	result := make(map[gid.GID]*coredata.InternalControl, len(internalControls))
	for _, v := range internalControls {
		result[v.ID] = v
	}

	return result, nil
}

func (f *batchFetcher) fetchTasks(ctx context.Context, keys []gid.GID) (map[gid.GID]*coredata.Task, error) {
	scope := scopeFromContext(ctx, keys[0].TenantID())

	tasks, err := f.task.GetByIDs(ctx, scope, keys...)
	if err != nil {
		return nil, fmt.Errorf("cannot batch load tasks: %w", err)
	}

	result := make(map[gid.GID]*coredata.Task, len(tasks))
	for _, v := range tasks {
		result[v.ID] = v
	}

	return result, nil
}

func (f *batchFetcher) fetchTaskComments(
	ctx context.Context,
	keys []gid.GID,
) (map[gid.GID]*coredata.TaskComment, error) {
	result := make(map[gid.GID]*coredata.TaskComment, len(keys))
	commentIDsByTenant := make(map[gid.TenantID][]gid.GID)

	for _, commentID := range keys {
		tenantID := commentID.TenantID()
		commentIDsByTenant[tenantID] = append(commentIDsByTenant[tenantID], commentID)
	}

	for tenantID, commentIDs := range commentIDsByTenant {
		comments, err := f.task.GetCommentsByIDs(ctx, scopeFromContext(ctx, tenantID), commentIDs...)
		if err != nil {
			return nil, fmt.Errorf("cannot batch load task comments: %w", err)
		}

		for _, comment := range comments {
			result[comment.ID] = comment
		}
	}

	return result, nil
}

func (f *batchFetcher) fetchTaskExternalLinks(
	ctx context.Context,
	keys []gid.GID,
) (map[gid.GID]*coredata.TaskExternalLink, error) {
	result := make(map[gid.GID]*coredata.TaskExternalLink, len(keys))
	if f.task == nil || f.task.Sync == nil {
		return result, nil
	}

	taskIDsByTenant := make(map[gid.TenantID][]gid.GID)

	for _, taskID := range keys {
		tenantID := taskID.TenantID()
		taskIDsByTenant[tenantID] = append(taskIDsByTenant[tenantID], taskID)
	}

	for tenantID, taskIDs := range taskIDsByTenant {
		links, err := f.task.Sync.GetLinksByTaskIDs(ctx, scopeFromContext(ctx, tenantID), taskIDs)
		if err != nil {
			return nil, fmt.Errorf("cannot batch load task external links: %w", err)
		}

		maps.Copy(result, links)
	}

	return result, nil
}

func (f *batchFetcher) fetchFiles(ctx context.Context, keys []gid.GID) (map[gid.GID]*coredata.File, error) {
	result := make(map[gid.GID]*coredata.File, len(keys))
	fileIDsByTenant := make(map[gid.TenantID][]gid.GID)

	for _, fileID := range keys {
		tenantID := fileID.TenantID()
		fileIDsByTenant[tenantID] = append(fileIDsByTenant[tenantID], fileID)
	}

	for tenantID, fileIDs := range fileIDsByTenant {
		files, err := f.probo.Files.GetByIDs(ctx, scopeFromContext(ctx, tenantID), fileIDs...)
		if err != nil {
			return nil, fmt.Errorf("cannot batch load files: %w", err)
		}

		for _, file := range files {
			result[file.ID] = file
		}
	}

	return result, nil
}

func (f *batchFetcher) fetchCookieBanners(ctx context.Context, keys []gid.GID) (map[gid.GID]*coredata.CookieBanner, error) {
	scope := scopeFromContext(ctx, keys[0].TenantID())

	banners, err := f.cookieBanner.GetCookieBannersByIDs(ctx, scope, keys...)
	if err != nil {
		return nil, fmt.Errorf("cannot batch load cookie banners: %w", err)
	}

	result := make(map[gid.GID]*coredata.CookieBanner, len(banners))
	for _, v := range banners {
		result[v.ID] = v
	}

	return result, nil
}

func (f *batchFetcher) fetchDailyPageLoads(
	ctx context.Context,
	keys []PageLoadsKey,
) (map[PageLoadsKey][]cookiebanner.DailyPageLoads, error) {
	type batchKey struct {
		tenantID gid.TenantID
		days     int
	}

	result := make(map[PageLoadsKey][]cookiebanner.DailyPageLoads, len(keys))
	idsByBatch := make(map[batchKey][]gid.GID)

	for _, key := range keys {
		batch := batchKey{tenantID: key.CookieBannerID.TenantID(), days: key.Days}
		idsByBatch[batch] = append(idsByBatch[batch], key.CookieBannerID)
	}

	for batch, cookieBannerIDs := range idsByBatch {
		loads, err := f.cookieBanner.GetDailyPageLoads(
			ctx,
			scopeFromContext(ctx, batch.tenantID),
			cookieBannerIDs,
			batch.days,
		)
		if err != nil {
			return nil, fmt.Errorf("cannot batch load daily page loads: %w", err)
		}

		for cookieBannerID, series := range loads {
			result[PageLoadsKey{CookieBannerID: cookieBannerID, Days: batch.days}] = series
		}
	}

	return result, nil
}

func (f *batchFetcher) fetchDailyHits(
	ctx context.Context,
	keys []DailyHitsKey,
) (map[DailyHitsKey][]cookiebanner.DailyHits, error) {
	type batchKey struct {
		tenantID gid.TenantID
		days     int
	}

	result := make(map[DailyHitsKey][]cookiebanner.DailyHits, len(keys))
	idsByBatch := make(map[batchKey][]gid.GID)

	for _, key := range keys {
		batch := batchKey{tenantID: key.PatternID.TenantID(), days: key.Days}
		idsByBatch[batch] = append(idsByBatch[batch], key.PatternID)
	}

	for batch, patternIDs := range idsByBatch {
		series, err := f.cookieBanner.GetDailyHits(
			ctx,
			scopeFromContext(ctx, batch.tenantID),
			patternIDs,
			batch.days,
		)
		if err != nil {
			return nil, fmt.Errorf("cannot batch load daily hits: %w", err)
		}

		for patternID, days := range series {
			result[DailyHitsKey{PatternID: patternID, Days: batch.days}] = days
		}
	}

	return result, nil
}

func (f *batchFetcher) fetchTrackerPatternObservers(
	ctx context.Context,
	keys []gid.GID,
) (map[gid.GID][]coredata.DetectedTrackerObserver, error) {
	result := make(map[gid.GID][]coredata.DetectedTrackerObserver, len(keys))
	for _, patternID := range keys {
		result[patternID] = []coredata.DetectedTrackerObserver{}
	}

	for tenantID, patternIDs := range gidKeysByTenant(keys) {
		observers, err := f.cookieBanner.LoadObserversByTrackerPatternIDs(
			ctx,
			scopeFromContext(ctx, tenantID),
			patternIDs,
		)
		if err != nil {
			return nil, fmt.Errorf("cannot load tracker pattern observers: %w", err)
		}

		maps.Copy(result, observers)
	}

	return result, nil
}

func (f *batchFetcher) fetchCookieCategories(ctx context.Context, keys []gid.GID) (map[gid.GID]*coredata.CookieCategory, error) {
	scope := scopeFromContext(ctx, keys[0].TenantID())

	categories, err := f.cookieBanner.GetCookieCategoriesByIDs(ctx, scope, keys...)
	if err != nil {
		return nil, fmt.Errorf("cannot batch load cookie categories: %w", err)
	}

	result := make(map[gid.GID]*coredata.CookieCategory, len(categories))
	for _, v := range categories {
		result[v.ID] = v
	}

	return result, nil
}

func (f *batchFetcher) fetchCommonTrackerPatterns(ctx context.Context, keys []gid.GID) (map[gid.GID]*coredata.CommonTrackerPattern, error) {
	patterns, err := f.cookieBanner.GetCommonTrackerPatternsByIDs(ctx, keys...)
	if err != nil {
		return nil, fmt.Errorf("cannot batch load common tracker patterns: %w", err)
	}

	result := make(map[gid.GID]*coredata.CommonTrackerPattern, len(patterns))
	for _, v := range patterns {
		result[v.ID] = v
	}

	return result, nil
}

func (f *batchFetcher) fetchCommonThirdParties(ctx context.Context, keys []gid.GID) (map[gid.GID]*coredata.CommonThirdParty, error) {
	parties, err := f.thirdParty.GetCommonThirdPartiesByIDs(ctx, keys...)
	if err != nil {
		return nil, fmt.Errorf("cannot batch load common third parties: %w", err)
	}

	result := make(map[gid.GID]*coredata.CommonThirdParty, len(parties))
	for _, v := range parties {
		result[v.ID] = v
	}

	return result, nil
}

func (f *batchFetcher) fetchThirdPartyAdministratorIDs(ctx context.Context, keys []gid.GID) (map[gid.GID][]gid.GID, error) {
	scope := scopeFromContext(ctx, keys[0].TenantID())

	administratorIDsByThirdPartyID, err := f.probo.ThirdParties.MapAdministratorIDsForThirdPartyIDs(ctx, scope, keys)
	if err != nil {
		return nil, fmt.Errorf("cannot batch load third party administrator ids: %w", err)
	}

	result := make(map[gid.GID][]gid.GID, len(keys))
	for _, id := range keys {
		if ids, ok := administratorIDsByThirdPartyID[id]; ok {
			result[id] = ids
		} else {
			result[id] = []gid.GID{}
		}
	}

	return result, nil
}

// fetchAuthorizes evaluates the batch with a single AuthorizeMulti call and
// surfaces per-key denials via dataloadgen.MappedFetchError. When
// AuthorizeMulti cannot evaluate the batch as a whole (e.g. mixed
// organizations), we fall back to per-item Authorize so every key still
// gets a scope or iam error.
//
// The Authorize loader is created with WithoutCache() so repeated calls
// with the same (resource, action) within a single request still produce
// one audit log entry per call.
func (f *batchFetcher) fetchAuthorizes(
	ctx context.Context,
	keys []AuthorizeKey,
) (map[AuthorizeKey]AuthorizeResult, error) {
	identity := authn.IdentityFromContext(ctx)
	if identity == nil {
		return nil, fmt.Errorf("cannot authorize without an identity in context")
	}

	session := authn.SessionFromContext(ctx)

	items := make([]iam.MultiAuthorizeItem, 0, len(keys))
	for _, key := range keys {
		attrs, err := decodeAuthorizeKeyAttributes(key.ResourceAttributes)
		if err != nil {
			return nil, fmt.Errorf("cannot decode authorize key attributes: %w", err)
		}

		items = append(items, iam.MultiAuthorizeItem{
			Resource:            key.ResourceID,
			Action:              key.Action,
			ResourceAttributes:  attrs,
			DryRun:              key.DryRun,
			SkipAssumptionCheck: key.SkipAssumptionCheck,
		})
	}

	multiParams := iam.AuthorizeMultiParams{
		Principal: identity.ID,
		Items:     items,
		Request:   authz.RequestMetadataFromHTTP(gqlx.HTTPRequestFromContext(ctx)),
	}
	if session != nil {
		multiParams.Session = &session.ID
	}

	scope, decisions, err := f.iam.Authorizer.AuthorizeMulti(ctx, multiParams)
	if err != nil {
		return f.fetchAuthorizesIndividually(ctx, keys, identity.ID, session)
	}

	result := make(map[AuthorizeKey]AuthorizeResult, len(keys))
	perKeyErrs := make(dataloadgen.MappedFetchError[AuthorizeKey])

	for i, key := range keys {
		if decisions[i] != nil {
			perKeyErrs[key] = decisions[i]
			continue
		}

		result[key] = AuthorizeResult{Scope: scope}
	}

	if len(perKeyErrs) > 0 {
		return result, perKeyErrs
	}

	return result, nil
}

// fetchAuthorizesIndividually is the per-item fallback used when
// AuthorizeMulti cannot evaluate the batch as a whole.
func (f *batchFetcher) fetchAuthorizesIndividually(
	ctx context.Context,
	keys []AuthorizeKey,
	principalID gid.GID,
	session *coredata.Session,
) (map[AuthorizeKey]AuthorizeResult, error) {
	result := make(map[AuthorizeKey]AuthorizeResult, len(keys))
	perKeyErrs := make(dataloadgen.MappedFetchError[AuthorizeKey])

	for _, key := range keys {
		attrs, err := decodeAuthorizeKeyAttributes(key.ResourceAttributes)
		if err != nil {
			return nil, fmt.Errorf("cannot decode authorize key attributes: %w", err)
		}

		params := iam.AuthorizeParams{
			Principal:           principalID,
			Resource:            key.ResourceID,
			Action:              key.Action,
			ResourceAttributes:  make(map[string]string, len(attrs)),
			DryRun:              key.DryRun,
			SkipAssumptionCheck: key.SkipAssumptionCheck,
		}
		maps.Copy(params.ResourceAttributes, attrs)

		if session != nil {
			params.Session = &session.ID
		}

		params.Request = authz.RequestMetadataFromHTTP(gqlx.HTTPRequestFromContext(ctx))

		scope, err := f.iam.Authorizer.Authorize(ctx, params)
		if err != nil {
			perKeyErrs[key] = err
			continue
		}

		result[key] = AuthorizeResult{Scope: scope}
	}

	if len(perKeyErrs) > 0 {
		return result, perKeyErrs
	}

	return result, nil
}

func EncodeAuthorizeKeyAttributes(attrs policy.Attributes) string {
	if len(attrs) == 0 {
		return ""
	}

	b, _ := json.Marshal(attrs)

	return string(b)
}

func decodeAuthorizeKeyAttributes(s string) (policy.Attributes, error) {
	attrs := policy.Attributes{}
	if s == "" {
		return attrs, nil
	}

	if err := json.Unmarshal([]byte(s), &attrs); err != nil {
		return nil, err
	}

	return attrs, nil
}

func scopeFromContext(ctx context.Context, tenantID gid.TenantID) *coredata.Scope {
	return coredata.NewScope(tenantID, authn.IdentityFromContext(ctx).ID)
}

func gidKeysByTenant(keys []gid.GID) map[gid.TenantID][]gid.GID {
	keysByTenant := make(map[gid.TenantID][]gid.GID)

	for _, key := range keys {
		tenantID := key.TenantID()
		keysByTenant[tenantID] = append(keysByTenant[tenantID], key)
	}

	return keysByTenant
}
