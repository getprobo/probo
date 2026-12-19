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
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"go.probo.inc/probo/pkg/automerge"
	"go.probo.inc/probo/pkg/collaboration"
	"go.probo.inc/probo/pkg/gid"
)

// clockSkew is how far apart a version and the change it was taken at, or
// the audit entry of its publish, may be.
const clockSkew = 10 * time.Minute

type (
	version struct {
		id        gid.GID
		major     int
		minor     int
		content   string
		createdAt time.Time
		heads     []byte
	}

	// anchor is the comment or suggestion anchor of one row.
	anchor struct {
		ID    gid.GID `json:"id"`
		Start []byte  `json:"start"`
		End   []byte  `json:"end"`
	}

	// author is who a rebuilt change is credited to. A zero identityID
	// leaves the change unattributed.
	author struct {
		identityID gid.GID
		profileID  *gid.GID
		source     string
	}

	newActor struct {
		actorID automerge.ActorID
		author  author
	}

	relinked struct {
		version *version
		outcome string
		heads   []byte
		source  string
	}

	rebuildInput struct {
		old         *automerge.Document
		versions    []*version
		legacy      []*version
		authors     map[gid.GID]author
		oldActors   map[string]author
		threads     []anchor
		suggestions []anchor
	}

	rebuildResult struct {
		skipReason  string
		document    *automerge.Document
		actors      []newActor
		versions    []relinked
		threads     []anchor
		suggestions []anchor
		oldHeads    []automerge.Hash
		newHeads    []automerge.Hash
		replayed    int
		lost        int
		reconciled  bool
	}

	// builder writes a linear history into main. Each write happens on the
	// writer of the actor making it, caught up with main first and merged
	// back after, so every change sits on top of the previous one.
	builder struct {
		main    *automerge.Document
		writers map[string]*automerge.Document
		actors  []newActor
	}
)

func (b *builder) close() {
	for _, writer := range b.writers {
		_ = writer.Close()
	}
}

func (b *builder) writer(key string, a author) (*automerge.Document, error) {
	if writer, ok := b.writers[key]; ok {
		return writer, nil
	}

	actorID, err := automerge.NewActorID()
	if err != nil {
		return nil, fmt.Errorf("cannot create actor: %w", err)
	}

	writer, err := b.main.Fork(actorID)
	if err != nil {
		return nil, fmt.Errorf("cannot fork rebuilt document: %w", err)
	}

	b.writers[key] = writer
	b.actors = append(b.actors, newActor{actorID: actorID, author: a})

	return writer, nil
}

// write applies apply on the writer and commits it at at. It returns false
// when apply failed, leaving the document as it was.
func (b *builder) write(
	writer *automerge.Document,
	message string,
	at time.Time,
	apply func(*automerge.Document) error,
) (bool, error) {
	if _, err := writer.Merge(b.main); err != nil {
		return false, fmt.Errorf("cannot catch writer up: %w", err)
	}

	if err := apply(writer); err != nil {
		if _, err := writer.Rollback(); err != nil {
			return false, fmt.Errorf("cannot roll back failed write: %w", err)
		}

		return false, nil
	}

	if _, err := writer.Commit(message, at); err != nil {
		if errors.Is(err, automerge.ErrNoOperations) {
			return true, nil
		}

		return false, fmt.Errorf("cannot commit rebuilt change: %w", err)
	}

	if _, err := b.main.Merge(writer); err != nil {
		return false, fmt.Errorf("cannot merge rebuilt change: %w", err)
	}

	return true, nil
}

// legacyVersions returns the unlinked versions created before the first
// change of the history, in version order, or why there are none.
func legacyVersions(versions []*version, changes []automerge.ChangeInfo) ([]*version, string) {
	var first time.Time

	for _, change := range changes {
		if !change.Time.IsZero() && (first.IsZero() || change.Time.Before(first)) {
			first = change.Time
		}
	}

	if first.IsZero() {
		return nil, "history is empty or has no timestamps"
	}

	var legacy []*version

	for _, v := range versions {
		if len(v.heads) == 0 && v.createdAt.Before(first) {
			legacy = append(legacy, v)
		}
	}

	if len(legacy) == 0 {
		return nil, "no unlinked version predates the history"
	}

	slices.SortStableFunc(
		legacy,
		func(a, b *version) int {
			if a.major != b.major {
				return a.major - b.major
			}

			if a.minor != b.minor {
				return a.minor - b.minor
			}

			return a.createdAt.Compare(b.createdAt)
		},
	)

	return legacy, ""
}

