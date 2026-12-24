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

package visitor

import (
	"context"
	_ "embed"
	"fmt"
	"io"
	"strings"
	"text/template"

	"go.gearno.de/x/ref"
	portal "go.probo.inc/probo/pkg/complianceportal"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
)

//go:embed compliance.md.tmpl
var complianceTmplContent string

//go:embed sitemap.xml.tmpl
var sitemapTmplContent string

//go:embed robots.txt.tmpl
var robotsTmplContent string

var complianceTmpl = template.Must(
	template.New("compliance").
		Funcs(template.FuncMap{
			"cell": func(s string) string {
				s = strings.ReplaceAll(s, `|`, `\|`)
				s = strings.ReplaceAll(s, "\n", " ")
				s = strings.ReplaceAll(s, "\r", "")

				return s
			},
		}).
		Parse(complianceTmplContent),
)

var sitemapTmpl = template.Must(
	template.New("sitemap").Parse(sitemapTmplContent),
)

var robotsTmpl = template.Must(
	template.New("robots").Parse(robotsTmplContent),
)

type (
	// PublicFacts is the shared public SEO/GEO dataset for llms.txt and
	// (later) bot HTML enrichment. Only publicly visible portal fields.
	PublicFacts struct {
		OrgName      string
		Description  string
		Details      []PublicFactDetail
		Frameworks   []PublicFactFramework
		Documents    []PublicFactDocument
		Audits       []PublicFactAudit
		ThirdParties []PublicFactThirdParty
		References   []PublicFactReference
		CustomLinks  []PublicFactCustomLink
	}

	PublicFactDetail struct {
		Label string
		Value string
	}

	PublicFactFramework struct {
		Name        string
		Description string
	}

	PublicFactDocument struct {
		Title string
		Type  string
	}

	PublicFactAudit struct {
		Name       string
		Frameworks string
		ValidFrom  string
		ValidUntil string
	}

	PublicFactThirdParty struct {
		Name      string
		Category  string
		Countries string
		Website   string
	}

	PublicFactReference struct {
		Name        string
		Description string
		Website     string
	}

	PublicFactCustomLink struct {
		Name string
		URL  string
	}
)

// LoadPublicFacts assembles the public compliance-portal facts used by
// llms.txt and bot HTML enrichment. Filters match the unauthenticated
// markdown / sitemap surface (public visibility only).
func (s *Service) LoadPublicFacts(
	ctx context.Context,
	compliancePageID gid.GID,
	scope coredata.Scoper,
) (*PublicFacts, error) {
	org, err := s.GetPortalOrganization(ctx, compliancePageID)
	if err != nil {
		return nil, fmt.Errorf("cannot load organization for compliance page: %w", err)
	}

	compliancePage, err := s.GetPortalByID(ctx, compliancePageID)
	if err != nil {
		return nil, fmt.Errorf("cannot load compliance page: %w", err)
	}

	facts := &PublicFacts{
		OrgName: org.Name,
	}

	if compliancePage.Description != nil && *compliancePage.Description != "" {
		facts.Description = *compliancePage.Description
	}

	if compliancePage.WebsiteURL != nil && *compliancePage.WebsiteURL != "" {
		facts.Details = append(
			facts.Details,
			PublicFactDetail{Label: "Website", Value: *compliancePage.WebsiteURL},
		)
	}

	if compliancePage.Email != nil && *compliancePage.Email != "" {
		facts.Details = append(
			facts.Details,
			PublicFactDetail{Label: "Email", Value: *compliancePage.Email},
		)
	}

	if compliancePage.HeadquarterAddress != nil && *compliancePage.HeadquarterAddress != "" {
		facts.Details = append(
			facts.Details,
			PublicFactDetail{Label: "Headquarters", Value: *compliancePage.HeadquarterAddress},
		)
	}

	facts.Frameworks, err = s.fetchComplianceFrameworks(ctx, scope, compliancePageID)
	if err != nil {
		return nil, fmt.Errorf("cannot fetch compliance frameworks: %w", err)
	}

	facts.Documents, err = s.fetchDocuments(ctx, scope, compliancePageID)
	if err != nil {
		return nil, fmt.Errorf("cannot fetch documents: %w", err)
	}

	facts.Audits, err = s.fetchAudits(ctx, scope, compliancePageID)
	if err != nil {
		return nil, fmt.Errorf("cannot fetch audits: %w", err)
	}

	facts.ThirdParties, err = s.fetchThirdParties(ctx, scope, compliancePageID)
	if err != nil {
		return nil, fmt.Errorf("cannot fetch thirdParties: %w", err)
	}

	facts.References, err = s.fetchReferences(ctx, scope, compliancePageID)
	if err != nil {
		return nil, fmt.Errorf("cannot fetch references: %w", err)
	}

	facts.CustomLinks, err = s.fetchCustomLinks(ctx, scope, compliancePageID)
	if err != nil {
		return nil, fmt.Errorf("cannot fetch external links: %w", err)
	}

	return facts, nil
}

