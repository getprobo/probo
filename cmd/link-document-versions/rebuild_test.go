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

package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/automerge"
	"go.probo.inc/probo/pkg/collaboration"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

var base = time.Unix(2_000_000, 0).UTC()

func paragraph(text string) string {
	encoded, _ := json.Marshal(text)

	return `{"type":"paragraph","content":[{"type":"text","text":` + string(encoded) + `}]}`
}

func doc(blocks ...string) string {
	return `{"type":"doc","content":[` + strings.Join(blocks, ",") + `]}`
}

func tableRow(cellType string, texts ...string) string {
	cells := make([]string, 0, len(texts))
	for _, text := range texts {
		cells = append(cells, `{"type":"`+cellType+`","content":[`+paragraph(text)+`]}`)
	}

	return `{"type":"tableRow","content":[` + strings.Join(cells, ",") + `]}`
}

// fixture is a document whose CRDT was seeded at hour 3 from the content of
// version 3, while versions 1 and 2 were published before it.
type fixture struct {
	tenantID gid.TenantID
	old      *automerge.Document
	versions []*version
	editor   []byte
}

func newFixture(t *testing.T) *fixture {
	t.Helper()

	editor, err := automerge.NewActorID()
	require.NoError(t, err)

	old, err := automerge.New(editor)
	require.NoError(t, err)
	t.Cleanup(func() { _ = old.Close() })

	for i, text := range []string{"three", "three edited", "four"} {
		require.NoError(t, collaboration.WriteContent(old, doc(paragraph(text)), i == 0))

		_, err := old.Commit("edit", base.Add(time.Duration(3+i)*time.Hour))
		require.NoError(t, err)
	}

	changes, err := old.ChangeHistory()
	require.NoError(t, err)

	tenantID := gid.NewTenantID()
	v := func(major int, content string, hour int, heads []automerge.Hash) *version {
		return &version{
			id:        gid.New(tenantID, coredata.DocumentVersionEntityType),
			major:     major,
			content:   content,
			createdAt: base.Add(time.Duration(hour)*time.Hour + time.Minute),
			heads:     collaboration.EncodeHeads(heads),
		}
	}

	return &fixture{
		tenantID: tenantID,
		old:      old,
		editor:   editor[:],
		versions: []*version{
			v(1, doc(paragraph("one")), 1, nil),
			v(2, doc(paragraph("two")), 2, nil),
			v(3, render(t, old, []automerge.Hash{changes[0].Hash}), 3, []automerge.Hash{changes[0].Hash}),
			v(4, render(t, old, []automerge.Hash{changes[2].Hash}), 5, []automerge.Hash{changes[2].Hash}),
		},
	}
}

func (f *fixture) input(t *testing.T) rebuildInput {
	t.Helper()

	changes, err := f.old.ChangeHistory()
	require.NoError(t, err)

	legacy, reason := legacyVersions(f.versions, changes)
	require.Empty(t, reason)

	in := rebuildInput{
		old:      f.old,
		versions: f.versions,
		legacy:   legacy,
		authors:  map[gid.GID]author{},
		oldActors: map[string]author{
			string(f.editor): {identityID: gid.New(f.tenantID, coredata.IdentityEntityType)},
		},
	}

	for _, v := range legacy {
		in.authors[v.id] = author{identityID: gid.New(f.tenantID, coredata.IdentityEntityType), source: "audit_log"}
	}

	return in
}

func mustRebuild(t *testing.T, in rebuildInput) *rebuildResult {
	t.Helper()

	result, err := rebuild(in)
	require.NoError(t, err)
	require.Empty(t, result.skipReason)
	t.Cleanup(func() { _ = result.document.Close() })

	return result
}

func render(t *testing.T, document *automerge.Document, heads []automerge.Hash) string {
	t.Helper()

	content, err := collaboration.MaterializeAcceptedAtHeads(document, heads)
	require.NoError(t, err)

	return content
}

func renderEncoded(t *testing.T, document *automerge.Document, encoded []byte) string {
	t.Helper()

	heads, err := collaboration.DecodeHeads(encoded)
	require.NoError(t, err)

	return render(t, document, heads)
}

// renderContent renders content the way the CRDT holds it.
func renderContent(t *testing.T, content string) string {
	t.Helper()

	actorID, err := automerge.NewActorID()
	require.NoError(t, err)

	seeded, err := automerge.New(actorID)
	require.NoError(t, err)
	t.Cleanup(func() { _ = seeded.Close() })

	require.NoError(t, collaboration.WriteContent(seeded, content, true))
	_, err = seeded.Commit("seed", time.Now())
	require.NoError(t, err)

	heads, err := seeded.Heads()
	require.NoError(t, err)

	return render(t, seeded, heads)
}

