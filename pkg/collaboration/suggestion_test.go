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
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/fxamacker/cbor/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/automerge"
	collabpkg "go.probo.inc/probo/pkg/automerge/collaboration"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

func TestProjectAcceptedSpans_DropsInsertionsAndKeepsDeletions(t *testing.T) {
	t.Parallel()

	spans := []automerge.Span{
		{Type: automerge.SpanTypeBlock, Block: map[string]any{"type": "paragraph"}},
		{Type: automerge.SpanTypeText, Text: "Keep "},
		{
			Type: automerge.SpanTypeText,
			Text: "inserted",
			Marks: map[string]any{
				SuggestionInsertMark: `{"id":"s1"}`,
			},
		},
		{
			Type: automerge.SpanTypeText,
			Text: "gone",
			Marks: map[string]any{
				SuggestionDeleteMark: `{"id":"s1"}`,
				"strong":             true,
			},
		},
	}

	projected := ProjectAcceptedSpans(spans)
	require.Len(t, projected, 3)
	assert.Equal(t, "Keep ", projected[1].Text)
	assert.Equal(t, "gone", projected[2].Text)
	assert.NotContains(t, projected[2].Marks, SuggestionDeleteMark)
	assert.Equal(t, true, projected[2].Marks["strong"])
	assert.True(t, HasOpenSuggestions(spans))
	assert.False(t, HasOpenSuggestions(projected))
}

func TestCommentChangeAllowed_AcceptsSuggestionShapedEdits(t *testing.T) {
	t.Parallel()

	before := []automerge.Span{
		{Type: automerge.SpanTypeBlock, Block: map[string]any{"type": "paragraph"}},
		{Type: automerge.SpanTypeText, Text: "Hello"},
	}
	inserted := []automerge.Span{
		before[0],
		before[1],
		{
			Type: automerge.SpanTypeText,
			Text: "!",
			Marks: map[string]any{
				SuggestionInsertMark: `{"id":"s1"}`,
			},
		},
	}
	deleted := []automerge.Span{
		before[0],
		{
			Type: automerge.SpanTypeText,
			Text: "Hello",
			Marks: map[string]any{
				SuggestionDeleteMark: `{"id":"s2"}`,
			},
		},
	}
	directDelete := []automerge.Span{
		before[0],
		{Type: automerge.SpanTypeText, Text: "Hell"},
	}

	open := map[string]bool{"s1": true, "s2": true}

	assert.True(t, CommentChangeAllowed(before, inserted, open))
	assert.True(t, CommentChangeAllowed(before, deleted, open))
	assert.False(t, CommentChangeAllowed(before, directDelete, open))
	assert.False(t, CommentChangeAllowed(inserted, before, open))
}

func TestCommentChangeAllowed_RejectsUntrackedSuggestionID(t *testing.T) {
	t.Parallel()

	before := []automerge.Span{
		{Type: automerge.SpanTypeBlock, Block: map[string]any{"type": "paragraph"}},
		{Type: automerge.SpanTypeText, Text: "Hello"},
	}
	inserted := []automerge.Span{
		before[0],
		before[1],
		{
			Type: automerge.SpanTypeText,
			Text: "!",
			Marks: map[string]any{
				SuggestionInsertMark: `{"id":"phantom"}`,
			},
		},
	}

	assert.False(t, CommentChangeAllowed(before, inserted, map[string]bool{}))
	assert.False(t, CommentChangeAllowed(before, inserted, map[string]bool{"other": true}))
	assert.True(t, CommentChangeAllowed(before, inserted, map[string]bool{"phantom": true}))
	assert.Equal(t, []string{"phantom"}, NewSuggestionIDs(before, inserted))
	assert.Empty(t, NewSuggestionIDs(inserted, inserted))
}

