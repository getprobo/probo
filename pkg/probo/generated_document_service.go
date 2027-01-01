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

package probo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"text/template"
	"time"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/docgen"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
	"go.probo.inc/probo/pkg/prosemirror"
	"go.probo.inc/probo/pkg/richtext"
	"go.probo.inc/probo/pkg/riskmanagement"
	webhooktypes "go.probo.inc/probo/pkg/webhook/types"
)

type GeneratedDocumentService struct {
	svc *Service
}

// omitEmptyText drops text nodes whose text is empty. Generated templates emit
// one for each blank field, and a text node must carry text.
func omitEmptyText(raw string) (string, error) {
	node, err := prosemirror.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("cannot parse generated document: %w", err)
	}

	if !dropEmptyText(&node) {
		return raw, nil
	}

	out, err := json.Marshal(node)
	if err != nil {
		return "", fmt.Errorf("cannot marshal generated document: %w", err)
	}

	return string(out), nil
}

func dropEmptyText(n *prosemirror.Node) bool {
	changed := false
	kept := make([]prosemirror.Node, 0, len(n.Content))

	for i := range n.Content {
		child := n.Content[i]
		if child.Type == prosemirror.NodeText && child.Text == "" {
			changed = true

			continue
		}

		if dropEmptyText(&child) {
			changed = true
		}

		kept = append(kept, child)
	}

	n.Content = kept

	return changed
}

func (s *GeneratedDocumentService) PublishStatementOfApplicability(
	ctx context.Context, scope coredata.Scoper,
	statementOfApplicabilityID gid.GID,
	approverIDs []gid.GID,
	minor bool,
) (*coredata.Document, *coredata.DocumentVersion, error) {
	var (
		document        *coredata.Document
		documentVersion *coredata.DocumentVersion
	)

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			soa := &coredata.StatementOfApplicability{}
			if err := soa.LoadByID(ctx, tx, scope, statementOfApplicabilityID); err != nil {
				return fmt.Errorf("cannot load statement of applicability: %w", err)
			}

			documentData, err := s.buildStatementOfApplicabilityDocumentData(ctx, scope, tx, soa)
			if err != nil {
				return fmt.Errorf("cannot build document data: %w", err)
			}

			prosemirrorJSON, err := BuildStatementOfApplicabilityDocument(documentData)
			if err != nil {
				return fmt.Errorf("cannot build prosemirror document: %w", err)
			}

			now := time.Now()

			var existingDoc *coredata.Document

			if soa.DocumentID != nil {
				doc := &coredata.Document{}

				err = doc.LoadByID(ctx, tx, scope, *soa.DocumentID)
				if err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
					return fmt.Errorf("cannot load statement of applicability document: %w", err)
				}

				if err == nil && doc.ArchivedAt == nil {
					existingDoc = doc
				} else {
					soa.DocumentID = nil

					soa.UpdatedAt = now
					if err := soa.Update(ctx, tx, scope); err != nil {
						return fmt.Errorf("cannot clear document reference: %w", err)
					}
				}
			}

			if existingDoc == nil {
				documentID := gid.New(scope.GetTenantID(), coredata.DocumentEntityType)

				document = &coredata.Document{
					ID:             documentID,
					OrganizationID: soa.OrganizationID,
					WriteMode:      coredata.DocumentWriteModeGenerated,
					Status:         coredata.DocumentStatusActive,
					CreatedAt:      now,
					UpdatedAt:      now,
				}

				if err := document.Insert(ctx, tx, scope); err != nil {
					return fmt.Errorf("cannot insert document: %w", err)
				}

				soa.DocumentID = &documentID

				soa.UpdatedAt = now
				if err := soa.Update(ctx, tx, scope); err != nil {
					return fmt.Errorf("cannot update document reference: %w", err)
				}
			} else {
				document = existingDoc
			}

			documentVersionID := gid.New(scope.GetTenantID(), coredata.DocumentVersionEntityType)
			documentVersion = &coredata.DocumentVersion{
				ID:             documentVersionID,
				OrganizationID: soa.OrganizationID,
				DocumentID:     document.ID,
				Title:          soa.Name,
				Content:        prosemirrorJSON,
				Classification: coredata.DocumentClassificationConfidential,
				DocumentType:   coredata.DocumentTypeStatementOfApplicability,
				Orientation:    coredata.DocumentVersionOrientationLandscape,
				CreatedAt:      now,
				UpdatedAt:      now,
			}

			return s.publishOrRequestApproval(
				ctx,
				scope,
				tx,
				document,
				documentVersion,
				soa.OrganizationID,
				approverIDs,
				minor,
				now,
			)
		},
	)
	if err != nil {
		return nil, nil, err
	}

	return document, documentVersion, nil
}

func (s *GeneratedDocumentService) buildStatementOfApplicabilityDocumentData(
	ctx context.Context, scope coredata.Scoper,
	conn pg.Querier,
	statementOfApplicability *coredata.StatementOfApplicability,
) (docgen.StatementOfApplicabilityData, error) {
	organization := &coredata.Organization{}
	if err := organization.LoadByID(ctx, conn, scope, statementOfApplicability.OrganizationID); err != nil {
		return docgen.StatementOfApplicabilityData{}, fmt.Errorf("cannot load organization: %w", err)
	}

	applicabilityStatements, err := page.LoadAll(
		ctx,
		page.OrderBy[coredata.ApplicabilityStatementOrderField]{
			Field:     coredata.ApplicabilityStatementOrderFieldControlSectionTitle,
			Direction: page.OrderDirectionAsc,
		},
		func(ctx context.Context, cursor *page.Cursor[coredata.ApplicabilityStatementOrderField]) ([]*coredata.ApplicabilityStatement, error) {
			var batch coredata.ApplicabilityStatements
			if err := batch.LoadByStatementOfApplicabilityID(ctx, conn, scope, statementOfApplicability.ID, cursor); err != nil {
				return nil, fmt.Errorf("cannot load applicability statements: %w", err)
			}

			return batch, nil
		},
	)
	if err != nil {
		return docgen.StatementOfApplicabilityData{}, err
	}

	if len(applicabilityStatements) == 0 {
		return docgen.StatementOfApplicabilityData{
			Title:            statementOfApplicability.Name,
			OrganizationName: organization.Name,
			CreatedAt:        statementOfApplicability.CreatedAt,
			TotalControls:    0,
		}, nil
	}

	controlIDs := make([]gid.GID, len(applicabilityStatements))
	for i, stmt := range applicabilityStatements {
		controlIDs[i] = stmt.ControlID
	}

	var controls coredata.Controls
	if err := controls.LoadByIDs(ctx, conn, scope, controlIDs); err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
		return docgen.StatementOfApplicabilityData{}, fmt.Errorf("cannot load controls: %w", err)
	}

	controlMap := make(map[gid.GID]*coredata.Control, len(controls))
	frameworkIDSet := make(map[gid.GID]struct{})

	for _, c := range controls {
		controlMap[c.ID] = c
		frameworkIDSet[c.FrameworkID] = struct{}{}
	}

	frameworkIDs := make([]gid.GID, 0, len(frameworkIDSet))
	for id := range frameworkIDSet {
		frameworkIDs = append(frameworkIDs, id)
	}

	var frameworks coredata.Frameworks
	if err := frameworks.LoadByIDs(ctx, conn, scope, frameworkIDs); err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
		return docgen.StatementOfApplicabilityData{}, fmt.Errorf("cannot load frameworks: %w", err)
	}

	frameworkMap := make(map[gid.GID]*coredata.Framework, len(frameworks))
	for _, f := range frameworks {
		frameworkMap[f.ID] = f
	}

	controlOblTypes, err := coredata.LoadObligationTypesByControlIDs(ctx, conn, scope, controlIDs)
	if err != nil {
		return docgen.StatementOfApplicabilityData{}, fmt.Errorf("cannot load obligation types: %w", err)
	}

	type obligationKey struct {
		controlID gid.GID
		oblType   coredata.ObligationType
	}

	oblSet := make(map[obligationKey]struct{}, len(controlOblTypes))
	for _, co := range controlOblTypes {
		oblSet[obligationKey{co.ControlID, co.ObligationType}] = struct{}{}
	}

	var controlsWithRisk coredata.ControlsWithRisk
	if err := controlsWithRisk.LoadByControlIDs(ctx, conn, scope, controlIDs); err != nil {
		return docgen.StatementOfApplicabilityData{}, fmt.Errorf("cannot load controls with risks: %w", err)
	}

	riskSet := make(map[gid.GID]struct{}, len(controlsWithRisk))
	for _, cwr := range controlsWithRisk {
		riskSet[cwr.ControlID] = struct{}{}
	}

	rows := make([]docgen.SOARow, 0, len(applicabilityStatements))

	for _, stmt := range applicabilityStatements {
		control := controlMap[stmt.ControlID]
		if control == nil {
			continue
		}

		framework := frameworkMap[control.FrameworkID]
		if framework == nil {
			continue
		}

		applicable := stmt.Applicability

		justification := "-"
		if !applicable && stmt.Justification != nil {
			justification = *stmt.Justification
		}

		notImplJustification := "-"
		if applicable && control.MaturityLevel == coredata.ControlMaturityLevelNone && control.NotImplementedJustification != nil {
			notImplJustification = *control.NotImplementedJustification
		}

		regulatory := "-"
		contractual := "-"
		bestPractice := "-"
		riskAssessment := "-"

		if applicable {
			_, hasLegal := oblSet[obligationKey{stmt.ControlID, coredata.ObligationTypeLegal}]
			regulatory = docgen.BoolLabel(hasLegal)
			_, hasContractual := oblSet[obligationKey{stmt.ControlID, coredata.ObligationTypeContractual}]
			contractual = docgen.BoolLabel(hasContractual)
			bestPractice = docgen.BoolLabel(control.BestPractice)
			_, hasRisk := riskSet[stmt.ControlID]
			riskAssessment = docgen.BoolLabel(hasRisk)
		}

		maturityLevel := "-"
		if applicable {
			maturityLevel = docgen.MaturityLabel(control.MaturityLevel)
		}

		rows = append(rows, docgen.SOARow{
			FrameworkName:        framework.Name,
			ControlSection:       control.SectionTitle,
			ControlName:          control.Name,
			Applicability:        docgen.BoolLabel(applicable),
			Justification:        justification,
			MaturityLevel:        maturityLevel,
			NotImplJustification: notImplJustification,
			Regulatory:           regulatory,
			Contractual:          contractual,
			BestPractice:         bestPractice,
			RiskAssessment:       riskAssessment,
		})
	}

	return docgen.StatementOfApplicabilityData{
		Title:            statementOfApplicability.Name,
		OrganizationName: organization.Name,
		CreatedAt:        statementOfApplicability.CreatedAt,
		TotalControls:    len(applicabilityStatements),
		Rows:             rows,
	}, nil
}

func (s *GeneratedDocumentService) PublishDataList(
	ctx context.Context, scope coredata.Scoper,
	organizationID gid.GID,
	approverIDs []gid.GID,
	minor bool,
) (*coredata.Document, *coredata.DocumentVersion, error) {
	var (
		document        *coredata.Document
		documentVersion *coredata.DocumentVersion
	)

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			organization := &coredata.Organization{}
			if err := organization.LoadByID(ctx, tx, scope, organizationID); err != nil {
				return fmt.Errorf("cannot load organization: %w", err)
			}

			documentData, err := s.buildDataListDocumentData(ctx, scope, tx, organization)
			if err != nil {
				return fmt.Errorf("cannot build document data: %w", err)
			}

			prosemirrorJSON, err := BuildDataListDocument(documentData)
			if err != nil {
				return fmt.Errorf("cannot build prosemirror document: %w", err)
			}

			now := time.Now()

			datum := coredata.Datum{}

			dataDocumentID, err := datum.GetGeneratedDocumentID(ctx, tx, organizationID)
			if err != nil {
				return fmt.Errorf("cannot query generated documents: %w", err)
			}

			var existingDoc *coredata.Document

			if dataDocumentID != nil {
				doc := &coredata.Document{}

				err = doc.LoadByID(ctx, tx, scope, *dataDocumentID)
				if err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
					return fmt.Errorf("cannot load data list document: %w", err)
				}

				if err == nil && doc.ArchivedAt == nil {
					existingDoc = doc
				} else {
					if err := datum.ClearGeneratedDocumentID(ctx, tx, []gid.GID{*dataDocumentID}); err != nil {
						return fmt.Errorf("cannot clear document reference: %w", err)
					}
				}
			}

			if existingDoc == nil {
				documentID := gid.New(scope.GetTenantID(), coredata.DocumentEntityType)

				document = &coredata.Document{
					ID:             documentID,
					OrganizationID: organizationID,
					WriteMode:      coredata.DocumentWriteModeGenerated,
					Status:         coredata.DocumentStatusActive,
					CreatedAt:      now,
					UpdatedAt:      now,
				}

				if err := document.Insert(ctx, tx, scope); err != nil {
					return fmt.Errorf("cannot insert document: %w", err)
				}

				if err := datum.UpsertGeneratedDocumentID(ctx, tx, organizationID, scope.GetTenantID(), documentID); err != nil {
					return fmt.Errorf("cannot upsert generated documents: %w", err)
				}
			} else {
				document = existingDoc
			}

			documentVersionID := gid.New(scope.GetTenantID(), coredata.DocumentVersionEntityType)
			documentVersion = &coredata.DocumentVersion{
				ID:             documentVersionID,
				OrganizationID: organizationID,
				DocumentID:     document.ID,
				Title:          "Data",
				Content:        prosemirrorJSON,
				Classification: coredata.DocumentClassificationConfidential,
				DocumentType:   coredata.DocumentTypeRegister,
				Orientation:    coredata.DocumentVersionOrientationPortrait,
				CreatedAt:      now,
				UpdatedAt:      now,
			}

			return s.publishOrRequestApproval(
				ctx,
				scope,
				tx,
				document,
				documentVersion,
				organizationID,
				approverIDs,
				minor,
				now,
			)
		},
	)
	if err != nil {
		return nil, nil, err
	}

	return document, documentVersion, nil
}

func (s *GeneratedDocumentService) GetDataListDocumentID(
	ctx context.Context, scope coredata.Scoper,
	organizationID gid.GID,
) (*gid.GID, error) {
	var dataDocumentID *gid.GID

	err := s.svc.pg.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		datum := coredata.Datum{}

		var err error

		dataDocumentID, err = datum.GetGeneratedDocumentID(ctx, conn, organizationID)

		return err
	})
	if err != nil {
		return nil, fmt.Errorf("cannot get data list document ID: %w", err)
	}

	return dataDocumentID, nil
}

func (s *GeneratedDocumentService) buildDataListDocumentData(
	ctx context.Context, scope coredata.Scoper,
	conn pg.Querier,
	organization *coredata.Organization,
) (docgen.DataListData, error) {
	data, err := page.LoadAll(
		ctx,
		page.OrderBy[coredata.DatumOrderField]{
			Field:     coredata.DatumOrderFieldName,
			Direction: page.OrderDirectionAsc,
		},
		func(ctx context.Context, cursor *page.Cursor[coredata.DatumOrderField]) ([]*coredata.Datum, error) {
			var batch coredata.Data
			if err := batch.LoadByOrganizationID(ctx, conn, scope, organization.ID, cursor); err != nil {
				return nil, fmt.Errorf("cannot load data: %w", err)
			}

			return batch, nil
		},
	)
	if err != nil {
		return docgen.DataListData{}, err
	}

	if len(data) == 0 {
		return docgen.DataListData{
			Title:            "Data",
			OrganizationName: organization.Name,
			CreatedAt:        time.Now(),
			TotalData:        0,
		}, nil
	}

	ownerIDs := make([]gid.GID, 0, len(data))

	ownerIDSet := make(map[gid.GID]struct{})
	for _, d := range data {
		if _, ok := ownerIDSet[d.OwnerID]; !ok {
			ownerIDs = append(ownerIDs, d.OwnerID)
			ownerIDSet[d.OwnerID] = struct{}{}
		}
	}

	var profiles coredata.MembershipProfiles
	if err := profiles.LoadByIDs(ctx, conn, scope, ownerIDs); err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
		return docgen.DataListData{}, fmt.Errorf("cannot load profiles: %w", err)
	}

	profileMap := make(map[gid.GID]*coredata.MembershipProfile, len(profiles))
	for _, p := range profiles {
		profileMap[p.ID] = p
	}

	rows := make([]docgen.DataListRow, 0, len(data))
	for _, d := range data {
		ownerName := "-"
		if p, ok := profileMap[d.OwnerID]; ok && p.FullName != "" {
			ownerName = p.FullName
		}

		thirdParties, err := page.LoadAll(
			ctx,
			page.OrderBy[coredata.ThirdPartyOrderField]{
				Field:     coredata.ThirdPartyOrderFieldName,
				Direction: page.OrderDirectionAsc,
			},
			func(ctx context.Context, cursor *page.Cursor[coredata.ThirdPartyOrderField]) ([]*coredata.ThirdParty, error) {
				var batch coredata.ThirdParties
				if err := batch.LoadByDatumID(ctx, conn, scope, d.ID, cursor); err != nil {
					return nil, fmt.Errorf("cannot load thirdParties for datum %s: %w", d.ID, err)
				}

				return batch, nil
			},
		)
		if err != nil {
			return docgen.DataListData{}, err
		}

		thirdPartyNames := make([]string, 0, len(thirdParties))
		for _, v := range thirdParties {
			thirdPartyNames = append(thirdPartyNames, v.Name)
		}

		thirdPartyStr := "-"
		if len(thirdPartyNames) > 0 {
			thirdPartyStr = strings.Join(thirdPartyNames, ", ")
		}

		rows = append(rows, docgen.DataListRow{
			Name:           d.Name,
			Classification: formatClassification(d.DataClassification),
			Owner:          ownerName,
			ThirdParties:   thirdPartyStr,
		})
	}

	return docgen.DataListData{
		Title:            "Data",
		OrganizationName: organization.Name,
		CreatedAt:        time.Now(),
		TotalData:        len(data),
		Rows:             rows,
	}, nil
}

func formatClassification(c coredata.DataClassification) string {
	switch c {
	case coredata.DataClassificationPublic:
		return "Public"
	case coredata.DataClassificationInternal:
		return "Internal"
	case coredata.DataClassificationConfidential:
		return "Confidential"
	case coredata.DataClassificationSecret:
		return "Secret"
	default:
		return stringOrNotSpecified(string(c))
	}
}

var dataListTemplate = template.Must(
	template.New("data_list.json.tmpl").
		Funcs(template.FuncMap{
			"json": func(v any) (string, error) {
				b, err := json.Marshal(v)
				if err != nil {
					return "", err
				}

				return string(b), nil
			},
		}).
		ParseFS(Templates, "templates/data_list.json.tmpl"),
)

func BuildDataListDocument(data docgen.DataListData) (string, error) {
	var buf bytes.Buffer
	if err := dataListTemplate.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("cannot execute data list template: %w", err)
	}

	return omitEmptyText(buf.String())
}

func (s *GeneratedDocumentService) PublishAssetList(
	ctx context.Context, scope coredata.Scoper,
	organizationID gid.GID,
	approverIDs []gid.GID,
	minor bool,
	assetIDs []gid.GID,
) (*coredata.Document, *coredata.DocumentVersion, error) {
	var (
		document        *coredata.Document
		documentVersion *coredata.DocumentVersion
	)

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			organization := &coredata.Organization{}
			if err := organization.LoadByID(ctx, tx, scope, organizationID); err != nil {
				return fmt.Errorf("cannot load organization: %w", err)
			}

			documentData, err := s.buildAssetListDocumentData(ctx, scope, tx, organization, assetIDs)
			if err != nil {
				return fmt.Errorf("cannot build document data: %w", err)
			}

			prosemirrorJSON, err := BuildAssetListDocument(documentData)
			if err != nil {
				return fmt.Errorf("cannot build prosemirror document: %w", err)
			}

			now := time.Now()

			asset := coredata.Asset{}

			assetDocumentID, err := asset.GetGeneratedDocumentID(ctx, tx, organizationID)
			if err != nil {
				return fmt.Errorf("cannot query generated documents: %w", err)
			}

			var existingDoc *coredata.Document

			if assetDocumentID != nil {
				doc := &coredata.Document{}

				err = doc.LoadByID(ctx, tx, scope, *assetDocumentID)
				if err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
					return fmt.Errorf("cannot load asset list document: %w", err)
				}

				if err == nil && doc.ArchivedAt == nil {
					existingDoc = doc
				} else {
					if err := asset.ClearGeneratedDocumentID(ctx, tx, []gid.GID{*assetDocumentID}); err != nil {
						return fmt.Errorf("cannot clear document reference: %w", err)
					}
				}
			}

			if existingDoc == nil {
				documentID := gid.New(scope.GetTenantID(), coredata.DocumentEntityType)

				document = &coredata.Document{
					ID:             documentID,
					OrganizationID: organizationID,
					WriteMode:      coredata.DocumentWriteModeGenerated,
					Status:         coredata.DocumentStatusActive,
					CreatedAt:      now,
					UpdatedAt:      now,
				}

				if err := document.Insert(ctx, tx, scope); err != nil {
					return fmt.Errorf("cannot insert document: %w", err)
				}

				if err := asset.UpsertGeneratedDocumentID(ctx, tx, organizationID, scope.GetTenantID(), documentID); err != nil {
					return fmt.Errorf("cannot upsert generated documents: %w", err)
				}
			} else {
				document = existingDoc
			}

			documentVersionID := gid.New(scope.GetTenantID(), coredata.DocumentVersionEntityType)
			documentVersion = &coredata.DocumentVersion{
				ID:             documentVersionID,
				OrganizationID: organizationID,
				DocumentID:     document.ID,
				Title:          "Assets",
				Content:        prosemirrorJSON,
				Classification: coredata.DocumentClassificationConfidential,
				DocumentType:   coredata.DocumentTypeRegister,
				Orientation:    coredata.DocumentVersionOrientationPortrait,
				CreatedAt:      now,
				UpdatedAt:      now,
			}

			return s.publishOrRequestApproval(
				ctx,
				scope,
				tx,
				document,
				documentVersion,
				organizationID,
				approverIDs,
				minor,
				now,
			)
		},
	)
	if err != nil {
		return nil, nil, err
	}

	return document, documentVersion, nil
}

func (s *GeneratedDocumentService) GetAssetListDocumentID(
	ctx context.Context, scope coredata.Scoper,
	organizationID gid.GID,
) (*gid.GID, error) {
	var assetDocumentID *gid.GID

	err := s.svc.pg.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		asset := coredata.Asset{}

		var err error

		assetDocumentID, err = asset.GetGeneratedDocumentID(ctx, conn, organizationID)

		return err
	})
	if err != nil {
		return nil, fmt.Errorf("cannot get asset list document ID: %w", err)
	}

	return assetDocumentID, nil
}

