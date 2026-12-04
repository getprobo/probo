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
	"context"
	"errors"
	"fmt"
	"time"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/collaboration"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
	"go.probo.inc/probo/pkg/timespan"
	"go.probo.inc/probo/pkg/validator"
)

const (
	documentReviewCommentMaxLength = 5000
	documentReviewFrequencyMin     = 24 * time.Hour
	documentReviewFrequencyMax     = 5 * 365 * 24 * time.Hour
)

var ErrDocumentNotPublished = errors.New("document has no published version to review")

type (
	MarkDocumentReviewedRequest struct {
		DocumentID     gid.GID
		IdentityID     gid.GID
		Outcome        coredata.DocumentReviewOutcome
		Comment        *string
		NextReviewDate *time.Time
	}
)

func (req *MarkDocumentReviewedRequest) Validate() error {
	v := validator.New()

	v.Check(req.DocumentID, "document_id", validator.Required(), validator.GID(coredata.DocumentEntityType))
	v.Check(req.IdentityID, "identity_id", validator.Required(), validator.GID(coredata.IdentityEntityType))
	v.Check(
		req.Outcome,
		"outcome",
		validator.Required(),
		validator.OneOfSlice(
			[]coredata.DocumentReviewOutcome{
				coredata.DocumentReviewOutcomeNoChanges,
				coredata.DocumentReviewOutcomeChangesNeeded,
			},
		),
	)
	v.Check(req.Comment, "comment", validator.SafeText(documentReviewCommentMaxLength))

	return v.Error()
}

// reviewDate truncates a time to its UTC calendar date, the date a review
// is due.
func reviewDate(t time.Time) time.Time {
	t = t.UTC()

	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// nextReviewDate returns the date the next review is due after a review at
// reviewedAt, or nil when the document has no review frequency.
func nextReviewDate(frequency *timespan.TimeSpan, reviewedAt time.Time) *time.Time {
	if frequency == nil {
		return nil
	}

	next := reviewDate(frequency.AddTo(reviewedAt))

	return &next
}

// MarkReviewed records that the reviewer confirmed the current published
// version of the document. No version is created and approvals and
// signatures stay as they are. Without an explicit date, a review with no
// changes moves the next review date by the review frequency; a review that
// asks for changes leaves the date as it is, so the document stays due until
// a new version is published.
func (s *DocumentService) MarkReviewed(
	ctx context.Context,
	scope coredata.Scoper,
	req MarkDocumentReviewedRequest,
) (*coredata.DocumentReview, *coredata.Document, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, err
	}

	var (
		review   *coredata.DocumentReview
		document = &coredata.Document{}
		now      = time.Now()
	)

	err := s.svc.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := document.LoadByID(ctx, tx, scope, req.DocumentID); err != nil {
				return fmt.Errorf("cannot load document: %w", err)
			}

			if document.ArchivedAt != nil {
				return &collaboration.ErrDocumentArchived{}
			}

			version := &coredata.DocumentVersion{}
			if err := version.LoadLatestPublishedVersion(ctx, tx, scope, document.ID); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return ErrDocumentNotPublished
				}

				return fmt.Errorf("cannot load published version: %w", err)
			}

			profile, err := s.reviewProfile(ctx, tx, scope, document.OrganizationID, req.IdentityID)
			if err != nil {
				return err
			}

			next := document.NextReviewDate
			switch {
			case req.NextReviewDate != nil:
				date := reviewDate(*req.NextReviewDate)
				next = &date
			case req.Outcome == coredata.DocumentReviewOutcomeNoChanges && document.ReviewFrequency != nil:
				next = nextReviewDate(document.ReviewFrequency, now)
			}

			review = &coredata.DocumentReview{
				ID:                gid.New(scope.GetTenantID(), coredata.DocumentReviewEntityType),
				OrganizationID:    document.OrganizationID,
				DocumentID:        document.ID,
				DocumentVersionID: &version.ID,
				ReviewerProfileID: &profile.ID,
				Outcome:           req.Outcome,
				Comment:           req.Comment,
				ReviewedAt:        now,
				NextReviewDate:    next,
				CreatedAt:         now,
				UpdatedAt:         now,
			}

			if err := review.Insert(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot insert document review: %w", err)
			}

			document.NextReviewDate = next
			if err := document.UpdateNextReviewDate(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot update document: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, nil, err
	}

	return review, document, nil
}

