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
	DocumentSigningConfigOrderBy OrderBy[coredata.DocumentSigningConfigOrderField]

	DocumentSigningConfigConnection struct {
		TotalCount int
		Edges      []*DocumentSigningConfigEdge
		PageInfo   PageInfo

		Resolver any
		ParentID gid.GID
	}

	ClickwrapAcceptanceConnection struct {
		TotalCount *int
		Edges      []*ClickwrapAcceptanceEdge
		PageInfo   *PageInfo
	}

	ClickwrapSubjectConnection struct {
		TotalCount *int
		Edges      []*ClickwrapSubjectEdge
		PageInfo   *PageInfo
	}
)

func NewDocumentSigningConfig(c *coredata.DocumentSigningConfig) *DocumentSigningConfig {
	origins := c.AllowedOrigins
	if origins == nil {
		origins = []string{}
	}

	return &DocumentSigningConfig{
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

func NewDocumentSigningConfigEdge(
	c *coredata.DocumentSigningConfig,
	orderField coredata.DocumentSigningConfigOrderField,
) *DocumentSigningConfigEdge {
	return &DocumentSigningConfigEdge{
		Cursor: c.CursorKey(orderField),
		Node:   NewDocumentSigningConfig(c),
	}
}

func NewDocumentSigningConfigConnection(
	p *page.Page[*coredata.DocumentSigningConfig, coredata.DocumentSigningConfigOrderField],
	parentType any,
	parentID gid.GID,
) *DocumentSigningConfigConnection {
	edges := make([]*DocumentSigningConfigEdge, len(p.Data))
	for i, cfg := range p.Data {
		edges[i] = NewDocumentSigningConfigEdge(cfg, p.Cursor.OrderBy.Field)
	}

	return &DocumentSigningConfigConnection{
		Edges:    edges,
		PageInfo: *NewPageInfo(p),

		Resolver: parentType,
		ParentID: parentID,
	}
}

func NewClickwrapAcceptance(a *coredata.ClickwrapAcceptance) *ClickwrapAcceptance {
	return &ClickwrapAcceptance{
		ID: a.ID,
		SigningConfig: &DocumentSigningConfig{
			ID: a.SigningConfigID,
		},
		DocumentVersion: &DocumentVersion{
			ID: a.DocumentVersionID,
		},
		Subject: &ClickwrapSubject{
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

func NewClickwrapAcceptanceEdge(
	a *coredata.ClickwrapAcceptance,
	orderBy coredata.ClickwrapAcceptanceOrderField,
) *ClickwrapAcceptanceEdge {
	return &ClickwrapAcceptanceEdge{
		Cursor: a.CursorKey(orderBy),
		Node:   NewClickwrapAcceptance(a),
	}
}

func NewClickwrapAcceptanceConnection(
	p *page.Page[*coredata.ClickwrapAcceptance, coredata.ClickwrapAcceptanceOrderField],
) *ClickwrapAcceptanceConnection {
	edges := make([]*ClickwrapAcceptanceEdge, len(p.Data))
	for i, a := range p.Data {
		edges[i] = NewClickwrapAcceptanceEdge(a, p.Cursor.OrderBy.Field)
	}

	return &ClickwrapAcceptanceConnection{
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

func NewClickwrapSubject(s *coredata.ClickwrapSubject) *ClickwrapSubject {
	return &ClickwrapSubject{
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

func NewClickwrapSubjectEdge(
	s *coredata.ClickwrapSubject,
	orderBy coredata.ClickwrapSubjectOrderField,
) *ClickwrapSubjectEdge {
	return &ClickwrapSubjectEdge{
		Cursor: s.CursorKey(orderBy),
		Node:   NewClickwrapSubject(s),
	}
}

func NewClickwrapSubjectConnection(
	p *page.Page[*coredata.ClickwrapSubject, coredata.ClickwrapSubjectOrderField],
) *ClickwrapSubjectConnection {
	edges := make([]*ClickwrapSubjectEdge, len(p.Data))
	for i, s := range p.Data {
		edges[i] = NewClickwrapSubjectEdge(s, p.Cursor.OrderBy.Field)
	}

	return &ClickwrapSubjectConnection{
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