// loadPublishAssets returns the rows a publish writes into the asset-list
// document. A selection must name active assets of the organization. An
// inactive asset, or one from another organization, rejects the publish
// instead of being left out. An empty selection includes every active asset
// the organization list shows. Discovered rows are included only when
// inventory is enabled.
func loadPublishAssets(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	organizationID gid.GID,
	assetIDs []gid.GID,
	includeDiscovered bool,
) ([]*coredata.Asset, error) {
	if len(assetIDs) == 0 {
		filter := coredata.NewInventoryAssetFilter(nil, nil, nil, nil)

		return page.LoadAll(
			ctx,
			page.OrderBy[coredata.AssetOrderField]{
				Field:     coredata.AssetOrderFieldName,
				Direction: page.OrderDirectionAsc,
			},
			func(ctx context.Context, cursor *page.Cursor[coredata.AssetOrderField]) ([]*coredata.Asset, error) {
				var batch coredata.Assets
				if err := batch.LoadInventoryByOrganizationID(
					ctx,
					conn,
					scope,
					organizationID,
					coredata.AssetStatusActive,
					includeDiscovered,
					filter,
					cursor,
				); err != nil {
					return nil, fmt.Errorf("cannot load assets: %w", err)
				}

				return batch, nil
			},
		)
	}

	var loaded coredata.Assets

	if err := loaded.LoadByIDs(ctx, conn, scope, assetIDs); err != nil {
		return nil, fmt.Errorf("cannot load selected assets: %w", err)
	}

	selected := make([]*coredata.Asset, 0, len(loaded))
	accepted := make(map[gid.GID]struct{}, len(loaded))

	for _, asset := range loaded {
		if asset.OrganizationID != organizationID || asset.Status != coredata.AssetStatusActive {
			return nil, fmt.Errorf("cannot load selected asset: %w", coredata.ErrResourceNotFound)
		}

		selected = append(selected, asset)
		accepted[asset.ID] = struct{}{}
	}

	for _, id := range assetIDs {
		if _, ok := accepted[id]; !ok {
			return nil, fmt.Errorf("cannot load selected asset: %w", coredata.ErrResourceNotFound)
		}
	}

	slices.SortFunc(selected, func(left, right *coredata.Asset) int {
		return strings.Compare(left.Name, right.Name)
	})

	return selected, nil
}

func (s *GeneratedDocumentService) buildAssetListDocumentData(
	ctx context.Context, scope coredata.Scoper,
	conn pg.Querier,
	organization *coredata.Organization,
	assetIDs []gid.GID,
) (docgen.AssetListData, error) {
	assets, err := loadPublishAssets(
		ctx,
		conn,
		scope,
		organization.ID,
		assetIDs,
		organization.AssetInventoryEnabled,
	)
	if err != nil {
		return docgen.AssetListData{}, err
	}

	if len(assets) == 0 {
		return docgen.AssetListData{
			Title:            "Assets",
			OrganizationName: organization.Name,
			CreatedAt:        time.Now(),
			TotalAssets:      0,
		}, nil
	}

	ownerIDs := make([]gid.GID, 0, len(assets))

	ownerIDSet := make(map[gid.GID]struct{})

	for _, a := range assets {
		if a.OwnerID == nil {
			continue
		}

		if _, ok := ownerIDSet[*a.OwnerID]; !ok {
			ownerIDs = append(ownerIDs, *a.OwnerID)
			ownerIDSet[*a.OwnerID] = struct{}{}
		}
	}

	var profiles coredata.MembershipProfiles
	if len(ownerIDs) > 0 {
		if err := profiles.LoadByIDs(ctx, conn, scope, ownerIDs); err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
			return docgen.AssetListData{}, fmt.Errorf("cannot load profiles: %w", err)
		}
	}

	profileMap := make(map[gid.GID]*coredata.MembershipProfile, len(profiles))
	for _, p := range profiles {
		profileMap[p.ID] = p
	}

	rows := make([]docgen.AssetListRow, 0, len(assets))
	for _, a := range assets {
		ownerName := "-"

		if a.OwnerID != nil {
			if p, ok := profileMap[*a.OwnerID]; ok && p.FullName != "" {
				ownerName = p.FullName
			}
		}

		thirdParties, err := page.LoadAll(
			ctx,
			page.OrderBy[coredata.ThirdPartyOrderField]{
				Field:     coredata.ThirdPartyOrderFieldName,
				Direction: page.OrderDirectionAsc,
			},
			func(ctx context.Context, cursor *page.Cursor[coredata.ThirdPartyOrderField]) ([]*coredata.ThirdParty, error) {
				var batch coredata.ThirdParties
				if err := batch.LoadByAssetID(ctx, conn, scope, a.ID, cursor); err != nil {
					return nil, fmt.Errorf("cannot load thirdParties for asset %s: %w", a.ID, err)
				}

				return batch, nil
			},
		)
		if err != nil {
			return docgen.AssetListData{}, err
		}

		thirdPartyNames := make([]string, 0, len(thirdParties))
		for _, v := range thirdParties {
			thirdPartyNames = append(thirdPartyNames, v.Name)
		}

		thirdPartyStr := "-"
		if len(thirdPartyNames) > 0 {
			thirdPartyStr = strings.Join(thirdPartyNames, ", ")
		}

		name := ""

		if a.DisplayName != nil {
			name = *a.DisplayName
		}

		rows = append(rows, docgen.AssetListRow{
			Name:            name,
			AssetType:       formatAssetType(a.AssetType),
			Amount:          a.Amount,
			DataTypesStored: stringOrNotSpecified(stringOrEmpty(a.DataTypesStored)),
			Owner:           ownerName,
			ThirdParties:    thirdPartyStr,
		})
	}

	return docgen.AssetListData{
		Title:            "Assets",
		OrganizationName: organization.Name,
		CreatedAt:        time.Now(),
		TotalAssets:      len(assets),
		Rows:             rows,
	}, nil
}

func formatAssetType(t coredata.AssetType) string {
	switch t {
	case coredata.AssetTypePhysical:
		return "Physical"
	case coredata.AssetTypeVirtual:
		return "Virtual"
	default:
		return stringOrNotSpecified(string(t))
	}
}

var assetListTemplate = template.Must(
	template.New("asset_list.json.tmpl").
		Funcs(template.FuncMap{
			"json": func(v any) (string, error) {
				b, err := json.Marshal(v)
				if err != nil {
					return "", err
				}

				return string(b), nil
			},
			"printf": fmt.Sprintf,
		}).
		ParseFS(Templates, "templates/asset_list.json.tmpl"),
)

func BuildAssetListDocument(data docgen.AssetListData) (string, error) {
	var buf bytes.Buffer
	if err := assetListTemplate.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("cannot execute asset list template: %w", err)
	}

	return omitEmptyText(buf.String())
}

var soaTemplate = template.Must(
	template.New("statement_of_applicability.json.tmpl").
		Funcs(template.FuncMap{
			"json": func(v any) (string, error) {
				b, err := json.Marshal(v)
				if err != nil {
					return "", err
				}

				return string(b), nil
			},
		}).
		ParseFS(Templates, "templates/statement_of_applicability.json.tmpl"),
)

func BuildStatementOfApplicabilityDocument(data docgen.StatementOfApplicabilityData) (string, error) {
	var buf bytes.Buffer
	if err := soaTemplate.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("cannot execute soa template: %w", err)
	}

	return omitEmptyText(buf.String())
}

func (s *GeneratedDocumentService) PublishFindingList(
	ctx context.Context, scope coredata.Scoper,
	organizationID gid.GID,
	approverIDs []gid.GID,
	minor bool,
) (*coredata.Document, *coredata.DocumentVersion, error) {
	var (
		document        *coredata.Document
		documentVersion *coredata.DocumentVersion
	)

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			organization := &coredata.Organization{}
			if err := organization.LoadByID(ctx, tx, scope, organizationID); err != nil {
				return fmt.Errorf("cannot load organization: %w", err)
			}

			documentData, err := s.buildFindingListDocumentData(ctx, scope, tx, organization)
			if err != nil {
				return fmt.Errorf("cannot build document data: %w", err)
			}

			prosemirrorJSON, err := BuildFindingListDocument(documentData)
			if err != nil {
				return fmt.Errorf("cannot build prosemirror document: %w", err)
			}

			now := time.Now()

			finding := coredata.Finding{}

			findingDocumentID, err := finding.GetGeneratedDocumentID(ctx, tx, organizationID)
			if err != nil {
				return fmt.Errorf("cannot query generated documents: %w", err)
			}

			var existingDoc *coredata.Document

			if findingDocumentID != nil {
				doc := &coredata.Document{}

				err = doc.LoadByID(ctx, tx, scope, *findingDocumentID)
				if err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
					return fmt.Errorf("cannot load finding list document: %w", err)
				}

				if err == nil && doc.ArchivedAt == nil {
					existingDoc = doc
				} else {
					if err := finding.ClearGeneratedDocumentID(ctx, tx, []gid.GID{*findingDocumentID}); err != nil {
						return fmt.Errorf("cannot clear document reference: %w", err)
					}
				}
			}

			if existingDoc == nil {
				documentID := gid.New(scope.GetTenantID(), coredata.DocumentEntityType)

				document = &coredata.Document{
					ID:             documentID,
					OrganizationID: organizationID,
					WriteMode:      coredata.DocumentWriteModeGenerated,
					Status:         coredata.DocumentStatusActive,
					CreatedAt:      now,
					UpdatedAt:      now,
				}

				if err := document.Insert(ctx, tx, scope); err != nil {
					return fmt.Errorf("cannot insert document: %w", err)
				}

				if err := finding.UpsertGeneratedDocumentID(ctx, tx, organizationID, scope.GetTenantID(), documentID); err != nil {
					return fmt.Errorf("cannot upsert generated documents: %w", err)
				}
			} else {
				document = existingDoc
			}

			documentVersionID := gid.New(scope.GetTenantID(), coredata.DocumentVersionEntityType)
			documentVersion = &coredata.DocumentVersion{
				ID:             documentVersionID,
				OrganizationID: organizationID,
				DocumentID:     document.ID,
				Title:          "Findings",
				Content:        prosemirrorJSON,
				Classification: coredata.DocumentClassificationConfidential,
				DocumentType:   coredata.DocumentTypeRegister,
				Orientation:    coredata.DocumentVersionOrientationLandscape,
				CreatedAt:      now,
				UpdatedAt:      now,
			}

			return s.publishOrRequestApproval(
				ctx,
				scope,
				tx,
				document,
				documentVersion,
				organizationID,
				approverIDs,
				minor,
				now,
			)
		},
	)
	if err != nil {
		return nil, nil, err
	}

	return document, documentVersion, nil
}

func (s *GeneratedDocumentService) GetFindingsDocumentID(
	ctx context.Context, scope coredata.Scoper,
	organizationID gid.GID,
) (*gid.GID, error) {
	var findingDocumentID *gid.GID

	err := s.svc.pg.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		finding := coredata.Finding{}

		var err error

		findingDocumentID, err = finding.GetGeneratedDocumentID(ctx, conn, organizationID)

		return err
	})
	if err != nil {
		return nil, fmt.Errorf("cannot get finding list document ID: %w", err)
	}

	return findingDocumentID, nil
}

func (s *GeneratedDocumentService) buildFindingListDocumentData(
	ctx context.Context, scope coredata.Scoper,
	conn pg.Querier,
	organization *coredata.Organization,
) (docgen.FindingListData, error) {
	findings, err := page.LoadAll(
		ctx,
		page.OrderBy[coredata.FindingOrderField]{
			Field:     coredata.FindingOrderFieldReferenceId,
			Direction: page.OrderDirectionAsc,
		},
		func(ctx context.Context, cursor *page.Cursor[coredata.FindingOrderField]) ([]*coredata.Finding, error) {
			var batch coredata.Findings
			if err := batch.LoadByOrganizationID(ctx, conn, scope, organization.ID, cursor, coredata.NewFindingFilter(nil, nil, nil, nil, nil, nil)); err != nil {
				return nil, fmt.Errorf("cannot load findings: %w", err)
			}

			return batch, nil
		},
	)
	if err != nil {
		return docgen.FindingListData{}, err
	}

	if len(findings) == 0 {
		return docgen.FindingListData{
			Title:            "Findings",
			OrganizationName: organization.Name,
			CreatedAt:        time.Now(),
			TotalFindings:    0,
		}, nil
	}

	ownerIDs := make([]gid.GID, 0, len(findings))
	ownerIDSet := make(map[gid.GID]struct{})

	for _, f := range findings {
		if f.OwnerID != nil {
			if _, ok := ownerIDSet[*f.OwnerID]; !ok {
				ownerIDs = append(ownerIDs, *f.OwnerID)
				ownerIDSet[*f.OwnerID] = struct{}{}
			}
		}
	}

	profileMap := make(map[gid.GID]*coredata.MembershipProfile)

	if len(ownerIDs) > 0 {
		var profiles coredata.MembershipProfiles
		if err := profiles.LoadByIDs(ctx, conn, scope, ownerIDs); err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
			return docgen.FindingListData{}, fmt.Errorf("cannot load profiles: %w", err)
		}

		for _, p := range profiles {
			profileMap[p.ID] = p
		}
	}

	rows := make([]docgen.FindingListRow, 0, len(findings))
	for _, f := range findings {
		ownerName := "-"

		if f.OwnerID != nil {
			if p, ok := profileMap[*f.OwnerID]; ok && p.FullName != "" {
				ownerName = p.FullName
			}
		}

		description := "-"
		if f.Description != nil && strings.TrimSpace(*f.Description) != "" {
			description = *f.Description
		}

		source := "-"
		if f.Source != nil && *f.Source != "" {
			source = *f.Source
		}

		identifiedOn := "-"
		if f.IdentifiedOn != nil {
			identifiedOn = f.IdentifiedOn.Format("2006-01-02")
		}

		rootCause := "-"
		if f.RootCause != nil && *f.RootCause != "" {
			rootCause = *f.RootCause
		}

		correctiveAction := "-"
		if f.CorrectiveAction != nil && *f.CorrectiveAction != "" {
			correctiveAction = *f.CorrectiveAction
		}

		effectivenessCheck := "-"
		if f.EffectivenessCheck != nil && *f.EffectivenessCheck != "" {
			effectivenessCheck = *f.EffectivenessCheck
		}

		dueDate := "-"
		if f.DueDate != nil {
			dueDate = f.DueDate.Format("2006-01-02")
		}

		rows = append(rows, docgen.FindingListRow{
			ReferenceID:        f.ReferenceID,
			Title:              f.Title,
			Kind:               formatFindingKind(f.Kind),
			Description:        description,
			Source:             source,
			IdentifiedOn:       identifiedOn,
			RootCause:          rootCause,
			CorrectiveAction:   correctiveAction,
			EffectivenessCheck: effectivenessCheck,
			Status:             formatFindingStatus(f.Status),
			Priority:           formatFindingPriority(f.Priority),
			Owner:              ownerName,
			DueDate:            dueDate,
		})
	}

	return docgen.FindingListData{
		Title:            "Findings",
		OrganizationName: organization.Name,
		CreatedAt:        time.Now(),
		TotalFindings:    len(findings),
		Rows:             rows,
	}, nil
}

func formatFindingKind(k coredata.FindingKind) string {
	switch k {
	case coredata.FindingKindMinorNonconformity:
		return "Minor Nonconformity"
	case coredata.FindingKindMajorNonconformity:
		return "Major Nonconformity"
	case coredata.FindingKindObservation:
		return "Observation"
	case coredata.FindingKindException:
		return "Exception"
	default:
		return stringOrNotSpecified(string(k))
	}
}

func formatFindingStatus(s coredata.FindingStatus) string {
	switch s {
	case coredata.FindingStatusOpen:
		return "Open"
	case coredata.FindingStatusInProgress:
		return "In Progress"
	case coredata.FindingStatusClosed:
		return "Closed"
	case coredata.FindingStatusRiskAccepted:
		return "Risk Accepted"
	case coredata.FindingStatusMitigated:
		return "Mitigated"
	case coredata.FindingStatusFalsePositive:
		return "False Positive"
	default:
		return stringOrNotSpecified(string(s))
	}
}

func formatFindingPriority(p coredata.FindingPriority) string {
	switch p {
	case coredata.FindingPriorityLow:
		return "Low"
	case coredata.FindingPriorityMedium:
		return "Medium"
	case coredata.FindingPriorityHigh:
		return "High"
	default:
		return stringOrNotSpecified(string(p))
	}
}

func formatAiSystemStatus(status coredata.AiSystemStatus) string {
	switch status {
	case coredata.AiSystemStatusActive:
		return "Active"
	case coredata.AiSystemStatusInDevelopment:
		return "In development"
	case coredata.AiSystemStatusDecommissioned:
		return "Decommissioned"
	default:
		return stringOrNotSpecified(string(status))
	}
}

func formatAiSystemRiskClassification(
	classification coredata.AiSystemRiskClassification,
) string {
	switch classification {
	case coredata.AiSystemRiskClassificationHighRisk:
		return "High-risk"
	case coredata.AiSystemRiskClassificationLimited:
		return "Limited"
	case coredata.AiSystemRiskClassificationMinimal:
		return "Minimal"
	case coredata.AiSystemRiskClassificationGPAI:
		return "GPAI"
	default:
		return stringOrNotSpecified(string(classification))
	}
}

func formatAiSystemCompanyRole(role coredata.AiSystemCompanyRole) string {
	switch role {
	case coredata.AiSystemCompanyRoleProvider:
		return "Provider"
	case coredata.AiSystemCompanyRoleDeployer:
		return "Deployer"
	case coredata.AiSystemCompanyRoleUser:
		return "User"
	case coredata.AiSystemCompanyRoleDeveloper:
		return "Developer"
	default:
		return stringOrNotSpecified(string(role))
	}
}

var findingListTemplate = template.Must(
	template.New("finding_list.json.tmpl").
		Funcs(template.FuncMap{
			"json": func(v any) (string, error) {
				b, err := json.Marshal(v)
				if err != nil {
					return "", err
				}

				return string(b), nil
			},
		}).
		ParseFS(Templates, "templates/finding_list.json.tmpl"),
)

func BuildFindingListDocument(data docgen.FindingListData) (string, error) {
	for i := range data.Rows {
		if data.Rows[i].DescriptionBlocks != "" {
			continue
		}

		blocks, err := proseMirrorBlocksFromFindingDescription(data.Rows[i].Description)
		if err != nil {
			return "", fmt.Errorf("cannot convert finding description: %w", err)
		}

		data.Rows[i].DescriptionBlocks = blocks
	}

	var buf bytes.Buffer
	if err := findingListTemplate.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("cannot execute finding list template: %w", err)
	}

	return omitEmptyText(buf.String())
}

func proseMirrorBlocksFromFindingDescription(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "-" {
		return marshalProseMirrorBlocks(plainTextFindingDescriptionNodes("-"))
	}

	if doc, err := prosemirror.Parse(trimmed); err == nil && len(doc.Content) > 0 {
		return marshalProseMirrorBlocks(doc.Content)
	}

	if doc, err := richtext.ParseMarkdown(trimmed); err == nil && len(doc.Content) > 0 {
		return marshalProseMirrorBlocks(doc.Content)
	}

	return marshalProseMirrorBlocks(plainTextFindingDescriptionNodes(trimmed))
}

func marshalProseMirrorBlocks(nodes []prosemirror.Node) (string, error) {
	parts := make([]string, 0, len(nodes))
	for _, node := range nodes {
		raw, err := json.Marshal(node)
		if err != nil {
			return "", fmt.Errorf("cannot marshal finding description block: %w", err)
		}

		parts = append(parts, string(raw))
	}

	return strings.Join(parts, ","), nil
}

func plainTextFindingDescriptionNodes(text string) []prosemirror.Node {
	return []prosemirror.Node{
		{
			Type: prosemirror.NodeParagraph,
			Content: []prosemirror.Node{
				{Type: prosemirror.NodeText, Text: text},
			},
		},
	}
}

var treatmentPlanTemplate = template.Must(
	template.New("treatment_plan.md.tmpl").
		Funcs(template.FuncMap{
			"add": func(a, b int) int {
				return a + b
			},
		}).
		ParseFS(Templates, "templates/treatment_plan.md.tmpl"),
)

func BuildTreatmentPlanDocument(data docgen.TreatmentPlanData) (string, error) {
	var buf bytes.Buffer
	if err := treatmentPlanTemplate.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("cannot execute treatment plan template: %w", err)
	}

	node, err := richtext.ParseMarkdown(buf.String())
	if err != nil {
		return "", fmt.Errorf("cannot convert treatment plan markdown: %w", err)
	}

	out, err := json.Marshal(node)
	if err != nil {
		return "", fmt.Errorf("cannot marshal treatment plan prosemirror node: %w", err)
	}

	return string(out), nil
}

func (s *GeneratedDocumentService) PublishTreatmentPlan(
	ctx context.Context,
	scope coredata.Scoper,
	treatmentPlanID gid.GID,
	approverIDs []gid.GID,
	minor bool,
) (*coredata.Document, *coredata.DocumentVersion, error) {
	var (
		document        *coredata.Document
		documentVersion *coredata.DocumentVersion
	)

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			treatmentPlan := &coredata.TreatmentPlan{}
			if err := treatmentPlan.LoadByIDForUpdate(ctx, tx, scope, treatmentPlanID); err != nil {
				return fmt.Errorf("cannot load treatment plan: %w", err)
			}

			documentData, err := s.buildTreatmentPlanDocumentData(ctx, scope, tx, treatmentPlan)
			if err != nil {
				return fmt.Errorf("cannot build document data: %w", err)
			}

			prosemirrorJSON, err := BuildTreatmentPlanDocument(documentData)
			if err != nil {
				return fmt.Errorf("cannot build prosemirror document: %w", err)
			}

			now := time.Now()

			var existingDoc *coredata.Document

			if treatmentPlan.DocumentID != nil {
				doc := &coredata.Document{}

				err = doc.LoadByID(ctx, tx, scope, *treatmentPlan.DocumentID)
				if err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
					return fmt.Errorf("cannot load treatment plan document: %w", err)
				}

				if err == nil && doc.ArchivedAt == nil {
					existingDoc = doc
				} else {
					treatmentPlan.DocumentID = nil

					treatmentPlan.UpdatedAt = now
					if err := treatmentPlan.Update(ctx, tx, scope); err != nil {
						return fmt.Errorf("cannot clear document reference: %w", err)
					}
				}
			}

			if existingDoc == nil {
				documentID := gid.New(scope.GetTenantID(), coredata.DocumentEntityType)

				document = &coredata.Document{
					ID:             documentID,
					OrganizationID: treatmentPlan.OrganizationID,
					WriteMode:      coredata.DocumentWriteModeGenerated,
					Status:         coredata.DocumentStatusActive,
					CreatedAt:      now,
					UpdatedAt:      now,
				}

				if err := document.Insert(ctx, tx, scope); err != nil {
					return fmt.Errorf("cannot insert document: %w", err)
				}

				treatmentPlan.DocumentID = &documentID

				treatmentPlan.UpdatedAt = now
				if err := treatmentPlan.Update(ctx, tx, scope); err != nil {
					return fmt.Errorf("cannot update document reference: %w", err)
				}
			} else {
				document = existingDoc
			}

			documentVersionID := gid.New(scope.GetTenantID(), coredata.DocumentVersionEntityType)
			documentVersion = &coredata.DocumentVersion{
				ID:             documentVersionID,
				OrganizationID: treatmentPlan.OrganizationID,
				DocumentID:     document.ID,
				Title:          treatmentPlan.Title,
				Content:        prosemirrorJSON,
				Classification: coredata.DocumentClassificationConfidential,
				DocumentType:   coredata.DocumentTypeRegister,
				Orientation:    coredata.DocumentVersionOrientationPortrait,
				CreatedAt:      now,
				UpdatedAt:      now,
			}

			return s.publishOrRequestApproval(
				ctx,
				scope,
				tx,
				document,
				documentVersion,
				treatmentPlan.OrganizationID,
				approverIDs,
				minor,
				now,
			)
		},
	)
	if err != nil {
		return nil, nil, err
	}

	return document, documentVersion, nil
}

