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

package collaboration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"strings"
	"time"
	"unicode/utf16"

	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/automerge"
	collabpkg "go.probo.inc/probo/pkg/automerge/collaboration"
	automergeprosemirror "go.probo.inc/probo/pkg/automerge/prosemirror"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

const (
	SuggestionInsertMark = "suggestion-insert"
	SuggestionDeleteMark = "suggestion-delete"

	suggestionSplitAttr       = "suggestionSplit"
	suggestionSplitKindAttr   = "splitKind"
	suggestionSplitInsertion  = "insertion"
	suggestionSplitStructural = "structural"
	suggestionSplitDeletion   = "deletion"

	// BlockSpanWidth is the cursor-index width of one block marker. Block
	// operations are not characters in this text index, so the width is zero.
	BlockSpanWidth = 0
)

var (
	ErrSuggestionNotInDocument = errors.New("suggestion is not in the document")
	ErrSuggestionUnchanged     = errors.New("suggestion does not change the quoted text")
	ErrSuggestionOverlaps      = errors.New("quoted text overlaps an existing suggestion")
	ErrQuoteNotFound           = errors.New("quoted text was not found in the document")
)

type suggestionCoverage struct {
	insert string
	delete string
}

// ProjectAcceptedSpans drops suggested insertions and keeps strikethrough
// text without the suggestion mark. The result is the document readers see
// outside the editor.
func ProjectAcceptedSpans(spans []automerge.Span) []automerge.Span {
	projected := make([]automerge.Span, 0, len(spans))

	for _, span := range spans {
		if span.Type == automerge.SpanTypeText && markID(span.Marks, SuggestionInsertMark) != "" {
			continue
		}

		if span.Type == automerge.SpanTypeText {
			span.Marks = withoutMark(span.Marks, SuggestionDeleteMark)
			span.Marks = revertFormatMarks(span.Marks)
		}

		if span.Type == automerge.SpanTypeBlock {
			span = restoreBlockSuggestion(span)
		}

		projected = append(projected, span)
	}

	return omitOpenSplits(projected)
}

// HasOpenSuggestions reports whether the document still carries a redline.
func HasOpenSuggestions(spans []automerge.Span) bool {
	for _, span := range spans {
		if id, _ := suggestionSplit(span); id != "" {
			return true
		}

		if payload, ok := readBlockSuggestion(span); ok && payload.ID != "" {
			return true
		}

		if span.Type != automerge.SpanTypeText {
			continue
		}

		if markID(span.Marks, SuggestionInsertMark) != "" || markID(span.Marks, SuggestionDeleteMark) != "" {
			return true
		}

		if len(formatMarkIDs(span.Marks)) > 0 {
			return true
		}
	}

	return false
}

// CommentChangeAllowed reports whether a comment-only peer's sync is a
// suggestion. The accepted document must stay the same, existing redlines may
// grow but must not shrink, existing split markers must survive, and every
// newly introduced suggestion id must match an open suggestion row so a
// comment-only peer cannot manufacture an untracked redline.
func CommentChangeAllowed(
	before []automerge.Span,
	after []automerge.Span,
	openSuggestionIDs map[string]bool,
) bool {
	if !spansEqual(normalizeSuggestionSpans(before), normalizeSuggestionSpans(after)) {
		return false
	}

	if !coveragePreserved(suggestionCoverageByID(before), suggestionCoverageByID(after)) {
		return false
	}

	if !splitMarkersPreserved(before, after) {
		return false
	}

	return newSuggestionsTracked(before, after, openSuggestionIDs)
}

// ApplySuggestionDecision rewrites body spans for an accept or reject.
// Accept keeps insertions and drops strikethrough text. Reject does the opposite.
// changed is false when the suggestion id is not in the document.
func ApplySuggestionDecision(
	document *automerge.Document,
	suggestionID string,
	accept bool,
) (bool, error) {
	spans, err := BodySpans(document)
	if err != nil {
		return false, err
	}

	next, changed := decideSuggestionSpans(spans, suggestionID, accept)
	if !changed {
		return false, nil
	}

	if err := WriteBodySpans(document, next); err != nil {
		return false, err
	}

	if _, err := document.Commit("Resolve suggestion", time.Now()); err != nil && !errors.Is(err, automerge.ErrNoOperations) {
		return false, fmt.Errorf("cannot commit suggestion decision: %w", err)
	}

	return true, nil
}