func TestSuggestionIDs(t *testing.T) {
	t.Parallel()

	inserted := gid.New(gid.NilTenant, coredata.DocumentSuggestionEntityType)
	deleted := gid.New(gid.NilTenant, coredata.DocumentSuggestionEntityType)
	formatted := gid.New(gid.NilTenant, coredata.DocumentSuggestionEntityType)
	split := gid.New(gid.NilTenant, coredata.DocumentSuggestionEntityType)
	block := gid.New(gid.NilTenant, coredata.DocumentSuggestionEntityType)
	untyped := gid.New(gid.NilTenant, coredata.DocumentSuggestionEntityType)
	document := gid.New(gid.NilTenant, coredata.DocumentEntityType)

	spans := []automerge.Span{
		paragraphBlock(),
		{
			Type:  automerge.SpanTypeText,
			Text:  "new",
			Marks: map[string]any{SuggestionInsertMark: `{"id":"` + inserted.String() + `"}`},
		},
		{
			Type:  automerge.SpanTypeText,
			Text:  "old",
			Marks: map[string]any{SuggestionDeleteMark: `{"id":"` + deleted.String() + `"}`},
		},
		{
			Type:  automerge.SpanTypeText,
			Text:  "bold",
			Marks: map[string]any{"suggestion-format-strong": `{"id":"` + formatted.String() + `","action":"add"}`},
		},
		splitBlock(split.String(), suggestionSplitStructural),
		{
			Type:  automerge.SpanTypeText,
			Text:  "pending",
			Marks: map[string]any{SuggestionInsertMark: `{"id":"local:0b7e"}`},
		},
		{
			Type:  automerge.SpanTypeText,
			Text:  "wrong type",
			Marks: map[string]any{SuggestionInsertMark: `{"id":"` + document.String() + `"}`},
		},
		{Type: automerge.SpanTypeText, Text: "plain"},
		{
			Type: automerge.SpanTypeBlock,
			Block: map[string]any{
				"type": "heading",
				"attrs": map[string]any{
					"level":             int64(2),
					suggestionBlockAttr: `{"id":"` + block.String() + `","type":"paragraph"}`,
				},
			},
		},
		{
			Type: automerge.SpanTypeBlock,
			Block: map[string]any{
				"type": "paragraph",
				"attrs": map[string]any{
					suggestionBlockAttr: `{"id":"` + untyped.String() + `"}`,
				},
			},
		},
	}

	assert.ElementsMatch(t, []gid.GID{inserted, deleted, formatted, split, block}, SuggestionIDs(spans))
	assert.Empty(t, SuggestionIDs([]automerge.Span{paragraphBlock()}))
	assert.NotNil(t, SuggestionIDs(nil))
}

func TestCommentChangeAllowed_ParagraphSplit(t *testing.T) {
	t.Parallel()

	before := []automerge.Span{
		paragraphBlock(),
		{Type: automerge.SpanTypeText, Text: "HelloWorld"},
	}
	split := []automerge.Span{
		paragraphBlock(),
		{Type: automerge.SpanTypeText, Text: "Hello"},
		splitBlock("s1", suggestionSplitStructural),
		{Type: automerge.SpanTypeText, Text: "World"},
	}

	assert.True(t, CommentChangeAllowed(before, split, map[string]bool{"s1": true}))
	assert.False(t, CommentChangeAllowed(before, split, map[string]bool{}))
	assert.False(t, CommentChangeAllowed(split, before, map[string]bool{"s1": true}))
}

func TestDecideSuggestionSpans_AcceptAndReject(t *testing.T) {
	t.Parallel()

	spans := []automerge.Span{
		{Type: automerge.SpanTypeText, Text: "old", Marks: map[string]any{SuggestionDeleteMark: `{"id":"s1"}`}},
		{Type: automerge.SpanTypeText, Text: "new", Marks: map[string]any{SuggestionInsertMark: `{"id":"s1"}`}},
	}

	accepted, changed := decideSuggestionSpans(spans, "s1", true)
	require.True(t, changed)
	require.Len(t, accepted, 1)
	assert.Equal(t, "new", accepted[0].Text)
	assert.Empty(t, accepted[0].Marks)

	rejected, changed := decideSuggestionSpans(spans, "s1", false)
	require.True(t, changed)
	require.Len(t, rejected, 1)
	assert.Equal(t, "old", rejected[0].Text)
	assert.Empty(t, rejected[0].Marks)
}