// rebuild builds a new history for in.old: one change per legacy version,
// then every state of the old history replayed on top. It checks that the
// result reads exactly as the live document, then works out where every
// version and anchor goes. A non-empty skipReason means the document must be
// left alone. The caller closes result.document.
func rebuild(in rebuildInput) (*rebuildResult, error) {
	result := &rebuildResult{}

	oldHeads, err := in.old.Heads()
	if err != nil {
		return nil, fmt.Errorf("cannot read heads: %w", err)
	}

	result.oldHeads = oldHeads

	liveContent, err := collaboration.MaterializeAcceptedAtHeads(in.old, oldHeads)
	if err != nil {
		result.skipReason = fmt.Sprintf("live content does not render: %v", err)
		return result, nil
	}

	liveSpans, err := collaboration.SpansAtHeads(in.old, oldHeads)
	if err != nil {
		result.skipReason = fmt.Sprintf("live content does not render: %v", err)
		return result, nil
	}

	changes, err := in.old.ChangeHistory()
	if err != nil {
		return nil, fmt.Errorf("cannot read change history: %w", err)
	}

	actorID, err := automerge.NewActorID()
	if err != nil {
		return nil, fmt.Errorf("cannot create actor: %w", err)
	}

	main, err := automerge.New(actorID)
	if err != nil {
		return nil, fmt.Errorf("cannot create rebuilt document: %w", err)
	}

	b := &builder{main: main, writers: map[string]*automerge.Document{}}
	defer b.close()

	ok := false
	defer func() {
		if !ok {
			_ = main.Close()
		}
	}()

	// The legacy versions, each by its own actor credited to its author.
	prefix := map[gid.GID][]automerge.Hash{}
	created := false

	for _, v := range in.legacy {
		writer, err := b.writer("version:"+v.id.String(), in.authors[v.id])
		if err != nil {
			return nil, err
		}

		content := v.content

		wrote, err := b.write(
			writer,
			fmt.Sprintf("Version %d.%d", v.major, v.minor),
			v.createdAt,
			func(d *automerge.Document) error { return collaboration.WriteContent(d, content, !created) },
		)
		if err != nil {
			return nil, err
		}

		created = created || wrote
		if !created {
			continue
		}

		if prefix[v.id], err = main.Heads(); err != nil {
			return nil, fmt.Errorf("cannot read rebuilt heads: %w", err)
		}
	}

	if !created {
		result.skipReason = "no legacy version could be written"
		return result, nil
	}

	// The old history. The state after a change is the document at every
	// change up to it, so concurrent edits come out as they were merged.
	// Spans are written with WriteBodySpans, which keeps suggestion marks
	// from growing when someone types at their edge.
	mapping := make(map[automerge.Hash][]automerge.Hash, len(changes))
	lossy := map[automerge.Hash]bool{}
	seen := make([]automerge.Hash, 0, len(changes))

	for _, change := range changes {
		seen = append(seen, change.Hash)

		writer, err := b.writer("actor:"+string(change.Actor), in.oldActors[string(change.Actor)])
		if err != nil {
			return nil, err
		}

		wrote := false

		spans, err := collaboration.SpansAtHeads(in.old, seen)
		if err == nil {
			wrote, err = b.write(
				writer,
				"Replay",
				change.Time,
				func(d *automerge.Document) error { return collaboration.WriteBodySpans(d, spans) },
			)
			if err != nil {
				return nil, err
			}
		}

		if wrote {
			result.replayed++
		} else {
			lossy[change.Hash] = true
			result.lost++
		}

		if mapping[change.Hash], err = main.Heads(); err != nil {
			return nil, fmt.Errorf("cannot read rebuilt heads: %w", err)
		}
	}

	// Land on the live content if the replay fell short of it.
	before, err := main.Heads()
	if err != nil {
		return nil, fmt.Errorf("cannot read rebuilt heads: %w", err)
	}

	writer, err := b.writer("reconcile", author{})
	if err != nil {
		return nil, err
	}

	if _, err := b.write(
		writer,
		"Reconcile",
		time.Now(),
		func(d *automerge.Document) error { return collaboration.WriteBodySpans(d, liveSpans) },
	); err != nil {
		return nil, err
	}

	if result.newHeads, err = main.Heads(); err != nil {
		return nil, fmt.Errorf("cannot read rebuilt heads: %w", err)
	}

	result.reconciled = !sameHashes(before, result.newHeads)

	if reason := sameBody(main, result.newHeads, liveContent, liveSpans); reason != "" {
		result.skipReason = reason
		return result, nil
	}

	if result.versions, result.skipReason, err = relink(in, main, prefix, mapping, lossy); err != nil || result.skipReason != "" {
		return result, err
	}

	if result.threads, err = moveAnchors(in.old, main, in.threads); err != nil {
		return nil, err
	}

	if result.suggestions, err = moveAnchors(in.old, main, in.suggestions); err != nil {
		return nil, err
	}

	result.document = main
	result.actors = b.actors
	ok = true

	return result, nil
}

