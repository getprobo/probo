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
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/jackc/pgx/v5"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/automerge"
	"go.probo.inc/probo/pkg/collaboration"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

// publishAction is the audit log action of a version publish.
const publishAction = "core:document-version:publish"

var errMoved = errors.New("document changed since it was read")

// backup is what a document held before its rebuild. -restore puts it back.
type backup struct {
	DocumentID   string            `json:"document_id"`
	Snapshot     []byte            `json:"snapshot"`
	Heads        []byte            `json:"heads"`
	RebuiltHeads []byte            `json:"rebuilt_heads"`
	VersionHeads map[string][]byte `json:"version_heads"`
	Threads      []anchor          `json:"threads"`
	Suggestions  []anchor          `json:"suggestions"`
	// Created is set when the document had no history: restoring removes
	// the one the command created.
	Created bool `json:"created,omitempty"`
}

func loadVersions(ctx context.Context, conn pg.Querier, documentID gid.GID) ([]*version, error) {
	rows, err := conn.Query(
		ctx,
		`
SELECT id, major, minor, content, created_at, collaboration_heads
FROM document_versions
WHERE document_id = @document_id
ORDER BY created_at, id
`,
		pgx.StrictNamedArgs{"document_id": documentID},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot load versions: %w", err)
	}

	return pgx.CollectRows(
		rows,
		func(row pgx.CollectableRow) (*version, error) {
			v := &version{}

			err := row.Scan(&v.id, &v.major, &v.minor, &v.content, &v.createdAt, &v.heads)

			return v, err
		},
	)
}

// loadAnchors loads the anchors of the comment threads or suggestions of a
// document.
func loadAnchors(ctx context.Context, conn pg.Querier, table string, documentID gid.GID) ([]anchor, error) {
	rows, err := conn.Query(
		ctx,
		fmt.Sprintf(`SELECT id, anchor_start, anchor_end FROM %s WHERE document_id = @document_id ORDER BY id`, table),
		pgx.StrictNamedArgs{"document_id": documentID},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot load %s anchors: %w", table, err)
	}

	return pgx.CollectRows(
		rows,
		func(row pgx.CollectableRow) (anchor, error) {
			var a anchor

			err := row.Scan(&a.ID, &a.Start, &a.End)

			return a, err
		},
	)
}

func updateAnchor(ctx context.Context, tx pg.Tx, table string, a anchor) error {
	_, err := tx.Exec(
		ctx,
		fmt.Sprintf(`UPDATE %s SET anchor_start = @anchor_start, anchor_end = @anchor_end WHERE id = @id`, table),
		pgx.StrictNamedArgs{"id": a.ID, "anchor_start": a.Start, "anchor_end": a.End},
	)
	if err != nil {
		return fmt.Errorf("cannot update %s anchor of %s: %w", table, a.ID, err)
	}

	return nil
}