func (s *GeneratedDocumentService) buildTreatmentPlanDocumentData(
	ctx context.Context,
	scope coredata.Scoper,
	conn pg.Querier,
	treatmentPlan *coredata.TreatmentPlan,
) (docgen.TreatmentPlanData, error) {
	organization := &coredata.Organization{}
	if err := organization.LoadByID(ctx, conn, scope, treatmentPlan.OrganizationID); err != nil {
		return docgen.TreatmentPlanData{}, fmt.Errorf("cannot load organization: %w", err)
	}

	findings, err := page.LoadAll(
		ctx,
		page.OrderBy[coredata.FindingOrderField]{
			Field:     coredata.FindingOrderFieldReferenceId,
			Direction: page.OrderDirectionAsc,
		},
		func(ctx context.Context, cursor *page.Cursor[coredata.FindingOrderField]) ([]*coredata.Finding, error) {
			var batch coredata.Findings
			if err := batch.LoadByTreatmentPlanID(
				ctx,
				conn,
				scope,
				treatmentPlan.ID,
				cursor,
				coredata.NewFindingFilter(nil, nil, nil, nil, nil, nil),
			); err != nil {
				return nil, fmt.Errorf("cannot load findings: %w", err)
			}

			return batch, nil
		},
	)
	if err != nil {
		return docgen.TreatmentPlanData{}, err
	}

	tasks, err := page.LoadAll(
		ctx,
		page.OrderBy[coredata.TaskOrderField]{
			Field:     coredata.TaskOrderFieldCreatedAt,
			Direction: page.OrderDirectionAsc,
		},
		func(ctx context.Context, cursor *page.Cursor[coredata.TaskOrderField]) ([]*coredata.Task, error) {
			var batch coredata.Tasks
			if err := batch.LoadByTreatmentPlanID(
				ctx,
				conn,
				scope,
				treatmentPlan.ID,
				cursor,
				coredata.NewTaskFilter(nil, nil, nil, nil, nil, nil, nil, nil),
			); err != nil {
				return nil, fmt.Errorf("cannot load tasks: %w", err)
			}

			return batch, nil
		},
	)
	if err != nil {
		return docgen.TreatmentPlanData{}, err
	}

	profileIDSet := make(map[gid.GID]struct{})
	if treatmentPlan.OwnerID != nil {
		profileIDSet[*treatmentPlan.OwnerID] = struct{}{}
	}

	for _, f := range findings {
		if f.OwnerID != nil {
			profileIDSet[*f.OwnerID] = struct{}{}
		}
	}

	for _, t := range tasks {
		if t.AssignedToID != nil {
			profileIDSet[*t.AssignedToID] = struct{}{}
		}
	}

	profileNames := make(map[gid.GID]string, len(profileIDSet))
	if len(profileIDSet) > 0 {
		profileIDs := make([]gid.GID, 0, len(profileIDSet))
		for id := range profileIDSet {
			profileIDs = append(profileIDs, id)
		}

		var profiles coredata.MembershipProfiles
		if err := profiles.LoadByIDs(ctx, conn, scope, profileIDs); err != nil {
			return docgen.TreatmentPlanData{}, fmt.Errorf("cannot load profiles: %w", err)
		}

		for _, p := range profiles {
			profileNames[p.ID] = p.FullName
		}
	}

	ownerName := "Unassigned"

	if treatmentPlan.OwnerID != nil {
		if name, ok := profileNames[*treatmentPlan.OwnerID]; ok {
			ownerName = name
		}
	}

	description := ""
	if treatmentPlan.Description != nil {
		description = *treatmentPlan.Description
	}

	findingRows := make([]docgen.TreatmentPlanFindingRow, 0, len(findings))
	for _, f := range findings {
		findingOwner := "Unassigned"

		if f.OwnerID != nil {
			if name, ok := profileNames[*f.OwnerID]; ok {
				findingOwner = name
			}
		}

		findingDescription := "Not specified"
		if md, err := riskAnalysisDescriptionMarkdown(f.Description); err == nil && md != "" {
			findingDescription = md
		} else if err != nil && f.Description != nil && *f.Description != "" {
			findingDescription = *f.Description
		}

		source := "Not specified"
		if f.Source != nil && *f.Source != "" {
			source = *f.Source
		}

		rootCause := "Not specified"
		if f.RootCause != nil && *f.RootCause != "" {
			rootCause = *f.RootCause
		}

		correctiveAction := "Not specified"
		if f.CorrectiveAction != nil && *f.CorrectiveAction != "" {
			correctiveAction = *f.CorrectiveAction
		}

		effectivenessCheck := "Not specified"
		if f.EffectivenessCheck != nil && *f.EffectivenessCheck != "" {
			effectivenessCheck = *f.EffectivenessCheck
		}

		findingRows = append(
			findingRows,
			docgen.TreatmentPlanFindingRow{
				ReferenceID:        f.ReferenceID,
				Title:              f.Title,
				Kind:               formatFindingKind(f.Kind),
				Status:             formatFindingStatus(f.Status),
				Priority:           formatFindingPriority(f.Priority),
				Owner:              findingOwner,
				DueDate:            formatTimeOrNotSpecified(f.DueDate),
				IdentifiedOn:       formatTimeOrNotSpecified(f.IdentifiedOn),
				Source:             source,
				Description:        findingDescription,
				RootCause:          rootCause,
				CorrectiveAction:   correctiveAction,
				EffectivenessCheck: effectivenessCheck,
			},
		)
	}

	taskRows := make([]docgen.TreatmentPlanTaskRow, 0, len(tasks))
	for _, t := range tasks {
		assignedTo := "Unassigned"

		if t.AssignedToID != nil {
			if name, ok := profileNames[*t.AssignedToID]; ok {
				assignedTo = name
			}
		}

		taskRows = append(
			taskRows,
			docgen.TreatmentPlanTaskRow{
				ReferenceID: t.ReferenceID,
				Name:        t.Name,
				State:       formatTaskState(t.State),
				AssignedTo:  assignedTo,
				Deadline:    formatTimeOrNotSpecified(t.Deadline),
			},
		)
	}

	return docgen.TreatmentPlanData{
		Title:            treatmentPlan.Title,
		OrganizationName: organization.Name,
		CreatedAt:        time.Now(),
		Description:      description,
		Owner:            ownerName,
		DueDate:          formatTimeOrNotSpecified(treatmentPlan.DueDate),
		Findings:         findingRows,
		Tasks:            taskRows,
	}, nil
}

func formatTaskState(s coredata.TaskState) string {
	switch s {
	case coredata.TaskStateBacklog:
		return "Backlog"
	case coredata.TaskStateTodo:
		return "To Do"
	case coredata.TaskStateInProgress:
		return "In Progress"
	case coredata.TaskStateDone:
		return "Done"
	case coredata.TaskStateCanceled:
		return "Canceled"
	case coredata.TaskStateDuplicate:
		return "Duplicate"
	default:
		return string(s)
	}
}

func (s *GeneratedDocumentService) PublishBusinessFunctionList(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
	approverIDs []gid.GID,
	minor bool,
) (*coredata.Document, *coredata.DocumentVersion, error) {
	var (
		document        *coredata.Document
		documentVersion *coredata.DocumentVersion
	)

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			organization := &coredata.Organization{}
			if err := organization.LoadByID(ctx, tx, scope, organizationID); err != nil {
				return fmt.Errorf("cannot load organization: %w", err)
			}

			documentData, err := s.buildBusinessFunctionListDocumentData(ctx, scope, tx, organization)
			if err != nil {
				return fmt.Errorf("cannot build document data: %w", err)
			}

			prosemirrorJSON, err := BuildBusinessFunctionListDocument(documentData)
			if err != nil {
				return fmt.Errorf("cannot build prosemirror document: %w", err)
			}

			now := time.Now()

			businessFunction := coredata.BusinessFunction{}

			businessFunctionDocumentID, err := businessFunction.GetGeneratedDocumentID(ctx, tx, organizationID)
			if err != nil {
				return fmt.Errorf("cannot query generated documents: %w", err)
			}

			var existingDoc *coredata.Document

			if businessFunctionDocumentID != nil {
				doc := &coredata.Document{}

				err = doc.LoadByID(ctx, tx, scope, *businessFunctionDocumentID)
				if err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
					return fmt.Errorf("cannot load business function list document: %w", err)
				}

				if err == nil && doc.ArchivedAt == nil {
					existingDoc = doc
				} else {
					if err := businessFunction.ClearGeneratedDocumentID(ctx, tx, []gid.GID{*businessFunctionDocumentID}); err != nil {
						return fmt.Errorf("cannot clear document reference: %w", err)
					}
				}
			}

			if existingDoc == nil {
				documentID := gid.New(scope.GetTenantID(), coredata.DocumentEntityType)

				document = &coredata.Document{
					ID:             documentID,
					OrganizationID: organizationID,
					WriteMode:      coredata.DocumentWriteModeGenerated,
					Status:         coredata.DocumentStatusActive,
					CreatedAt:      now,
					UpdatedAt:      now,
				}

				if err := document.Insert(ctx, tx, scope); err != nil {
					return fmt.Errorf("cannot insert document: %w", err)
				}

				if err := businessFunction.UpsertGeneratedDocumentID(ctx, tx, organizationID, scope.GetTenantID(), documentID); err != nil {
					return fmt.Errorf("cannot upsert generated documents: %w", err)
				}
			} else {
				document = existingDoc
			}

			documentVersionID := gid.New(scope.GetTenantID(), coredata.DocumentVersionEntityType)
			documentVersion = &coredata.DocumentVersion{
				ID:             documentVersionID,
				OrganizationID: organizationID,
				DocumentID:     document.ID,
				Title:          "Business Functions",
				Content:        prosemirrorJSON,
				Classification: coredata.DocumentClassificationConfidential,
				DocumentType:   coredata.DocumentTypeRegister,
				Orientation:    coredata.DocumentVersionOrientationLandscape,
				CreatedAt:      now,
				UpdatedAt:      now,
			}

			return s.publishOrRequestApproval(
				ctx,
				scope,
				tx,
				document,
				documentVersion,
				organizationID,
				approverIDs,
				minor,
				now,
			)
		},
	)
	if err != nil {
		return nil, nil, err
	}

	return document, documentVersion, nil
}

func (s *GeneratedDocumentService) GetBusinessFunctionsDocumentID(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
) (*gid.GID, error) {
	var businessFunctionDocumentID *gid.GID

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			businessFunction := coredata.BusinessFunction{}

			var err error

			businessFunctionDocumentID, err = businessFunction.GetGeneratedDocumentID(ctx, conn, organizationID)

			return err
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot get business function list document ID: %w", err)
	}

	return businessFunctionDocumentID, nil
}

func (s *GeneratedDocumentService) buildBusinessFunctionListDocumentData(
	ctx context.Context,
	scope coredata.Scoper,
	conn pg.Querier,
	organization *coredata.Organization,
) (docgen.BusinessFunctionListData, error) {
	var businessFunctions []*coredata.BusinessFunction

	err := page.WalkAll(
		ctx,
		page.OrderBy[coredata.BusinessFunctionOrderField]{
			Field:     coredata.BusinessFunctionOrderFieldReferenceID,
			Direction: page.OrderDirectionAsc,
		},
		func(ctx context.Context, cursor *page.Cursor[coredata.BusinessFunctionOrderField]) ([]*coredata.BusinessFunction, error) {
			var batch coredata.BusinessFunctions
			if err := batch.LoadByOrganizationID(ctx, conn, scope, organization.ID, cursor, coredata.NewBusinessFunctionFilter(nil)); err != nil {
				return nil, fmt.Errorf("cannot load business functions: %w", err)
			}

			return batch, nil
		},
		func(rows []*coredata.BusinessFunction) error {
			businessFunctions = append(businessFunctions, rows...)
			return nil
		},
	)
	if err != nil {
		return docgen.BusinessFunctionListData{}, err
	}

	if len(businessFunctions) == 0 {
		return docgen.BusinessFunctionListData{
			Title:                  "Business Functions",
			OrganizationName:       organization.Name,
			CreatedAt:              time.Now(),
			TotalBusinessFunctions: 0,
		}, nil
	}

	ownerIDs := make([]gid.GID, 0, len(businessFunctions))
	ownerIDSet := make(map[gid.GID]struct{})
	businessFunctionIDs := make([]gid.GID, 0, len(businessFunctions))

	for _, bf := range businessFunctions {
		businessFunctionIDs = append(businessFunctionIDs, bf.ID)

		if bf.OwnerID != nil {
			if _, ok := ownerIDSet[*bf.OwnerID]; !ok {
				ownerIDs = append(ownerIDs, *bf.OwnerID)
				ownerIDSet[*bf.OwnerID] = struct{}{}
			}
		}
	}

	profileMap := make(map[gid.GID]*coredata.MembershipProfile)

	if len(ownerIDs) > 0 {
		var profiles coredata.MembershipProfiles
		if err := profiles.LoadByIDs(ctx, conn, scope, ownerIDs); err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
			return docgen.BusinessFunctionListData{}, fmt.Errorf("cannot load profiles: %w", err)
		}

		for _, p := range profiles {
			profileMap[p.ID] = p
		}
	}

	businessFunctionAssets := coredata.BusinessFunctionAssets{}

	assetIDsByBusinessFunction, err := businessFunctionAssets.LoadAssetIDsByBusinessFunctionIDs(
		ctx,
		conn,
		scope,
		businessFunctionIDs,
	)
	if err != nil {
		return docgen.BusinessFunctionListData{}, fmt.Errorf("cannot load business function assets: %w", err)
	}

	assetIDSet := make(map[gid.GID]struct{})

	for _, assetIDs := range assetIDsByBusinessFunction {
		for _, assetID := range assetIDs {
			assetIDSet[assetID] = struct{}{}
		}
	}

	assetNameByID := make(map[gid.GID]string)
	if len(assetIDSet) > 0 {
		assetIDs := make([]gid.GID, 0, len(assetIDSet))
		for assetID := range assetIDSet {
			assetIDs = append(assetIDs, assetID)
		}

		var assets coredata.Assets
		if err := assets.LoadByIDs(ctx, conn, scope, assetIDs); err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
			return docgen.BusinessFunctionListData{}, fmt.Errorf("cannot load assets: %w", err)
		}

		for _, asset := range assets {
			name := ""

			if asset.DisplayName != nil {
				name = *asset.DisplayName
			}

			assetNameByID[asset.ID] = name
		}
	}

	businessFunctionThirdParties := coredata.BusinessFunctionThirdParties{}

	thirdPartyIDsByBusinessFunction, err := businessFunctionThirdParties.LoadThirdPartyIDsByBusinessFunctionIDs(
		ctx,
		conn,
		scope,
		businessFunctionIDs,
	)
	if err != nil {
		return docgen.BusinessFunctionListData{}, fmt.Errorf("cannot load business function third parties: %w", err)
	}

	thirdPartyIDSet := make(map[gid.GID]struct{})

	for _, thirdPartyIDs := range thirdPartyIDsByBusinessFunction {
		for _, thirdPartyID := range thirdPartyIDs {
			thirdPartyIDSet[thirdPartyID] = struct{}{}
		}
	}

	thirdPartyNameByID := make(map[gid.GID]string)
	if len(thirdPartyIDSet) > 0 {
		thirdPartyIDs := make([]gid.GID, 0, len(thirdPartyIDSet))
		for thirdPartyID := range thirdPartyIDSet {
			thirdPartyIDs = append(thirdPartyIDs, thirdPartyID)
		}

		var thirdParties coredata.ThirdParties
		if err := thirdParties.LoadByIDs(ctx, conn, scope, thirdPartyIDs); err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
			return docgen.BusinessFunctionListData{}, fmt.Errorf("cannot load third parties: %w", err)
		}

		for _, thirdParty := range thirdParties {
			thirdPartyNameByID[thirdParty.ID] = thirdParty.Name
		}
	}

	rows := make([]docgen.BusinessFunctionListRow, 0, len(businessFunctions))
	for _, bf := range businessFunctions {
		ownerName := "-"

		if bf.OwnerID != nil {
			if p, ok := profileMap[*bf.OwnerID]; ok && p.FullName != "" {
				ownerName = p.FullName
			}
		}

		impactTolerance := "-"
		if bf.ImpactTolerance != nil && *bf.ImpactTolerance != "" {
			impactTolerance = *bf.ImpactTolerance
		}

		notes := "-"
		if bf.Notes != nil && *bf.Notes != "" {
			notes = *bf.Notes
		}

		assetNames := make([]string, 0, len(assetIDsByBusinessFunction[bf.ID]))
		for _, assetID := range assetIDsByBusinessFunction[bf.ID] {
			if name, ok := assetNameByID[assetID]; ok && name != "" {
				assetNames = append(assetNames, name)
			}
		}

		slices.Sort(assetNames)

		assetsStr := "-"
		if len(assetNames) > 0 {
			assetsStr = strings.Join(assetNames, ", ")
		}

		thirdPartyNames := make([]string, 0, len(thirdPartyIDsByBusinessFunction[bf.ID]))
		for _, thirdPartyID := range thirdPartyIDsByBusinessFunction[bf.ID] {
			if name, ok := thirdPartyNameByID[thirdPartyID]; ok && name != "" {
				thirdPartyNames = append(thirdPartyNames, name)
			}
		}

		slices.Sort(thirdPartyNames)

		thirdPartiesStr := "-"
		if len(thirdPartyNames) > 0 {
			thirdPartiesStr = strings.Join(thirdPartyNames, ", ")
		}

		rows = append(
			rows,
			docgen.BusinessFunctionListRow{
				ReferenceID:     sanitizeTrackerCell(bf.ReferenceID),
				Name:            sanitizeTrackerCell(bf.Name),
				Classification:  sanitizeTrackerCell(formatBusinessFunctionClassification(bf.Classification)),
				MTD:             sanitizeTrackerCell(formatDurationMinutes(bf.MTDMinutes)),
				RTO:             sanitizeTrackerCell(formatDurationMinutes(bf.RTOMinutes)),
				RPO:             sanitizeTrackerCell(formatDurationMinutes(bf.RPOMinutes)),
				ImpactTolerance: sanitizeTrackerCell(impactTolerance),
				Notes:           sanitizeTrackerCell(notes),
				Owner:           sanitizeTrackerCell(ownerName),
				Assets:          sanitizeTrackerCell(assetsStr),
				ThirdParties:    sanitizeTrackerCell(thirdPartiesStr),
			},
		)
	}

	return docgen.BusinessFunctionListData{
		Title:                  "Business Functions",
		OrganizationName:       organization.Name,
		CreatedAt:              time.Now(),
		TotalBusinessFunctions: len(businessFunctions),
		Rows:                   rows,
	}, nil
}

func formatBusinessFunctionClassification(classification coredata.BusinessFunctionClassification) string {
	switch classification {
	case coredata.BusinessFunctionClassificationCritical:
		return "Critical"
	case coredata.BusinessFunctionClassificationImportant:
		return "Important"
	case coredata.BusinessFunctionClassificationSecondary:
		return "Secondary"
	case coredata.BusinessFunctionClassificationStandard:
		return "Standard"
	default:
		return string(classification)
	}
}

func formatDurationMinutes(minutes int) string {
	if minutes <= 0 {
		return "0m"
	}

	if minutes%1440 == 0 {
		return fmt.Sprintf("%dd", minutes/1440)
	}

	if minutes%60 == 0 {
		return fmt.Sprintf("%dh", minutes/60)
	}

	return fmt.Sprintf("%dm", minutes)
}

var businessFunctionListTemplate = template.Must(
	template.New("business_function_list.md.tmpl").
		ParseFS(Templates, "templates/business_function_list.md.tmpl"),
)

func BuildBusinessFunctionListDocument(data docgen.BusinessFunctionListData) (string, error) {
	var buf bytes.Buffer
	if err := businessFunctionListTemplate.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("cannot execute business function list template: %w", err)
	}

	node, err := richtext.ParseMarkdown(buf.String())
	if err != nil {
		return "", fmt.Errorf("cannot convert business function list markdown: %w", err)
	}

	out, err := json.Marshal(node)
	if err != nil {
		return "", fmt.Errorf("cannot marshal business function list prosemirror node: %w", err)
	}

	return string(out), nil
}

