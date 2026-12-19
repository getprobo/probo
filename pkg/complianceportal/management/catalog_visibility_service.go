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

package management

import (
	"context"
	"fmt"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

func (s *Service) GetDocumentLinks(
	ctx context.Context,
	scope coredata.Scoper,
	compliancePortalID gid.GID,
	documentIDs []gid.GID,
) (coredata.CompliancePortalDocuments, error) {
	var rows coredata.CompliancePortalDocuments

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return rows.LoadByCompliancePortalIDAndDocumentIDs(
				ctx,
				conn,
				scope,
				compliancePortalID,
				documentIDs,
			)
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot load portal document links: %w", err)
	}

	return rows, nil
}

func (s *Service) GetAuditLinks(
	ctx context.Context,
	scope coredata.Scoper,
	compliancePortalID gid.GID,
	auditIDs []gid.GID,
) (coredata.CompliancePortalAudits, error) {
	var rows coredata.CompliancePortalAudits

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			byAuditID, err := coredata.LoadCompliancePortalAuditsByCompliancePortalIDAndAuditIDs(
				ctx,
				conn,
				scope,
				compliancePortalID,
				auditIDs,
			)
			if err != nil {
				return err
			}

			rows = make(coredata.CompliancePortalAudits, 0, len(byAuditID))
			for _, link := range byAuditID {
				rows = append(rows, link)
			}

			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot load portal audit links: %w", err)
	}

	return rows, nil
}

func (s *Service) GetAuditLinksByReportFileIDs(
	ctx context.Context,
	scope coredata.Scoper,
	compliancePortalID gid.GID,
	reportFileIDs []gid.GID,
) (map[gid.GID][]*coredata.CompliancePortalAudit, error) {
	if len(reportFileIDs) == 0 {
		return map[gid.GID][]*coredata.CompliancePortalAudit{}, nil
	}

	var rowsByReportFileID map[gid.GID][]*coredata.CompliancePortalAudit

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			var audits coredata.Audits
			if err := audits.LoadByReportFileIDs(ctx, conn, scope, reportFileIDs); err != nil {
				return err
			}

			auditIDs := make([]gid.GID, 0, len(audits))
			for _, audit := range audits {
				auditIDs = append(auditIDs, audit.ID)
			}

			var reportLinks coredata.AuditReportFiles
			if err := reportLinks.LoadByAuditIDs(ctx, conn, scope, auditIDs); err != nil {
				return err
			}

			requested := make(map[gid.GID]struct{}, len(reportFileIDs))
			for _, id := range reportFileIDs {
				requested[id] = struct{}{}
			}

			reportFileIDsByAuditID := make(map[gid.GID][]gid.GID, len(audits))

			for _, link := range reportLinks {
				if _, ok := requested[link.FileID]; !ok {
					continue
				}

				reportFileIDsByAuditID[link.AuditID] = append(reportFileIDsByAuditID[link.AuditID], link.FileID)
			}

			linksByAuditID, err := coredata.LoadCompliancePortalAuditsByCompliancePortalIDAndAuditIDs(
				ctx,
				conn,
				scope,
				compliancePortalID,
				auditIDs,
			)
			if err != nil {
				return err
			}

			rowsByReportFileID = make(map[gid.GID][]*coredata.CompliancePortalAudit, len(reportFileIDs))

			for auditID, link := range linksByAuditID {
				for _, reportFileID := range reportFileIDsByAuditID[auditID] {
					rowsByReportFileID[reportFileID] = append(rowsByReportFileID[reportFileID], link)
				}
			}

			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot load portal audit links: %w", err)
	}

	return rowsByReportFileID, nil
}

func (s *Service) GetThirdPartyLinks(
	ctx context.Context,
	scope coredata.Scoper,
	compliancePortalID gid.GID,
	thirdPartyIDs []gid.GID,
) (coredata.CompliancePortalThirdParties, error) {
	var rows coredata.CompliancePortalThirdParties

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			byThirdPartyID, err := coredata.LoadCompliancePortalThirdPartiesByCompliancePortalIDAndThirdPartyIDs(
				ctx,
				conn,
				scope,
				compliancePortalID,
				thirdPartyIDs,
			)
			if err != nil {
				return err
			}

			rows = make(coredata.CompliancePortalThirdParties, 0, len(byThirdPartyID))
			for _, link := range byThirdPartyID {
				rows = append(rows, link)
			}

			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot load portal third party links: %w", err)
	}

	return rows, nil
}

func (s *Service) GetInternalControlLinks(
	ctx context.Context,
	scope coredata.Scoper,
	compliancePortalID gid.GID,
	internalControlIDs []gid.GID,
) (coredata.CompliancePortalInternalControls, error) {
	var rows coredata.CompliancePortalInternalControls

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			byInternalControlID, err := coredata.LoadCompliancePortalInternalControlsByCompliancePortalIDAndInternalControlIDs(
				ctx,
				conn,
				scope,
				compliancePortalID,
				internalControlIDs,
			)
			if err != nil {
				return err
			}

			rows = make(coredata.CompliancePortalInternalControls, 0, len(byInternalControlID))
			for _, link := range byInternalControlID {
				rows = append(rows, link)
			}

			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot load portal internal control links: %w", err)
	}

	return rows, nil
}
