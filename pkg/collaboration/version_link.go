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
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/automerge"
	automergeprosemirror "go.probo.inc/probo/pkg/automerge/prosemirror"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/richtext"
)

const (
	// versionLinkClockSkew absorbs the gap between the client clock stamped
	// on a change and the server clock stamped on the version.
	versionLinkClockSkew = 10 * time.Minute
)

type (
	// VersionLink is the outcome of tying one legacy version to the history.
	VersionLink struct {
		VersionID gid.GID
		Major     int
		Minor     int
		// Heads are the encoded heads the version was linked to. Nil when no
		// state of the history matches the version content.
		Heads []byte
	}

	renderAt func(heads []automerge.Hash) (string, error)

	stateDigest [sha256.Size]byte

	// stateDigests renders each state of the history at most once, however
	// many versions are matched against it, and keeps a digest of it instead
	// of the content.
	stateDigests struct {
		render  renderAt
		digests map[automerge.Hash]stateDigest
		failed  map[automerge.Hash]struct{}
		first   error
	}
)

func newStateDigests(render renderAt) *stateDigests {
	return &stateDigests{
		render:  render,
		digests: make(map[automerge.Hash]stateDigest),
		failed:  make(map[automerge.Hash]struct{}),
	}
}

func (d *stateDigests) at(hash automerge.Hash) (stateDigest, bool) {
	if digest, ok := d.digests[hash]; ok {
		return digest, true
	}

	if _, ok := d.failed[hash]; ok {
		return stateDigest{}, false
	}

	rendered, err := d.render([]automerge.Hash{hash})
	if err != nil {
		d.failed[hash] = struct{}{}
		if d.first == nil {
			d.first = err
		}

		return stateDigest{}, false
	}

	digest := sha256.Sum256([]byte(rendered))
	d.digests[hash] = digest

	return digest, true
}

// LinkVersionHeads ties the versions of a document that predate the link to
// the revision of the history whose content they hold. A version is linked to
// the state after the change that reproduces its content, the closest one to
// the time it was created. A version that matches no state is left unlinked
// and stays out of the history. With dryRun nothing is written.
func (s *Service) LinkVersionHeads(
	ctx context.Context,
	scope coredata.Scoper,
	documentID gid.GID,
	dryRun bool,
) ([]VersionLink, error) {
	var versions coredata.DocumentVersions

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return versions.LoadWithoutCollaborationHeadsByDocumentID(ctx, conn, scope, documentID)
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot load unlinked document versions: %w", err)
	}

	if len(versions) == 0 {
		return nil, nil
	}

	opened, err := s.Open(ctx, scope, documentID)
	if err != nil {
		if errors.Is(err, ErrDocumentCollaborationNotFound) {
			return unlinkedVersions(versions), nil
		}

		return nil, fmt.Errorf("cannot open collaboration to link versions: %w", err)
	}

	defer func() { _ = opened.Document.Close() }()

	changes, err := opened.Document.ChangeHistory()
	if err != nil {
		return nil, fmt.Errorf("cannot read collaboration change history: %w", err)
	}

	states := newStateDigests(
		func(heads []automerge.Hash) (string, error) {
			return materializeAcceptedAtHeads(opened.Document, heads)
		},
	)

	links := make([]VersionLink, len(versions))

	for i, version := range versions {
		links[i] = VersionLink{
			VersionID: version.ID,
			Major:     version.Major,
			Minor:     version.Minor,
		}

		hash, ok, err := matchVersionChange(version.Content, version.CreatedAt, changes, states)
		if err != nil {
			return links, fmt.Errorf("cannot match version %s to the history: %w", version.ID, err)
		}

		if !ok {
			continue
		}

		links[i].Heads = encodeHeads([]automerge.Hash{hash})

		if dryRun {
			continue
		}

		version.CollaborationHeads = links[i].Heads

		err = s.pg.WithConn(
			ctx,
			func(ctx context.Context, conn pg.Querier) error {
				return version.UpdateCollaborationHeads(ctx, conn, scope)
			},
		)
		if err != nil {
			return links, fmt.Errorf("cannot link version %s to the history: %w", version.ID, err)
		}
	}

	return links, nil
}

func unlinkedVersions(versions coredata.DocumentVersions) []VersionLink {
	links := make([]VersionLink, len(versions))
	for i, version := range versions {
		links[i] = VersionLink{VersionID: version.ID, Major: version.Major, Minor: version.Minor}
	}

	return links
}

// matchVersionChange finds the change after which the document reads as
// content. It starts from the last change made before the version was created
// and walks back, then forward, so the closest state wins. A state that cannot
// be rendered is not a match and does not stop the search. When no state of
// the history renders at all, the first render error is returned: the
// history is unreadable, which is not the same as a version matching nothing.
func matchVersionChange(
	content string,
	createdAt time.Time,
	changes []automerge.ChangeInfo,
	states *stateDigests,
) (automerge.Hash, bool, error) {
	if len(changes) == 0 {
		return automerge.Hash{}, false, nil
	}

	start := 0

	for i, change := range changes {
		if !change.Time.IsZero() && change.Time.After(createdAt.Add(versionLinkClockSkew)) {
			break
		}

		start = i
	}

	want := sha256.Sum256([]byte(content))

	try := func(index int) bool {
		digest, ok := states.at(changes[index].Hash)
		return ok && digest == want
	}

	for i := start; i >= 0; i-- {
		if try(i) {
			return changes[i].Hash, true, nil
		}
	}

	for i := start + 1; i < len(changes); i++ {
		if try(i) {
			return changes[i].Hash, true, nil
		}
	}

	if len(states.failed) == len(changes) {
		return automerge.Hash{}, false, fmt.Errorf("cannot render any state of the history: %w", states.first)
	}

	return automerge.Hash{}, false, nil
}

// materializeAcceptedAtHeads renders the document at heads the way a version
// is taken: suggestions that are still open are left out.
func materializeAcceptedAtHeads(
	document *automerge.Document,
	heads []automerge.Hash,
) (string, error) {
	spans, err := spansAtHeads(document, heads)
	if err != nil {
		return "", err
	}

	content, err := automergeprosemirror.Render(ProjectAcceptedSpans(spans))
	if err != nil {
		return "", fmt.Errorf("cannot render collaboration spans at heads: %w", err)
	}

	content, err = richtext.DocumentSchema.Sanitize(content)
	if err != nil {
		return "", fmt.Errorf("cannot sanitize collaboration content at heads: %w", err)
	}

	return content, nil
}