func (s *GeneratedDocumentService) PublishAiSystemList(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
	approverIDs []gid.GID,
	minor bool,
) (*coredata.Document, *coredata.DocumentVersion, error) {
	var (
		document        *coredata.Document
		documentVersion *coredata.DocumentVersion
	)

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			organization := &coredata.Organization{}
			if err := organization.LoadByID(ctx, tx, scope, organizationID); err != nil {
				return fmt.Errorf("cannot load organization: %w", err)
			}

			documentData, err := s.buildAiSystemListDocumentData(ctx, scope, tx, organization)
			if err != nil {
				return fmt.Errorf("cannot build document data: %w", err)
			}

			prosemirrorJSON, err := BuildAiSystemListDocument(documentData)
			if err != nil {
				return fmt.Errorf("cannot build prosemirror document: %w", err)
			}

			now := time.Now()

			aiSystem := coredata.AiSystem{}

			aiSystemDocumentID, err := aiSystem.GetGeneratedDocumentID(ctx, tx, organizationID)
			if err != nil {
				return fmt.Errorf("cannot query generated documents: %w", err)
			}

			var existingDoc *coredata.Document

			if aiSystemDocumentID != nil {
				doc := &coredata.Document{}

				err = doc.LoadByID(ctx, tx, scope, *aiSystemDocumentID)
				if err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
					return fmt.Errorf("cannot load ai system list document: %w", err)
				}

				if err == nil && doc.ArchivedAt == nil {
					existingDoc = doc
				} else {
					if err := aiSystem.ClearGeneratedDocumentID(ctx, tx, []gid.GID{*aiSystemDocumentID}); err != nil {
						return fmt.Errorf("cannot clear document reference: %w", err)
					}
				}
			}

			if existingDoc == nil {
				documentID := gid.New(scope.GetTenantID(), coredata.DocumentEntityType)

				document = &coredata.Document{
					ID:             documentID,
					OrganizationID: organizationID,
					WriteMode:      coredata.DocumentWriteModeGenerated,
					Status:         coredata.DocumentStatusActive,
					CreatedAt:      now,
					UpdatedAt:      now,
				}

				if err := document.Insert(ctx, tx, scope); err != nil {
					return fmt.Errorf("cannot insert document: %w", err)
				}

				if err := aiSystem.UpsertGeneratedDocumentID(ctx, tx, organizationID, scope.GetTenantID(), documentID); err != nil {
					return fmt.Errorf("cannot upsert generated documents: %w", err)
				}
			} else {
				document = existingDoc
			}

			documentVersionID := gid.New(scope.GetTenantID(), coredata.DocumentVersionEntityType)
			documentVersion = &coredata.DocumentVersion{
				ID:             documentVersionID,
				OrganizationID: organizationID,
				DocumentID:     document.ID,
				Title:          "AI Systems",
				Content:        prosemirrorJSON,
				Classification: coredata.DocumentClassificationConfidential,
				DocumentType:   coredata.DocumentTypeRegister,
				Orientation:    coredata.DocumentVersionOrientationPortrait,
				CreatedAt:      now,
				UpdatedAt:      now,
			}

			return s.publishOrRequestApproval(
				ctx,
				scope,
				tx,
				document,
				documentVersion,
				organizationID,
				approverIDs,
				minor,
				now,
			)
		},
	)
	if err != nil {
		return nil, nil, err
	}

	return document, documentVersion, nil
}

func (s *GeneratedDocumentService) GetAiSystemsDocumentID(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
) (*gid.GID, error) {
	var aiSystemDocumentID *gid.GID

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			aiSystem := coredata.AiSystem{}

			var err error

			aiSystemDocumentID, err = aiSystem.GetGeneratedDocumentID(ctx, conn, organizationID)

			return err
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot get ai system list document ID: %w", err)
	}

	return aiSystemDocumentID, nil
}

func (s *GeneratedDocumentService) buildAiSystemListDocumentData(
	ctx context.Context,
	scope coredata.Scoper,
	conn pg.Querier,
	organization *coredata.Organization,
) (docgen.AiSystemListData, error) {
	var aiSystems []*coredata.AiSystem

	err := page.WalkAll(
		ctx,
		page.OrderBy[coredata.AiSystemOrderField]{
			Field:     coredata.AiSystemOrderFieldName,
			Direction: page.OrderDirectionAsc,
		},
		func(ctx context.Context, cursor *page.Cursor[coredata.AiSystemOrderField]) ([]*coredata.AiSystem, error) {
			var batch coredata.AiSystems
			if err := batch.LoadByOrganizationID(ctx, conn, scope, organization.ID, cursor, coredata.NewAiSystemFilter(nil, nil)); err != nil {
				return nil, fmt.Errorf("cannot load ai systems: %w", err)
			}

			return batch, nil
		},
		func(rows []*coredata.AiSystem) error {
			aiSystems = append(aiSystems, rows...)
			return nil
		},
	)
	if err != nil {
		return docgen.AiSystemListData{}, err
	}

	if len(aiSystems) == 0 {
		return docgen.AiSystemListData{
			Title:            "AI Systems",
			OrganizationName: organization.Name,
			CreatedAt:        time.Now(),
			TotalAiSystems:   0,
		}, nil
	}

	ownerIDs := make([]gid.GID, 0, len(aiSystems))
	ownerIDSet := make(map[gid.GID]struct{})

	for _, system := range aiSystems {
		if system.OwnerID != nil {
			if _, ok := ownerIDSet[*system.OwnerID]; !ok {
				ownerIDs = append(ownerIDs, *system.OwnerID)
				ownerIDSet[*system.OwnerID] = struct{}{}
			}
		}
	}

	profileMap := make(map[gid.GID]*coredata.MembershipProfile)

	if len(ownerIDs) > 0 {
		var profiles coredata.MembershipProfiles
		if err := profiles.LoadByIDs(ctx, conn, scope, ownerIDs); err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
			return docgen.AiSystemListData{}, fmt.Errorf("cannot load profiles: %w", err)
		}

		for _, p := range profiles {
			profileMap[p.ID] = p
		}
	}

	rows := make([]docgen.AiSystemListRow, 0, len(aiSystems))
	for _, system := range aiSystems {
		ownerName := "-"

		if system.OwnerID != nil {
			if p, ok := profileMap[*system.OwnerID]; ok && p.FullName != "" {
				ownerName = p.FullName
			}
		}

		companyRoles := "-"

		if len(system.CompanyRoles) > 0 {
			parts := make([]string, len(system.CompanyRoles))
			for i, role := range system.CompanyRoles {
				parts[i] = formatAiSystemCompanyRole(role)
			}

			companyRoles = strings.Join(parts, ", ")
		}

		riskClassification := "-"
		if system.RiskClassification != nil {
			riskClassification = formatAiSystemRiskClassification(*system.RiskClassification)
		}

		rows = append(
			rows,
			docgen.AiSystemListRow{
				Name:                    sanitizeTrackerCell(system.Name),
				Version:                 sanitizeTrackerCell(optionalStringOrDash(system.Version)),
				CompanyRoles:            sanitizeTrackerCell(companyRoles),
				Status:                  sanitizeTrackerCell(formatAiSystemStatus(system.Status)),
				Owner:                   sanitizeTrackerCell(ownerName),
				Source:                  sanitizeTrackerCell(optionalStringOrDash(system.Source)),
				Purpose:                 sanitizeTrackerCell(optionalStringOrDash(system.Purpose)),
				IntendedUseCases:        sanitizeTrackerCell(optionalStringOrDash(system.IntendedUseCases)),
				AutonomyLevel:           sanitizeTrackerCell(optionalStringOrDash(system.AutonomyLevel)),
				HumanOversightMechanism: sanitizeTrackerCell(optionalStringOrDash(system.HumanOversightMechanism)),
				RiskClassification:      sanitizeTrackerCell(riskClassification),
				KeyStakeholders:         sanitizeTrackerCell(optionalStringOrDash(system.KeyStakeholders)),
				DataSourcesAndType:      sanitizeTrackerCell(optionalStringOrDash(system.DataSourcesAndType)),
				DeploymentDate:          sanitizeTrackerCell(optionalDateOrDash(system.DeploymentDate)),
				LastReviewDate:          sanitizeTrackerCell(optionalDateOrDash(system.LastReviewDate)),
				NextReviewDate:          sanitizeTrackerCell(optionalDateOrDash(system.NextReviewDate)),
				Notes:                   sanitizeTrackerCell(optionalStringOrDash(system.Notes)),
			},
		)
	}

	return docgen.AiSystemListData{
		Title:            "AI Systems",
		OrganizationName: sanitizeTrackerCell(organization.Name),
		CreatedAt:        time.Now(),
		TotalAiSystems:   len(aiSystems),
		Rows:             rows,
	}, nil
}

var aiSystemListTemplate = template.Must(
	template.New("ai_system_list.md.tmpl").
		Funcs(template.FuncMap{
			"add": func(a, b int) int {
				return a + b
			},
		}).
		ParseFS(Templates, "templates/ai_system_list.md.tmpl"),
)

func BuildAiSystemListDocument(data docgen.AiSystemListData) (string, error) {
	var buf bytes.Buffer
	if err := aiSystemListTemplate.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("cannot execute ai system list template: %w", err)
	}

	node, err := richtext.ParseMarkdown(buf.String())
	if err != nil {
		return "", fmt.Errorf("cannot convert ai system list markdown: %w", err)
	}

	out, err := json.Marshal(node)
	if err != nil {
		return "", fmt.Errorf("cannot marshal ai system list prosemirror node: %w", err)
	}

	return string(out), nil
}

func optionalStringOrDash(value *string) string {
	if value != nil && *value != "" {
		return *value
	}

	return "-"
}

func optionalDateOrDash(value *time.Time) string {
	if value != nil {
		return value.Format("2006-01-02")
	}

	return "-"
}

func (s *GeneratedDocumentService) PublishObligationList(
	ctx context.Context, scope coredata.Scoper,
	organizationID gid.GID,
	approverIDs []gid.GID,
	minor bool,
) (*coredata.Document, *coredata.DocumentVersion, error) {
	var (
		document        *coredata.Document
		documentVersion *coredata.DocumentVersion
	)

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			organization := &coredata.Organization{}
			if err := organization.LoadByID(ctx, tx, scope, organizationID); err != nil {
				return fmt.Errorf("cannot load organization: %w", err)
			}

			documentData, err := s.buildObligationListDocumentData(ctx, scope, tx, organization)
			if err != nil {
				return fmt.Errorf("cannot build document data: %w", err)
			}

			prosemirrorJSON, err := BuildObligationListDocument(documentData)
			if err != nil {
				return fmt.Errorf("cannot build prosemirror document: %w", err)
			}

			now := time.Now()

			obligation := coredata.Obligation{}

			obligationDocumentID, err := obligation.GetGeneratedDocumentID(ctx, tx, organizationID)
			if err != nil {
				return fmt.Errorf("cannot query generated documents: %w", err)
			}

			var existingDoc *coredata.Document

			if obligationDocumentID != nil {
				doc := &coredata.Document{}

				err = doc.LoadByID(ctx, tx, scope, *obligationDocumentID)
				if err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
					return fmt.Errorf("cannot load obligation list document: %w", err)
				}

				if err == nil && doc.ArchivedAt == nil {
					existingDoc = doc
				} else {
					if err := obligation.ClearGeneratedDocumentID(ctx, tx, []gid.GID{*obligationDocumentID}); err != nil {
						return fmt.Errorf("cannot clear document reference: %w", err)
					}
				}
			}

			if existingDoc == nil {
				documentID := gid.New(scope.GetTenantID(), coredata.DocumentEntityType)

				document = &coredata.Document{
					ID:             documentID,
					OrganizationID: organizationID,
					WriteMode:      coredata.DocumentWriteModeGenerated,
					Status:         coredata.DocumentStatusActive,
					CreatedAt:      now,
					UpdatedAt:      now,
				}

				if err := document.Insert(ctx, tx, scope); err != nil {
					return fmt.Errorf("cannot insert document: %w", err)
				}

				if err := obligation.UpsertGeneratedDocumentID(ctx, tx, organizationID, scope.GetTenantID(), documentID); err != nil {
					return fmt.Errorf("cannot upsert generated documents: %w", err)
				}
			} else {
				document = existingDoc
			}

			documentVersionID := gid.New(scope.GetTenantID(), coredata.DocumentVersionEntityType)
			documentVersion = &coredata.DocumentVersion{
				ID:             documentVersionID,
				OrganizationID: organizationID,
				DocumentID:     document.ID,
				Title:          "Obligations",
				Content:        prosemirrorJSON,
				Classification: coredata.DocumentClassificationConfidential,
				DocumentType:   coredata.DocumentTypeRegister,
				Orientation:    coredata.DocumentVersionOrientationLandscape,
				CreatedAt:      now,
				UpdatedAt:      now,
			}

			return s.publishOrRequestApproval(
				ctx,
				scope,
				tx,
				document,
				documentVersion,
				organizationID,
				approverIDs,
				minor,
				now,
			)
		},
	)
	if err != nil {
		return nil, nil, err
	}

	return document, documentVersion, nil
}

func (s *GeneratedDocumentService) GetObligationsDocumentID(
	ctx context.Context, scope coredata.Scoper,
	organizationID gid.GID,
) (*gid.GID, error) {
	var obligationDocumentID *gid.GID

	err := s.svc.pg.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		obligation := coredata.Obligation{}

		var err error

		obligationDocumentID, err = obligation.GetGeneratedDocumentID(ctx, conn, organizationID)

		return err
	})
	if err != nil {
		return nil, fmt.Errorf("cannot get obligation list document ID: %w", err)
	}

	return obligationDocumentID, nil
}

func (s *GeneratedDocumentService) buildObligationListDocumentData(
	ctx context.Context, scope coredata.Scoper,
	conn pg.Querier,
	organization *coredata.Organization,
) (docgen.ObligationListData, error) {
	obligations, err := page.LoadAll(
		ctx,
		page.OrderBy[coredata.ObligationOrderField]{
			Field:     coredata.ObligationOrderFieldCreatedAt,
			Direction: page.OrderDirectionAsc,
		},
		func(ctx context.Context, cursor *page.Cursor[coredata.ObligationOrderField]) ([]*coredata.Obligation, error) {
			var batch coredata.Obligations
			if err := batch.LoadByOrganizationID(ctx, conn, scope, organization.ID, cursor); err != nil {
				return nil, fmt.Errorf("cannot load obligations: %w", err)
			}

			return batch, nil
		},
	)
	if err != nil {
		return docgen.ObligationListData{}, err
	}

	if len(obligations) == 0 {
		return docgen.ObligationListData{
			Title:            "Obligations",
			OrganizationName: organization.Name,
			CreatedAt:        time.Now(),
			TotalObligations: 0,
		}, nil
	}

	ownerIDs := make([]gid.GID, 0, len(obligations))
	ownerIDSet := make(map[gid.GID]struct{})

	for _, o := range obligations {
		if o.OwnerID == gid.Nil {
			continue
		}

		if _, ok := ownerIDSet[o.OwnerID]; !ok {
			ownerIDs = append(ownerIDs, o.OwnerID)
			ownerIDSet[o.OwnerID] = struct{}{}
		}
	}

	profileMap := make(map[gid.GID]*coredata.MembershipProfile)

	if len(ownerIDs) > 0 {
		var profiles coredata.MembershipProfiles
		if err := profiles.LoadByIDs(ctx, conn, scope, ownerIDs); err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
			return docgen.ObligationListData{}, fmt.Errorf("cannot load profiles: %w", err)
		}

		for _, p := range profiles {
			profileMap[p.ID] = p
		}
	}

	rows := make([]docgen.ObligationListRow, 0, len(obligations))
	for _, o := range obligations {
		ownerName := "-"
		if p, ok := profileMap[o.OwnerID]; ok && p.FullName != "" {
			ownerName = p.FullName
		}

		area := "-"
		if o.Area != nil && *o.Area != "" {
			area = *o.Area
		}

		source := "-"
		if o.Source != nil && *o.Source != "" {
			source = *o.Source
		}

		requirement := "-"
		if o.Requirement != nil && *o.Requirement != "" {
			requirement = *o.Requirement
		}

		actionsToBeImplemented := "-"
		if o.ActionsToBeImplemented != nil && *o.ActionsToBeImplemented != "" {
			actionsToBeImplemented = *o.ActionsToBeImplemented
		}

		regulator := "-"
		if o.Regulator != nil && *o.Regulator != "" {
			regulator = *o.Regulator
		}

		dueDate := "-"
		if o.DueDate != nil {
			dueDate = o.DueDate.Format("2006-01-02")
		}

		rows = append(rows, docgen.ObligationListRow{
			Area:                   area,
			Source:                 source,
			Requirement:            requirement,
			ActionsToBeImplemented: actionsToBeImplemented,
			Status:                 formatObligationStatus(o.Status),
			Type:                   formatObligationType(o.Type),
			Regulator:              regulator,
			Owner:                  ownerName,
			DueDate:                dueDate,
		})
	}

	return docgen.ObligationListData{
		Title:            "Obligations",
		OrganizationName: organization.Name,
		CreatedAt:        time.Now(),
		TotalObligations: len(obligations),
		Rows:             rows,
	}, nil
}

func formatObligationStatus(s coredata.ObligationStatus) string {
	switch s {
	case coredata.ObligationStatusNonCompliant:
		return "Non Compliant"
	case coredata.ObligationStatusPartiallyCompliant:
		return "Partially Compliant"
	case coredata.ObligationStatusCompliant:
		return "Compliant"
	default:
		return stringOrNotSpecified(string(s))
	}
}

func formatObligationType(t coredata.ObligationType) string {
	switch t {
	case coredata.ObligationTypeLegal:
		return "Legal"
	case coredata.ObligationTypeContractual:
		return "Contractual"
	default:
		return stringOrNotSpecified(string(t))
	}
}

var obligationListTemplate = template.Must(
	template.New("obligation_list.json.tmpl").
		Funcs(template.FuncMap{
			"json": func(v any) (string, error) {
				b, err := json.Marshal(v)
				if err != nil {
					return "", err
				}

				return string(b), nil
			},
		}).
		ParseFS(Templates, "templates/obligation_list.json.tmpl"),
)

func BuildObligationListDocument(data docgen.ObligationListData) (string, error) {
	var buf bytes.Buffer
	if err := obligationListTemplate.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("cannot execute obligation list template: %w", err)
	}

	return omitEmptyText(buf.String())
}

func (s *GeneratedDocumentService) PublishProcessingActivityList(
	ctx context.Context, scope coredata.Scoper,
	organizationID gid.GID,
	approverIDs []gid.GID,
	minor bool,
) (*coredata.Document, *coredata.DocumentVersion, error) {
	var (
		document        *coredata.Document
		documentVersion *coredata.DocumentVersion
	)

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			organization := &coredata.Organization{}
			if err := organization.LoadByID(ctx, tx, scope, organizationID); err != nil {
				return fmt.Errorf("cannot load organization: %w", err)
			}

			documentData, err := s.buildProcessingActivityListDocumentData(ctx, scope, tx, organization)
			if err != nil {
				return fmt.Errorf("cannot build document data: %w", err)
			}

			prosemirrorJSON, err := BuildProcessingActivityListDocument(documentData)
			if err != nil {
				return fmt.Errorf("cannot build prosemirror document: %w", err)
			}

			now := time.Now()

			processingActivity := coredata.ProcessingActivity{}

			processingActivityDocumentID, err := processingActivity.GetGeneratedDocumentID(ctx, tx, organizationID)
			if err != nil {
				return fmt.Errorf("cannot query generated documents: %w", err)
			}

			var existingDoc *coredata.Document

			if processingActivityDocumentID != nil {
				doc := &coredata.Document{}

				err = doc.LoadByID(ctx, tx, scope, *processingActivityDocumentID)
				if err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
					return fmt.Errorf("cannot load processing activity list document: %w", err)
				}

				if err == nil && doc.ArchivedAt == nil {
					existingDoc = doc
				} else {
					if err := processingActivity.ClearGeneratedDocumentID(ctx, tx, []gid.GID{*processingActivityDocumentID}); err != nil {
						return fmt.Errorf("cannot clear document reference: %w", err)
					}
				}
			}

			if existingDoc == nil {
				documentID := gid.New(scope.GetTenantID(), coredata.DocumentEntityType)

				document = &coredata.Document{
					ID:             documentID,
					OrganizationID: organizationID,
					WriteMode:      coredata.DocumentWriteModeGenerated,
					Status:         coredata.DocumentStatusActive,
					CreatedAt:      now,
					UpdatedAt:      now,
				}

				if err := document.Insert(ctx, tx, scope); err != nil {
					return fmt.Errorf("cannot insert document: %w", err)
				}

				if err := processingActivity.UpsertGeneratedDocumentID(ctx, tx, organizationID, scope.GetTenantID(), documentID); err != nil {
					return fmt.Errorf("cannot upsert generated documents: %w", err)
				}
			} else {
				document = existingDoc
			}

			documentVersionID := gid.New(scope.GetTenantID(), coredata.DocumentVersionEntityType)
			documentVersion = &coredata.DocumentVersion{
				ID:             documentVersionID,
				OrganizationID: organizationID,
				DocumentID:     document.ID,
				Title:          "Processing Activities",
				Content:        prosemirrorJSON,
				Classification: coredata.DocumentClassificationConfidential,
				DocumentType:   coredata.DocumentTypeRegister,
				Orientation:    coredata.DocumentVersionOrientationPortrait,
				CreatedAt:      now,
				UpdatedAt:      now,
			}

			return s.publishOrRequestApproval(
				ctx,
				scope,
				tx,
				document,
				documentVersion,
				organizationID,
				approverIDs,
				minor,
				now,
			)
		},
	)
	if err != nil {
		return nil, nil, err
	}

	return document, documentVersion, nil
}

func (s *GeneratedDocumentService) GetProcessingActivitiesDocumentID(
	ctx context.Context, scope coredata.Scoper,
	organizationID gid.GID,
) (*gid.GID, error) {
	var documentID *gid.GID

	err := s.svc.pg.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		processingActivity := coredata.ProcessingActivity{}

		var err error

		documentID, err = processingActivity.GetGeneratedDocumentID(ctx, conn, organizationID)

		return err
	})
	if err != nil {
		return nil, fmt.Errorf("cannot get processing activity list document ID: %w", err)
	}

	return documentID, nil
}