func TestDecideSuggestionSpans_Splits(t *testing.T) {
	t.Parallel()

	insertion := []automerge.Span{
		paragraphBlock(),
		{Type: automerge.SpanTypeText, Text: "Hello"},
		splitBlock("s1", suggestionSplitInsertion),
		{Type: automerge.SpanTypeText, Text: "there", Marks: map[string]any{SuggestionInsertMark: `{"id":"s1"}`}},
	}

	rejected, changed := decideSuggestionSpans(insertion, "s1", false)
	require.True(t, changed)
	require.Len(t, rejected, 2)
	assert.Equal(t, automerge.SpanTypeBlock, rejected[0].Type)
	assert.Equal(t, "Hello", rejected[1].Text)

	diagram := []automerge.Span{
		paragraphBlock(),
		{Type: automerge.SpanTypeText, Text: "Scope"},
		{
			Type: automerge.SpanTypeBlock,
			Block: map[string]any{
				"type": "code-block",
				"attrs": map[string]any{
					"language":              "mermaid",
					suggestionSplitAttr:     "s1",
					suggestionSplitKindAttr: suggestionSplitInsertion,
				},
			},
		},
		paragraphBlock(),
		{Type: automerge.SpanTypeText, Text: "Next"},
	}

	withoutDiagram, changed := decideSuggestionSpans(diagram, "s1", false)
	require.True(t, changed)
	require.Len(t, withoutDiagram, 4)
	assert.Equal(t, "paragraph", withoutDiagram[0].Block["type"])
	assert.Equal(t, "Scope", withoutDiagram[1].Text)
	assert.Equal(t, "paragraph", withoutDiagram[2].Block["type"])
	assert.Equal(t, "Next", withoutDiagram[3].Text)

	structural := []automerge.Span{
		paragraphBlock(),
		{Type: automerge.SpanTypeText, Text: "Hello"},
		splitBlock("s1", suggestionSplitStructural),
		{Type: automerge.SpanTypeText, Text: "World"},
	}

	merged, changed := decideSuggestionSpans(structural, "s1", false)
	require.True(t, changed)
	require.Len(t, merged, 3)
	assert.Equal(t, "Hello", merged[1].Text)
	assert.Equal(t, "World", merged[2].Text)

	accepted, changed := decideSuggestionSpans(structural, "s1", true)
	require.True(t, changed)
	require.Len(t, accepted, 4)
	_, kind := suggestionSplit(accepted[2])
	assert.Empty(t, kind)
	assert.Equal(t, "World", accepted[3].Text)

	quote := []automerge.Span{
		paragraphBlock(),
		{Type: automerge.SpanTypeText, Text: "Hello", Marks: map[string]any{SuggestionInsertMark: `{"id":"s1"}`}},
		splitBlock("s1", suggestionSplitInsertion),
		{Type: automerge.SpanTypeText, Text: "there", Marks: map[string]any{SuggestionInsertMark: `{"id":"s1"}`}},
	}
	assert.Equal(t, "Hello\nthere", SuggestionQuote(quote, "s1"))
	assert.True(t, HasOpenSuggestions([]automerge.Span{splitBlock("s1", suggestionSplitStructural)}))

	projected := ProjectAcceptedSpans(structural)
	require.Len(t, projected, 3)
	assert.Equal(t, "Hello", projected[1].Text)
	assert.Equal(t, "World", projected[2].Text)
}

func TestDecideSuggestionSpans_DeletedLine(t *testing.T) {
	t.Parallel()

	before := []automerge.Span{
		paragraphBlock(),
		{Type: automerge.SpanTypeText, Text: "Hello"},
		paragraphBlock(),
		{Type: automerge.SpanTypeText, Text: "World"},
	}
	deleted := []automerge.Span{
		paragraphBlock(),
		{Type: automerge.SpanTypeText, Text: "Hello"},
		splitBlock("s1", suggestionSplitDeletion),
		{Type: automerge.SpanTypeText, Text: "World"},
	}

	assert.True(t, CommentChangeAllowed(before, deleted, map[string]bool{"s1": true}))
	assert.False(t, CommentChangeAllowed(before, deleted, map[string]bool{}))
	assert.Equal(t, "\n", SuggestionQuote(deleted, "s1"))

	accepted, changed := decideSuggestionSpans(deleted, "s1", true)
	require.True(t, changed)
	require.Len(t, accepted, 3)
	assert.Equal(t, "Hello", accepted[1].Text)
	assert.Equal(t, "World", accepted[2].Text)

	rejected, changed := decideSuggestionSpans(deleted, "s1", false)
	require.True(t, changed)
	require.Len(t, rejected, 4)
	_, kind := suggestionSplit(rejected[2])
	assert.Empty(t, kind)
	assert.Equal(t, "World", rejected[3].Text)

	projected := ProjectAcceptedSpans(deleted)
	require.Len(t, projected, 4)
	_, projectedKind := suggestionSplit(projected[2])
	assert.Empty(t, projectedKind)
}