// BodySpans reads the collaborative body. A document with no body has no spans.
func BodySpans(document *automerge.Document) ([]automerge.Span, error) {
	text, err := document.Text("body")
	if err != nil {
		return nil, fmt.Errorf("cannot get collaboration body: %w", err)
	}

	spans, err := text.Spans()
	if err != nil {
		return nil, fmt.Errorf("cannot read collaboration spans: %w", err)
	}

	return spans, nil
}

// WriteBodySpans replaces the body with spans. Suggestion marks do not expand
// into text typed after them.
func WriteBodySpans(document *automerge.Document, spans []automerge.Span) error {
	text, err := document.Text("body")
	if err != nil {
		return fmt.Errorf("cannot get collaboration body: %w", err)
	}

	inputs, err := spanInputs(spans)
	if err != nil {
		return err
	}

	config := automergeprosemirror.UpdateSpansConfig()
	if config.PerMarkExpands == nil {
		config.PerMarkExpands = map[string]automerge.MarkExpand{}
	}

	config.PerMarkExpands[SuggestionInsertMark] = automerge.MarkExpandNone
	config.PerMarkExpands[SuggestionDeleteMark] = automerge.MarkExpandNone
	registerFormatExpand(config.PerMarkExpands)

	if err := text.UpdateSpans(inputs, config); err != nil {
		return fmt.Errorf("cannot write collaboration spans: %w", err)
	}

	return nil
}

// QuoteCursors finds quote in the visible text and returns Automerge cursors
// for the match. occurrence is zero-based.
func QuoteCursors(
	document *automerge.Document,
	quote string,
	occurrence int,
) (start []byte, end []byte, err error) {
	return quoteCursors(document, quote, occurrence, func(visible string) (int, int, error) {
		index, err := findQuote(visible, quote, occurrence)

		return index, len(quote), err
	})
}

// QuoteCursorsIgnoringWhitespace is QuoteCursors where a run of whitespace in
// the quote matches any run of whitespace in the visible text, a paragraph
// break included.
func QuoteCursorsIgnoringWhitespace(
	document *automerge.Document,
	quote string,
	occurrence int,
) (start []byte, end []byte, err error) {
	return quoteCursors(document, quote, occurrence, func(visible string) (int, int, error) {
		return findQuoteIgnoringWhitespace(visible, quote, occurrence)
	})
}

func quoteCursors(
	document *automerge.Document,
	quote string,
	occurrence int,
	find func(visible string) (index int, length int, err error),
) (start []byte, end []byte, err error) {
	if quote == "" || occurrence < 0 {
		return nil, nil, ErrQuoteNotFound
	}

	spans, err := BodySpans(document)
	if err != nil {
		return nil, nil, err
	}

	visible, offsets := visibleText(spans)

	index, length, err := find(visible)
	if err != nil {
		return nil, nil, err
	}

	startUTF16 := utf16Len(visible[:index])
	endUTF16 := startUTF16 + utf16Len(visible[index:index+length])

	absoluteStart, ok := absoluteUTF16(offsets, startUTF16)
	if !ok {
		return nil, nil, ErrQuoteNotFound
	}

	absoluteEnd, ok := absoluteUTF16(offsets, endUTF16)
	if !ok {
		return nil, nil, ErrQuoteNotFound
	}

	text, err := document.Text("body")
	if err != nil {
		return nil, nil, fmt.Errorf("cannot get collaboration body: %w", err)
	}

	startCursor, err := textCursor(text, absoluteStart)
	if err != nil {
		return nil, nil, fmt.Errorf("cannot create suggestion start cursor: %w", err)
	}

	endCursor, err := textCursor(text, absoluteEnd)
	if err != nil {
		return nil, nil, fmt.Errorf("cannot create suggestion end cursor: %w", err)
	}

	return startCursor, endCursor, nil
}