func (s *GeneratedDocumentService) buildProcessingActivityListDocumentData(
	ctx context.Context, scope coredata.Scoper,
	conn pg.Querier,
	organization *coredata.Organization,
) (docgen.ProcessingActivityListData, error) {
	processingActivities, err := page.LoadAll(
		ctx,
		page.OrderBy[coredata.ProcessingActivityOrderField]{
			Field:     coredata.ProcessingActivityOrderFieldCreatedAt,
			Direction: page.OrderDirectionDesc,
		},
		func(ctx context.Context, cursor *page.Cursor[coredata.ProcessingActivityOrderField]) ([]*coredata.ProcessingActivity, error) {
			var batch coredata.ProcessingActivities
			if err := batch.LoadByOrganizationID(ctx, conn, scope, organization.ID, cursor); err != nil {
				return nil, fmt.Errorf("cannot load processing activities: %w", err)
			}

			return batch, nil
		},
	)
	if err != nil {
		return docgen.ProcessingActivityListData{}, err
	}

	if len(processingActivities) == 0 {
		return docgen.ProcessingActivityListData{
			Title:                     "Processing Activities",
			OrganizationName:          organization.Name,
			CreatedAt:                 time.Now(),
			TotalProcessingActivities: 0,
		}, nil
	}

	var thirdParties coredata.ThirdParties

	thirdPartyMap, err := thirdParties.LoadAllByProcessingActivities(ctx, conn, scope, organization.ID)
	if err != nil {
		return docgen.ProcessingActivityListData{}, fmt.Errorf("cannot load thirdParties: %w", err)
	}

	dpoIDs := make([]gid.GID, 0, len(processingActivities))
	dpoIDSet := make(map[gid.GID]struct{})

	for _, pa := range processingActivities {
		if pa.DataProtectionOfficerID != nil {
			if _, ok := dpoIDSet[*pa.DataProtectionOfficerID]; !ok {
				dpoIDs = append(dpoIDs, *pa.DataProtectionOfficerID)
				dpoIDSet[*pa.DataProtectionOfficerID] = struct{}{}
			}
		}
	}

	dpoMap := make(map[gid.GID]*coredata.MembershipProfile)

	if len(dpoIDs) > 0 {
		var profiles coredata.MembershipProfiles
		if err := profiles.LoadByIDs(ctx, conn, scope, dpoIDs); err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
			return docgen.ProcessingActivityListData{}, fmt.Errorf("cannot load DPO profiles: %w", err)
		}

		for _, p := range profiles {
			dpoMap[p.ID] = p
		}
	}

	rows := make([]docgen.ProcessingActivityListRow, 0, len(processingActivities))
	for _, pa := range processingActivities {
		dpoName := "Not assigned"

		if pa.DataProtectionOfficerID != nil {
			if p, ok := dpoMap[*pa.DataProtectionOfficerID]; ok && p.FullName != "" {
				dpoName = p.FullName
			}
		}

		thirdPartyStr := "None"
		if thirdPartyNames, ok := thirdPartyMap[pa.ID]; ok && len(thirdPartyNames) > 0 {
			thirdPartyStr = strings.Join(thirdPartyNames, ", ")
		}

		rows = append(rows, docgen.ProcessingActivityListRow{
			Name:                                 pa.Name,
			Purpose:                              derefStringOrNotSpecified(pa.Purpose),
			Role:                                 formatProcessingActivityRole(pa.Role),
			DataSubjectCategory:                  derefStringOrNotSpecified(pa.DataSubjectCategory),
			PersonalDataCategory:                 derefStringOrNotSpecified(pa.PersonalDataCategory),
			SpecialOrCriminalData:                formatSpecialOrCriminalData(pa.SpecialOrCriminalData),
			LawfulBasis:                          formatLawfulBasis(pa.LawfulBasis),
			ConsentEvidenceLink:                  derefStringOrNotSpecified(pa.ConsentEvidenceLink),
			Recipients:                           derefStringOrNotSpecified(pa.Recipients),
			Location:                             derefStringOrNotSpecified(pa.Location),
			InternationalTransfers:               yesNoLabel(pa.InternationalTransfers),
			TransferSafeguards:                   formatTransferSafeguard(pa.TransferSafeguard),
			RetentionPeriod:                      derefStringOrNotSpecified(pa.RetentionPeriod),
			SecurityMeasures:                     derefStringOrNotSpecified(pa.SecurityMeasures),
			DataProtectionImpactAssessmentNeeded: formatDPIANeeded(pa.DataProtectionImpactAssessmentNeeded),
			TransferImpactAssessmentNeeded:       formatTIANeeded(pa.TransferImpactAssessmentNeeded),
			LastReviewDate:                       formatDateOrNotSpecified(pa.LastReviewDate),
			NextReviewDate:                       formatDateOrNotSpecified(pa.NextReviewDate),
			DataProtectionOfficer:                dpoName,
			ThirdParties:                         thirdPartyStr,
		})
	}

	return docgen.ProcessingActivityListData{
		Title:                     "Processing Activities",
		OrganizationName:          organization.Name,
		CreatedAt:                 time.Now(),
		TotalProcessingActivities: len(processingActivities),
		Rows:                      rows,
	}, nil
}

func derefStringOrNotSpecified(s *string) string {
	if s == nil || *s == "" {
		return "Not specified"
	}

	return *s
}

func formatDateOrNotSpecified(t *time.Time) string {
	if t == nil {
		return "Not specified"
	}

	return t.Format("January 2, 2006")
}

func yesNoLabel(b bool) string {
	if b {
		return "Yes"
	}

	return "No"
}

func formatProcessingActivityRole(role coredata.ProcessingActivityRole) string {
	switch role {
	case coredata.ProcessingActivityRoleController:
		return "Controller"
	case coredata.ProcessingActivityRoleProcessor:
		return "Processor"
	default:
		return stringOrNotSpecified(string(role))
	}
}

func formatLawfulBasis(basis coredata.ProcessingActivityLawfulBasis) string {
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
		return stringOrNotSpecified(string(basis))
	}
}

func formatSpecialOrCriminalData(data coredata.ProcessingActivitySpecialOrCriminalDatum) string {
	switch data {
	case coredata.ProcessingActivitySpecialOrCriminalDatumYes:
		return "Yes"
	case coredata.ProcessingActivitySpecialOrCriminalDatumNo:
		return "No"
	case coredata.ProcessingActivitySpecialOrCriminalDatumPossible:
		return "Possible"
	default:
		return stringOrNotSpecified(string(data))
	}
}

func formatTransferSafeguard(safeguard *coredata.ProcessingActivityTransferSafeguard) string {
	if safeguard == nil {
		return "Not specified"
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
		return stringOrNotSpecified(string(*safeguard))
	}
}

func formatDPIANeeded(needed coredata.ProcessingActivityDataProtectionImpactAssessment) string {
	switch needed {
	case coredata.ProcessingActivityDataProtectionImpactAssessmentNeeded:
		return "Yes"
	case coredata.ProcessingActivityDataProtectionImpactAssessmentNotNeeded:
		return "No"
	default:
		return stringOrNotSpecified(string(needed))
	}
}

func formatTIANeeded(needed coredata.ProcessingActivityTransferImpactAssessment) string {
	switch needed {
	case coredata.ProcessingActivityTransferImpactAssessmentNeeded:
		return "Yes"
	case coredata.ProcessingActivityTransferImpactAssessmentNotNeeded:
		return "No"
	default:
		return stringOrNotSpecified(string(needed))
	}
}

func formatResidualRisk(risk *coredata.DataProtectionImpactAssessmentResidualRisk) string {
	if risk == nil {
		return "Not specified"
	}

	switch *risk {
	case coredata.DataProtectionImpactAssessmentResidualRiskLow:
		return "Low"
	case coredata.DataProtectionImpactAssessmentResidualRiskMedium:
		return "Medium"
	case coredata.DataProtectionImpactAssessmentResidualRiskHigh:
		return "High"
	default:
		return stringOrNotSpecified(string(*risk))
	}
}

var processingActivityListTemplate = template.Must(
	template.New("processing_activity_list.json.tmpl").
		Funcs(template.FuncMap{
			"json": func(v any) (string, error) {
				b, err := json.Marshal(v)
				if err != nil {
					return "", err
				}

				return string(b), nil
			},
			"printf": fmt.Sprintf,
			"add":    func(a, b int) int { return a + b },
		}).
		ParseFS(Templates, "templates/processing_activity_list.json.tmpl"),
)

func BuildProcessingActivityListDocument(data docgen.ProcessingActivityListData) (string, error) {
	var buf bytes.Buffer
	if err := processingActivityListTemplate.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("cannot execute processing activity list template: %w", err)
	}

	return omitEmptyText(buf.String())
}

func (s *GeneratedDocumentService) PublishDataProtectionImpactAssessmentList(
	ctx context.Context, scope coredata.Scoper,
	organizationID gid.GID,
	approverIDs []gid.GID,
	minor bool,
) (*coredata.Document, *coredata.DocumentVersion, error) {
	var (
		document        *coredata.Document
		documentVersion *coredata.DocumentVersion
	)

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			organization := &coredata.Organization{}
			if err := organization.LoadByID(ctx, tx, scope, organizationID); err != nil {
				return fmt.Errorf("cannot load organization: %w", err)
			}

			documentData, err := s.buildDataProtectionImpactAssessmentListDocumentData(ctx, scope, tx, organization)
			if err != nil {
				return fmt.Errorf("cannot build document data: %w", err)
			}

			prosemirrorJSON, err := BuildDataProtectionImpactAssessmentListDocument(documentData)
			if err != nil {
				return fmt.Errorf("cannot build prosemirror document: %w", err)
			}

			now := time.Now()

			dpia := coredata.DataProtectionImpactAssessment{}

			dpiaDocumentID, err := dpia.GetGeneratedDocumentID(ctx, tx, organizationID)
			if err != nil {
				return fmt.Errorf("cannot query generated documents: %w", err)
			}

			var existingDoc *coredata.Document

			if dpiaDocumentID != nil {
				doc := &coredata.Document{}

				err = doc.LoadByID(ctx, tx, scope, *dpiaDocumentID)
				if err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
					return fmt.Errorf("cannot load DPIA list document: %w", err)
				}

				if err == nil && doc.ArchivedAt == nil {
					existingDoc = doc
				} else {
					if err := dpia.ClearGeneratedDocumentID(ctx, tx, []gid.GID{*dpiaDocumentID}); err != nil {
						return fmt.Errorf("cannot clear document reference: %w", err)
					}
				}
			}

			if existingDoc == nil {
				documentID := gid.New(scope.GetTenantID(), coredata.DocumentEntityType)

				document = &coredata.Document{
					ID:             documentID,
					OrganizationID: organizationID,
					WriteMode:      coredata.DocumentWriteModeGenerated,
					Status:         coredata.DocumentStatusActive,
					CreatedAt:      now,
					UpdatedAt:      now,
				}

				if err := document.Insert(ctx, tx, scope); err != nil {
					return fmt.Errorf("cannot insert document: %w", err)
				}

				if err := dpia.UpsertGeneratedDocumentID(ctx, tx, organizationID, scope.GetTenantID(), documentID); err != nil {
					return fmt.Errorf("cannot upsert generated documents: %w", err)
				}
			} else {
				document = existingDoc
			}

			documentVersionID := gid.New(scope.GetTenantID(), coredata.DocumentVersionEntityType)
			documentVersion = &coredata.DocumentVersion{
				ID:             documentVersionID,
				OrganizationID: organizationID,
				DocumentID:     document.ID,
				Title:          "Data Protection Impact Assessments",
				Content:        prosemirrorJSON,
				Classification: coredata.DocumentClassificationConfidential,
				DocumentType:   coredata.DocumentTypeRegister,
				Orientation:    coredata.DocumentVersionOrientationPortrait,
				CreatedAt:      now,
				UpdatedAt:      now,
			}

			return s.publishOrRequestApproval(
				ctx,
				scope,
				tx,
				document,
				documentVersion,
				organizationID,
				approverIDs,
				minor,
				now,
			)
		},
	)
	if err != nil {
		return nil, nil, err
	}

	return document, documentVersion, nil
}

func (s *GeneratedDocumentService) GetDataProtectionImpactAssessmentsDocumentID(
	ctx context.Context, scope coredata.Scoper,
	organizationID gid.GID,
) (*gid.GID, error) {
	var documentID *gid.GID

	err := s.svc.pg.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		dpia := coredata.DataProtectionImpactAssessment{}

		var err error

		documentID, err = dpia.GetGeneratedDocumentID(ctx, conn, organizationID)

		return err
	})
	if err != nil {
		return nil, fmt.Errorf("cannot get DPIA list document ID: %w", err)
	}

	return documentID, nil
}

func (s *GeneratedDocumentService) buildDataProtectionImpactAssessmentListDocumentData(
	ctx context.Context, scope coredata.Scoper,
	conn pg.Querier,
	organization *coredata.Organization,
) (docgen.DataProtectionImpactAssessmentListData, error) {
	assessments, err := page.LoadAll(
		ctx,
		page.OrderBy[coredata.DataProtectionImpactAssessmentOrderField]{
			Field:     coredata.DataProtectionImpactAssessmentOrderFieldCreatedAt,
			Direction: page.OrderDirectionAsc,
		},
		func(ctx context.Context, cursor *page.Cursor[coredata.DataProtectionImpactAssessmentOrderField]) ([]*coredata.DataProtectionImpactAssessment, error) {
			var batch coredata.DataProtectionImpactAssessments
			if err := batch.LoadByOrganizationID(ctx, conn, scope, organization.ID, cursor); err != nil {
				return nil, fmt.Errorf("cannot load DPIAs: %w", err)
			}

			return batch, nil
		},
	)
	if err != nil {
		return docgen.DataProtectionImpactAssessmentListData{}, err
	}

	if len(assessments) == 0 {
		return docgen.DataProtectionImpactAssessmentListData{
			Title:                                "Data Protection Impact Assessments",
			OrganizationName:                     organization.Name,
			CreatedAt:                            time.Now(),
			TotalDataProtectionImpactAssessments: 0,
		}, nil
	}

	processingActivityIDs := make([]gid.GID, 0, len(assessments))

	processingActivityIDSet := make(map[gid.GID]struct{}, len(assessments))
	for _, a := range assessments {
		if _, ok := processingActivityIDSet[a.ProcessingActivityID]; !ok {
			processingActivityIDs = append(processingActivityIDs, a.ProcessingActivityID)
			processingActivityIDSet[a.ProcessingActivityID] = struct{}{}
		}
	}

	var processingActivities coredata.ProcessingActivities
	if err := processingActivities.LoadByIDs(ctx, conn, scope, processingActivityIDs); err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
		return docgen.DataProtectionImpactAssessmentListData{}, fmt.Errorf("cannot load processing activities: %w", err)
	}

	processingActivityMap := make(map[gid.GID]*coredata.ProcessingActivity, len(processingActivities))
	for _, pa := range processingActivities {
		processingActivityMap[pa.ID] = pa
	}

	rows := make([]docgen.DataProtectionImpactAssessmentListRow, 0, len(assessments))
	for _, a := range assessments {
		paName := "-"
		if pa, ok := processingActivityMap[a.ProcessingActivityID]; ok {
			paName = pa.Name
		}

		rows = append(rows, docgen.DataProtectionImpactAssessmentListRow{
			ProcessingActivityName:      paName,
			Description:                 derefStringOrNotSpecified(a.Description),
			NecessityAndProportionality: derefStringOrNotSpecified(a.NecessityAndProportionality),
			PotentialRisk:               derefStringOrNotSpecified(a.PotentialRisk),
			Mitigations:                 derefStringOrNotSpecified(a.Mitigations),
			ResidualRisk:                formatResidualRisk(a.ResidualRisk),
		})
	}

	return docgen.DataProtectionImpactAssessmentListData{
		Title:                                "Data Protection Impact Assessments",
		OrganizationName:                     organization.Name,
		CreatedAt:                            time.Now(),
		TotalDataProtectionImpactAssessments: len(assessments),
		Rows:                                 rows,
	}, nil
}

var dataProtectionImpactAssessmentListTemplate = template.Must(
	template.New("data_protection_impact_assessment_list.json.tmpl").
		Funcs(template.FuncMap{
			"json": func(v any) (string, error) {
				b, err := json.Marshal(v)
				if err != nil {
					return "", err
				}

				return string(b), nil
			},
			"printf": fmt.Sprintf,
			"add":    func(a, b int) int { return a + b },
		}).
		ParseFS(Templates, "templates/data_protection_impact_assessment_list.json.tmpl"),
)

func BuildDataProtectionImpactAssessmentListDocument(data docgen.DataProtectionImpactAssessmentListData) (string, error) {
	var buf bytes.Buffer
	if err := dataProtectionImpactAssessmentListTemplate.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("cannot execute DPIA list template: %w", err)
	}

	return omitEmptyText(buf.String())
}

func (s *GeneratedDocumentService) PublishTransferImpactAssessmentList(
	ctx context.Context, scope coredata.Scoper,
	organizationID gid.GID,
	approverIDs []gid.GID,
	minor bool,
) (*coredata.Document, *coredata.DocumentVersion, error) {
	var (
		document        *coredata.Document
		documentVersion *coredata.DocumentVersion
	)

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			organization := &coredata.Organization{}
			if err := organization.LoadByID(ctx, tx, scope, organizationID); err != nil {
				return fmt.Errorf("cannot load organization: %w", err)
			}

			documentData, err := s.buildTransferImpactAssessmentListDocumentData(ctx, scope, tx, organization)
			if err != nil {
				return fmt.Errorf("cannot build document data: %w", err)
			}

			prosemirrorJSON, err := BuildTransferImpactAssessmentListDocument(documentData)
			if err != nil {
				return fmt.Errorf("cannot build prosemirror document: %w", err)
			}

			now := time.Now()

			tia := coredata.TransferImpactAssessment{}

			tiaDocumentID, err := tia.GetGeneratedDocumentID(ctx, tx, organizationID)
			if err != nil {
				return fmt.Errorf("cannot query generated documents: %w", err)
			}

			var existingDoc *coredata.Document

			if tiaDocumentID != nil {
				doc := &coredata.Document{}

				err = doc.LoadByID(ctx, tx, scope, *tiaDocumentID)
				if err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
					return fmt.Errorf("cannot load TIA list document: %w", err)
				}

				if err == nil && doc.ArchivedAt == nil {
					existingDoc = doc
				} else {
					if err := tia.ClearGeneratedDocumentID(ctx, tx, []gid.GID{*tiaDocumentID}); err != nil {
						return fmt.Errorf("cannot clear document reference: %w", err)
					}
				}
			}

			if existingDoc == nil {
				documentID := gid.New(scope.GetTenantID(), coredata.DocumentEntityType)

				document = &coredata.Document{
					ID:             documentID,
					OrganizationID: organizationID,
					WriteMode:      coredata.DocumentWriteModeGenerated,
					Status:         coredata.DocumentStatusActive,
					CreatedAt:      now,
					UpdatedAt:      now,
				}

				if err := document.Insert(ctx, tx, scope); err != nil {
					return fmt.Errorf("cannot insert document: %w", err)
				}

				if err := tia.UpsertGeneratedDocumentID(ctx, tx, organizationID, scope.GetTenantID(), documentID); err != nil {
					return fmt.Errorf("cannot upsert generated documents: %w", err)
				}
			} else {
				document = existingDoc
			}

			documentVersionID := gid.New(scope.GetTenantID(), coredata.DocumentVersionEntityType)
			documentVersion = &coredata.DocumentVersion{
				ID:             documentVersionID,
				OrganizationID: organizationID,
				DocumentID:     document.ID,
				Title:          "Transfer Impact Assessments",
				Content:        prosemirrorJSON,
				Classification: coredata.DocumentClassificationConfidential,
				DocumentType:   coredata.DocumentTypeRegister,
				Orientation:    coredata.DocumentVersionOrientationPortrait,
				CreatedAt:      now,
				UpdatedAt:      now,
			}

			return s.publishOrRequestApproval(
				ctx,
				scope,
				tx,
				document,
				documentVersion,
				organizationID,
				approverIDs,
				minor,
				now,
			)
		},
	)
	if err != nil {
		return nil, nil, err
	}

	return document, documentVersion, nil
}

func (s *GeneratedDocumentService) GetTransferImpactAssessmentsDocumentID(
	ctx context.Context, scope coredata.Scoper,
	organizationID gid.GID,
) (*gid.GID, error) {
	var documentID *gid.GID

	err := s.svc.pg.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		tia := coredata.TransferImpactAssessment{}

		var err error

		documentID, err = tia.GetGeneratedDocumentID(ctx, conn, organizationID)

		return err
	})
	if err != nil {
		return nil, fmt.Errorf("cannot get TIA list document ID: %w", err)
	}

	return documentID, nil
}

func (s *GeneratedDocumentService) buildTransferImpactAssessmentListDocumentData(
	ctx context.Context, scope coredata.Scoper,
	conn pg.Querier,
	organization *coredata.Organization,
) (docgen.TransferImpactAssessmentListData, error) {
	assessments, err := page.LoadAll(
		ctx,
		page.OrderBy[coredata.TransferImpactAssessmentOrderField]{
			Field:     coredata.TransferImpactAssessmentOrderFieldCreatedAt,
			Direction: page.OrderDirectionAsc,
		},
		func(ctx context.Context, cursor *page.Cursor[coredata.TransferImpactAssessmentOrderField]) ([]*coredata.TransferImpactAssessment, error) {
			var batch coredata.TransferImpactAssessments
			if err := batch.LoadByOrganizationID(ctx, conn, scope, organization.ID, cursor); err != nil {
				return nil, fmt.Errorf("cannot load TIAs: %w", err)
			}

			return batch, nil
		},
	)
	if err != nil {
		return docgen.TransferImpactAssessmentListData{}, err
	}

	if len(assessments) == 0 {
		return docgen.TransferImpactAssessmentListData{
			Title:                          "Transfer Impact Assessments",
			OrganizationName:               organization.Name,
			CreatedAt:                      time.Now(),
			TotalTransferImpactAssessments: 0,
		}, nil
	}

	processingActivityIDs := make([]gid.GID, 0, len(assessments))

	processingActivityIDSet := make(map[gid.GID]struct{}, len(assessments))
	for _, a := range assessments {
		if _, ok := processingActivityIDSet[a.ProcessingActivityID]; !ok {
			processingActivityIDs = append(processingActivityIDs, a.ProcessingActivityID)
			processingActivityIDSet[a.ProcessingActivityID] = struct{}{}
		}
	}

	var processingActivities coredata.ProcessingActivities
	if err := processingActivities.LoadByIDs(ctx, conn, scope, processingActivityIDs); err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
		return docgen.TransferImpactAssessmentListData{}, fmt.Errorf("cannot load processing activities: %w", err)
	}

	processingActivityMap := make(map[gid.GID]*coredata.ProcessingActivity, len(processingActivities))
	for _, pa := range processingActivities {
		processingActivityMap[pa.ID] = pa
	}

	rows := make([]docgen.TransferImpactAssessmentListRow, 0, len(assessments))
	for _, a := range assessments {
		paName := "-"
		if pa, ok := processingActivityMap[a.ProcessingActivityID]; ok {
			paName = pa.Name
		}

		rows = append(rows, docgen.TransferImpactAssessmentListRow{
			ProcessingActivityName: paName,
			DataSubjects:           derefStringOrNotSpecified(a.DataSubjects),
			Transfer:               derefStringOrNotSpecified(a.Transfer),
			LegalMechanism:         derefStringOrNotSpecified(a.LegalMechanism),
			LocalLawRisk:           derefStringOrNotSpecified(a.LocalLawRisk),
			SupplementaryMeasures:  derefStringOrNotSpecified(a.SupplementaryMeasures),
		})
	}

	return docgen.TransferImpactAssessmentListData{
		Title:                          "Transfer Impact Assessments",
		OrganizationName:               organization.Name,
		CreatedAt:                      time.Now(),
		TotalTransferImpactAssessments: len(assessments),
		Rows:                           rows,
	}, nil
}