// sameBody checks that the rebuilt document reads exactly as the live one:
// the same accepted content, and the same spans with every mark, open
// suggestions included. It returns why not, or "".
func sameBody(rebuilt *automerge.Document, heads []automerge.Hash, content string, spans []automerge.Span) string {
	got, err := collaboration.MaterializeAcceptedAtHeads(rebuilt, heads)
	if err != nil {
		return fmt.Sprintf("rebuilt content does not render: %v", err)
	}

	if got != content {
		return "rebuilt content differs from the live content"
	}

	gotSpans, err := collaboration.SpansAtHeads(rebuilt, heads)
	if err != nil {
		return fmt.Sprintf("rebuilt spans cannot be read: %v", err)
	}

	if !spansEqual(spans, gotSpans) {
		return "rebuilt spans differ from the live spans"
	}

	return ""
}

// spansEqual compares spans with adjacent text runs carrying the same marks
// joined, so two ways of splitting the same run compare equal.
func spansEqual(a, b []automerge.Span) bool {
	left, err := json.Marshal(joinSpans(a))
	if err != nil {
		return false
	}

	right, err := json.Marshal(joinSpans(b))
	if err != nil {
		return false
	}

	return bytes.Equal(left, right)
}

func joinSpans(spans []automerge.Span) []automerge.Span {
	joined := make([]automerge.Span, 0, len(spans))

	for _, span := range spans {
		if n := len(joined); n > 0 && span.Type == automerge.SpanTypeText && joined[n-1].Type == automerge.SpanTypeText {
			left, _ := json.Marshal(joined[n-1].Marks)
			right, _ := json.Marshal(span.Marks)

			if bytes.Equal(left, right) {
				joined[n-1].Text += span.Text
				continue
			}
		}

		joined = append(joined, span)
	}

	return joined
}