// SuggestionQuote returns the visible text covered by a suggestion id.
func SuggestionQuote(spans []automerge.Span, suggestionID string) string {
	var quote strings.Builder

	wrote := false
	pendingBreak := false

	for _, span := range spans {
		if span.Type == automerge.SpanTypeBlock {
			id, kind := suggestionSplit(span)
			if id == suggestionID && kind == suggestionSplitDeletion && !isTableStructure(span) {
				quote.WriteByte('\n')

				wrote = true
				pendingBreak = false

				continue
			}

			if wrote {
				pendingBreak = true
			}

			continue
		}

		if span.Type != automerge.SpanTypeText {
			continue
		}

		if markID(span.Marks, SuggestionInsertMark) != suggestionID &&
			markID(span.Marks, SuggestionDeleteMark) != suggestionID &&
			!formatMarkMatches(span.Marks, suggestionID) {
			continue
		}

		if pendingBreak {
			quote.WriteByte('\n')

			pendingBreak = false
		}

		quote.WriteString(span.Text)

		wrote = true
	}

	return quote.String()
}

// SuggestionCursors returns cursors covering every span of a suggestion.
func SuggestionCursors(
	document *automerge.Document,
	suggestionID string,
) (start []byte, end []byte, quote string, err error) {
	spans, err := BodySpans(document)
	if err != nil {
		return nil, nil, "", err
	}

	var (
		found      bool
		startUTF16 uint32
		endUTF16   uint32
		absolute   uint32
	)

	for _, span := range spans {
		width := spanUTF16Width(span)
		splitID, splitKind := suggestionSplit(span)
		matches := (span.Type == automerge.SpanTypeText &&
			(markID(span.Marks, SuggestionInsertMark) == suggestionID ||
				markID(span.Marks, SuggestionDeleteMark) == suggestionID ||
				formatMarkMatches(span.Marks, suggestionID))) ||
			(splitID == suggestionID && (splitKind == suggestionSplitDeletion || isTableStructure(span)))

		if matches {
			if !found {
				startUTF16 = absolute
				found = true
			}

			endUTF16 = absolute + width
		}

		absolute += width
	}

	if !found {
		return nil, nil, "", ErrSuggestionNotInDocument
	}

	text, err := document.Text("body")
	if err != nil {
		return nil, nil, "", fmt.Errorf("cannot get collaboration body: %w", err)
	}

	startCursor, err := textCursor(text, startUTF16)
	if err != nil {
		return nil, nil, "", fmt.Errorf("cannot create suggestion start cursor: %w", err)
	}

	endCursor, err := textCursor(text, endUTF16)
	if err != nil {
		return nil, nil, "", fmt.Errorf("cannot create suggestion end cursor: %w", err)
	}

	return startCursor, endCursor, SuggestionQuote(spans, suggestionID), nil
}

// DecidedSuggestionCursors returns cursors covering the text of a suggestion
// that survives the decision, read from the body spans of document before the
// decision applies. Accepting keeps inserted and format-changed text;
// rejecting keeps deleted-marked and format-changed text. When nothing
// survives, both cursors sit on the first character after the suggestion, so
// the place it was in stays findable.
func DecidedSuggestionCursors(
	document *automerge.Document,
	spans []automerge.Span,
	suggestionID string,
	accept bool,
) (start []byte, end []byte, err error) {
	var (
		found        bool
		survives     bool
		startUTF16   uint32
		endUTF16     uint32
		lastUTF16    uint32
		absolute     uint32
		keptMarkName = SuggestionDeleteMark
	)

	if accept {
		keptMarkName = SuggestionInsertMark
	}

	for _, span := range spans {
		width := spanUTF16Width(span)
		splitID, splitKind := suggestionSplit(span)
		isText := span.Type == automerge.SpanTypeText
		kept := isText &&
			(markID(span.Marks, keptMarkName) == suggestionID || formatMarkMatches(span.Marks, suggestionID))
		matches := kept ||
			(isText && (markID(span.Marks, SuggestionInsertMark) == suggestionID ||
				markID(span.Marks, SuggestionDeleteMark) == suggestionID)) ||
			(splitID == suggestionID && (splitKind == suggestionSplitDeletion || isTableStructure(span)))

		if kept {
			if !survives {
				startUTF16 = absolute
				survives = true
			}

			endUTF16 = absolute + width
		}

		if matches {
			found = true
			lastUTF16 = absolute + width
		}

		absolute += width
	}

	if !found {
		return nil, nil, ErrSuggestionNotInDocument
	}

	if !survives {
		startUTF16 = lastUTF16
		endUTF16 = lastUTF16
	}

	text, err := document.Text("body")
	if err != nil {
		return nil, nil, fmt.Errorf("cannot get collaboration body: %w", err)
	}

	startCursor, err := textCursor(text, startUTF16)
	if err != nil {
		return nil, nil, fmt.Errorf("cannot create suggestion start cursor: %w", err)
	}

	endCursor, err := textCursor(text, endUTF16)
	if err != nil {
		return nil, nil, fmt.Errorf("cannot create suggestion end cursor: %w", err)
	}

	return startCursor, endCursor, nil
}