var transferImpactAssessmentListTemplate = template.Must(
	template.New("transfer_impact_assessment_list.json.tmpl").
		Funcs(template.FuncMap{
			"json": func(v any) (string, error) {
				b, err := json.Marshal(v)
				if err != nil {
					return "", err
				}

				return string(b), nil
			},
			"printf": fmt.Sprintf,
			"add":    func(a, b int) int { return a + b },
		}).
		ParseFS(Templates, "templates/transfer_impact_assessment_list.json.tmpl"),
)

func BuildTransferImpactAssessmentListDocument(data docgen.TransferImpactAssessmentListData) (string, error) {
	var buf bytes.Buffer
	if err := transferImpactAssessmentListTemplate.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("cannot execute TIA list template: %w", err)
	}

	return omitEmptyText(buf.String())
}

func (s *GeneratedDocumentService) PublishThirdPartyList(
	ctx context.Context, scope coredata.Scoper,
	organizationID gid.GID,
	approverIDs []gid.GID,
	minor bool,
) (*coredata.Document, *coredata.DocumentVersion, error) {
	// Phase 1: collect data and render the prosemirror document outside any
	// write transaction. Both the bulk reads of thirdParties + sub-entities and the
	// JSON template rendering are slow enough that holding write locks across
	// them would needlessly block other writers.
	var documentData docgen.ThirdPartyListData

	err := s.svc.pg.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		organization := &coredata.Organization{}
		if err := organization.LoadByID(ctx, conn, scope, organizationID); err != nil {
			return fmt.Errorf("cannot load organization: %w", err)
		}

		var err error

		documentData, err = s.buildThirdPartyListDocumentData(ctx, scope, conn, organization)
		if err != nil {
			return fmt.Errorf("cannot build document data: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, nil, err
	}

	prosemirrorJSON, err := BuildThirdPartyListDocument(documentData)
	if err != nil {
		return nil, nil, fmt.Errorf("cannot build prosemirror document: %w", err)
	}

	// Phase 2: persist the document and version in a write transaction.
	var (
		document        *coredata.Document
		documentVersion *coredata.DocumentVersion
	)

	err = s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			now := time.Now()

			thirdParty := coredata.ThirdParty{}

			thirdPartyDocumentID, err := thirdParty.GetGeneratedDocumentID(ctx, tx, organizationID)
			if err != nil {
				return fmt.Errorf("cannot query generated documents: %w", err)
			}

			var existingDoc *coredata.Document

			if thirdPartyDocumentID != nil {
				doc := &coredata.Document{}

				err = doc.LoadByID(ctx, tx, scope, *thirdPartyDocumentID)
				if err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
					return fmt.Errorf("cannot load thirdParty list document: %w", err)
				}

				if err == nil && doc.ArchivedAt == nil {
					existingDoc = doc
				} else {
					if err := thirdParty.ClearGeneratedDocumentID(ctx, tx, []gid.GID{*thirdPartyDocumentID}); err != nil {
						return fmt.Errorf("cannot clear document reference: %w", err)
					}
				}
			}

			if existingDoc == nil {
				documentID := gid.New(scope.GetTenantID(), coredata.DocumentEntityType)

				document = &coredata.Document{
					ID:             documentID,
					OrganizationID: organizationID,
					WriteMode:      coredata.DocumentWriteModeGenerated,
					Status:         coredata.DocumentStatusActive,
					CreatedAt:      now,
					UpdatedAt:      now,
				}

				if err := document.Insert(ctx, tx, scope); err != nil {
					return fmt.Errorf("cannot insert document: %w", err)
				}

				if err := thirdParty.UpsertGeneratedDocumentID(ctx, tx, organizationID, scope.GetTenantID(), documentID); err != nil {
					return fmt.Errorf("cannot upsert generated documents: %w", err)
				}
			} else {
				document = existingDoc
			}

			documentVersionID := gid.New(scope.GetTenantID(), coredata.DocumentVersionEntityType)
			documentVersion = &coredata.DocumentVersion{
				ID:             documentVersionID,
				OrganizationID: organizationID,
				DocumentID:     document.ID,
				Title:          "ThirdParties",
				Content:        prosemirrorJSON,
				Classification: coredata.DocumentClassificationConfidential,
				DocumentType:   coredata.DocumentTypeRegister,
				Orientation:    coredata.DocumentVersionOrientationPortrait,
				CreatedAt:      now,
				UpdatedAt:      now,
			}

			return s.publishOrRequestApproval(
				ctx,
				scope,
				tx,
				document,
				documentVersion,
				organizationID,
				approverIDs,
				minor,
				now,
			)
		},
	)
	if err != nil {
		return nil, nil, err
	}

	return document, documentVersion, nil
}

func (s *GeneratedDocumentService) GetThirdPartiesDocumentID(
	ctx context.Context, scope coredata.Scoper,
	organizationID gid.GID,
) (*gid.GID, error) {
	var documentID *gid.GID

	err := s.svc.pg.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		thirdParty := coredata.ThirdParty{}

		var err error

		documentID, err = thirdParty.GetGeneratedDocumentID(ctx, conn, organizationID)

		return err
	})
	if err != nil {
		return nil, fmt.Errorf("cannot get thirdParty list document ID: %w", err)
	}

	return documentID, nil
}

func (s *GeneratedDocumentService) buildThirdPartyListDocumentData(
	ctx context.Context, scope coredata.Scoper,
	conn pg.Querier,
	organization *coredata.Organization,
) (docgen.ThirdPartyListData, error) {
	firstLevel := 1

	thirdParties, err := page.LoadAll(
		ctx,
		page.OrderBy[coredata.ThirdPartyOrderField]{
			Field:     coredata.ThirdPartyOrderFieldName,
			Direction: page.OrderDirectionAsc,
		},
		func(ctx context.Context, cursor *page.Cursor[coredata.ThirdPartyOrderField]) ([]*coredata.ThirdParty, error) {
			var batch coredata.ThirdParties
			if err := batch.LoadByOrganizationID(ctx, conn, scope, organization.ID, cursor, coredata.NewThirdPartyFilter(&firstLevel, nil, nil, nil)); err != nil {
				return nil, fmt.Errorf("cannot load thirdParties: %w", err)
			}

			return batch, nil
		},
	)
	if err != nil {
		return docgen.ThirdPartyListData{}, err
	}

	if len(thirdParties) == 0 {
		return docgen.ThirdPartyListData{
			Title:             "ThirdParties",
			OrganizationName:  organization.Name,
			CreatedAt:         time.Now(),
			TotalThirdParties: 0,
		}, nil
	}

	thirdPartyIDs := make([]gid.GID, len(thirdParties))
	for i, v := range thirdParties {
		thirdPartyIDs[i] = v.ID
	}

	var allAdministrators coredata.ThirdPartyAdministrators
	if err := allAdministrators.LoadByThirdPartyIDs(ctx, conn, scope, thirdPartyIDs); err != nil {
		return docgen.ThirdPartyListData{}, fmt.Errorf("cannot load third party administrators: %w", err)
	}

	administratorsByThirdParty := make(map[gid.GID][]gid.GID, len(thirdParties))
	adminIDSet := make(map[gid.GID]struct{})
	adminIDs := make([]gid.GID, 0)

	for _, a := range allAdministrators {
		administratorsByThirdParty[a.ThirdPartyID] = append(administratorsByThirdParty[a.ThirdPartyID], a.AdministratorProfileID)
		if _, ok := adminIDSet[a.AdministratorProfileID]; !ok {
			adminIDs = append(adminIDs, a.AdministratorProfileID)
			adminIDSet[a.AdministratorProfileID] = struct{}{}
		}
	}

	profileMap := make(map[gid.GID]*coredata.MembershipProfile)

	if len(adminIDs) > 0 {
		var profiles coredata.MembershipProfiles
		if err := profiles.LoadByIDs(ctx, conn, scope, adminIDs); err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
			return docgen.ThirdPartyListData{}, fmt.Errorf("cannot load administrator profiles: %w", err)
		}

		for _, p := range profiles {
			profileMap[p.ID] = p
		}
	}

	var allServices coredata.ThirdPartyServices
	if err := allServices.LoadByThirdPartyIDs(ctx, conn, scope, thirdPartyIDs); err != nil {
		return docgen.ThirdPartyListData{}, fmt.Errorf("cannot load thirdParty services: %w", err)
	}

	servicesByThirdParty := make(map[gid.GID]coredata.ThirdPartyServices, len(thirdParties))
	for _, vs := range allServices {
		servicesByThirdParty[vs.ThirdPartyID] = append(servicesByThirdParty[vs.ThirdPartyID], vs)
	}

	var allContacts coredata.ThirdPartyContacts
	if err := allContacts.LoadByThirdPartyIDs(ctx, conn, scope, thirdPartyIDs); err != nil {
		return docgen.ThirdPartyListData{}, fmt.Errorf("cannot load thirdParty contacts: %w", err)
	}

	contactsByThirdParty := make(map[gid.GID]coredata.ThirdPartyContacts, len(thirdParties))
	for _, c := range allContacts {
		contactsByThirdParty[c.ThirdPartyID] = append(contactsByThirdParty[c.ThirdPartyID], c)
	}

	var allAssessments coredata.ThirdPartyRiskAssessments
	if err := allAssessments.LoadByThirdPartyIDs(ctx, conn, scope, thirdPartyIDs); err != nil {
		return docgen.ThirdPartyListData{}, fmt.Errorf("cannot load thirdParty risk assessments: %w", err)
	}

	now := time.Now()

	assessmentsByThirdParty := make(map[gid.GID]coredata.ThirdPartyRiskAssessments, len(thirdParties))
	for _, ra := range allAssessments {
		assessmentsByThirdParty[ra.ThirdPartyID] = append(assessmentsByThirdParty[ra.ThirdPartyID], ra)
	}

	var allReports coredata.ThirdPartyComplianceReports
	if err := allReports.LoadByThirdPartyIDs(ctx, conn, scope, thirdPartyIDs); err != nil {
		return docgen.ThirdPartyListData{}, fmt.Errorf("cannot load thirdParty compliance reports: %w", err)
	}

	reportsByThirdParty := make(map[gid.GID]coredata.ThirdPartyComplianceReports, len(thirdParties))
	for _, r := range allReports {
		reportsByThirdParty[r.ThirdPartyID] = append(reportsByThirdParty[r.ThirdPartyID], r)
	}

	var allAgreements coredata.ThirdPartyAgreements
	if err := allAgreements.LoadByThirdPartyIDs(ctx, conn, scope, thirdPartyIDs); err != nil {
		return docgen.ThirdPartyListData{}, fmt.Errorf("cannot load third party agreements: %w", err)
	}

	agreementsByThirdParty := make(map[gid.GID]coredata.ThirdPartyAgreements, len(thirdParties))
	for _, agreement := range allAgreements {
		agreementsByThirdParty[agreement.ThirdPartyID] = append(agreementsByThirdParty[agreement.ThirdPartyID], agreement)
	}

	rows := make([]docgen.ThirdPartyListRow, 0, len(thirdParties))
	for _, v := range thirdParties {
		row := docgen.ThirdPartyListRow{
			Name:                          v.Name,
			LegalName:                     derefStringOrNotSpecified(v.LegalName),
			Description:                   derefStringOrNotSpecified(v.Description),
			Category:                      formatThirdPartyCategory(v.Category),
			HeadquarterAddress:            derefStringOrNotSpecified(v.HeadquarterAddress),
			WebsiteURL:                    derefStringOrNotSpecified(v.WebsiteURL),
			PrivacyPolicyURL:              derefStringOrNotSpecified(v.PrivacyPolicyURL),
			ServiceLevelAgreementURL:      derefStringOrNotSpecified(v.ServiceLevelAgreementURL),
			DataProcessingAgreementURL:    derefStringOrNotSpecified(v.DataProcessingAgreementURL),
			BusinessAssociateAgreementURL: derefStringOrNotSpecified(v.BusinessAssociateAgreementURL),
			SubprocessorsListURL:          derefStringOrNotSpecified(v.SubprocessorsListURL),
			StatusPageURL:                 derefStringOrNotSpecified(v.StatusPageURL),
			TermsOfServiceURL:             derefStringOrNotSpecified(v.TermsOfServiceURL),
			SecurityPageURL:               derefStringOrNotSpecified(v.SecurityPageURL),
			TrustPageURL:                  derefStringOrNotSpecified(v.TrustPageURL),
			Certifications:                joinOrNotSpecified(v.Certifications),
			Countries:                     formatCountries(v.Countries),
			Administrators:                lookupProfileNames(profileMap, administratorsByThirdParty[v.ID]),
		}

		for _, vs := range servicesByThirdParty[v.ID] {
			row.Services = append(row.Services, docgen.ThirdPartyListService{
				Name:        vs.Name,
				Description: derefStringOrNotSpecified(vs.Description),
			})
		}

		for _, c := range contactsByThirdParty[v.ID] {
			email := ""
			if c.Email != nil {
				email = c.Email.String()
			}

			row.Contacts = append(row.Contacts, docgen.ThirdPartyListContact{
				FullName: derefStringOrNotSpecified(c.FullName),
				Email:    stringOrNotSpecified(email),
				Phone:    derefStringOrNotSpecified(c.Phone),
				Role:     derefStringOrNotSpecified(c.Role),
			})
		}

		if ra := latestActiveThirdPartyRiskAssessment(assessmentsByThirdParty[v.ID], now); ra != nil {
			row.RiskAnalyses = append(row.RiskAnalyses, docgen.ThirdPartyListRiskAssessment{
				AssessedAt:      ra.CreatedAt.Format("2006-01-02"),
				ExpiresAt:       ra.ExpiresAt.Format("2006-01-02"),
				DataSensitivity: formatDataSensitivity(ra.DataSensitivity),
				BusinessImpact:  formatBusinessImpact(ra.BusinessImpact),
				Notes:           derefStringOrNotSpecified(ra.Notes),
			})
		}

		for _, r := range reportsByThirdParty[v.ID] {
			row.ComplianceReports = append(row.ComplianceReports, docgen.ThirdPartyListComplianceReport{
				ReportName: r.ReportName,
				ReportDate: r.ReportDate.Format("2006-01-02"),
				ValidUntil: formatTimeOrNotSpecified(r.ValidUntil),
			})
		}

		for _, agreement := range agreementsByThirdParty[v.ID] {
			row.Agreements = append(
				row.Agreements,
				docgen.ThirdPartyListAgreement{
					Title:      agreement.Title,
					Type:       formatThirdPartyAgreementType(agreement.Type),
					ValidFrom:  formatTimeOrNotSpecified(agreement.ValidFrom),
					ValidUntil: formatTimeOrNotSpecified(agreement.ValidUntil),
				},
			)
		}

		rows = append(rows, row)
	}

	return docgen.ThirdPartyListData{
		Title:             "ThirdParties",
		OrganizationName:  organization.Name,
		CreatedAt:         now,
		TotalThirdParties: len(thirdParties),
		Rows:              rows,
	}, nil
}

func latestActiveThirdPartyRiskAssessment(
	assessments coredata.ThirdPartyRiskAssessments,
	now time.Time,
) *coredata.ThirdPartyRiskAssessment {
	var latest *coredata.ThirdPartyRiskAssessment

	for _, ra := range assessments {
		if ra == nil || !ra.ExpiresAt.After(now) {
			continue
		}

		if latest == nil ||
			ra.CreatedAt.After(latest.CreatedAt) ||
			(ra.CreatedAt.Equal(latest.CreatedAt) && bytes.Compare(ra.ID[:], latest.ID[:]) > 0) {
			latest = ra
		}
	}

	return latest
}

func stringOrEmpty(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}

func stringOrNotSpecified(s string) string {
	if s == "" {
		return "Not specified"
	}

	return s
}

func formatTimeOrNotSpecified(t *time.Time) string {
	if t == nil {
		return "Not specified"
	}

	return t.Format("2006-01-02")
}

func joinOrNotSpecified(items []string) string {
	if len(items) == 0 {
		return "Not specified"
	}

	return strings.Join(items, ", ")
}

func formatCountries(c coredata.CountryCodes) string {
	if len(c) == 0 {
		return "Not specified"
	}

	parts := make([]string, len(c))
	for i, cc := range c {
		parts[i] = string(cc)
	}

	return strings.Join(parts, ", ")
}

func lookupProfileName(profiles map[gid.GID]*coredata.MembershipProfile, id *gid.GID) string {
	if id == nil {
		return "Not assigned"
	}

	if p, ok := profiles[*id]; ok && p.FullName != "" {
		return p.FullName
	}

	return "Not assigned"
}

func lookupProfileNames(profiles map[gid.GID]*coredata.MembershipProfile, ids []gid.GID) string {
	if len(ids) == 0 {
		return "Not assigned"
	}

	names := make([]string, 0, len(ids))
	for _, id := range ids {
		if p, ok := profiles[id]; ok && p.FullName != "" {
			names = append(names, p.FullName)
		}
	}

	if len(names) == 0 {
		return "Not assigned"
	}

	return strings.Join(names, ", ")
}

func formatDataSensitivity(s coredata.DataSensitivity) string {
	switch s {
	case coredata.DataSensitivityNone:
		return "None"
	case coredata.DataSensitivityLow:
		return "Low"
	case coredata.DataSensitivityMedium:
		return "Medium"
	case coredata.DataSensitivityHigh:
		return "High"
	case coredata.DataSensitivityCritical:
		return "Critical"
	default:
		return stringOrNotSpecified(string(s))
	}
}

func formatBusinessImpact(b coredata.BusinessImpact) string {
	switch b {
	case coredata.BusinessImpactLow:
		return "Low"
	case coredata.BusinessImpactMedium:
		return "Medium"
	case coredata.BusinessImpactHigh:
		return "High"
	case coredata.BusinessImpactCritical:
		return "Critical"
	default:
		return stringOrNotSpecified(string(b))
	}
}

func formatThirdPartyCategory(c coredata.ThirdPartyCategory) string {
	switch c {
	case coredata.ThirdPartyCategoryAnalytics:
		return "Analytics"
	case coredata.ThirdPartyCategoryCloudMonitoring:
		return "Cloud Monitoring"
	case coredata.ThirdPartyCategoryCloudProvider:
		return "Cloud Provider"
	case coredata.ThirdPartyCategoryCollaboration:
		return "Collaboration"
	case coredata.ThirdPartyCategoryCustomerSupport:
		return "Customer Support"
	case coredata.ThirdPartyCategoryDataStorageAndProcessing:
		return "Data Storage and Processing"
	case coredata.ThirdPartyCategoryDocumentManagement:
		return "Document Management"
	case coredata.ThirdPartyCategoryEmployeeManagement:
		return "Employee Management"
	case coredata.ThirdPartyCategoryEngineering:
		return "Engineering"
	case coredata.ThirdPartyCategoryFinance:
		return "Finance"
	case coredata.ThirdPartyCategoryIdentityProvider:
		return "Identity Provider"
	case coredata.ThirdPartyCategoryIT:
		return "IT"
	case coredata.ThirdPartyCategoryMarketing:
		return "Marketing"
	case coredata.ThirdPartyCategoryOfficeOperations:
		return "Office Operations"
	case coredata.ThirdPartyCategoryOther:
		return "Other"
	case coredata.ThirdPartyCategoryPasswordManagement:
		return "Password Management"
	case coredata.ThirdPartyCategoryProductAndDesign:
		return "Product and Design"
	case coredata.ThirdPartyCategoryProfessionalServices:
		return "Professional Services"
	case coredata.ThirdPartyCategoryRecruiting:
		return "Recruiting"
	case coredata.ThirdPartyCategorySales:
		return "Sales"
	case coredata.ThirdPartyCategorySecurity:
		return "Security"
	case coredata.ThirdPartyCategoryVersionControl:
		return "Version Control"
	default:
		return stringOrNotSpecified(string(c))
	}
}

func formatThirdPartyAgreementType(t coredata.ThirdPartyAgreementType) string {
	switch t {
	case coredata.ThirdPartyAgreementTypeAmendment:
		return "Amendment"
	case coredata.ThirdPartyAgreementTypeAnnex:
		return "Annex"
	case coredata.ThirdPartyAgreementTypeBusinessAssociate:
		return "Business Associate Agreement"
	case coredata.ThirdPartyAgreementTypeDataPrivacy:
		return "Data Privacy Agreement"
	case coredata.ThirdPartyAgreementTypeMasterService:
		return "Master Service Agreement"
	case coredata.ThirdPartyAgreementTypeOther:
		return "Other"
	case coredata.ThirdPartyAgreementTypeTerms:
		return "Terms (CGV/CGU)"
	default:
		return stringOrNotSpecified(string(t))
	}
}

var thirdPartyListTemplate = template.Must(
	template.New("third_party_list.json.tmpl").
		Funcs(template.FuncMap{
			"json": func(v any) (string, error) {
				b, err := json.Marshal(v)
				if err != nil {
					return "", err
				}

				return string(b), nil
			},
			"printf": fmt.Sprintf,
			"add":    func(a, b int) int { return a + b },
			"default": func(fallback string, v any) string {
				switch s := v.(type) {
				case nil:
					return fallback
				case string:
					if s == "" {
						return fallback
					}

					return s
				default:
					str := fmt.Sprint(v)
					if str == "" {
						return fallback
					}

					return str
				}
			},
		}).
		ParseFS(Templates, "templates/third_party_list.json.tmpl"),
)

func BuildThirdPartyListDocument(data docgen.ThirdPartyListData) (string, error) {
	for i := range data.Rows {
		for j := range data.Rows[i].RiskAnalyses {
			blocks, err := proseMirrorBlocksFromMarkdownNotes(data.Rows[i].RiskAnalyses[j].Notes)
			if err != nil {
				return "", fmt.Errorf("cannot convert risk assessment notes: %w", err)
			}

			data.Rows[i].RiskAnalyses[j].NotesBlocks = blocks
		}
	}

	var buf bytes.Buffer
	if err := thirdPartyListTemplate.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("cannot execute thirdParty list template: %w", err)
	}

	return omitEmptyText(buf.String())
}

var riskListTemplate = template.Must(
	template.New("risk_list.json.tmpl").
		Funcs(template.FuncMap{
			"json": func(v any) (string, error) {
				b, err := json.Marshal(v)
				if err != nil {
					return "", err
				}

				return string(b), nil
			},
			"printf": fmt.Sprintf,
			"add":    func(a, b int) int { return a + b },
		}).
		ParseFS(Templates, "templates/risk_list.json.tmpl"),
)

func BuildRiskListDocument(data docgen.RiskListData) (string, error) {
	var buf bytes.Buffer
	if err := riskListTemplate.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("cannot execute risk list template: %w", err)
	}

	return omitEmptyText(buf.String())
}