func (s *Service) RenderCompliancePortalMarkdown(
	ctx context.Context,
	w io.Writer,
	compliancePageID gid.GID,
	scope coredata.Scoper,
) error {
	facts, err := s.LoadPublicFacts(ctx, compliancePageID, scope)
	if err != nil {
		return err
	}

	if err := complianceTmpl.Execute(w, facts); err != nil {
		return fmt.Errorf("cannot render compliance page markdown: %w", err)
	}

	return nil
}

type (
	sitemapData struct {
		BaseURL   string
		Locale    string
		Documents []string
	}

	robotsData struct {
		Indexable bool
		BaseURL   string
	}
)

func (s *Service) RenderSitemap(
	ctx context.Context,
	w io.Writer,
	compliancePageID gid.GID,
	scope coredata.Scoper,
	baseURL string,
	locale string,
) error {
	if locale == "" {
		locale = portal.DefaultLocale
	}

	data := &sitemapData{
		BaseURL: baseURL,
		Locale:  locale,
	}

	documents, err := s.fetchDocumentIDs(ctx, scope, compliancePageID)
	if err != nil {
		return fmt.Errorf("cannot fetch document IDs for sitemap: %w", err)
	}

	data.Documents = documents

	if err := sitemapTmpl.Execute(w, data); err != nil {
		return fmt.Errorf("cannot render sitemap: %w", err)
	}

	return nil
}

func (s *Service) RenderRobotsTxt(
	ctx context.Context,
	w io.Writer,
	searchEngineIndexing coredata.SearchEngineIndexing,
	baseURL string,
) error {
	data := &robotsData{
		Indexable: searchEngineIndexing == coredata.SearchEngineIndexingIndexable,
		BaseURL:   baseURL,
	}

	if err := robotsTmpl.Execute(w, data); err != nil {
		return fmt.Errorf("cannot render robots.txt: %w", err)
	}

	return nil
}

