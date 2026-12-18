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

package types

import (
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
)

type (
	AgreementOrderBy OrderBy[coredata.AgreementOrderField]

	AgreementConnection struct {
		TotalCount int
		Edges      []*AgreementEdge
		PageInfo   PageInfo

		Resolver any
		ParentID gid.GID
	}

	AgreementAcceptanceConnection struct {
		TotalCount *int
		Edges      []*AgreementAcceptanceEdge
		PageInfo   *PageInfo
	}

	AgreementSubjectConnection struct {
		TotalCount *int
		Edges      []*AgreementSubjectEdge
		PageInfo   *PageInfo
	}
)

func NewAgreement(c *coredata.Agreement) *Agreement {
	origins := c.AllowedOrigins
	if origins == nil {
		origins = []string{}
	}

	return &Agreement{
		ID:   c.ID,
		Name: c.Name,
		Document: &Document{
			ID: c.DocumentID,
		},
		PublishableKey:     c.PublishableKey,
		State:              c.State,
		Kind:               c.Kind,
		ReacceptancePolicy: c.ReacceptancePolicy,
		AllowedOrigins:     origins,
		CreatedAt:          c.CreatedAt,
		UpdatedAt:          c.UpdatedAt,
	}
}

func NewAgreementEdge(
	c *coredata.Agreement,
	orderField coredata.AgreementOrderField,
) *AgreementEdge {
	return &AgreementEdge{
		Cursor: c.CursorKey(orderField),
		Node:   NewAgreement(c),
	}
}

func NewAgreementConnection(
	p *page.Page[*coredata.Agreement, coredata.AgreementOrderField],
	parentType any,
	parentID gid.GID,
) *AgreementConnection {
	edges := make([]*AgreementEdge, len(p.Data))
	for i, cfg := range p.Data {
		edges[i] = NewAgreementEdge(cfg, p.Cursor.OrderBy.Field)
	}

	return &AgreementConnection{
		Edges:    edges,
		PageInfo: *NewPageInfo(p),

		Resolver: parentType,
		ParentID: parentID,
	}
}

func NewAgreementAcceptance(a *coredata.AgreementAcceptance) *AgreementAcceptance {
	return &AgreementAcceptance{
		ID: a.ID,
		Agreement: &Agreement{
			ID: a.AgreementID,
		},
		DocumentVersion: &DocumentVersion{
			ID: a.DocumentVersionID,
		},
		Subject: &AgreementSubject{
			ID: a.SubjectID,
		},
		AcceptedEmail:    a.AcceptedEmail,
		AcceptedFullName: a.AcceptedFullName,
		ConsentText:      a.ConsentText,
		ContentSha256:    a.ContentSha256,
		IPAddress:        a.IPAddress,
		Sealed:           a.SealedAt != nil,
		RevokedAt:        a.RevokedAt,
		AcceptedAt:       a.AcceptedAt,
		CreatedAt:        a.CreatedAt,
		UpdatedAt:        a.UpdatedAt,
	}
}

func NewAgreementAcceptanceEdge(
	a *coredata.AgreementAcceptance,
	orderBy coredata.AgreementAcceptanceOrderField,
) *AgreementAcceptanceEdge {
	return &AgreementAcceptanceEdge{
		Cursor: a.CursorKey(orderBy),
		Node:   NewAgreementAcceptance(a),
	}
}

func NewAgreementAcceptanceConnection(
	p *page.Page[*coredata.AgreementAcceptance, coredata.AgreementAcceptanceOrderField],
) *AgreementAcceptanceConnection {
	edges := make([]*AgreementAcceptanceEdge, len(p.Data))
	for i, a := range p.Data {
		edges[i] = NewAgreementAcceptanceEdge(a, p.Cursor.OrderBy.Field)
	}

	return &AgreementAcceptanceConnection{
		Edges:    edges,
		PageInfo: NewPageInfo(p),
	}
}

func NewOrganizationSigningSecret(s *coredata.OrganizationSigningSecret) *OrganizationSigningSecret {
	return &OrganizationSigningSecret{
		ID:        s.ID,
		CreatedAt: s.CreatedAt,
		UpdatedAt: s.UpdatedAt,
	}
}

func NewAgreementSubject(s *coredata.AgreementSubject) *AgreementSubject {
	return &AgreementSubject{
		ID: s.ID,
		Organization: &Organization{
			ID: s.OrganizationID,
		},
		ExternalUserID:    s.ExternalUserID,
		Email:             s.Email,
		FullName:          s.FullName,
		ExternalAccountID: s.ExternalAccountID,
		CreatedAt:         s.CreatedAt,
		UpdatedAt:         s.UpdatedAt,
	}
}

func NewAgreementSubjectEdge(
	s *coredata.AgreementSubject,
	orderBy coredata.AgreementSubjectOrderField,
) *AgreementSubjectEdge {
	return &AgreementSubjectEdge{
		Cursor: s.CursorKey(orderBy),
		Node:   NewAgreementSubject(s),
	}
}

func NewAgreementSubjectConnection(
	p *page.Page[*coredata.AgreementSubject, coredata.AgreementSubjectOrderField],
) *AgreementSubjectConnection {
	edges := make([]*AgreementSubjectEdge, len(p.Data))
	for i, s := range p.Data {
		edges[i] = NewAgreementSubjectEdge(s, p.Cursor.OrderBy.Field)
	}

	return &AgreementSubjectConnection{
		Edges:    edges,
		PageInfo: NewPageInfo(p),
	}
}

func NewDataPlaneRequestLogEntry(l *coredata.DataPlaneRequestLog) *DataPlaneRequestLogEntry {
	return &DataPlaneRequestLogEntry{
		ID:          l.ID,
		RequestPath: l.RequestPath,
		Method:      l.Method,
		StatusCode:  l.StatusCode,
		ErrorCode:   l.ErrorCode,
		RequestID:   l.RequestID,
		OccurredAt:  l.OccurredAt,
	}
}