func (s *GeneratedDocumentService) PublishRiskList(
	ctx context.Context, scope coredata.Scoper,
	organizationID gid.GID,
	approverIDs []gid.GID,
	minor bool,
) (*coredata.Document, *coredata.DocumentVersion, error) {
	var (
		document        *coredata.Document
		documentVersion *coredata.DocumentVersion
	)

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			organization := &coredata.Organization{}
			if err := organization.LoadByID(ctx, tx, scope, organizationID); err != nil {
				return fmt.Errorf("cannot load organization: %w", err)
			}

			documentData, err := s.buildRiskListDocumentData(ctx, scope, tx, organization)
			if err != nil {
				return fmt.Errorf("cannot build document data: %w", err)
			}

			prosemirrorJSON, err := BuildRiskListDocument(documentData)
			if err != nil {
				return fmt.Errorf("cannot build prosemirror document: %w", err)
			}

			now := time.Now()

			risk := coredata.Risk{}

			riskDocumentID, err := risk.GetGeneratedDocumentID(ctx, tx, organizationID)
			if err != nil {
				return fmt.Errorf("cannot query generated documents: %w", err)
			}

			var existingDoc *coredata.Document

			if riskDocumentID != nil {
				doc := &coredata.Document{}

				err = doc.LoadByID(ctx, tx, scope, *riskDocumentID)
				if err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
					return fmt.Errorf("cannot load risk list document: %w", err)
				}

				if err == nil && doc.ArchivedAt == nil {
					existingDoc = doc
				} else {
					if err := risk.ClearGeneratedDocumentID(ctx, tx, []gid.GID{*riskDocumentID}); err != nil {
						return fmt.Errorf("cannot clear document reference: %w", err)
					}
				}
			}

			if existingDoc == nil {
				documentID := gid.New(scope.GetTenantID(), coredata.DocumentEntityType)

				document = &coredata.Document{
					ID:             documentID,
					OrganizationID: organizationID,
					WriteMode:      coredata.DocumentWriteModeGenerated,
					Status:         coredata.DocumentStatusActive,
					CreatedAt:      now,
					UpdatedAt:      now,
				}

				if err := document.Insert(ctx, tx, scope); err != nil {
					return fmt.Errorf("cannot insert document: %w", err)
				}

				if err := risk.UpsertGeneratedDocumentID(ctx, tx, organizationID, scope.GetTenantID(), documentID); err != nil {
					return fmt.Errorf("cannot upsert generated documents: %w", err)
				}
			} else {
				document = existingDoc
			}

			documentVersionID := gid.New(scope.GetTenantID(), coredata.DocumentVersionEntityType)
			documentVersion = &coredata.DocumentVersion{
				ID:             documentVersionID,
				OrganizationID: organizationID,
				DocumentID:     document.ID,
				Title:          "Risks",
				Content:        prosemirrorJSON,
				Classification: coredata.DocumentClassificationConfidential,
				DocumentType:   coredata.DocumentTypeRegister,
				Orientation:    coredata.DocumentVersionOrientationPortrait,
				CreatedAt:      now,
				UpdatedAt:      now,
			}

			return s.publishOrRequestApproval(
				ctx,
				scope,
				tx,
				document,
				documentVersion,
				organizationID,
				approverIDs,
				minor,
				now,
			)
		},
	)
	if err != nil {
		return nil, nil, err
	}

	return document, documentVersion, nil
}

func (s *GeneratedDocumentService) GetRisksDocumentID(
	ctx context.Context, scope coredata.Scoper,
	organizationID gid.GID,
) (*gid.GID, error) {
	var riskDocumentID *gid.GID

	err := s.svc.pg.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		risk := coredata.Risk{}

		var err error

		riskDocumentID, err = risk.GetGeneratedDocumentID(ctx, conn, organizationID)

		return err
	})
	if err != nil {
		return nil, fmt.Errorf("cannot get risk list document ID: %w", err)
	}

	return riskDocumentID, nil
}

func (s *GeneratedDocumentService) buildRiskListDocumentData(
	ctx context.Context, scope coredata.Scoper,
	conn pg.Querier,
	organization *coredata.Organization,
) (docgen.RiskListData, error) {
	risks, err := page.LoadAll(
		ctx,
		page.OrderBy[coredata.RiskOrderField]{
			Field:     coredata.RiskOrderFieldName,
			Direction: page.OrderDirectionAsc,
		},
		func(ctx context.Context, cursor *page.Cursor[coredata.RiskOrderField]) ([]*coredata.Risk, error) {
			var batch coredata.Risks
			if err := batch.LoadByOrganizationID(ctx, conn, scope, organization.ID, cursor, coredata.NewRiskFilter(nil)); err != nil {
				return nil, fmt.Errorf("cannot load risks: %w", err)
			}

			return batch, nil
		},
	)
	if err != nil {
		return docgen.RiskListData{}, err
	}

	if len(risks) == 0 {
		return docgen.RiskListData{
			Title:            "Risks",
			OrganizationName: organization.Name,
			CreatedAt:        time.Now(),
			TotalRisks:       0,
		}, nil
	}

	rows := make([]docgen.RiskListRow, 0, len(risks))
	for _, r := range risks {
		rows = append(rows, docgen.RiskListRow{
			Name:        r.Name,
			Description: derefStringOrNotSpecified(r.Description),
			Category:    stringOrNotSpecified(r.Category),
			Note:        stringOrNotSpecified(r.Note),
		})
	}

	return docgen.RiskListData{
		Title:            "Risks",
		OrganizationName: organization.Name,
		CreatedAt:        time.Now(),
		TotalRisks:       len(risks),
		Rows:             rows,
	}, nil
}

func formatScoreCell(value *int, label string) string {
	if value == nil {
		return label
	}

	return fmt.Sprintf("%d — %s", *value, label)
}

// riskLikelihoodScales and riskImpactScales hold the level labels for each
// scale size, mirroring helpers.riskScales in packages/helpers/src/risk.ts.
var (
	riskLikelihoodScales = map[int][]string{
		2: {"Unlikely", "Likely"},
		3: {"Unlikely", "Possible", "Likely"},
		4: {"Unlikely", "Possible", "Likely", "Almost certain"},
		5: {"Improbable", "Remote", "Occasional", "Probable", "Frequent"},
	}
	riskImpactScales = map[int][]string{
		2: {"Low", "High"},
		3: {"Low", "Medium", "High"},
		4: {"Low", "Medium", "High", "Critical"},
		5: {"Negligible", "Low", "Moderate", "Significant", "Catastrophic"},
	}
)

// riskLikelihoodDescriptions and riskImpactDescriptions only exist for the
// 5-level scale.
var (
	riskLikelihoodDescriptions = []string{
		"Highly unlikely to occur under normal circumstances.",
		"Unlikely but possible.",
		"Could occur from time to time.",
		"Likely to occur in most circumstances.",
		"Expected to occur regularly.",
	}
	riskImpactDescriptions = []string{
		"Minimal disruption; absorbed by routine operations.",
		"Limited disruption; localized impact.",
		"Notable disruption to operations or finances.",
		"Major disruption; prolonged recovery effort needed.",
		"Severe organization-wide impact threatening continuity.",
	}
)

func riskScaleLabel(scales map[int][]string, v, size int) string {
	labels, ok := scales[size]
	if !ok || v < 1 || v > len(labels) {
		return "Unknown"
	}

	return labels[v-1]
}

func riskLikelihoodLabel(v, size int) string {
	return riskScaleLabel(riskLikelihoodScales, v, size)
}

func riskImpactLabel(v, size int) string {
	return riskScaleLabel(riskImpactScales, v, size)
}

// buildRiskAnalysisScales returns the likelihood and impact levels of a
// matrix: likelihood follows the rows, impact follows the columns.
func buildRiskAnalysisScales(rows, cols int) (likelihoods, impacts []docgen.RiskAnalysisScaleLevel) {
	return buildRiskScaleLevels(riskLikelihoodScales, riskLikelihoodDescriptions, rows),
		buildRiskScaleLevels(riskImpactScales, riskImpactDescriptions, cols)
}

func buildRiskScaleLevels(scales map[int][]string, descriptions []string, size int) []docgen.RiskAnalysisScaleLevel {
	labels := scales[size]
	levels := make([]docgen.RiskAnalysisScaleLevel, 0, len(labels))

	for i, label := range labels {
		level := docgen.RiskAnalysisScaleLevel{Value: i + 1, Label: label}
		if size == 5 {
			level.Description = descriptions[i]
		}

		levels = append(levels, level)
	}

	return levels
}

func riskScoreLevelLabel(score int, levels coredata.ScoreLevels) string {
	level := levels.LevelFor(score)
	if level == "" {
		return ""
	}

	return scoreLevelName(level)
}

func formatScoreBands(levels coredata.ScoreLevels, maxScore int) string {
	if maxScore < 1 {
		maxScore = 1
	}

	parts := make([]string, 0, len(levels))
	for i, level := range levels {
		upper := maxScore
		if i+1 < len(levels) {
			upper = levels[i+1].MinScore - 1
		}

		parts = append(parts, fmt.Sprintf("%s (%s)", scoreLevelName(level.Level), formatScoreBand(level.MinScore, upper)))
	}

	return strings.Join(parts, ", ")
}

func formatScoreBand(minScore, maxScore int) string {
	return fmt.Sprintf("%d-%d", minScore, maxScore)
}

func scoreLevelName(level coredata.RiskScoreLevel) string {
	switch level {
	case coredata.RiskScoreLevelCritical:
		return "Critical"
	case coredata.RiskScoreLevelHigh:
		return "High"
	case coredata.RiskScoreLevelMedium:
		return "Medium"
	default:
		return "Low"
	}
}

func buildRiskAnalysisMatrix(
	rows, cols int,
	cells []*coredata.RiskAnalysisMatrixCell,
) docgen.RiskAnalysisMatrix {
	if rows < 1 {
		rows = 5
	}

	if cols < 1 {
		cols = 5
	}

	countsByType := map[coredata.MitigationScoreType]map[[2]int]int{
		coredata.MitigationScoreTypeInherent: {},
		coredata.MitigationScoreTypeNet:      {},
		coredata.MitigationScoreTypeResidual: {},
	}

	for _, cell := range cells {
		counts, ok := countsByType[cell.Type]
		if !ok {
			continue
		}

		if cell.Likelihood < 1 || cell.Likelihood > rows || cell.Impact < 1 || cell.Impact > cols {
			continue
		}

		counts[[2]int{cell.Likelihood, cell.Impact}] = cell.Count
	}

	return docgen.RiskAnalysisMatrix{
		Size: fmt.Sprintf("%d×%d", rows, cols),
		Charts: []docgen.RiskAnalysisMatrixChart{
			riskAnalysisMatrixChart("Initial", rows, cols, countsByType[coredata.MitigationScoreTypeInherent]),
			riskAnalysisMatrixChart("Net", rows, cols, countsByType[coredata.MitigationScoreTypeNet]),
			riskAnalysisMatrixChart("Residual", rows, cols, countsByType[coredata.MitigationScoreTypeResidual]),
		},
	}
}

func riskAnalysisMatrixChart(
	title string,
	likelihoodMax, impactMax int,
	counts map[[2]int]int,
) docgen.RiskAnalysisMatrixChart {
	var b strings.Builder
	b.WriteString("<table><tr><th></th>")

	for likelihood := 1; likelihood <= likelihoodMax; likelihood++ {
		fmt.Fprintf(&b, "<th>%d</th>", likelihood)
	}

	b.WriteString("</tr>")

	for impact := impactMax; impact >= 1; impact-- {
		fmt.Fprintf(&b, "<tr><th>%d</th>", impact)

		for likelihood := 1; likelihood <= likelihoodMax; likelihood++ {
			n := counts[[2]int{likelihood, impact}]
			if n == 0 {
				b.WriteString("<td></td>")
				continue
			}

			fmt.Fprintf(&b, "<td>%d</td>", n)
		}

		b.WriteString("</tr>")
	}

	b.WriteString("</table>\n")

	return docgen.RiskAnalysisMatrixChart{
		Title: title,
		HTML:  b.String(),
	}
}

func formatRiskTreatment(t *coredata.RiskTreatment) string {
	if t == nil {
		return "Not specified"
	}

	switch *t {
	case coredata.RiskTreatmentMitigated:
		return "Mitigated"
	case coredata.RiskTreatmentAccepted:
		return "Accepted"
	case coredata.RiskTreatmentAvoided:
		return "Avoided"
	case coredata.RiskTreatmentTransferred:
		return "Transferred"
	default:
		return stringOrNotSpecified(string(*t))
	}
}

func formatRiskTreatmentValue(t coredata.RiskTreatment) string {
	return formatRiskTreatment(&t)
}

func formatRiskAnalysisPeriod(start, end *time.Time) string {
	if start == nil && end == nil {
		return "Not specified"
	}

	return formatTimeOrNotSpecified(start) + " – " + formatTimeOrNotSpecified(end)
}

var riskAnalysisTemplate = template.Must(
	template.New("risk_analysis.md.tmpl").
		Funcs(template.FuncMap{
			"add": func(a, b int) int {
				return a + b
			},
		}).
		ParseFS(Templates, "templates/risk_analysis.md.tmpl"),
)

func BuildRiskAnalysisDocument(data docgen.RiskAnalysisData) (string, error) {
	var buf bytes.Buffer
	if err := riskAnalysisTemplate.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("cannot execute risk analysis template: %w", err)
	}

	node, err := richtext.ParseMarkdown(buf.String())
	if err != nil {
		return "", fmt.Errorf("cannot convert risk analysis markdown: %w", err)
	}

	out, err := json.Marshal(node)
	if err != nil {
		return "", fmt.Errorf("cannot marshal risk analysis prosemirror node: %w", err)
	}

	return string(out), nil
}

func (s *GeneratedDocumentService) PublishRiskAnalysis(
	ctx context.Context, scope coredata.Scoper,
	riskAnalysisID gid.GID,
	approverIDs []gid.GID,
	minor bool,
) (*coredata.Document, *coredata.DocumentVersion, error) {
	var (
		document        *coredata.Document
		documentVersion *coredata.DocumentVersion
	)

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			riskAnalysis := &coredata.RiskAnalysis{}
			if err := riskAnalysis.LoadByID(ctx, tx, scope, riskAnalysisID); err != nil {
				return fmt.Errorf("cannot load risk analysis: %w", err)
			}

			documentData, err := s.buildRiskAnalysisDocumentData(ctx, scope, tx, riskAnalysis)
			if err != nil {
				return fmt.Errorf("cannot build document data: %w", err)
			}

			prosemirrorJSON, err := BuildRiskAnalysisDocument(documentData)
			if err != nil {
				return fmt.Errorf("cannot build prosemirror document: %w", err)
			}

			now := time.Now()

			var existingDoc *coredata.Document

			if riskAnalysis.DocumentID != nil {
				doc := &coredata.Document{}

				err = doc.LoadByID(ctx, tx, scope, *riskAnalysis.DocumentID)
				if err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
					return fmt.Errorf("cannot load risk analysis document: %w", err)
				}

				if err == nil && doc.ArchivedAt == nil {
					existingDoc = doc
				} else {
					riskAnalysis.DocumentID = nil

					riskAnalysis.UpdatedAt = now
					if err := riskAnalysis.Update(ctx, tx, scope); err != nil {
						return fmt.Errorf("cannot clear document reference: %w", err)
					}
				}
			}

			if existingDoc == nil {
				documentID := gid.New(scope.GetTenantID(), coredata.DocumentEntityType)

				document = &coredata.Document{
					ID:             documentID,
					OrganizationID: riskAnalysis.OrganizationID,
					WriteMode:      coredata.DocumentWriteModeGenerated,
					Status:         coredata.DocumentStatusActive,
					CreatedAt:      now,
					UpdatedAt:      now,
				}

				if err := document.Insert(ctx, tx, scope); err != nil {
					return fmt.Errorf("cannot insert document: %w", err)
				}

				riskAnalysis.DocumentID = &documentID

				riskAnalysis.UpdatedAt = now
				if err := riskAnalysis.Update(ctx, tx, scope); err != nil {
					return fmt.Errorf("cannot update document reference: %w", err)
				}
			} else {
				document = existingDoc
			}

			documentVersionID := gid.New(scope.GetTenantID(), coredata.DocumentVersionEntityType)
			documentVersion = &coredata.DocumentVersion{
				ID:             documentVersionID,
				OrganizationID: riskAnalysis.OrganizationID,
				DocumentID:     document.ID,
				Title:          riskAnalysis.Name,
				Content:        prosemirrorJSON,
				Classification: coredata.DocumentClassificationConfidential,
				DocumentType:   coredata.DocumentTypeRegister,
				Orientation:    coredata.DocumentVersionOrientationPortrait,
				CreatedAt:      now,
				UpdatedAt:      now,
			}

			return s.publishOrRequestApproval(
				ctx,
				scope,
				tx,
				document,
				documentVersion,
				riskAnalysis.OrganizationID,
				approverIDs,
				minor,
				now,
			)
		},
	)
	if err != nil {
		return nil, nil, err
	}

	return document, documentVersion, nil
}

func (s *GeneratedDocumentService) buildRiskAnalysisDocumentData(
	ctx context.Context, scope coredata.Scoper,
	conn pg.Querier,
	riskAnalysis *coredata.RiskAnalysis,
) (docgen.RiskAnalysisData, error) {
	organization := &coredata.Organization{}
	if err := organization.LoadByID(ctx, conn, scope, riskAnalysis.OrganizationID); err != nil {
		return docgen.RiskAnalysisData{}, fmt.Errorf("cannot load organization: %w", err)
	}

	mitigations, err := page.LoadAll(
		ctx,
		page.OrderBy[coredata.MitigationOrderField]{
			Field:     coredata.MitigationOrderFieldCategory,
			Direction: page.OrderDirectionAsc,
		},
		func(ctx context.Context, cursor *page.Cursor[coredata.MitigationOrderField]) ([]*coredata.Mitigation, error) {
			var batch coredata.Mitigations
			if err := batch.LoadByRiskAnalysisID(ctx, conn, scope, riskAnalysis.ID, cursor, coredata.NewMitigationFilter(nil, nil, nil)); err != nil {
				return nil, fmt.Errorf("cannot load mitigations: %w", err)
			}

			return batch, nil
		},
	)
	if err != nil {
		return docgen.RiskAnalysisData{}, err
	}

	diagrams, err := s.buildRiskAnalysisDiagrams(ctx, scope, conn, riskAnalysis.ID)
	if err != nil {
		return docgen.RiskAnalysisData{}, err
	}

	description, err := riskAnalysisDescriptionMarkdown(riskAnalysis.Description)
	if err != nil {
		return docgen.RiskAnalysisData{}, err
	}

	var mitigationsForMatrix coredata.Mitigations

	matrixCells, err := mitigationsForMatrix.CountMatrixCellsByRiskAnalysisID(
		ctx,
		conn,
		scope,
		riskAnalysis.ID,
	)
	if err != nil {
		return docgen.RiskAnalysisData{}, fmt.Errorf("cannot load risk analysis matrix cells: %w", err)
	}

	matrix := buildRiskAnalysisMatrix(riskAnalysis.MatrixRows, riskAnalysis.MatrixCols, matrixCells)
	maxScore := riskAnalysis.MatrixRows * riskAnalysis.MatrixCols
	scoreBands := formatScoreBands(riskAnalysis.ScoreLevels, maxScore)
	likelihoods, impacts := buildRiskAnalysisScales(riskAnalysis.MatrixRows, riskAnalysis.MatrixCols)

	if len(mitigations) == 0 {
		return docgen.RiskAnalysisData{
			Title:            sanitizeTrackerCell(riskAnalysis.Name),
			OrganizationName: sanitizeTrackerCell(organization.Name),
			CreatedAt:        riskAnalysis.CreatedAt,
			Period:           sanitizeTrackerCell(formatRiskAnalysisPeriod(riskAnalysis.PeriodStart, riskAnalysis.PeriodEnd)),
			Description:      description,
			Matrix:           matrix,
			MaxScore:         maxScore,
			ScoreBands:       scoreBands,
			Likelihoods:      likelihoods,
			Impacts:          impacts,
			TotalPlans:       0,
			Diagrams:         diagrams,
		}, nil
	}

	riskIDs := make([]gid.GID, 0, len(mitigations))
	riskIDSet := make(map[gid.GID]struct{}, len(mitigations))
	ownerIDs := make([]gid.GID, 0, len(mitigations))
	ownerIDSet := make(map[gid.GID]struct{}, len(mitigations))
	planIDs := make([]gid.GID, 0, len(mitigations))

	for _, tp := range mitigations {
		planIDs = append(planIDs, tp.ID)

		if _, ok := riskIDSet[tp.RiskID]; !ok {
			riskIDs = append(riskIDs, tp.RiskID)
			riskIDSet[tp.RiskID] = struct{}{}
		}

		if _, ok := ownerIDSet[tp.OwnerID]; !ok {
			ownerIDs = append(ownerIDs, tp.OwnerID)
			ownerIDSet[tp.OwnerID] = struct{}{}
		}
	}

	riskMap := make(map[gid.GID]*coredata.Risk, len(riskIDs))

	if len(riskIDs) > 0 {
		var risks coredata.Risks
		if err := risks.LoadByIDs(ctx, conn, scope, riskIDs); err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
			return docgen.RiskAnalysisData{}, fmt.Errorf("cannot load risks: %w", err)
		}

		for _, r := range risks {
			riskMap[r.ID] = r
		}
	}

	profileMap := make(map[gid.GID]*coredata.MembershipProfile)

	if len(ownerIDs) > 0 {
		var profiles coredata.MembershipProfiles
		if err := profiles.LoadByIDs(ctx, conn, scope, ownerIDs); err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
			return docgen.RiskAnalysisData{}, fmt.Errorf("cannot load profiles: %w", err)
		}

		for _, p := range profiles {
			profileMap[p.ID] = p
		}
	}

	internalControlsByPlan, err := s.loadRiskAnalysisInternalControlsByPlan(ctx, scope, conn, planIDs)
	if err != nil {
		return docgen.RiskAnalysisData{}, err
	}

	rows := make([]docgen.RiskAnalysisRow, 0, len(mitigations))
	for _, tp := range mitigations {
		name := "Not specified"
		description := "Not specified"
		referenceID := ""

		if risk, ok := riskMap[tp.RiskID]; ok {
			name = risk.Name
			description = derefStringOrNotSpecified(risk.Description)
			referenceID = risk.ReferenceID
		}

		ownerID := tp.OwnerID
		inherentLikelihood := tp.InherentLikelihood
		inherentImpact := tp.InherentImpact
		inherentRiskScore := tp.InherentRiskScore
		residualLikelihood := tp.ResidualLikelihood
		residualImpact := tp.ResidualImpact
		residualRiskScore := tp.ResidualRiskScore

		rows = append(rows, docgen.RiskAnalysisRow{
			ReferenceID:        sanitizeTrackerCell(referenceID),
			Name:               sanitizeTrackerCell(name),
			Description:        sanitizeTrackerCell(description),
			Category:           sanitizeTrackerCell(stringOrNotSpecified(tp.Category)),
			Treatment:          sanitizeTrackerCell(formatRiskTreatmentValue(tp.Treatment)),
			Owner:              sanitizeTrackerCell(lookupProfileName(profileMap, &ownerID)),
			InherentLikelihood: sanitizeTrackerCell(formatScoreCell(&inherentLikelihood, riskLikelihoodLabel(inherentLikelihood, riskAnalysis.MatrixRows))),
			InherentImpact:     sanitizeTrackerCell(formatScoreCell(&inherentImpact, riskImpactLabel(inherentImpact, riskAnalysis.MatrixCols))),
			InherentRiskScore:  sanitizeTrackerCell(formatScoreCell(&inherentRiskScore, riskScoreLevelLabel(inherentRiskScore, riskAnalysis.ScoreLevels))),
			ResidualLikelihood: sanitizeTrackerCell(formatScoreCell(&residualLikelihood, riskLikelihoodLabel(residualLikelihood, riskAnalysis.MatrixRows))),
			ResidualImpact:     sanitizeTrackerCell(formatScoreCell(&residualImpact, riskImpactLabel(residualImpact, riskAnalysis.MatrixCols))),
			ResidualRiskScore:  sanitizeTrackerCell(formatScoreCell(&residualRiskScore, riskScoreLevelLabel(residualRiskScore, riskAnalysis.ScoreLevels))),
			InternalControls:   internalControlsByPlan[tp.ID],
		})
	}

	return docgen.RiskAnalysisData{
		Title:            sanitizeTrackerCell(riskAnalysis.Name),
		OrganizationName: sanitizeTrackerCell(organization.Name),
		CreatedAt:        riskAnalysis.CreatedAt,
		Period:           sanitizeTrackerCell(formatRiskAnalysisPeriod(riskAnalysis.PeriodStart, riskAnalysis.PeriodEnd)),
		Description:      description,
		Matrix:           matrix,
		MaxScore:         maxScore,
		ScoreBands:       scoreBands,
		Likelihoods:      likelihoods,
		Impacts:          impacts,
		TotalPlans:       len(mitigations),
		Rows:             rows,
		Diagrams:         diagrams,
	}, nil
}