// legacyAuthor finds who made a legacy version, which carries no author: the
// person whose publish the audit log recorded on the document when the
// version was created, when exactly one person did; then the version's last
// approver. Otherwise the version stays unattributed.
func legacyAuthor(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	documentID gid.GID,
	organizationID gid.GID,
	v *version,
) (author, error) {
	rows, err := conn.Query(
		ctx,
		`
SELECT DISTINCT actor_id
FROM audit_log_entries
WHERE organization_id = @organization_id
	AND resource_id = @document_id
	AND action = @action
	AND outcome = @outcome
	AND actor_type IN (@user, @api_key)
	AND created_at BETWEEN @from AND @to
`,
		pgx.StrictNamedArgs{
			"organization_id": organizationID,
			"document_id":     documentID,
			"action":          publishAction,
			"outcome":         coredata.AuditLogOutcomeAllowed,
			"user":            coredata.AuditLogActorTypeUser,
			"api_key":         coredata.AuditLogActorTypeAPIKey,
			"from":            v.createdAt.Add(-clockSkew),
			"to":              v.createdAt.Add(clockSkew),
		},
	)
	if err != nil {
		return author{}, fmt.Errorf("cannot load publish audit entries: %w", err)
	}

	actors, err := pgx.CollectRows(rows, pgx.RowTo[gid.GID])
	if err != nil {
		return author{}, fmt.Errorf("cannot load publish audit entries: %w", err)
	}

	if len(actors) == 1 {
		profile := &coredata.MembershipProfile{}

		err := profile.LoadByIdentityIDAndOrganizationID(ctx, conn, scope, actors[0], organizationID)
		switch {
		case err == nil:
			return author{identityID: actors[0], profileID: &profile.ID, source: "audit_log"}, nil
		case errors.Is(err, coredata.ErrResourceNotFound):
			return author{identityID: actors[0], source: "audit_log"}, nil
		default:
			return author{}, fmt.Errorf("cannot load publisher profile: %w", err)
		}
	}

	var (
		profileID  gid.GID
		identityID gid.GID
	)

	err = conn.QueryRow(
		ctx,
		`
SELECT p.id, p.identity_id
FROM document_version_approval_decisions d
JOIN document_version_approval_quorums q ON q.id = d.quorum_id
JOIN iam_membership_profiles p ON p.id = d.approver_id
WHERE q.version_id = @version_id
	AND d.state = 'APPROVED'
	AND d.decided_at IS NOT NULL
ORDER BY d.decided_at DESC
LIMIT 1
`,
		pgx.StrictNamedArgs{"version_id": v.id},
	).Scan(&profileID, &identityID)
	switch {
	case err == nil:
		return author{identityID: identityID, profileID: &profileID, source: "approval"}, nil
	case errors.Is(err, pgx.ErrNoRows):
		return author{source: "none"}, nil
	default:
		return author{}, fmt.Errorf("cannot load version approval: %w", err)
	}
}

// loadOldActors loads who each actor of the old history stands for.
func loadOldActors(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	documentID gid.GID,
	changes []automerge.ChangeInfo,
) (map[string]author, error) {
	ids := make([][]byte, 0, len(changes))
	for _, change := range changes {
		ids = append(ids, change.Actor)
	}

	var actors coredata.CollaborationActors
	if err := actors.LoadByDocumentIDAndActorIDs(ctx, conn, scope, documentID, ids); err != nil {
		return nil, fmt.Errorf("cannot load collaboration actors: %w", err)
	}

	byActor := make(map[string]author, len(actors))
	for _, actor := range actors {
		byActor[string(actor.ActorID)] = author{identityID: actor.IdentityID, profileID: actor.ProfileID}
	}

	return byActor, nil
}

// writeBackup writes b under dir and returns its path.
func writeBackup(dir string, b backup) (string, error) {
	data, err := json.Marshal(b)
	if err != nil {
		return "", fmt.Errorf("cannot encode backup: %w", err)
	}

	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("cannot create backup directory: %w", err)
	}

	path := filepath.Join(dir, fmt.Sprintf("%s-%d.json", b.DocumentID, time.Now().UnixNano()))
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return "", fmt.Errorf("cannot write backup: %w", err)
	}

	return path, nil
}

// replaceState swaps the CRDT of a locked collaboration document. The change
// log offset stays monotonic, as in PutContent, so a live room never mistakes
// an old offset for a new row.
func replaceState(
	ctx context.Context,
	tx pg.Tx,
	scope coredata.Scoper,
	doc *coredata.CollaborationDocument,
	snapshot []byte,
	heads []byte,
) error {
	if err := coredata.DeleteCollaborationChangesThroughRevision(ctx, tx, scope, doc.DocumentID, doc.ChangeRevision); err != nil {
		return err
	}

	doc.Snapshot = snapshot
	doc.Heads = heads
	doc.Revision++
	doc.ChangeRevision++
	doc.SnapshotRevision = doc.ChangeRevision
	doc.UpdatedAt = time.Now()

	if err := doc.Update(ctx, tx, scope); err != nil {
		return fmt.Errorf("cannot store collaboration state: %w", err)
	}

	return nil
}

func sameEncodedHeads(a, b []byte) bool {
	left, err := collaboration.DecodeHeads(a)
	if err != nil {
		return false
	}

	right, err := collaboration.DecodeHeads(b)
	if err != nil {
		return false
	}

	return sameHashes(left, right)
}