// recordPublicationReviewInTx records that publishing the version reviewed
// the document, and moves the next review date when the document has a
// review frequency. The publisher is not stored on versions, so the review
// has no reviewer.
func (s *DocumentService) recordPublicationReviewInTx(
	ctx context.Context,
	scope coredata.Scoper,
	tx pg.Tx,
	document *coredata.Document,
	version *coredata.DocumentVersion,
	publishedAt time.Time,
) error {
	next := document.NextReviewDate
	if document.ReviewFrequency != nil {
		next = nextReviewDate(document.ReviewFrequency, publishedAt)
	}

	review := &coredata.DocumentReview{
		ID:                gid.New(scope.GetTenantID(), coredata.DocumentReviewEntityType),
		OrganizationID:    document.OrganizationID,
		DocumentID:        document.ID,
		DocumentVersionID: &version.ID,
		Outcome:           coredata.DocumentReviewOutcomeUpdated,
		ReviewedAt:        publishedAt,
		NextReviewDate:    next,
		CreatedAt:         publishedAt,
		UpdatedAt:         publishedAt,
	}

	if err := review.Insert(ctx, tx, scope); err != nil {
		return fmt.Errorf("cannot insert publication review: %w", err)
	}

	if document.ReviewFrequency == nil {
		return nil
	}

	document.NextReviewDate = next
	if err := document.UpdateNextReviewDate(ctx, tx, scope); err != nil {
		return fmt.Errorf("cannot move next review date: %w", err)
	}

	return nil
}

// firstReviewDateInTx schedules the first review of a document that gets a
// review frequency: one period after its last review, or after its latest
// publication when it was never reviewed, or from now.
func (s *DocumentService) firstReviewDateInTx(
	ctx context.Context,
	scope coredata.Scoper,
	tx pg.Tx,
	document *coredata.Document,
	now time.Time,
) (*time.Time, error) {
	review := &coredata.DocumentReview{}

	err := review.LoadLatestByDocumentID(ctx, tx, scope, document.ID)
	if err == nil {
		return nextReviewDate(document.ReviewFrequency, review.ReviewedAt), nil
	}

	if !errors.Is(err, coredata.ErrResourceNotFound) {
		return nil, fmt.Errorf("cannot load latest document review: %w", err)
	}

	version := &coredata.DocumentVersion{}

	err = version.LoadLatestPublishedVersion(ctx, tx, scope, document.ID)
	if err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
		return nil, fmt.Errorf("cannot load published version: %w", err)
	}

	if err == nil && version.PublishedAt != nil {
		return nextReviewDate(document.ReviewFrequency, *version.PublishedAt), nil
	}

	return nextReviewDate(document.ReviewFrequency, now), nil
}

func (s *DocumentService) GetReview(
	ctx context.Context,
	scope coredata.Scoper,
	reviewID gid.GID,
) (*coredata.DocumentReview, error) {
	review := &coredata.DocumentReview{}

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := review.LoadByID(ctx, conn, scope, reviewID); err != nil {
				return fmt.Errorf("cannot load document review: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return review, nil
}

func (s *DocumentService) ListReviews(
	ctx context.Context,
	scope coredata.Scoper,
	documentID gid.GID,
	cursor *page.Cursor[coredata.DocumentReviewOrderField],
) (*page.Page[*coredata.DocumentReview, coredata.DocumentReviewOrderField], error) {
	var reviews coredata.DocumentReviews

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := reviews.LoadByDocumentID(ctx, conn, scope, documentID, cursor); err != nil {
				return fmt.Errorf("cannot load document reviews: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return page.NewPage(reviews, cursor), nil
}

func (s *DocumentService) CountReviews(
	ctx context.Context,
	scope coredata.Scoper,
	documentID gid.GID,
) (int, error) {
	var count int

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			var (
				reviews coredata.DocumentReviews
				err     error
			)

			count, err = reviews.CountByDocumentID(ctx, conn, scope, documentID)
			if err != nil {
				return fmt.Errorf("cannot count document reviews: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, err
	}

	return count, nil
}