func decideSuggestionSpans(
	spans []automerge.Span,
	suggestionID string,
	accept bool,
) ([]automerge.Span, bool) {
	next := make([]automerge.Span, 0, len(spans))
	changed := false

	for index := 0; index < len(spans); index++ {
		span := spans[index]
		if span.Type != automerge.SpanTypeText {
			if payload, ok := readBlockSuggestion(span); ok && payload.ID == suggestionID {
				changed = true

				if accept {
					next = append(next, clearBlockSuggestion(span))
				} else {
					next = append(next, restoreBlockSuggestion(span))
				}

				continue
			}

			id, kind := suggestionSplit(span)
			if id == suggestionID {
				changed = true

				// A table, row, or cell owns every block after it until the
				// path leaves it. Removing only its marker would graft its
				// children onto the previous sibling.
				if isTableStructure(span) &&
					((accept && kind == suggestionSplitDeletion) || (!accept && kind == suggestionSplitInsertion)) {
					index = subtreeEnd(spans, index) - 1
					continue
				}

				if accept && kind == suggestionSplitDeletion {
					continue
				}

				if !accept && kind == suggestionSplitDeletion {
					next = append(next, clearSuggestionSplit(span))

					continue
				}

				if !accept && kind == suggestionSplitStructural {
					continue
				}

				if accept {
					next = append(next, clearSuggestionSplit(span))
					continue
				}
			}

			next = append(next, span)

			continue
		}

		insertID := markID(span.Marks, SuggestionInsertMark)
		deleteID := markID(span.Marks, SuggestionDeleteMark)

		switch {
		case accept && insertID == suggestionID && insertID != "":
			span.Marks = withoutMark(span.Marks, SuggestionInsertMark)
			changed = true
		case accept && deleteID == suggestionID && deleteID != "":
			changed = true
			continue
		case !accept && insertID == suggestionID && insertID != "":
			changed = true
			continue
		case !accept && deleteID == suggestionID && deleteID != "":
			span.Marks = withoutMark(span.Marks, SuggestionDeleteMark)
			changed = true
		}

		var formatChanged bool

		span.Marks, formatChanged = decideFormatMarks(span.Marks, suggestionID, accept)
		if formatChanged {
			changed = true
		}

		next = append(next, span)
	}

	if !accept {
		next = dropEmptyInsertionBlocks(next, suggestionID)
	}

	return next, changed
}

func omitOpenSplits(spans []automerge.Span) []automerge.Span {
	next := make([]automerge.Span, 0, len(spans))

	for index := 0; index < len(spans); index++ {
		span := spans[index]

		id, kind := suggestionSplit(span)
		if id == "" {
			next = append(next, span)
			continue
		}

		if kind == suggestionSplitInsertion && isTableStructure(span) {
			index = subtreeEnd(spans, index) - 1
			continue
		}

		if kind == suggestionSplitStructural ||
			(kind == suggestionSplitInsertion && (blockIsEmbed(span) || !blockHasFollowingText(spans, index))) {
			continue
		}

		next = append(next, clearSuggestionSplit(span))
	}

	return restoreBlock(spans, next)
}