// storeRebuild swaps in the rebuilt document and moves every version and
// anchor to it, in one transaction. It returns errMoved when the document
// changed since it was read.
func storeRebuild(
	ctx context.Context,
	pgClient *pg.Client,
	scope coredata.Scoper,
	documentID gid.GID,
	read *collaboration.DocumentCollaboration,
	in rebuildInput,
	result *rebuildResult,
	snapshot []byte,
) error {
	return pgClient.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			doc := &coredata.CollaborationDocument{}
			if err := doc.LoadByDocumentIDForUpdate(ctx, tx, scope, documentID); err != nil {
				return fmt.Errorf("cannot lock collaboration document: %w", err)
			}

			if doc.Revision != read.Revision ||
				doc.ChangeRevision != read.ChangeRevision ||
				!sameEncodedHeads(doc.Heads, collaboration.EncodeHeads(result.oldHeads)) {
				return errMoved
			}

			// A version, thread or suggestion created since the read would
			// keep pointing into the old history.
			if moved, err := rowsChanged(ctx, tx, documentID, in); err != nil || moved {
				if err != nil {
					return err
				}

				return errMoved
			}

			if err := replaceState(ctx, tx, scope, doc, snapshot, collaboration.EncodeHeads(result.newHeads)); err != nil {
				return err
			}

			for _, v := range result.versions {
				row := coredata.DocumentVersion{ID: v.version.id, CollaborationHeads: v.heads}
				if err := row.UpdateCollaborationHeads(ctx, tx, scope); err != nil {
					return fmt.Errorf("cannot relink version %s: %w", v.version.id, err)
				}
			}

			for _, a := range result.threads {
				if err := updateAnchor(ctx, tx, "document_comment_threads", a); err != nil {
					return err
				}
			}

			for _, a := range result.suggestions {
				if err := updateAnchor(ctx, tx, "document_suggestions", a); err != nil {
					return err
				}
			}

			return insertActors(ctx, tx, scope, documentID, doc.OrganizationID, result.actors)
		},
	)
}

// insertActors records who each attributed actor of the new history stands
// for.
func insertActors(
	ctx context.Context,
	tx pg.Tx,
	scope coredata.Scoper,
	documentID gid.GID,
	organizationID gid.GID,
	actors []newActor,
) error {
	for _, actor := range actors {
		if actor.author.identityID == gid.Nil {
			continue
		}

		row := coredata.CollaborationActor{
			DocumentID:     documentID,
			OrganizationID: organizationID,
			ActorID:        append([]byte(nil), actor.actorID[:]...),
			IdentityID:     actor.author.identityID,
			ProfileID:      actor.author.profileID,
			CreatedAt:      time.Now(),
		}
		if err := row.Insert(ctx, tx, scope); err != nil {
			return fmt.Errorf("cannot record actor: %w", err)
		}
	}

	return nil
}

// storeCreated stores the history created for a document that had none and
// links its versions to it, in one transaction. It returns errMoved when the
// document gained a history, a version, a comment thread or a suggestion
// since it was read.
func storeCreated(
	ctx context.Context,
	pgClient *pg.Client,
	scope coredata.Scoper,
	documentID gid.GID,
	organizationID gid.GID,
	read rebuildInput,
	result *rebuildResult,
	snapshot []byte,
) error {
	return pgClient.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if moved, err := rowsChanged(ctx, tx, documentID, read); err != nil || moved {
				if err != nil {
					return err
				}

				return errMoved
			}

			now := time.Now()
			doc := coredata.CollaborationDocument{
				DocumentID:       documentID,
				OrganizationID:   organizationID,
				Snapshot:         snapshot,
				Heads:            collaboration.EncodeHeads(result.newHeads),
				Revision:         1,
				SnapshotRevision: 1,
				ChangeRevision:   1,
				CreatedAt:        now,
				UpdatedAt:        now,
			}

			inserted, err := doc.Insert(ctx, tx, scope)
			if err != nil {
				return err
			}

			if !inserted {
				return errMoved
			}

			for _, v := range result.versions {
				if len(v.heads) == 0 {
					continue
				}

				row := coredata.DocumentVersion{ID: v.version.id, CollaborationHeads: v.heads}
				if err := row.UpdateCollaborationHeads(ctx, tx, scope); err != nil {
					return fmt.Errorf("cannot link version %s: %w", v.version.id, err)
				}
			}

			return insertActors(ctx, tx, scope, documentID, organizationID, result.actors)
		},
	)
}

