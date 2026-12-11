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
	DocumentVersionApprovalQuorumOrderBy = OrderBy[coredata.DocumentVersionApprovalQuorumOrderField]

	DocumentVersionApprovalQuorumConnection struct {
		TotalCount int
		Edges      []*DocumentVersionApprovalQuorumEdge
		PageInfo   PageInfo

		Resolver any
		ParentID gid.GID
	}
)

func NewDocumentVersionApprovalQuorumConnection(
	p *page.Page[*coredata.DocumentVersionApprovalQuorum, coredata.DocumentVersionApprovalQuorumOrderField],
	parentType any,
	parentID gid.GID,
) *DocumentVersionApprovalQuorumConnection {
	edges := make([]*DocumentVersionApprovalQuorumEdge, len(p.Data))
	for i, quorum := range p.Data {
		edges[i] = NewDocumentVersionApprovalQuorumEdge(quorum, page.KeyFor(p.Cursor, quorum))
	}

	return &DocumentVersionApprovalQuorumConnection{
		Edges:    edges,
		PageInfo: *NewPageInfo(p),

		Resolver: parentType,
		ParentID: parentID,
	}
}

func NewDocumentVersionApprovalQuorumEdge(
	quorum *coredata.DocumentVersionApprovalQuorum,
	cursor page.CursorKey,
) *DocumentVersionApprovalQuorumEdge {
	return &DocumentVersionApprovalQuorumEdge{
		Cursor: cursor,
		Node:   NewDocumentVersionApprovalQuorum(quorum),
	}
}

func NewDocumentVersionApprovalQuorum(quorum *coredata.DocumentVersionApprovalQuorum) *DocumentVersionApprovalQuorum {
	return &DocumentVersionApprovalQuorum{
		ID: quorum.ID,
		DocumentVersion: &DocumentVersion{
			ID: quorum.VersionID,
		},
		Status:    quorum.Status,
		CreatedAt: quorum.CreatedAt,
		UpdatedAt: quorum.UpdatedAt,
	}
}