func TestApplySuggestionDecision_ClearsDeletedLine(t *testing.T) {
	t.Parallel()

	actorID, err := automerge.NewActorID()
	require.NoError(t, err)

	document, err := automerge.New(actorID)
	require.NoError(t, err)
	t.Cleanup(func() { _ = document.Close() })

	require.NoError(t, writeSpans(
		document,
		`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Hello"}]},{"type":"paragraph","content":[{"type":"text","text":"World"}]}]}`,
		true,
	))

	spans, err := BodySpans(document)
	require.NoError(t, err)

	marked := false

	for index, span := range spans {
		if span.Type != automerge.SpanTypeBlock {
			continue
		}

		if span.Block["type"] != "paragraph" {
			continue
		}

		// The following paragraph carries the deleted line break.
		if !marked && index > 0 {
			spans[index].Block = withSuggestionSplit(span.Block, "s1", suggestionSplitDeletion)
			marked = true
		}
	}

	require.True(t, marked)
	require.NoError(t, WriteBodySpans(document, spans))
	_, err = document.Commit("Suggest deleted line", time.Now())
	require.NoError(t, err)

	stored, err := BodySpans(document)
	require.NoError(t, err)

	var storedKind string

	for _, span := range stored {
		id, kind := suggestionSplit(span)
		if id == "s1" {
			storedKind = kind
		}
	}

	require.Equal(t, suggestionSplitDeletion, storedKind)

	changed, err := ApplySuggestionDecision(document, "s1", false)
	require.NoError(t, err)
	require.True(t, changed)

	rejected, err := BodySpans(document)
	require.NoError(t, err)

	for _, span := range rejected {
		id, kind := suggestionSplit(span)
		assert.Empty(t, id)
		assert.Empty(t, kind)
	}

	assert.Equal(t, "Hello", rejectedText(rejected, 0))
	assert.Equal(t, "World", rejectedText(rejected, 1))
}

func withSuggestionSplit(block map[string]any, id string, kind string) map[string]any {
	next := copyMap(block)
	attrs, _ := next["attrs"].(map[string]any)
	nextAttrs := copyMap(attrs)
	nextAttrs[suggestionSplitAttr] = id
	nextAttrs[suggestionSplitKindAttr] = kind
	next["attrs"] = nextAttrs

	return next
}

func rejectedText(spans []automerge.Span, paragraph int) string {
	seen := -1

	var text string

	for _, span := range spans {
		if span.Type == automerge.SpanTypeBlock {
			seen++

			continue
		}

		if seen == paragraph {
			text += span.Text
		}
	}

	return text
}

func paragraphBlock() automerge.Span {
	return automerge.Span{
		Type:  automerge.SpanTypeBlock,
		Block: map[string]any{"type": "paragraph"},
	}
}

func splitBlock(id string, kind string) automerge.Span {
	return automerge.Span{
		Type: automerge.SpanTypeBlock,
		Block: map[string]any{
			"type": "paragraph",
			"attrs": map[string]any{
				suggestionSplitAttr:     id,
				suggestionSplitKindAttr: kind,
			},
		},
	}
}

func TestQuoteCursors_ResolvesAFullParagraph(t *testing.T) {
	t.Parallel()

	actorID, err := automerge.NewActorID()
	require.NoError(t, err)

	document, err := automerge.New(actorID)
	require.NoError(t, err)

	defer func() { _ = document.Close() }()

	const body = "Keep this sentence."

	require.NoError(t, writeSpans(
		document,
		`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Keep this sentence."}]}]}`,
		true,
	))
	_, err = document.Commit("Set document content", time.Now())
	require.NoError(t, err)

	start, end, err := QuoteCursors(document, body, 0)
	require.NoError(t, err)
	require.NotEmpty(t, start)
	require.NotEmpty(t, end)

	text, err := document.Text("body")
	require.NoError(t, err)

	startPos, err := text.CursorPosition(start)
	require.NoError(t, err)
	endPos, err := text.CursorPosition(end)
	require.NoError(t, err)
	assert.Equal(t, uint32(0), startPos)
	assert.Equal(t, utf16Len(body), endPos)

	start, end, err = QuoteCursors(document, "this", 0)
	require.NoError(t, err)
	startPos, err = text.CursorPosition(start)
	require.NoError(t, err)
	endPos, err = text.CursorPosition(end)
	require.NoError(t, err)
	assert.Equal(t, utf16Len("Keep "), startPos)
	assert.Equal(t, utf16Len("Keep this"), endPos)
}