func dropEmptyInsertionBlocks(spans []automerge.Span, suggestionID string) []automerge.Span {
	next := make([]automerge.Span, 0, len(spans))

	for index, span := range spans {
		id, kind := suggestionSplit(span)
		if id == suggestionID && kind == suggestionSplitInsertion {
			if blockIsEmbed(span) || !blockHasFollowingText(spans, index) {
				continue
			}

			next = append(next, clearSuggestionSplit(span))

			continue
		}

		next = append(next, span)
	}

	return restoreBlock(spans, next)
}

func restoreBlock(original []automerge.Span, next []automerge.Span) []automerge.Span {
	if hasBlock(next) || !hasBlock(original) {
		return next
	}

	for _, span := range original {
		if span.Type != automerge.SpanTypeBlock {
			continue
		}

		return append([]automerge.Span{clearSuggestionSplit(span)}, next...)
	}

	return next
}

func blockHasFollowingText(spans []automerge.Span, index int) bool {
	for _, span := range spans[index+1:] {
		if span.Type == automerge.SpanTypeBlock {
			return false
		}

		if span.Text != "" {
			return true
		}
	}

	return false
}

func hasBlock(spans []automerge.Span) bool {
	for _, span := range spans {
		if span.Type == automerge.SpanTypeBlock {
			return true
		}
	}

	return false
}

func suggestionSplit(span automerge.Span) (string, string) {
	if span.Type != automerge.SpanTypeBlock || span.Block == nil {
		return "", ""
	}

	attrs, ok := span.Block["attrs"].(map[string]any)
	if !ok {
		return "", ""
	}

	id, _ := attrs[suggestionSplitAttr].(string)
	kind, _ := attrs[suggestionSplitKindAttr].(string)

	return id, kind
}

func clearSuggestionSplit(span automerge.Span) automerge.Span {
	block := copyMap(span.Block)

	attrs, ok := block["attrs"].(map[string]any)
	if !ok {
		span.Block = block
		return span
	}

	nextAttrs := copyMap(attrs)
	delete(nextAttrs, suggestionSplitAttr)
	delete(nextAttrs, suggestionSplitKindAttr)

	block["attrs"] = nextAttrs
	span.Block = block

	return span
}

func copyMap(value map[string]any) map[string]any {
	next := make(map[string]any, len(value))
	maps.Copy(next, value)

	return next
}

// normalizeSuggestionSpans reduces spans to the document readers see with every
// open suggestion rolled back: suggested insertions vanish, suggestion marks
// drop, and suggestion split markers collapse so adding a split (an Enter in a
// suggestion) is treated as metadata rather than a structural edit.
func normalizeSuggestionSpans(spans []automerge.Span) []automerge.Span {
	normalized := make([]automerge.Span, 0, len(spans))

	for _, span := range spans {
		span = restoreBlockSuggestion(span)

		id, kind := suggestionSplit(span)
		if id != "" && kind != suggestionSplitDeletion {
			continue
		}

		if kind == suggestionSplitDeletion {
			span = clearSuggestionSplit(span)
		}

		if span.Type == automerge.SpanTypeText && markID(span.Marks, SuggestionInsertMark) != "" {
			continue
		}

		if span.Type == automerge.SpanTypeText {
			span.Marks = withoutMark(span.Marks, SuggestionDeleteMark)
			span.Marks = revertFormatMarks(span.Marks)
		}

		normalized = appendMergingText(normalized, span)
	}

	return normalized
}

// appendMergingText coalesces adjacent text runs that share marks. Dropping a
// split marker leaves the surrounding text runs adjacent, so merging keeps the
// normalized form equal to the un-split baseline.
func appendMergingText(spans []automerge.Span, span automerge.Span) []automerge.Span {
	if span.Type == automerge.SpanTypeText && len(spans) > 0 {
		last := &spans[len(spans)-1]
		if last.Type == automerge.SpanTypeText && jsonEqual(last.Marks, span.Marks) {
			last.Text += span.Text
			return spans
		}
	}

	return append(spans, span)
}