func (s *Service) fetchDocumentIDs(
	ctx context.Context,
	scope coredata.Scoper,
	compliancePageID gid.GID,
) ([]string, error) {
	seen := make(map[gid.GID]struct{})

	var resourceIDs []gid.GID

	appendResourceID := func(id gid.GID) {
		if _, ok := seen[id]; ok {
			return
		}

		seen[id] = struct{}{}
		resourceIDs = append(resourceIDs, id)
	}

	// The sitemap is served to unauthenticated crawlers: only resources
	// published publicly on this portal may be enumerated.
	documentFilter := coredata.NewDocumentCompliancePortalFilter().
		WithCompliancePortalVisibilities(coredata.CompliancePortalVisibilityPublic)

	var cursorKey *page.CursorKey
	for {
		cursor := page.NewCursor(
			page.MaxCursorSize,
			cursorKey,
			page.Head,
			page.OrderBy[coredata.DocumentOrderField]{
				Field:     coredata.DocumentOrderFieldTitle,
				Direction: page.OrderDirectionAsc,
			},
		)

		result, err := s.ListDocumentsForCompliancePortalID(ctx, scope, compliancePageID, cursor, documentFilter)
		if err != nil {
			return nil, fmt.Errorf("cannot list documents: %w", err)
		}

		for _, doc := range result.Data {
			appendResourceID(doc.ID)
		}

		if !result.Info.HasNext {
			break
		}

		last := result.Data[len(result.Data)-1]
		ck := last.CursorKey(coredata.DocumentOrderFieldTitle)
		cursorKey = &ck
	}

	portalFileFilter := coredata.NewCompliancePortalFileFilter(
		coredata.WithCompliancePortalFileVisibilities(coredata.CompliancePortalVisibilityPublic),
	)

	cursorKey = nil
	for {
		cursor := page.NewCursor(
			page.MaxCursorSize,
			cursorKey,
			page.Head,
			page.OrderBy[coredata.CompliancePortalFileOrderField]{
				Field:     coredata.CompliancePortalFileOrderFieldCreatedAt,
				Direction: page.OrderDirectionAsc,
			},
		)

		result, err := s.ListPortalFilesForCompliancePortalID(
			ctx,
			scope,
			compliancePageID,
			cursor,
			portalFileFilter,
		)
		if err != nil {
			return nil, fmt.Errorf("cannot list compliance page files: %w", err)
		}

		for _, file := range result.Data {
			appendResourceID(file.ID)
		}

		if !result.Info.HasNext {
			break
		}

		last := result.Data[len(result.Data)-1]
		ck := last.CursorKey(coredata.CompliancePortalFileOrderFieldCreatedAt)
		cursorKey = &ck
	}

	auditFilter := coredata.NewAuditCompliancePortalFilter().
		WithCompliancePortalVisibilities(coredata.CompliancePortalVisibilityPublic)

	cursorKey = nil
	for {
		cursor := page.NewCursor(
			page.MaxCursorSize,
			cursorKey,
			page.Head,
			page.OrderBy[coredata.AuditOrderField]{
				Field:     coredata.AuditOrderFieldCreatedAt,
				Direction: page.OrderDirectionAsc,
			},
		)

		result, err := s.ListAuditsForCompliancePortalID(ctx, scope, compliancePageID, cursor, auditFilter)
		if err != nil {
			return nil, fmt.Errorf("cannot list audits: %w", err)
		}

		auditIDs := make([]gid.GID, len(result.Data))
		for i, audit := range result.Data {
			auditIDs[i] = audit.ID
		}

		reportFileIDsByAuditID, err := s.ListReportFileIDsByAuditIDs(ctx, scope, auditIDs)
		if err != nil {
			return nil, fmt.Errorf("cannot list audit report files: %w", err)
		}

		for _, audit := range result.Data {
			for _, reportFileID := range reportFileIDsByAuditID[audit.ID] {
				appendResourceID(reportFileID)
			}
		}

		if !result.Info.HasNext {
			break
		}

		last := result.Data[len(result.Data)-1]
		ck := last.CursorKey(coredata.AuditOrderFieldCreatedAt)
		cursorKey = &ck
	}

	aliases, err := s.resourceAlias.LoadByResourceIDs(ctx, scope, resourceIDs)
	if err != nil {
		return nil, fmt.Errorf("cannot load resource aliases: %w", err)
	}

	paths := make([]string, 0, len(resourceIDs))
	for _, resourceID := range resourceIDs {
		if alias, ok := aliases[resourceID]; ok {
			paths = append(paths, alias)
			continue
		}

		paths = append(paths, resourceID.String())
	}

	return paths, nil
}

func (s *Service) fetchComplianceFrameworks(
	ctx context.Context,
	scope coredata.Scoper,
	compliancePageID gid.GID,
) ([]PublicFactFramework, error) {
	var frameworks []PublicFactFramework

	var cursorKey *page.CursorKey
	for {
		cursor := page.NewCursor(
			page.MaxCursorSize,
			cursorKey,
			page.Head,
			page.OrderBy[coredata.ComplianceFrameworkOrderField]{
				Field:     coredata.ComplianceFrameworkOrderFieldRank,
				Direction: page.OrderDirectionAsc,
			},
		)

		result, err := s.ListComplianceFrameworksByPortalID(ctx, scope, compliancePageID, cursor)
		if err != nil {
			return nil, fmt.Errorf("cannot list compliance frameworks: %w", err)
		}

		for _, cf := range result.Data {
			if cf.Visibility != coredata.ComplianceFrameworkVisibilityPublic {
				continue
			}

			fw, err := s.GetFramework(ctx, scope, cf.FrameworkID)
			if err != nil {
				return nil, fmt.Errorf("cannot get framework %s: %w", cf.FrameworkID, err)
			}

			fi := PublicFactFramework{Name: fw.Name}
			if fw.Description != nil {
				fi.Description = *fw.Description
			}

			frameworks = append(frameworks, fi)
		}

		if !result.Info.HasNext {
			break
		}

		last := result.Data[len(result.Data)-1]
		ck := last.CursorKey(coredata.ComplianceFrameworkOrderFieldRank)
		cursorKey = &ck
	}

	return frameworks, nil
}