// relink ties every version to the rebuilt history. A legacy version tags
// its own change. A version on one change of the old history follows it,
// since the replay wrote that exact state. A version on a merge, or on a
// state the replay could not write, is matched to the rebuilt state with the
// same content. Other versions were not in the history and keep their heads.
// A version that was in the history and cannot be placed stops the rebuild.
func relink(
	in rebuildInput,
	rebuilt *automerge.Document,
	prefix map[gid.GID][]automerge.Hash,
	mapping map[automerge.Hash][]automerge.Hash,
	lossy map[automerge.Hash]bool,
) ([]relinked, string, error) {
	changes, err := rebuilt.ChangeHistory()
	if err != nil {
		return nil, "", fmt.Errorf("cannot read rebuilt history: %w", err)
	}

	contents := map[automerge.Hash]string{}
	contentAt := func(hash automerge.Hash) string {
		if content, ok := contents[hash]; ok {
			return content
		}

		content, err := collaboration.MaterializeAcceptedAtHeads(rebuilt, []automerge.Hash{hash})
		if err != nil {
			content = ""
		}

		contents[hash] = content

		return content
	}

	isLegacy := map[gid.GID]bool{}
	for _, v := range in.legacy {
		isLegacy[v.id] = true
	}

	out := make([]relinked, 0, len(in.versions))

	for _, v := range in.versions {
		entry := relinked{version: v, outcome: "unmatched", heads: v.heads}

		if isLegacy[v.id] {
			entry.source = in.authors[v.id].source
			entry.heads = nil

			if heads, ok := prefix[v.id]; ok {
				entry.outcome = "prefix"
				entry.heads = collaboration.EncodeHeads(heads)
			}

			out = append(out, entry)

			continue
		}

		heads, err := collaboration.DecodeHeads(v.heads)
		known := err == nil && len(heads) > 0

		for _, head := range heads {
			if _, ok := mapping[head]; !ok {
				known = false
			}
		}

		if !known {
			out = append(out, entry)
			continue
		}

		if len(heads) == 1 && !lossy[heads[0]] {
			entry.outcome = "remapped"
			entry.heads = collaboration.EncodeHeads(mapping[heads[0]])
			out = append(out, entry)

			continue
		}

		want, err := collaboration.MaterializeAcceptedAtHeads(in.old, heads)
		if err != nil {
			return out, fmt.Sprintf("version %d.%d does not render in the old history", v.major, v.minor), nil
		}

		// The last rebuilt state with the same content, preferring one made
		// no later than the version.
		var match, late *automerge.Hash

		for i := range changes {
			if contentAt(changes[i].Hash) != want {
				continue
			}

			if !changes[i].Time.After(v.createdAt.Add(clockSkew)) {
				match = &changes[i].Hash
			} else if late == nil {
				late = &changes[i].Hash
			}
		}

		if match == nil {
			match = late
		}

		if match == nil {
			return out, fmt.Sprintf("version %d.%d cannot be placed in the rebuilt history", v.major, v.minor), nil
		}

		entry.outcome = "matched"
		entry.heads = collaboration.EncodeHeads([]automerge.Hash{*match})
		out = append(out, entry)
	}

	return out, "", nil
}

// moveAnchors moves anchors to the same position in the rebuilt document.
// Both documents hold the same text, so a position in one is the same place
// in the other. Start and end cursors, empty anchors and cursors that do not
// resolve are kept. It returns the anchors that moved.
func moveAnchors(old, rebuilt *automerge.Document, anchors []anchor) ([]anchor, error) {
	oldText, err := old.Text("body")
	if err != nil {
		return nil, fmt.Errorf("cannot get old body: %w", err)
	}

	newText, err := rebuilt.Text("body")
	if err != nil {
		return nil, fmt.Errorf("cannot get rebuilt body: %w", err)
	}

	move := func(cursor []byte) ([]byte, error) {
		if len(cursor) == 0 || bytes.Equal(cursor, automerge.StartCursor()) || bytes.Equal(cursor, automerge.EndCursor()) {
			return cursor, nil
		}

		position, err := oldText.CursorPosition(automerge.Cursor(cursor))
		if err != nil {
			return cursor, nil
		}

		return collaboration.TextCursor(newText, position)
	}

	var moved []anchor

	for _, a := range anchors {
		start, err := move(a.Start)
		if err != nil {
			return nil, fmt.Errorf("cannot move anchor of %s: %w", a.ID, err)
		}

		end, err := move(a.End)
		if err != nil {
			return nil, fmt.Errorf("cannot move anchor of %s: %w", a.ID, err)
		}

		if !bytes.Equal(start, a.Start) || !bytes.Equal(end, a.End) {
			moved = append(moved, anchor{ID: a.ID, Start: start, End: end})
		}
	}

	return moved, nil
}

func sameHashes(a, b []automerge.Hash) bool {
	if len(a) != len(b) {
		return false
	}

	set := make(map[automerge.Hash]bool, len(a))
	for _, hash := range a {
		set[hash] = true
	}

	for _, hash := range b {
		if !set[hash] {
			return false
		}
	}

	return true
}