func suggestionSpanIDs(spans []automerge.Span) map[string]bool {
	ids := map[string]bool{}

	for _, span := range spans {
		if id, _ := suggestionSplit(span); id != "" {
			ids[id] = true
		}

		if payload, ok := readBlockSuggestion(span); ok {
			ids[payload.ID] = true
		}

		if span.Type != automerge.SpanTypeText {
			continue
		}

		if id := markID(span.Marks, SuggestionInsertMark); id != "" {
			ids[id] = true
		}

		if id := markID(span.Marks, SuggestionDeleteMark); id != "" {
			ids[id] = true
		}

		for _, id := range formatMarkIDs(span.Marks) {
			ids[id] = true
		}
	}

	return ids
}

// SuggestionIDs returns the suggestions that still have marks, split markers or
// block changes in spans. Ids that are not suggestion GIDs, such as the local
// ids an editor uses until the server assigns one, are left out.
func SuggestionIDs(spans []automerge.Span) []gid.GID {
	ids := make([]gid.GID, 0)

	for raw := range suggestionSpanIDs(spans) {
		id, err := gid.ParseGID(raw)
		if err != nil || id.EntityType() != coredata.DocumentSuggestionEntityType {
			continue
		}

		ids = append(ids, id)
	}

	return ids
}

// NewSuggestionIDs returns suggestion ids that appear in after but not in before.
func NewSuggestionIDs(before []automerge.Span, after []automerge.Span) []string {
	beforeIDs := suggestionSpanIDs(before)
	ids := make([]string, 0)

	for id := range suggestionSpanIDs(after) {
		if beforeIDs[id] {
			continue
		}

		ids = append(ids, id)
	}

	return ids
}

func splitMarkerIDs(spans []automerge.Span) map[string]bool {
	ids := map[string]bool{}

	for _, span := range spans {
		if id, _ := suggestionSplit(span); id != "" {
			ids[id] = true
		}
	}

	return ids
}

// splitMarkersPreserved rejects a sync that removes a split marker a prior
// suggestion created; a comment-only peer may add splits but not merge away an
// existing one.
func splitMarkersPreserved(before []automerge.Span, after []automerge.Span) bool {
	afterSplits := splitMarkerIDs(after)

	for id := range splitMarkerIDs(before) {
		if !afterSplits[id] {
			return false
		}
	}

	return true
}

// newSuggestionsTracked rejects suggestion ids that appear in the sync but were
// not already in the document and do not match an open suggestion row.
func newSuggestionsTracked(
	before []automerge.Span,
	after []automerge.Span,
	openSuggestionIDs map[string]bool,
) bool {
	for _, id := range NewSuggestionIDs(before, after) {
		if !openSuggestionIDs[id] {
			return false
		}
	}

	return true
}

func suggestionCoverageByID(spans []automerge.Span) map[string]suggestionCoverage {
	coverage := map[string]suggestionCoverage{}

	for _, span := range spans {
		if span.Type != automerge.SpanTypeText {
			continue
		}

		if id := markID(span.Marks, SuggestionInsertMark); id != "" {
			current := coverage[id]
			current.insert += span.Text
			coverage[id] = current
		}

		if id := markID(span.Marks, SuggestionDeleteMark); id != "" {
			current := coverage[id]
			current.delete += span.Text
			coverage[id] = current
		}
	}

	return coverage
}

func coveragePreserved(before map[string]suggestionCoverage, after map[string]suggestionCoverage) bool {
	for id, previous := range before {
		next, ok := after[id]
		if !ok {
			return false
		}

		if !strings.Contains(next.insert, previous.insert) || !strings.Contains(next.delete, previous.delete) {
			return false
		}
	}

	return true
}

func spansEqual(left []automerge.Span, right []automerge.Span) bool {
	if len(left) != len(right) {
		return false
	}

	for index := range left {
		if left[index].Type != right[index].Type || left[index].Text != right[index].Text {
			return false
		}

		if !jsonEqual(comparableBlock(left[index].Block), comparableBlock(right[index].Block)) ||
			!jsonEqual(left[index].Marks, right[index].Marks) {
			return false
		}
	}

	return true
}