func assertSameBody(t *testing.T, want, got *automerge.Document) {
	t.Helper()

	wantSpans, err := collaboration.BodySpans(want)
	require.NoError(t, err)

	gotSpans, err := collaboration.BodySpans(got)
	require.NoError(t, err)

	assert.True(t, spansEqual(wantSpans, gotSpans), "bodies differ:\nwant %v\ngot  %v", wantSpans, gotSpans)
}

func TestLegacyVersions(t *testing.T) {
	t.Parallel()

	f := newFixture(t)

	changes, err := f.old.ChangeHistory()
	require.NoError(t, err)

	legacy, reason := legacyVersions(f.versions, changes)
	require.Empty(t, reason)
	require.Len(t, legacy, 2)
	assert.Equal(t, 1, legacy[0].major)
	assert.Equal(t, 2, legacy[1].major)

	_, reason = legacyVersions(f.versions[2:], changes)
	assert.Equal(t, "no unlinked version predates the history", reason)

	_, reason = legacyVersions(f.versions, nil)
	assert.Equal(t, "history is empty or has no timestamps", reason)
}

func TestRebuildPutsLegacyVersionsInTheHistory(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	result := mustRebuild(t, f.input(t))

	outcomes := map[int]string{}
	for i, v := range result.versions {
		outcomes[v.version.major] = v.outcome

		require.NotNil(t, v.heads, "version %d", v.version.major)

		want := renderContent(t, f.versions[i].content)
		if len(f.versions[i].heads) > 0 {
			want = renderEncoded(t, f.old, f.versions[i].heads)
		}

		assert.Equal(t, want, renderEncoded(t, result.document, v.heads), "version %d", v.version.major)
	}

	assert.Equal(t, map[int]string{1: "prefix", 2: "prefix", 3: "remapped", 4: "remapped"}, outcomes)

	// Two legacy versions then the three edits, in time order, and no
	// reconcile change since the replay reached the live content.
	changes, err := result.document.ChangeHistory()
	require.NoError(t, err)
	require.Len(t, changes, 5)
	assert.False(t, result.reconciled)
	assert.Equal(t, 3, result.replayed)
	assert.Zero(t, result.lost)

	for i := 1; i < len(changes); i++ {
		assert.False(t, changes[i].Time.Before(changes[i-1].Time))
	}

	assert.Equal(t, render(t, f.old, result.oldHeads), render(t, result.document, result.newHeads))
}

func TestRebuildAttributesEveryChange(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	in := f.input(t)
	result := mustRebuild(t, in)

	byActor := map[string]gid.GID{}
	counts := map[gid.GID]int{}

	for _, actor := range result.actors {
		assert.NotEqual(t, f.editor, actor.actorID[:], "old actors are never reused")

		byActor[string(actor.actorID[:])] = actor.author.identityID
		counts[actor.author.identityID]++
	}

	for _, a := range in.authors {
		assert.Equal(t, 1, counts[a.identityID], "each legacy version has its own attributed actor")
	}

	editor := in.oldActors[string(f.editor)].identityID

	changes, err := result.document.ChangeHistory()
	require.NoError(t, err)

	for _, change := range changes[len(in.legacy):] {
		assert.Equal(t, editor, byActor[string(change.Actor)], "the old editor keeps their attribution")
	}
}

func TestRebuildReplaysConcurrentEdits(t *testing.T) {
	t.Parallel()

	f := newFixture(t)

	var forks []*automerge.Document

	for _, text := range []string{"left four", "four right"} {
		actorID, err := automerge.NewActorID()
		require.NoError(t, err)

		fork, err := f.old.Fork(actorID)
		require.NoError(t, err)
		t.Cleanup(func() { _ = fork.Close() })

		require.NoError(t, collaboration.WriteContent(fork, doc(paragraph(text)), false))
		_, err = fork.Commit(text, base.Add(6*time.Hour))
		require.NoError(t, err)

		forks = append(forks, fork)
	}

	for _, fork := range forks {
		_, err := f.old.Merge(fork)
		require.NoError(t, err)
	}

	merged, err := f.old.Heads()
	require.NoError(t, err)
	require.Len(t, merged, 2)

	f.versions = append(f.versions, &version{
		id:        gid.New(f.tenantID, coredata.DocumentVersionEntityType),
		major:     5,
		content:   render(t, f.old, merged),
		createdAt: base.Add(7 * time.Hour),
		heads:     collaboration.EncodeHeads(merged),
	})

	result := mustRebuild(t, f.input(t))

	last := result.versions[len(result.versions)-1]
	require.Equal(t, 5, last.version.major)
	require.Equal(t, "matched", last.outcome)
	assert.Equal(t, render(t, f.old, merged), renderEncoded(t, result.document, last.heads))
	assert.Zero(t, result.lost)
	assert.False(t, result.reconciled, "the replay reaches the merged state on its own")
}