func TestQuoteCursors_ResolvesAcrossParagraphs(t *testing.T) {
	t.Parallel()

	actorID, err := automerge.NewActorID()
	require.NoError(t, err)

	document, err := automerge.New(actorID)
	require.NoError(t, err)

	defer func() { _ = document.Close() }()

	require.NoError(t, writeSpans(
		document,
		`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"First"}]},{"type":"paragraph","content":[{"type":"text","text":"Second"}]}]}`,
		true,
	))
	_, err = document.Commit("Set document content", time.Now())
	require.NoError(t, err)

	start, end, err := QuoteCursors(document, "First\nSecond", 0)
	require.NoError(t, err)

	text, err := document.Text("body")
	require.NoError(t, err)

	startPos, err := text.CursorPosition(start)
	require.NoError(t, err)
	endPos, err := text.CursorPosition(end)
	require.NoError(t, err)

	spans, err := BodySpans(document)
	require.NoError(t, err)

	quoted := textBetween(spans, startPos, endPos)
	assert.Equal(t, "FirstSecond", quoted)

	start, end, err = QuoteCursors(document, "st\nSe", 0)
	require.NoError(t, err)
	startPos, err = text.CursorPosition(start)
	require.NoError(t, err)
	endPos, err = text.CursorPosition(end)
	require.NoError(t, err)
	assert.Equal(t, "stSe", textBetween(spans, startPos, endPos))
}

func TestDecidedSuggestionCursors(t *testing.T) {
	t.Parallel()

	const body = "Keep the first part."

	cases := []struct {
		name        string
		quote       string
		replacement string
		accept      bool
		wantKept    string
		wantAt      uint32
	}{
		{
			name:        "accepting keeps the inserted text",
			quote:       "first",
			replacement: "opening",
			accept:      true,
			wantKept:    "opening",
		},
		{
			name:        "rejecting keeps the deleted text",
			quote:       "first",
			replacement: "opening",
			accept:      false,
			wantKept:    "first",
		},
		{
			name:        "nothing survives an accepted deletion",
			quote:       "first ",
			replacement: "",
			accept:      true,
			wantAt:      utf16Len("Keep the first "),
		},
		{
			name:        "nothing survives a rejected insertion",
			quote:       "first",
			replacement: "first and only",
			accept:      false,
			wantAt:      utf16Len("Keep the first and only"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			document := suggestionDocument(t, `{"type":"doc","content":[`+paragraphJSON(body)+`]}`)
			require.NoError(t, ApplySuggestionEdit(document, suggestionEditID, tc.quote, tc.replacement, 0))

			spans := bodySpans(t, document)
			start, end, err := DecidedSuggestionCursors(document, spans, suggestionEditID, tc.accept)
			require.NoError(t, err)

			text, err := document.Text("body")
			require.NoError(t, err)

			startPos, err := text.CursorPosition(start)
			require.NoError(t, err)
			endPos, err := text.CursorPosition(end)
			require.NoError(t, err)

			if tc.wantKept != "" {
				assert.Equal(t, tc.wantKept, textBetween(spans, startPos, endPos))

				return
			}

			assert.Equal(t, tc.wantAt, startPos)
			assert.Equal(t, tc.wantAt, endPos)
		})
	}
}

func TestDecidedSuggestionCursors_UnknownSuggestion(t *testing.T) {
	t.Parallel()

	document := suggestionDocument(t, `{"type":"doc","content":[`+paragraphJSON("Plain text.")+`]}`)

	_, _, err := DecidedSuggestionCursors(document, bodySpans(t, document), suggestionEditID, true)
	require.ErrorIs(t, err, ErrSuggestionNotInDocument)
}

