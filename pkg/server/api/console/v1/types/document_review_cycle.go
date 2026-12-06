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
	DocumentReviewOrderBy OrderBy[coredata.DocumentReviewOrderField]

	DocumentReviewConnection struct {
		TotalCount int
		Edges      []*DocumentReviewEdge
		PageInfo   PageInfo

		Resolver any
		ParentID gid.GID
	}
)

func NewDocumentReviewConnection(
	p *page.Page[*coredata.DocumentReview, coredata.DocumentReviewOrderField],
	parentType any,
	parentID gid.GID,
) *DocumentReviewConnection {
	edges := make([]*DocumentReviewEdge, len(p.Data))
	for i := range edges {
		edges[i] = NewDocumentReviewEdge(p.Data[i], p.Cursor.OrderBy.Field)
	}

	return &DocumentReviewConnection{
		Edges:    edges,
		PageInfo: *NewPageInfo(p),
		Resolver: parentType,
		ParentID: parentID,
	}
}

func NewDocumentReviewEdge(
	review *coredata.DocumentReview,
	orderBy coredata.DocumentReviewOrderField,
) *DocumentReviewEdge {
	return &DocumentReviewEdge{
		Cursor: review.CursorKey(orderBy),
		Node:   NewDocumentReview(review),
	}
}

func NewDocumentReview(review *coredata.DocumentReview) *DocumentReview {
	node := &DocumentReview{
		ID:             review.ID,
		Document:       &Document{ID: review.DocumentID},
		Outcome:        review.Outcome,
		Comment:        review.Comment,
		ReviewedAt:     review.ReviewedAt,
		NextReviewDate: review.NextReviewDate,
		CreatedAt:      review.CreatedAt,
		UpdatedAt:      review.UpdatedAt,
	}

	if review.DocumentVersionID != nil {
		node.DocumentVersion = &DocumentVersion{ID: *review.DocumentVersionID}
	}

	if review.ReviewerProfileID != nil {
		node.Reviewer = &Profile{ID: *review.ReviewerProfileID}
	}

	return node
}