func TestRebuildMovesCommentAnchors(t *testing.T) {
	t.Parallel()

	f := newFixture(t)

	start, end, err := collaboration.QuoteCursors(f.old, "four", 0)
	require.NoError(t, err)

	quoted := anchor{ID: gid.New(f.tenantID, coredata.DocumentCommentThreadEntityType), Start: start, End: end}
	whole := anchor{
		ID:    gid.New(f.tenantID, coredata.DocumentCommentThreadEntityType),
		Start: automerge.StartCursor(),
		End:   automerge.EndCursor(),
	}

	in := f.input(t)
	in.threads = []anchor{quoted, whole}

	result := mustRebuild(t, in)

	require.Len(t, result.threads, 1, "start and end cursors do not move")
	require.Equal(t, quoted.ID, result.threads[0].ID)

	oldText, err := f.old.Text("body")
	require.NoError(t, err)

	newText, err := result.document.Text("body")
	require.NoError(t, err)

	for _, pair := range [][2][]byte{{start, result.threads[0].Start}, {end, result.threads[0].End}} {
		want, err := oldText.CursorPosition(automerge.Cursor(pair[0]))
		require.NoError(t, err)

		got, err := newText.CursorPosition(automerge.Cursor(pair[1]))
		require.NoError(t, err)

		assert.Equal(t, want, got)
	}
}

func TestRebuildKeepsOpenSuggestions(t *testing.T) {
	t.Parallel()

	f := newFixture(t)

	content := doc(
		paragraph("Hello world"),
		paragraph("Make me bold"),
		paragraph("Turn me into a heading"),
		`{"type":"table","content":[`+tableRow("tableHeader", "Right", "Access")+`,`+tableRow("tableCell", "Read", "Yes")+`]}`,
	)

	require.NoError(t, collaboration.WriteContent(f.old, content, false))
	_, err := f.old.Commit("content", base.Add(6*time.Hour))
	require.NoError(t, err)

	commit := func() {
		if _, err := f.old.Commit("suggest", base.Add(7*time.Hour)); err != nil {
			require.ErrorIs(t, err, automerge.ErrNoOperations)
		}
	}

	require.NoError(t, collaboration.ApplySuggestionEdit(f.old, "s-edit", "world", "there", 0))
	commit()
	require.NoError(t, collaboration.ApplySuggestionFormat(f.old, "s-format", collaboration.FormatSuggestion{
		Mark:   collaboration.FormatSuggestionBold,
		Action: collaboration.FormatSuggestionAdd,
		Quote:  "Make me bold",
	}))
	commit()
	require.NoError(t, collaboration.ApplyBlock(f.old, collaboration.BlockChange{
		Operation:    collaboration.BlockSet,
		Quote:        "Turn me into a heading",
		Block:        collaboration.BlockKindHeading,
		Level:        2,
		SuggestionID: "s-block",
	}))
	commit()
	require.NoError(t, collaboration.ApplyTableSuggestion(f.old, "s-table", collaboration.TableSuggestion{
		Operation: collaboration.TableSuggestionInsertRow,
		Quote:     "Read",
		Cells:     []string{"Write", "No"},
	}))
	commit()

	spans, err := collaboration.BodySpans(f.old)
	require.NoError(t, err)
	require.True(t, collaboration.HasOpenSuggestions(spans))

	result := mustRebuild(t, f.input(t))
	rebuilt := result.document

	assert.Zero(t, result.lost)
	assertSameBody(t, f.old, rebuilt)

	// Typing right after a suggested insertion must not stretch it.
	for _, document := range []*automerge.Document{f.old, rebuilt} {
		text, err := document.Text("body")
		require.NoError(t, err)

		raw, err := text.String()
		require.NoError(t, err)

		index := strings.Index(raw, "there")
		require.GreaterOrEqual(t, index, 0)

		position := uint32(len(utf16.Encode([]rune(raw[:index] + "there"))))

		require.NoError(t, text.Splice(position, 0, "!"))

		_, err = document.Commit("type", time.Now())
		require.NoError(t, err)
	}

	typed, err := collaboration.BodySpans(rebuilt)
	require.NoError(t, err)

	found := false

	for _, span := range typed {
		if span.Type == automerge.SpanTypeText && strings.Contains(span.Text, "!") {
			found = true

			assert.NotContains(t, span.Marks, collaboration.SuggestionInsertMark, "typing at the edge does not extend the suggestion")
		}
	}

	assert.True(t, found)

	assertSameBody(t, f.old, rebuilt)

	for _, decision := range []struct {
		id     string
		accept bool
	}{
		{"s-edit", true},
		{"s-format", false},
		{"s-block", true},
		{"s-table", false},
	} {
		for _, document := range []*automerge.Document{f.old, rebuilt} {
			changed, err := collaboration.ApplySuggestionDecision(document, decision.id, decision.accept)
			require.NoError(t, err)
			require.True(t, changed, decision.id)
		}

		assertSameBody(t, f.old, rebuilt)
	}

	spans, err = collaboration.BodySpans(rebuilt)
	require.NoError(t, err)
	assert.False(t, collaboration.HasOpenSuggestions(spans))
}