func (s *Service) fetchDocuments(
	ctx context.Context,
	scope coredata.Scoper,
	compliancePageID gid.GID,
) ([]PublicFactDocument, error) {
	var docs []PublicFactDocument

	// The markdown rendition is served unauthenticated: only documents
	// published publicly on this portal may be listed.
	filter := coredata.NewDocumentCompliancePortalFilter().
		WithCompliancePortalVisibilities(coredata.CompliancePortalVisibilityPublic)

	var cursorKey *page.CursorKey
	for {
		cursor := page.NewCursor(
			page.MaxCursorSize,
			cursorKey,
			page.Head,
			page.OrderBy[coredata.DocumentOrderField]{
				Field:     coredata.DocumentOrderFieldTitle,
				Direction: page.OrderDirectionAsc,
			},
		)

		result, err := s.ListDocumentsForCompliancePortalID(ctx, scope, compliancePageID, cursor, filter)
		if err != nil {
			return nil, fmt.Errorf("cannot list documents: %w", err)
		}

		for _, doc := range result.Data {
			docs = append(
				docs,
				PublicFactDocument{
					Title: doc.Title,
					Type:  doc.DocumentType.String(),
				},
			)
		}

		if !result.Info.HasNext {
			break
		}

		last := result.Data[len(result.Data)-1]
		ck := last.CursorKey(coredata.DocumentOrderFieldTitle)
		cursorKey = &ck
	}

	return docs, nil
}

func (s *Service) fetchAudits(
	ctx context.Context,
	scope coredata.Scoper,
	compliancePageID gid.GID,
) ([]PublicFactAudit, error) {
	var audits []PublicFactAudit

	// The markdown rendition is served unauthenticated: only audits published
	// publicly on this portal may be listed.
	filter := coredata.NewAuditCompliancePortalFilter().
		WithCompliancePortalVisibilities(coredata.CompliancePortalVisibilityPublic)

	var cursorKey *page.CursorKey
	for {
		cursor := page.NewCursor(
			page.MaxCursorSize,
			cursorKey,
			page.Head,
			page.OrderBy[coredata.AuditOrderField]{
				Field:     coredata.AuditOrderFieldCreatedAt,
				Direction: page.OrderDirectionAsc,
			},
		)

		result, err := s.ListAuditsForCompliancePortalID(ctx, scope, compliancePageID, cursor, filter)
		if err != nil {
			return nil, fmt.Errorf("cannot list audits: %w", err)
		}

		auditIDs := make([]gid.GID, len(result.Data))

		for i, audit := range result.Data {
			auditIDs[i] = audit.ID
		}

		namesByAudit, err := s.frameworkNamesByAuditID(ctx, scope, auditIDs)
		if err != nil {
			return nil, fmt.Errorf("cannot list audit frameworks: %w", err)
		}

		for _, audit := range result.Data {
			ai := PublicFactAudit{
				Name:       ref.UnrefOrZero(audit.Name),
				Frameworks: strings.Join(namesByAudit[audit.ID], ", "),
			}
			if audit.ValidFrom != nil {
				ai.ValidFrom = audit.ValidFrom.Format("2006-01-02")
			}

			if audit.ValidUntil != nil {
				ai.ValidUntil = audit.ValidUntil.Format("2006-01-02")
			}

			audits = append(audits, ai)
		}

		if !result.Info.HasNext {
			break
		}

		last := result.Data[len(result.Data)-1]
		ck := last.CursorKey(coredata.AuditOrderFieldCreatedAt)
		cursorKey = &ck
	}

	return audits, nil
}

