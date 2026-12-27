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

package mcp_v1

import (
	"context"
	"errors"

	"go.gearno.de/kit/log"
	"go.gearno.de/x/ref"
	"go.probo.inc/probo/pkg/collaboration"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/document"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/server/api/authn"
	"go.probo.inc/probo/pkg/server/api/mcp/mcpx"
	"go.probo.inc/probo/pkg/server/api/mcp/v1/types"
	"go.probo.inc/probo/pkg/validator"
)

func (r *Resolver) setDocumentCommentThreadResolved(
	ctx context.Context,
	threadID gid.GID,
	resolved bool,
) (*types.DocumentCommentThread, error) {
	scope, err := r.Authorize(ctx, threadID, document.ActionDocumentCommentResolve)
	if err != nil {
		return nil, err
	}

	identity := authn.IdentityFromContext(ctx)

	thread, err := r.document.SetCommentThreadResolved(
		ctx,
		scope,
		document.ResolveDocumentCommentThreadRequest{
			ThreadID:   threadID,
			IdentityID: identity.ID,
			Resolved:   resolved,
		},
	)
	if err != nil {
		return nil, r.documentReviewError(ctx, "cannot update document comment thread", err)
	}

	return types.NewDocumentCommentThread(thread), nil
}

func (r *Resolver) documentReviewError(ctx context.Context, message string, err error) error {
	switch {
	case errors.Is(err, document.ErrNotDocumentCommentAuthor):
		return document.ErrNotDocumentCommentAuthor
	case errors.Is(err, document.ErrNotDocumentSuggestionAuthor):
		return document.ErrNotDocumentSuggestionAuthor
	case errors.Is(err, document.ErrDocumentSuggestionClosed):
		return document.ErrDocumentSuggestionClosed
	case errors.Is(err, document.ErrDocumentCommentThreadResolved):
		return document.ErrDocumentCommentThreadResolved
	case errors.Is(err, document.ErrDocumentSuggestionThread):
		return document.ErrDocumentSuggestionThread
	case errors.Is(err, document.ErrInvalidDocumentAnchor):
		return document.ErrInvalidDocumentAnchor
	case errors.Is(err, collaboration.ErrQuoteNotFound):
		return collaboration.ErrQuoteNotFound
	case errors.Is(err, collaboration.ErrSuggestionUnchanged):
		return collaboration.ErrSuggestionUnchanged
	case errors.Is(err, collaboration.ErrSuggestionOverlaps):
		return collaboration.ErrSuggestionOverlaps
	case errors.Is(err, collaboration.ErrSuggestionNotInDocument):
		return collaboration.ErrSuggestionNotInDocument
	case errors.Is(err, collaboration.ErrDocumentCollaborationNotFound):
		return collaboration.ErrDocumentCollaborationNotFound
	}

	for _, tableErr := range []error{
		collaboration.ErrQuoteNotInTable,
		collaboration.ErrTableHasMergedCells,
		collaboration.ErrTableCellCount,
		collaboration.ErrTableShape,
		collaboration.ErrTableLastRow,
		collaboration.ErrTableLastColumn,
		collaboration.ErrTableOperation,
		collaboration.ErrSuggestionFormat,
		collaboration.ErrSuggestionHref,
		collaboration.ErrBlockOperation,
		collaboration.ErrBlockTarget,
		collaboration.ErrLastListItem,
	} {
		if errors.Is(err, tableErr) {
			return tableErr
		}
	}

	if errArchived, ok := errors.AsType[*collaboration.ErrDocumentArchived](err); ok {
		return errArchived
	}

	if errGenerated, ok := errors.AsType[*document.ErrDocumentGenerated](err); ok {
		return errGenerated
	}

	return mcpx.MapError(ctx, r.logger, message, err)
}

func (r *Resolver) authorizeDocumentChange(
	ctx context.Context,
	mode document.DocumentChangeMode,
	documentID *gid.GID,
	suggestionID *gid.GID,
) (*coredata.Scope, error) {
	target := documentID
	field := "document_id"
	action := document.ActionDocumentUpdate

	if mode == document.DocumentChangeModeSuggest {
		target = suggestionID
		field = "suggestion_id"
		action = document.ActionDocumentSuggest
	}

	if ref.UnrefOrZero(target) == gid.Nil {
		v := validator.New()
		v.Check(nil, field, validator.Required())

		return nil, r.documentReviewError(ctx, "cannot change document", v.Error())
	}

	return r.Authorize(ctx, *target, action)
}

func (r *Resolver) changeDocumentParts(
	ctx context.Context,
	scope coredata.Scoper,
	result *document.DocumentChangeResult,
) (*types.Document, *types.DocumentSuggestion, error) {
	document := types.NewDocument(result.Document)

	if result.Suggestion == nil {
		return document, nil, nil
	}

	return document, r.changedDocumentSuggestion(ctx, scope, result.Suggestion), nil
}

// changedDocumentSuggestion runs after the change has committed. A failed
// thread lookup must not fail the tool, or a client retry would apply the
// change twice, so the thread id is left empty instead.
func (r *Resolver) changedDocumentSuggestion(
	ctx context.Context,
	scope coredata.Scoper,
	suggestion *coredata.DocumentSuggestion,
) *types.DocumentSuggestion {
	threadIDs, err := r.documentSuggestionThreadIDs(ctx, scope, []*coredata.DocumentSuggestion{suggestion})
	if err != nil {
		r.logger.ErrorCtx(
			ctx,
			"cannot load document suggestion thread",
			log.String("suggestion_id", suggestion.ID.String()),
			log.Error(err),
		)
	}

	return types.NewDocumentSuggestion(suggestion, threadIDs[suggestion.ID])
}

func (r *Resolver) newDocumentSuggestion(
	ctx context.Context,
	scope coredata.Scoper,
	suggestion *coredata.DocumentSuggestion,
) (*types.DocumentSuggestion, error) {
	threadIDs, err := r.documentSuggestionThreadIDs(ctx, scope, []*coredata.DocumentSuggestion{suggestion})
	if err != nil {
		return nil, err
	}

	return types.NewDocumentSuggestion(suggestion, threadIDs[suggestion.ID]), nil
}

func (r *Resolver) documentSuggestionThreadIDs(
	ctx context.Context,
	scope coredata.Scoper,
	suggestions []*coredata.DocumentSuggestion,
) (map[gid.GID]gid.GID, error) {
	suggestionIDs := make([]gid.GID, len(suggestions))
	for i, suggestion := range suggestions {
		suggestionIDs[i] = suggestion.ID
	}

	threads, err := r.document.LoadCommentThreadsBySuggestionIDs(ctx, scope, suggestionIDs)
	if err != nil {
		return nil, r.documentReviewError(ctx, "cannot load document suggestion threads", err)
	}

	threadIDs := make(map[gid.GID]gid.GID, len(threads))
	for _, thread := range threads {
		threadIDs[*thread.SuggestionID] = thread.ID
	}

	return threadIDs, nil
}