// comparableBlock treats a block without attrs and one with empty attrs as
// the same block, since clearing a split leaves the empty map behind.
func comparableBlock(block map[string]any) map[string]any {
	attrs, ok := block["attrs"].(map[string]any)
	if !ok || len(attrs) != 0 {
		return block
	}

	next := copyMap(block)
	delete(next, "attrs")

	return next
}

func jsonEqual(left any, right any) bool {
	leftRaw, leftErr := json.Marshal(left)

	rightRaw, rightErr := json.Marshal(right)
	if leftErr != nil || rightErr != nil {
		return false
	}

	return string(leftRaw) == string(rightRaw)
}

func markID(marks map[string]any, name string) string {
	if len(marks) == 0 {
		return ""
	}

	value, ok := marks[name]
	if !ok || value == nil {
		return ""
	}

	raw, ok := value.(string)
	if !ok || raw == "" {
		return ""
	}

	var payload struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(raw), &payload); err != nil || payload.ID == "" {
		return ""
	}

	return payload.ID
}

func withoutMark(marks map[string]any, name string) map[string]any {
	if len(marks) == 0 {
		return nil
	}

	next := make(map[string]any, len(marks))
	for key, value := range marks {
		if key == name {
			continue
		}

		next[key] = value
	}

	if len(next) == 0 {
		return nil
	}

	return next
}

func spanInputs(spans []automerge.Span) ([]automerge.SpanInput, error) {
	inputs := make([]automerge.SpanInput, 0, len(spans))

	for _, span := range spans {
		if span.Type == automerge.SpanTypeBlock {
			inputs = append(inputs, automerge.SpanInput{Block: span.Block})
			continue
		}

		marks := make(map[string]automerge.Scalar, len(span.Marks))
		for name, value := range span.Marks {
			scalar, err := scalarFromAny(value)
			if err != nil {
				return nil, fmt.Errorf("cannot encode span mark %q: %w", name, err)
			}

			marks[name] = scalar
		}

		inputs = append(inputs, automerge.SpanInput{Text: span.Text, Marks: marks})
	}

	return inputs, nil
}

func scalarFromAny(value any) (automerge.Scalar, error) {
	switch typed := value.(type) {
	case nil:
		return automerge.NullScalar(), nil
	case string:
		return automerge.StringScalar(typed), nil
	case bool:
		return automerge.BoolScalar(typed), nil
	case float64:
		return automerge.FloatScalar(typed), nil
	default:
		raw, err := json.Marshal(typed)
		if err != nil {
			return automerge.Scalar{}, err
		}

		return automerge.StringScalar(string(raw)), nil
	}
}

type visibleOffset struct {
	visible  uint32
	absolute uint32
}

// findQuote returns the byte index of the occurrence-th match. The loop
// counts down so occurrence == MaxInt cannot overflow into a negative range.
func findQuote(visible string, quote string, occurrence int) (int, error) {
	if quote == "" || occurrence < 0 {
		return 0, ErrQuoteNotFound
	}

	searchFrom := 0
	remaining := occurrence

	for {
		found := strings.Index(visible[searchFrom:], quote)
		if found < 0 {
			return 0, ErrQuoteNotFound
		}

		index := searchFrom + found
		if remaining == 0 {
			return index, nil
		}

		next := index + len(quote)
		if next <= searchFrom {
			return 0, ErrQuoteNotFound
		}

		searchFrom = next
		remaining--
	}
}

// findQuoteIgnoringWhitespace finds the occurrence of quote whose words are
// separated by any run of whitespace, and returns its byte index and length.
func findQuoteIgnoringWhitespace(visible string, quote string, occurrence int) (int, int, error) {
	words := strings.Fields(quote)
	if len(words) == 0 || occurrence < 0 {
		return 0, 0, ErrQuoteNotFound
	}

	for i, word := range words {
		words[i] = regexp.QuoteMeta(word)
	}

	// The class is the White_Space property that unicode.IsSpace, and so
	// strings.Fields, use: tab to carriage return, U+0085 and category Z.
	pattern, err := regexp.Compile(strings.Join(words, `[\t\n\v\f\r\x{85}\p{Z}]+`))
	if err != nil {
		return 0, 0, ErrQuoteNotFound
	}

	offset := 0

	for remaining := occurrence; ; remaining-- {
		match := pattern.FindStringIndex(visible[offset:])
		if match == nil {
			return 0, 0, ErrQuoteNotFound
		}

		start, end := offset+match[0], offset+match[1]
		if remaining == 0 {
			return start, end - start, nil
		}

		offset = end
	}
}