func (s *Service) fetchThirdParties(
	ctx context.Context,
	scope coredata.Scoper,
	compliancePageID gid.GID,
) ([]PublicFactThirdParty, error) {
	var thirdParties []PublicFactThirdParty

	var cursorKey *page.CursorKey
	for {
		cursor := page.NewCursor(
			page.MaxCursorSize,
			cursorKey,
			page.Head,
			page.OrderBy[coredata.ThirdPartyOrderField]{
				Field:     coredata.ThirdPartyOrderFieldName,
				Direction: page.OrderDirectionAsc,
			},
		)

		result, err := s.ListThirdPartiesForCompliancePortalID(ctx, scope, compliancePageID, cursor, nil)
		if err != nil {
			return nil, fmt.Errorf("cannot list thirdParties: %w", err)
		}

		for _, v := range result.Data {
			var countries []string
			for _, c := range v.Countries {
				countries = append(countries, c.String())
			}

			thirdParties = append(
				thirdParties,
				PublicFactThirdParty{
					Name:      v.Name,
					Category:  v.Category.String(),
					Countries: strings.Join(countries, ", "),
					Website:   ref.UnrefOrZero(v.WebsiteURL),
				},
			)
		}

		if !result.Info.HasNext {
			break
		}

		last := result.Data[len(result.Data)-1]
		ck := last.CursorKey(coredata.ThirdPartyOrderFieldName)
		cursorKey = &ck
	}

	return thirdParties, nil
}

func (s *Service) fetchReferences(
	ctx context.Context,
	scope coredata.Scoper,
	compliancePageID gid.GID,
) ([]PublicFactReference, error) {
	var refs []PublicFactReference

	var cursorKey *page.CursorKey
	for {
		cursor := page.NewCursor(
			page.MaxCursorSize,
			cursorKey,
			page.Head,
			page.OrderBy[coredata.CompliancePortalReferenceOrderField]{
				Field:     coredata.CompliancePortalReferenceOrderFieldRank,
				Direction: page.OrderDirectionAsc,
			},
		)

		result, err := s.ListPortalReferencesForPortalID(ctx, scope, compliancePageID, cursor)
		if err != nil {
			return nil, fmt.Errorf("cannot list references: %w", err)
		}

		for _, r := range result.Data {
			ri := PublicFactReference{
				Name:    r.Name,
				Website: r.WebsiteURL,
			}
			if r.Description != nil {
				ri.Description = *r.Description
			}

			refs = append(refs, ri)
		}

		if !result.Info.HasNext {
			break
		}

		last := result.Data[len(result.Data)-1]
		ck := last.CursorKey(coredata.CompliancePortalReferenceOrderFieldRank)
		cursorKey = &ck
	}

	return refs, nil
}

func (s *Service) fetchCustomLinks(
	ctx context.Context,
	scope coredata.Scoper,
	compliancePageID gid.GID,
) ([]PublicFactCustomLink, error) {
	var links []PublicFactCustomLink

	var cursorKey *page.CursorKey
	for {
		cursor := page.NewCursor(
			page.MaxCursorSize,
			cursorKey,
			page.Head,
			page.OrderBy[coredata.ComplianceCustomLinkOrderField]{
				Field:     coredata.ComplianceCustomLinkOrderFieldRank,
				Direction: page.OrderDirectionAsc,
			},
		)

		result, err := s.ListCustomLinksForPortalID(ctx, scope, compliancePageID, cursor)
		if err != nil {
			return nil, fmt.Errorf("cannot list custom links: %w", err)
		}

		for _, l := range result.Data {
			links = append(
				links,
				PublicFactCustomLink{
					Name: l.Name,
					URL:  l.URL,
				},
			)
		}

		if !result.Info.HasNext {
			break
		}

		last := result.Data[len(result.Data)-1]
		ck := last.CursorKey(coredata.ComplianceCustomLinkOrderFieldRank)
		cursorKey = &ck
	}

	return links, nil
}