// removeCreated deletes a history the command created, with its actors,
// and unlinks the versions. It refuses when the document was edited, or
// gained a version, a comment thread or a suggestion since.
func removeCreated(ctx context.Context, tx pg.Tx, scope coredata.Scoper, documentID gid.GID, b backup) error {
	doc := &coredata.CollaborationDocument{}
	if err := doc.LoadByDocumentIDForUpdate(ctx, tx, scope, documentID); err != nil {
		return fmt.Errorf("cannot lock collaboration document: %w", err)
	}

	if !sameEncodedHeads(doc.Heads, b.RebuiltHeads) {
		return fmt.Errorf("document was edited since its history was created: %w", errMoved)
	}

	versions, err := loadVersions(ctx, tx, documentID)
	if err != nil {
		return err
	}

	for _, v := range versions {
		if _, ok := b.VersionHeads[v.id.String()]; !ok {
			return fmt.Errorf("version %d.%d is newer than the history: %w", v.major, v.minor, errMoved)
		}
	}

	for _, table := range []string{"document_comment_threads", "document_suggestions"} {
		current, err := loadAnchors(ctx, tx, table, documentID)
		if err != nil {
			return err
		}

		if len(current) > 0 {
			return fmt.Errorf("%s row %s is newer than the history: %w", table, current[0].ID, errMoved)
		}
	}

	for _, table := range []string{"collaboration_changes", "collaboration_actors", "collaboration_documents"} {
		if _, err := tx.Exec(
			ctx,
			fmt.Sprintf("DELETE FROM %s WHERE document_id = @document_id", table),
			pgx.StrictNamedArgs{"document_id": documentID},
		); err != nil {
			return fmt.Errorf("cannot delete from %s: %w", table, err)
		}
	}

	for _, v := range versions {
		row := coredata.DocumentVersion{ID: v.id}
		if err := row.UpdateCollaborationHeads(ctx, tx, scope); err != nil {
			return fmt.Errorf("cannot unlink version %s: %w", v.id, err)
		}
	}

	return nil
}

// rowsChanged tells whether the document's versions, comment threads or
// suggestions are no longer the ones in.
func rowsChanged(ctx context.Context, tx pg.Tx, documentID gid.GID, in rebuildInput) (bool, error) {
	versions, err := loadVersions(ctx, tx, documentID)
	if err != nil {
		return false, err
	}

	threads, err := loadAnchors(ctx, tx, "document_comment_threads", documentID)
	if err != nil {
		return false, err
	}

	suggestions, err := loadAnchors(ctx, tx, "document_suggestions", documentID)
	if err != nil {
		return false, err
	}

	if len(versions) != len(in.versions) || len(threads) != len(in.threads) || len(suggestions) != len(in.suggestions) {
		return true, nil
	}

	known := make(map[gid.GID]bool, len(in.versions)+len(in.threads)+len(in.suggestions))

	for _, v := range in.versions {
		known[v.id] = true
	}

	for _, a := range append(append([]anchor(nil), in.threads...), in.suggestions...) {
		known[a.ID] = true
	}

	for _, v := range versions {
		if !known[v.id] {
			return true, nil
		}
	}

	for _, a := range append(threads, suggestions...) {
		if !known[a.ID] {
			return true, nil
		}
	}

	return false, nil
}