// visibleText joins block text with a newline so a quote spanning paragraphs
// resolves. The separator is visible-only; it maps to the block boundary's
// absolute position, which absoluteUTF16 clamps to.
func visibleText(spans []automerge.Span) (string, []visibleOffset) {
	var visible strings.Builder

	offsets := make([]visibleOffset, 0, len(spans)+1)

	var (
		visibleUTF16 uint32
		absolute     uint32
	)

	wrote := false
	pendingBreak := false

	offsets = append(offsets, visibleOffset{visible: 0, absolute: 0})

	for _, span := range spans {
		width := spanUTF16Width(span)
		if span.Type == automerge.SpanTypeBlock {
			if wrote {
				pendingBreak = true
			}

			absolute += width

			continue
		}

		if span.Type == automerge.SpanTypeText && span.Text != "" {
			if pendingBreak {
				visible.WriteByte('\n')

				visibleUTF16++
				offsets = append(offsets, visibleOffset{visible: visibleUTF16, absolute: absolute})
				pendingBreak = false
			}

			visible.WriteString(span.Text)

			visibleUTF16 += width
			absolute += width
			offsets = append(offsets, visibleOffset{visible: visibleUTF16, absolute: absolute})
			wrote = true

			continue
		}

		absolute += width
	}

	return visible.String(), offsets
}

func absoluteUTF16(offsets []visibleOffset, visible uint32) (uint32, bool) {
	if len(offsets) == 0 {
		return 0, false
	}

	for index := 1; index < len(offsets); index++ {
		previous := offsets[index-1]

		current := offsets[index]
		if visible < previous.visible || visible > current.visible {
			continue
		}

		absolute := min(previous.absolute+(visible-previous.visible), current.absolute)

		return absolute, true
	}

	last := offsets[len(offsets)-1]
	if visible == last.visible {
		return last.absolute, true
	}

	return 0, false
}

func spanUTF16Width(span automerge.Span) uint32 {
	if span.Type == automerge.SpanTypeBlock {
		return BlockSpanWidth
	}

	return utf16Len(span.Text)
}

func utf16Len(value string) uint32 {
	return uint32(len(utf16.Encode([]rune(value))))
}

func textCursor(text *automerge.Text, index uint32) ([]byte, error) {
	cursor, err := text.Cursor(index)
	if err != nil {
		if index > 0 && strings.Contains(err.Error(), "out of bounds") {
			return append([]byte(nil), automerge.EndCursor()...), nil
		}

		return nil, err
	}

	return append([]byte(nil), cursor...), nil
}

// reviewEphemeralFrame tells every open editor to refetch the margin.
// The protocol document id is the bare id. An automerge: URL is a different
// handle, so the tab that already has the redline never hears the notice.
func reviewEphemeralFrame(documentID gid.GID) ([]byte, error) {
	return collabpkg.EncodeReviewEphemeral(
		"probo-gateway",
		"probo-gateway",
		collabpkg.DeriveDocumentID(documentID.String()),
		fmt.Sprintf("%s:%d", documentID.String(), time.Now().UnixNano()),
	)
}

// NotifyReview tells open editors to refetch comment threads and suggestions.
func (s *Service) NotifyReview(
	ctx context.Context,
	documentID gid.GID,
) error {
	frame, err := reviewEphemeralFrame(documentID)
	if err != nil {
		return err
	}

	if err := s.NotifyEphemeral(ctx, documentID, "", frame); err != nil {
		s.logger.WarnCtx(
			ctx,
			"cannot notify document review",
			log.String("document_id", documentID.String()),
			log.Error(err),
		)

		return err
	}

	return nil
}