func riskAnalysisDescriptionMarkdown(raw *string) (string, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return "", nil
	}

	var node prosemirror.Node
	if err := json.Unmarshal([]byte(*raw), &node); err != nil {
		return "", fmt.Errorf("cannot parse risk analysis description: %w", err)
	}

	markdown, err := richtext.DocumentMarkdown.Render(node)
	if err != nil {
		return "", fmt.Errorf("cannot render risk analysis description: %w", err)
	}

	return strings.TrimSpace(markdown), nil
}

func (s *GeneratedDocumentService) loadRiskAnalysisInternalControlsByPlan(
	ctx context.Context,
	scope coredata.Scoper,
	conn pg.Querier,
	planIDs []gid.GID,
) (map[gid.GID][]docgen.RiskAnalysisInternalControl, error) {
	var mappings coredata.MitigationInternalControls
	if err := mappings.LoadByMitigationIDs(ctx, conn, scope, planIDs); err != nil {
		return nil, fmt.Errorf("cannot load mitigation internalControls: %w", err)
	}

	internalControlIDs := make([]gid.GID, 0, len(mappings))
	internalControlIDSet := make(map[gid.GID]struct{}, len(mappings))

	for _, mapping := range mappings {
		if _, ok := internalControlIDSet[mapping.InternalControlID]; !ok {
			internalControlIDs = append(internalControlIDs, mapping.InternalControlID)
			internalControlIDSet[mapping.InternalControlID] = struct{}{}
		}
	}

	internalControlMap := make(map[gid.GID]*coredata.InternalControl, len(internalControlIDs))

	if len(internalControlIDs) > 0 {
		var internalControls coredata.InternalControls
		if err := internalControls.LoadByIDs(ctx, conn, scope, internalControlIDs); err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
			return nil, fmt.Errorf("cannot load internalControls: %w", err)
		}

		for _, internalControl := range internalControls {
			internalControlMap[internalControl.ID] = internalControl
		}
	}

	internalControlsByPlan := make(map[gid.GID][]docgen.RiskAnalysisInternalControl, len(planIDs))

	for _, mapping := range mappings {
		internalControl, ok := internalControlMap[mapping.InternalControlID]
		if !ok {
			continue
		}

		internalControlsByPlan[mapping.MitigationID] = append(
			internalControlsByPlan[mapping.MitigationID],
			docgen.RiskAnalysisInternalControl{
				Name:  sanitizeTrackerCell(internalControl.Name),
				State: sanitizeTrackerCell(formatInternalControlState(internalControl.State)),
			},
		)
	}

	for _, internalControls := range internalControlsByPlan {
		slices.SortFunc(internalControls, func(a, b docgen.RiskAnalysisInternalControl) int {
			if cmp := strings.Compare(a.Name, b.Name); cmp != 0 {
				return cmp
			}

			return strings.Compare(a.State, b.State)
		})
	}

	return internalControlsByPlan, nil
}

func (s *GeneratedDocumentService) buildRiskAnalysisDiagrams(
	ctx context.Context,
	scope coredata.Scoper,
	conn pg.Querier,
	riskAnalysisID gid.GID,
) ([]docgen.RiskAnalysisDiagram, error) {
	diagrams, err := page.LoadAll(
		ctx,
		page.OrderBy[coredata.RiskAnalysisDiagramOrderField]{
			Field:     coredata.RiskAnalysisDiagramOrderFieldCreatedAt,
			Direction: page.OrderDirectionAsc,
		},
		func(ctx context.Context, cursor *page.Cursor[coredata.RiskAnalysisDiagramOrderField]) ([]*coredata.RiskAnalysisDiagram, error) {
			var batch coredata.RiskAnalysisDiagrams
			if err := batch.LoadByRiskAnalysisID(ctx, conn, scope, riskAnalysisID, cursor); err != nil {
				return nil, fmt.Errorf("cannot load diagrams: %w", err)
			}

			return batch, nil
		},
	)
	if err != nil {
		return nil, err
	}

	rows := make([]docgen.RiskAnalysisDiagram, 0, len(diagrams))
	for _, diagram := range diagrams {
		mermaid, err := s.buildRiskAnalysisDiagramMermaid(ctx, scope, conn, diagram.ID)
		if err != nil {
			return nil, err
		}

		scenarios, err := s.buildRiskAnalysisDiagramScenarios(ctx, scope, conn, diagram.ID)
		if err != nil {
			return nil, err
		}

		rows = append(rows, docgen.RiskAnalysisDiagram{
			Name:      sanitizeTrackerCell(diagram.Name),
			Mermaid:   mermaid,
			Scenarios: scenarios,
		})
	}

	return rows, nil
}

func (s *GeneratedDocumentService) buildRiskAnalysisDiagramMermaid(
	ctx context.Context,
	scope coredata.Scoper,
	conn pg.Querier,
	diagramID gid.GID,
) (string, error) {
	nodes, err := page.LoadAll(
		ctx,
		page.OrderBy[coredata.RiskAnalysisNodeOrderField]{
			Field:     coredata.RiskAnalysisNodeOrderFieldCreatedAt,
			Direction: page.OrderDirectionAsc,
		},
		func(ctx context.Context, cursor *page.Cursor[coredata.RiskAnalysisNodeOrderField]) ([]*coredata.RiskAnalysisNode, error) {
			var batch coredata.RiskAnalysisNodes
			if err := batch.LoadByRiskAnalysisDiagramID(ctx, conn, scope, diagramID, cursor); err != nil {
				return nil, fmt.Errorf("cannot load diagram nodes: %w", err)
			}

			return batch, nil
		},
	)
	if err != nil {
		return "", err
	}

	boundaries, err := page.LoadAll(
		ctx,
		page.OrderBy[coredata.RiskAnalysisBoundaryOrderField]{
			Field:     coredata.RiskAnalysisBoundaryOrderFieldCreatedAt,
			Direction: page.OrderDirectionAsc,
		},
		func(ctx context.Context, cursor *page.Cursor[coredata.RiskAnalysisBoundaryOrderField]) ([]*coredata.RiskAnalysisBoundary, error) {
			var batch coredata.RiskAnalysisBoundaries
			if err := batch.LoadByRiskAnalysisDiagramID(ctx, conn, scope, diagramID, cursor); err != nil {
				return nil, fmt.Errorf("cannot load diagram boundaries: %w", err)
			}

			return batch, nil
		},
	)
	if err != nil {
		return "", err
	}

	processes, err := page.LoadAll(
		ctx,
		page.OrderBy[coredata.RiskAnalysisProcessOrderField]{
			Field:     coredata.RiskAnalysisProcessOrderFieldCreatedAt,
			Direction: page.OrderDirectionAsc,
		},
		func(ctx context.Context, cursor *page.Cursor[coredata.RiskAnalysisProcessOrderField]) ([]*coredata.RiskAnalysisProcess, error) {
			var batch coredata.RiskAnalysisProcesses
			if err := batch.LoadByRiskAnalysisDiagramID(ctx, conn, scope, diagramID, cursor); err != nil {
				return nil, fmt.Errorf("cannot load diagram processes: %w", err)
			}

			return batch, nil
		},
	)
	if err != nil {
		return "", err
	}

	threats, err := page.LoadAll(
		ctx,
		page.OrderBy[coredata.RiskAnalysisThreatOrderField]{
			Field:     coredata.RiskAnalysisThreatOrderFieldCreatedAt,
			Direction: page.OrderDirectionAsc,
		},
		func(ctx context.Context, cursor *page.Cursor[coredata.RiskAnalysisThreatOrderField]) ([]*coredata.RiskAnalysisThreat, error) {
			var batch coredata.RiskAnalysisThreats
			if err := batch.LoadByRiskAnalysisDiagramID(ctx, conn, scope, diagramID, cursor); err != nil {
				return nil, fmt.Errorf("cannot load diagram threats: %w", err)
			}

			return batch, nil
		},
	)
	if err != nil {
		return "", err
	}

	return riskmanagement.DiagramMermaidChart(nodes, boundaries, processes, threats), nil
}

func (s *GeneratedDocumentService) buildRiskAnalysisDiagramScenarios(
	ctx context.Context,
	scope coredata.Scoper,
	conn pg.Querier,
	diagramID gid.GID,
) ([]docgen.RiskAnalysisScenario, error) {
	scenarios, err := page.LoadAll(
		ctx,
		page.OrderBy[coredata.RiskAnalysisScenarioOrderField]{
			Field:     coredata.RiskAnalysisScenarioOrderFieldCreatedAt,
			Direction: page.OrderDirectionAsc,
		},
		func(ctx context.Context, cursor *page.Cursor[coredata.RiskAnalysisScenarioOrderField]) ([]*coredata.RiskAnalysisScenario, error) {
			var batch coredata.RiskAnalysisScenarios
			if err := batch.LoadByRiskAnalysisDiagramID(ctx, conn, scope, diagramID, cursor); err != nil {
				return nil, fmt.Errorf("cannot load diagram scenarios: %w", err)
			}

			return batch, nil
		},
	)
	if err != nil {
		return nil, err
	}

	if len(scenarios) == 0 {
		return nil, nil
	}

	scenarioIDs := make([]gid.GID, 0, len(scenarios))
	for _, scenario := range scenarios {
		scenarioIDs = append(scenarioIDs, scenario.ID)
	}

	var riskLinks coredata.RiskAnalysisScenarioRisks
	if err := riskLinks.LoadByScenarioIDs(ctx, conn, scope, scenarioIDs); err != nil {
		return nil, fmt.Errorf("cannot load scenario risks: %w", err)
	}

	var threatLinks coredata.RiskAnalysisScenarioThreats
	if err := threatLinks.LoadByScenarioIDs(ctx, conn, scope, scenarioIDs); err != nil {
		return nil, fmt.Errorf("cannot load scenario threats: %w", err)
	}

	riskIDs := make([]gid.GID, 0, len(riskLinks))
	riskIDSet := make(map[gid.GID]struct{}, len(riskLinks))

	for _, link := range riskLinks {
		if _, ok := riskIDSet[link.RiskID]; !ok {
			riskIDs = append(riskIDs, link.RiskID)
			riskIDSet[link.RiskID] = struct{}{}
		}
	}

	riskMap := make(map[gid.GID]*coredata.Risk, len(riskIDs))

	if len(riskIDs) > 0 {
		var risks coredata.Risks
		if err := risks.LoadByIDs(ctx, conn, scope, riskIDs); err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
			return nil, fmt.Errorf("cannot load risks: %w", err)
		}

		for _, risk := range risks {
			riskMap[risk.ID] = risk
		}
	}

	threats, err := page.LoadAll(
		ctx,
		page.OrderBy[coredata.RiskAnalysisThreatOrderField]{
			Field:     coredata.RiskAnalysisThreatOrderFieldCreatedAt,
			Direction: page.OrderDirectionAsc,
		},
		func(ctx context.Context, cursor *page.Cursor[coredata.RiskAnalysisThreatOrderField]) ([]*coredata.RiskAnalysisThreat, error) {
			var batch coredata.RiskAnalysisThreats
			if err := batch.LoadByRiskAnalysisDiagramID(ctx, conn, scope, diagramID, cursor); err != nil {
				return nil, fmt.Errorf("cannot load diagram threats: %w", err)
			}

			return batch, nil
		},
	)
	if err != nil {
		return nil, err
	}

	threatMap := make(map[gid.GID]*coredata.RiskAnalysisThreat, len(threats))
	for _, threat := range threats {
		threatMap[threat.ID] = threat
	}

	risksByScenario := make(map[gid.GID][]string, len(scenarios))

	for _, link := range riskLinks {
		risk, ok := riskMap[link.RiskID]
		if !ok {
			continue
		}

		risksByScenario[link.RiskAnalysisScenarioID] = append(
			risksByScenario[link.RiskAnalysisScenarioID],
			sanitizeTrackerCell(risk.Name),
		)
	}

	threatsByScenario := make(map[gid.GID][]string, len(scenarios))

	for _, link := range threatLinks {
		threat, ok := threatMap[link.RiskAnalysisThreatID]
		if !ok {
			continue
		}

		label := sanitizeTrackerCell(threat.Name)
		if category := sanitizeTrackerCell(threat.Category); category != "" {
			label = label + " (" + category + ")"
		}

		threatsByScenario[link.RiskAnalysisScenarioID] = append(
			threatsByScenario[link.RiskAnalysisScenarioID],
			label,
		)
	}

	rows := make([]docgen.RiskAnalysisScenario, 0, len(scenarios))
	for _, scenario := range scenarios {
		riskNames := risksByScenario[scenario.ID]
		threatNames := threatsByScenario[scenario.ID]

		slices.Sort(riskNames)

		slices.Sort(threatNames)

		description := ""
		if scenario.Description != nil {
			description = sanitizeTrackerCell(*scenario.Description)
		}

		rows = append(rows, docgen.RiskAnalysisScenario{
			Name:        sanitizeTrackerCell(scenario.Name),
			Description: description,
			Risks:       riskNames,
			Threats:     threatNames,
		})
	}

	return rows, nil
}

func formatInternalControlState(state coredata.InternalControlState) string {
	switch state {
	case coredata.InternalControlStateNotStarted:
		return "Not started"
	case coredata.InternalControlStateInProgress:
		return "In progress"
	case coredata.InternalControlStateNotApplicable:
		return "Not applicable"
	case coredata.InternalControlStateImplemented:
		return "Implemented"
	case coredata.InternalControlStateUnknown:
		return "Unknown"
	case coredata.InternalControlStateNotImplemented:
		return "Not implemented"
	default:
		return stringOrNotSpecified(string(state))
	}
}

// publishOrRequestApproval finalises a freshly built generated document
// version. The version's Major, Minor, Status and PublishedAt fields are
// computed here based on the document's current published state, the minor
// flag, and whether approvers were provided. When minor is true the version
// is always published as a minor version and approvers are ignored. When
// minor is false a non-empty approverIDs triggers an approval request at
// (currentMajor+1).0; otherwise the version is published at (currentMajor+1).0.
func (s *GeneratedDocumentService) publishOrRequestApproval(
	ctx context.Context,
	scope coredata.Scoper,
	tx pg.Tx,
	document *coredata.Document,
	version *coredata.DocumentVersion,
	organizationID gid.GID,
	approverIDs []gid.GID,
	minor bool,
	now time.Time,
) error {
	isFirstVersion, err := s.writeGeneratedLiveDocument(ctx, scope, tx, document, version, now)
	if err != nil {
		return err
	}

	if minor {
		approverIDs = nil
	}

	status := coredata.DocumentVersionStatusPublished
	if len(approverIDs) > 0 {
		status = coredata.DocumentVersionStatusPendingApproval
	}

	snapshot, err := s.svc.documents.InsertSnapshot(ctx, scope, tx, document, minor, status, nil)
	if err != nil {
		if errors.Is(err, coredata.ErrResourceAlreadyExists) {
			return fmt.Errorf("a version is pending approval, approve or reject it before publishing a new one: %w", err)
		}

		return err
	}

	*version = *snapshot

	if len(approverIDs) > 0 {
		profiles := &coredata.MembershipProfiles{}
		if err := profiles.LoadByIDs(ctx, tx, scope, approverIDs); err != nil {
			return fmt.Errorf("cannot load approver profiles: %w", err)
		}

		defaultApprovers := &coredata.DocumentDefaultApprovers{}
		if err := defaultApprovers.MergeByDocumentID(ctx, tx, scope, document.ID, organizationID, approverIDs); err != nil {
			return fmt.Errorf("cannot save default approvers: %w", err)
		}

		quorum, err := s.svc.documents.Approvals.RequestApproval(ctx, scope, tx, document, version, approverIDs, nil)
		if err != nil {
			return fmt.Errorf("cannot request approval: %w", err)
		}

		if isFirstVersion {
			if err := s.svc.documents.EmitDocumentEvent(ctx, scope, tx, document.ID, coredata.WebhookEventTypeDocumentCreated, nil, nil, nil, nil); err != nil {
				return fmt.Errorf("cannot emit document created webhook: %w", err)
			}
		}

		if err := s.svc.documents.EmitDocumentEvent(
			ctx,
			scope,
			tx,
			version.DocumentID,
			coredata.WebhookEventTypeDocumentVersionApprovalQuorumRequested,
			version,
			nil,
			&quorum.ID,
			nil,
		); err != nil {
			return fmt.Errorf("cannot emit approval quorum requested webhook: %w", err)
		}

		return nil
	}

	if !minor {
		if err := s.svc.documents.CancelPreviousMajorSignatureRequestsInTx(ctx, scope, tx, document.ID, version.Major); err != nil {
			return fmt.Errorf("cannot cancel signature requests from previous major versions: %w", err)
		}
	}

	if isFirstVersion {
		if err := s.svc.documents.EmitDocumentEvent(ctx, scope, tx, document.ID, coredata.WebhookEventTypeDocumentCreated, nil, nil, nil, nil); err != nil {
			return fmt.Errorf("cannot emit document created webhook: %w", err)
		}
	}

	if err := s.svc.documents.EmitDocumentEvent(
		ctx,
		scope,
		tx,
		version.DocumentID,
		coredata.WebhookEventTypeDocumentVersionPublished,
		version,
		nil,
		nil,
		nil,
	); err != nil {
		return fmt.Errorf("cannot emit document version published webhook: %w", err)
	}

	return nil
}

// saveGeneratedDraft writes a freshly built generated document to the live
// document without publishing a version. The document stays unpublished, or
// keeps its last published version, until someone publishes it. Later saves
// also take the generated title.
func (s *GeneratedDocumentService) saveGeneratedDraft(
	ctx context.Context,
	scope coredata.Scoper,
	tx pg.Tx,
	document *coredata.Document,
	version *coredata.DocumentVersion,
	now time.Time,
) error {
	previousDocument := *document
	if document.Title != "" {
		document.Title = version.Title
	}

	isFirstVersion, err := s.writeGeneratedLiveDocument(ctx, scope, tx, document, version, now)
	if err != nil {
		return err
	}

	if isFirstVersion {
		if err := s.svc.documents.EmitDocumentEvent(ctx, scope, tx, document.ID, coredata.WebhookEventTypeDocumentCreated, nil, nil, nil, nil); err != nil {
			return fmt.Errorf("cannot emit document created webhook: %w", err)
		}

		return nil
	}

	if err := s.svc.documents.EmitDocumentEvent(
		ctx,
		scope,
		tx,
		document.ID,
		coredata.WebhookEventTypeDocumentUpdated,
		nil,
		nil,
		nil,
		webhooktypes.NewDocument(&previousDocument),
	); err != nil {
		return fmt.Errorf("cannot emit document updated webhook: %w", err)
	}

	return nil
}

// writeGeneratedLiveDocument copies a generated version onto the live
// document and its collaboration content. It reports whether this is the
// document's first write.
func (s *GeneratedDocumentService) writeGeneratedLiveDocument(
	ctx context.Context,
	scope coredata.Scoper,
	tx pg.Tx,
	document *coredata.Document,
	version *coredata.DocumentVersion,
	now time.Time,
) (bool, error) {
	if err := s.svc.documents.EnsureNoPendingApproval(ctx, scope, tx, document.ID); err != nil {
		return false, err
	}

	content, err := richtext.DocumentSchema.Sanitize(version.Content)
	if err != nil {
		return false, fmt.Errorf("cannot sanitize generated document content: %w", err)
	}

	isFirstVersion := document.Title == ""
	if isFirstVersion {
		document.Title = version.Title
		document.Classification = version.Classification

		document.DocumentType = version.DocumentType
		if version.Orientation != "" {
			document.Orientation = version.Orientation
		}
	}

	document.Content = content
	document.UpdatedAt = now

	if err := s.svc.documents.Collaboration().PutContent(
		ctx,
		tx,
		scope,
		document.ID,
		content,
	); err != nil {
		return false, fmt.Errorf("cannot store generated document content: %w", err)
	}

	if err := document.Update(ctx, tx, scope); err != nil {
		return false, fmt.Errorf("cannot update live document: %w", err)
	}

	if err := coredata.UpsertSearchResource(
		ctx,
		tx,
		document.ID,
		document.OrganizationID,
		document.Title,
		document.SearchText(),
	); err != nil {
		return false, fmt.Errorf("cannot sync search: %w", err)
	}

	if err := document.UpdateContent(ctx, tx, scope); err != nil {
		return false, fmt.Errorf("cannot update live document content: %w", err)
	}

	return isFirstVersion, nil
}