func TestQuoteCursorsIgnoringWhitespace(t *testing.T) {
	t.Parallel()

	actorID, err := automerge.NewActorID()
	require.NoError(t, err)

	document, err := automerge.New(actorID)
	require.NoError(t, err)

	defer func() { _ = document.Close() }()

	require.NoError(t, writeSpans(
		document,
		`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Back up the data daily."}]},{"type":"paragraph","content":[{"type":"text","text":"Test the backups. Back up the data again."}]}]}`,
		true,
	))
	_, err = document.Commit("Set document content", time.Now())
	require.NoError(t, err)

	text, err := document.Text("body")
	require.NoError(t, err)

	spans, err := BodySpans(document)
	require.NoError(t, err)

	quoted := func(start []byte, end []byte) string {
		startPos, err := text.CursorPosition(start)
		require.NoError(t, err)
		endPos, err := text.CursorPosition(end)
		require.NoError(t, err)

		return textBetween(spans, startPos, endPos)
	}

	_, _, err = QuoteCursors(document, "daily. Test", 0)
	require.ErrorIs(t, err, ErrQuoteNotFound, "the exact lookup keeps the paragraph break")

	start, end, err := QuoteCursorsIgnoringWhitespace(document, "daily. Test", 0)
	require.NoError(t, err)
	assert.Equal(t, "daily.Test", quoted(start, end), "a space matches the paragraph break")

	start, end, err = QuoteCursorsIgnoringWhitespace(document, "Back up\nthe  data", 1)
	require.NoError(t, err)
	assert.Equal(t, "Back up the data", quoted(start, end), "a line break matches a space")

	startPos, err := text.CursorPosition(start)
	require.NoError(t, err)
	assert.Greater(t, startPos, uint32(len("Back up the data daily.")), "the second occurrence is in the second paragraph")

	_, _, err = QuoteCursorsIgnoringWhitespace(document, "Back up the data", 2)
	require.ErrorIs(t, err, ErrQuoteNotFound)

	_, _, err = QuoteCursorsIgnoringWhitespace(document, " \n ", 0)
	require.ErrorIs(t, err, ErrQuoteNotFound)

	start, end, err = QuoteCursorsIgnoringWhitespace(document, "Test\u2028the\u0085backups.", 0)
	require.NoError(t, err)
	assert.Equal(t, "Test the backups.", quoted(start, end), "any Unicode space separates words")
}

func textBetween(spans []automerge.Span, start uint32, end uint32) string {
	selected := make([]uint16, 0, end-start)

	var absolute uint32

	for _, span := range spans {
		if span.Type != automerge.SpanTypeText {
			continue
		}

		for _, unit := range utf16.Encode([]rune(span.Text)) {
			if absolute >= start && absolute < end {
				selected = append(selected, unit)
			}

			absolute++
		}
	}

	return string(utf16.Decode(selected))
}

func TestMaterialize_DropsInsertionsAndOmitsSuggestionMarks(t *testing.T) {
	t.Parallel()

	actorID, err := automerge.NewActorID()
	require.NoError(t, err)

	document, err := automerge.New(actorID)
	require.NoError(t, err)

	defer func() { _ = document.Close() }()

	require.NoError(t, writeSpans(
		document,
		`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Keep gone"}]}]}`,
		true,
	))

	spans, err := BodySpans(document)
	require.NoError(t, err)

	var block automerge.Span

	for _, span := range spans {
		if span.Type == automerge.SpanTypeBlock {
			block = span
			break
		}
	}

	require.Equal(t, automerge.SpanTypeBlock, block.Type)

	require.NoError(t, WriteBodySpans(document, []automerge.Span{
		block,
		{Type: automerge.SpanTypeText, Text: "Keep "},
		{
			Type: automerge.SpanTypeText,
			Text: "gone",
			Marks: map[string]any{
				SuggestionDeleteMark: `{"id":"s1"}`,
			},
		},
		{
			Type: automerge.SpanTypeText,
			Text: "inserted",
			Marks: map[string]any{
				SuggestionInsertMark: `{"id":"s1"}`,
			},
		},
	}))
	_, err = document.Commit("Suggest", time.Now())
	require.NoError(t, err)

	stored, err := BodySpans(document)
	require.NoError(t, err)
	require.True(t, HasOpenSuggestions(stored))

	content, err := materialize(context.Background(), document)
	require.NoError(t, err)
	assert.Contains(t, content, "Keep ")
	assert.Contains(t, content, "gone")
	assert.NotContains(t, content, "inserted")
	assert.False(t, strings.Contains(content, SuggestionInsertMark))
	assert.False(t, strings.Contains(content, SuggestionDeleteMark))
}

func TestReviewEphemeralFrame_UsesBareDocumentID(t *testing.T) {
	t.Parallel()

	documentID := gid.New(gid.NilTenant, coredata.DocumentEntityType)
	frame, err := reviewEphemeralFrame(documentID)
	require.NoError(t, err)

	message, err := collabpkg.DecodeMessage(frame)
	require.NoError(t, err)

	assert.Equal(t, collabpkg.DeriveDocumentID(documentID.String()), message.DocumentID)
	assert.NotContains(t, message.DocumentID, "automerge:")

	var payload map[string]string
	require.NoError(t, cbor.Unmarshal(message.Data, &payload))
	assert.Equal(t, "document-review", payload["kind"])
}