// restoreBackup puts back the state a backup file holds. It refuses when the
// document was edited, or gained a version, a comment thread or a suggestion
// since the rebuild: the backup would not cover them.
func restoreBackup(ctx context.Context, pgClient *pg.Client, path string) (gid.GID, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return gid.Nil, fmt.Errorf("cannot read backup: %w", err)
	}

	var b backup
	if err := json.Unmarshal(data, &b); err != nil {
		return gid.Nil, fmt.Errorf("cannot decode backup: %w", err)
	}

	documentID, err := gid.ParseGID(b.DocumentID)
	if err != nil {
		return gid.Nil, fmt.Errorf("invalid document id in backup: %w", err)
	}

	scope := coredata.NewScopeFromObjectID(documentID)

	err = pgClient.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if b.Created {
				return removeCreated(ctx, tx, scope, documentID, b)
			}

			doc := &coredata.CollaborationDocument{}
			if err := doc.LoadByDocumentIDForUpdate(ctx, tx, scope, documentID); err != nil {
				return fmt.Errorf("cannot lock collaboration document: %w", err)
			}

			if !sameEncodedHeads(doc.Heads, b.RebuiltHeads) {
				return fmt.Errorf("document was edited since its rebuild: %w", errMoved)
			}

			versions, err := loadVersions(ctx, tx, documentID)
			if err != nil {
				return err
			}

			for _, v := range versions {
				if _, ok := b.VersionHeads[v.id.String()]; !ok {
					return fmt.Errorf("version %d.%d is newer than the rebuild: %w", v.major, v.minor, errMoved)
				}
			}

			for table, kept := range map[string][]anchor{
				"document_comment_threads": b.Threads,
				"document_suggestions":     b.Suggestions,
			} {
				current, err := loadAnchors(ctx, tx, table, documentID)
				if err != nil {
					return err
				}

				known := make(map[gid.GID]bool, len(kept))
				for _, a := range kept {
					known[a.ID] = true
				}

				for _, a := range current {
					if !known[a.ID] {
						return fmt.Errorf("%s row %s is newer than the rebuild: %w", table, a.ID, errMoved)
					}
				}

				for _, a := range kept {
					if err := updateAnchor(ctx, tx, table, a); err != nil {
						return err
					}
				}
			}

			if err := replaceState(ctx, tx, scope, doc, b.Snapshot, b.Heads); err != nil {
				return err
			}

			for _, v := range versions {
				row := coredata.DocumentVersion{ID: v.id, CollaborationHeads: b.VersionHeads[v.id.String()]}
				if err := row.UpdateCollaborationHeads(ctx, tx, scope); err != nil {
					return fmt.Errorf("cannot restore version %s: %w", v.id, err)
				}
			}

			return nil
		},
	)

	return documentID, err
}

// contentLink is a version tied to the history by its content.
type contentLink struct {
	version *version
	heads   []byte
	reason  string
}

// linkByContent ties each unlinked version to the state of the history that
// holds its content, compared once both are written the same way. With
// dryRun, nothing is written. A version whose content cannot be read comes
// back with a reason and no heads.
func linkByContent(
	ctx context.Context,
	pgClient *pg.Client,
	service *collaboration.Service,
	documentID gid.GID,
	dryRun bool,
) ([]contentLink, error) {
	scope := coredata.NewScopeFromObjectID(documentID)

	opened, err := service.Open(ctx, scope, documentID)
	if err != nil {
		if errors.Is(err, collaboration.ErrDocumentCollaborationNotFound) {
			return nil, nil
		}

		return nil, fmt.Errorf("cannot open collaboration: %w", err)
	}

	defer func() { _ = opened.Document.Close() }()

	var versions []*version

	err = pgClient.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			versions, err = loadVersions(ctx, conn, documentID)
			return err
		},
	)
	if err != nil {
		return nil, err
	}

	var links []contentLink

	for _, v := range versions {
		if len(v.heads) > 0 {
			continue
		}

		match, err := matchByContent(opened.Document, v)
		if err != nil {
			links = append(links, contentLink{version: v, reason: err.Error()})
			continue
		}

		if match == nil {
			continue
		}

		links = append(links, contentLink{version: v, heads: collaboration.EncodeHeads([]automerge.Hash{*match})})
	}

	if dryRun {
		return links, nil
	}

	err = pgClient.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			for _, link := range links {
				if len(link.heads) == 0 {
					continue
				}

				if _, err := tx.Exec(
					ctx,
					`
UPDATE document_versions
SET collaboration_heads = @heads, updated_at = @updated_at
WHERE id = @id
	AND collaboration_heads IS NULL
`,
					pgx.StrictNamedArgs{"id": link.version.id, "heads": link.heads, "updated_at": time.Now()},
				); err != nil {
					return fmt.Errorf("cannot link version %d.%d: %w", link.version.major, link.version.minor, err)
				}
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return links, nil
}
