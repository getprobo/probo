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

// Command link-document-versions ties the document versions that predate the
// link to the document history to the revision they were taken at.
//
// A version is a tag on a revision of the document's CRDT history. Versions
// published before the link existed carry no heads, so each one is matched to
// the state of the history that reproduces its content. A version that matches
// no state stays unlinked and does not appear in the history.
//
// With -rebuild, a document that still has versions older than its history,
// because they were published before its CRDT existed, gets its history
// rebuilt: one revision per legacy version, then every state of the existing
// history replayed on top by new actors credited to the same people, so every
// version appears in the history. The live content, open suggestions
// included, must come out identical or the document is skipped. Before a
// document is written, its old state goes to a file in -backup-dir, and
// -restore <file> puts it back.
//
// Run -rebuild while nobody is editing: an editor left open through the
// rebuild still holds the old history and can sync it back.
package main

import (
	"context"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"os"
	"slices"

	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/collaboration"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/proboctl/pgconn"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	var (
		pgDSN           string
		dryRun          bool
		continueOnError bool
		rebuild         bool
		backupDir       string
		restore         string
		documentFilter  string
	)

	flag.StringVar(
		&pgDSN,
		"pg-dsn",
		os.Getenv("DATABASE_URL"),
		"PostgreSQL connection URL (default: DATABASE_URL env)",
	)
	flag.BoolVar(&dryRun, "dry-run", false, "report the matches without writing")
	flag.BoolVar(
		&continueOnError,
		"continue-on-error",
		false,
		"keep going when a document fails; exit non-zero if any failed",
	)
	flag.BoolVar(
		&rebuild,
		"rebuild",
		false,
		"rebuild the history of documents whose versions predate it",
	)
	flag.StringVar(&backupDir, "backup-dir", "", "directory for the backups -rebuild writes (required with -rebuild)")
	flag.StringVar(
		&restore,
		"restore",
		"",
		"put back the state held in a backup file written by -rebuild, then exit",
	)
	flag.StringVar(&documentFilter, "document", "", "only process this document id")
	flag.Parse()

	if pgDSN == "" {
		return fmt.Errorf("set -pg-dsn or DATABASE_URL")
	}

	ctx := context.Background()

	pgClient, err := pgconn.NewPgClientFromDSN(pgDSN)
	if err != nil {
		return fmt.Errorf("cannot create pg client: %w", err)
	}

	if restore != "" {
		if dryRun {
			return fmt.Errorf("-restore cannot be combined with -dry-run")
		}

		documentID, err := restoreBackup(ctx, pgClient, restore)
		if err != nil {
			return err
		}

		fmt.Printf("restored %s\n", documentID)

		return nil
	}

	if rebuild && !dryRun && backupDir == "" {
		return fmt.Errorf("set -backup-dir to rebuild")
	}

	service := collaboration.NewService(pgClient, log.NewLogger())

	documentIDs, err := listDocumentIDs(ctx, pgClient)
	if err != nil {
		return err
	}

	if documentFilter != "" {
		documentID, err := gid.ParseGID(documentFilter)
		if err != nil {
			return fmt.Errorf("cannot parse -document: %w", err)
		}

		documentIDs = slices.DeleteFunc(
			documentIDs,
			func(id gid.GID) bool { return id != documentID },
		)
		if len(documentIDs) == 0 {
			return fmt.Errorf("document %s has no unlinked version", documentID)
		}
	}

	var (
		matched   int
		unmatched int
		failures  int
		rebuilt   int
		skipped   int
	)

	for _, documentID := range documentIDs {
		scope := coredata.NewScopeFromObjectID(documentID)

		links, err := service.LinkVersionHeads(ctx, scope, documentID, dryRun)
		if err != nil {
			fmt.Fprintf(os.Stderr, "document %s: %v\n", documentID, err)

			failures++
			if !continueOnError {
				return fmt.Errorf("stopped after %d failure(s)", failures)
			}

			continue
		}

		pending := 0

		for _, link := range links {
			if link.Heads == nil {
				pending++

				fmt.Printf("unmatched %s %d.%d (document %s)\n", link.VersionID, link.Major, link.Minor, documentID)

				continue
			}

			matched++

			verb := "linked"
			if dryRun {
				verb = "would link"
			}

			fmt.Printf("%s %s %d.%d to %s\n", verb, link.VersionID, link.Major, link.Minor, hex.EncodeToString(link.Heads))
		}

		// The regular match compares content as stored, so a version saved
		// with the same document written another way is missed. Try again
		// once both are written the same way.
		if pending > 0 {
			links, err := linkByContent(ctx, pgClient, service, documentID, dryRun)
			if err != nil {
				fmt.Fprintf(os.Stderr, "document %s: cannot link by content: %v\n", documentID, err)

				failures++
				if !continueOnError {
					return fmt.Errorf("stopped after %d failure(s)", failures)
				}

				unmatched += pending

				continue
			}

			for _, link := range links {
				if len(link.heads) == 0 {
					fmt.Printf("cannot match %s %d.%d by content: %s\n", link.version.id, link.version.major, link.version.minor, link.reason)
					continue
				}

				pending--
				matched++

				verb := "linked"
				if dryRun {
					verb = "would link"
				}

				fmt.Printf(
					"%s %s %d.%d by content to %s\n",
					verb,
					link.version.id,
					link.version.major,
					link.version.minor,
					hex.EncodeToString(link.heads),
				)
			}
		}

		if !rebuild || pending == 0 {
			unmatched += pending

			continue
		}

		result, err := rebuildDocument(ctx, pgClient, service, documentID, backupDir, dryRun)
		if err != nil {
			fmt.Fprintf(os.Stderr, "document %s: cannot rebuild: %v\n", documentID, err)

			unmatched += pending
			failures++

			if !continueOnError {
				return fmt.Errorf("stopped after %d failure(s)", failures)
			}

			continue
		}

		if result.skipReason != "" {
			skipped++

			fmt.Printf("skipped %s: %s\n", documentID, result.skipReason)

			unmatched += pending

			continue
		}

		rebuilt++

		switch {
		case result.created && dryRun:
			fmt.Printf("would create history of %s\n", documentID)
		case result.created:
			fmt.Printf("created history of %s\n", documentID)
		default:
			verb := "rebuilt"
			if dryRun {
				verb = "would rebuild"
			}

			fmt.Printf(
				"%s %s: %d changes replayed, %d states lost, reconciled %t\n",
				verb,
				documentID,
				result.replayed,
				result.lost,
				result.reconciled,
			)
		}

		for _, v := range result.versions {
			if len(v.heads) == 0 {
				unmatched++
			}

			line := fmt.Sprintf("  %s %d.%d %s", v.outcome, v.version.major, v.version.minor, v.version.id)
			if v.source != "" {
				line += " author " + v.source
			}

			fmt.Println(line)
		}
	}

	fmt.Printf("done: %d matched, %d unmatched, %d failed\n", matched, unmatched, failures)

	if rebuild {
		fmt.Printf("rebuild: %d rebuilt, %d skipped\n", rebuilt, skipped)
	}

	if failures > 0 {
		return fmt.Errorf("%d document(s) failed", failures)
	}

	return nil
}

// createHistory creates the history of a document that has none, from its
// versions and its current content. With dryRun, or when result.skipReason
// is set, nothing is written.
func createHistory(
	ctx context.Context,
	pgClient *pg.Client,
	documentID gid.GID,
	backupDir string,
	dryRun bool,
) (*rebuildResult, error) {
	scope := coredata.NewScopeFromObjectID(documentID)

	var (
		document = &coredata.Document{}
		read     rebuildInput
		in       = createInput{authors: map[gid.GID]author{}}
		deleted  bool
	)

	err := pgClient.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := document.LoadByID(ctx, conn, scope, documentID); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					deleted = true
					return nil
				}

				return fmt.Errorf("cannot load document: %w", err)
			}

			var err error

			if read.versions, err = loadVersions(ctx, conn, documentID); err != nil {
				return err
			}

			if read.threads, err = loadAnchors(ctx, conn, "document_comment_threads", documentID); err != nil {
				return err
			}

			if read.suggestions, err = loadAnchors(ctx, conn, "document_suggestions", documentID); err != nil {
				return err
			}

			for _, v := range read.versions {
				a, err := legacyAuthor(ctx, conn, scope, documentID, document.OrganizationID, v)
				if err != nil {
					return fmt.Errorf("cannot find author of version %d.%d: %w", v.major, v.minor, err)
				}

				in.authors[v.id] = a
			}

			inheritAuthors(read.versions, in.authors)

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	// LoadByID leaves deleted documents out: they get no history.
	if deleted {
		return &rebuildResult{skipReason: "document is deleted"}, nil
	}

	// Anchors are positions in a history, so rows without one would point
	// nowhere once it exists.
	if len(read.threads) > 0 || len(read.suggestions) > 0 {
		return &rebuildResult{skipReason: "comments or suggestions without a history"}, nil
	}

	in.versions = read.versions
	in.content = document.Content
	in.updatedAt = document.UpdatedAt

	result, err := create(in)
	if err != nil || result.skipReason != "" {
		return result, err
	}

	defer func() { _ = result.document.Close() }()

	if dryRun {
		return result, nil
	}

	snapshot, err := result.document.Save()
	if err != nil {
		return nil, fmt.Errorf("cannot save created document: %w", err)
	}

	if len(snapshot) > 8*1024*1024 {
		result.skipReason = fmt.Sprintf("created document is too large (%d bytes)", len(snapshot))
		return result, nil
	}

	b := backup{
		DocumentID:   documentID.String(),
		RebuiltHeads: collaboration.EncodeHeads(result.newHeads),
		VersionHeads: make(map[string][]byte, len(read.versions)),
		Created:      true,
	}

	for _, v := range read.versions {
		b.VersionHeads[v.id.String()] = v.heads
	}

	path, err := writeBackup(backupDir, b)
	if err != nil {
		return nil, err
	}

	if err := storeCreated(ctx, pgClient, scope, documentID, document.OrganizationID, read, result, snapshot); err != nil {
		_ = os.Remove(path)

		if errors.Is(err, errMoved) {
			result.skipReason = "document was edited during the rebuild"
			return result, nil
		}

		return nil, err
	}

	fmt.Printf("backup of %s written to %s\n", documentID, path)

	return result, nil
}

// rebuildDocument rebuilds the history of one document. With dryRun, or
// when result.skipReason is set, nothing is written.
func rebuildDocument(
	ctx context.Context,
	pgClient *pg.Client,
	service *collaboration.Service,
	documentID gid.GID,
	backupDir string,
	dryRun bool,
) (*rebuildResult, error) {
	scope := coredata.NewScopeFromObjectID(documentID)

	opened, err := service.Open(ctx, scope, documentID)
	if err != nil {
		if errors.Is(err, collaboration.ErrDocumentCollaborationNotFound) {
			return createHistory(ctx, pgClient, documentID, backupDir, dryRun)
		}

		return nil, fmt.Errorf("cannot open collaboration: %w", err)
	}

	defer func() { _ = opened.Document.Close() }()

	changes, err := opened.Document.ChangeHistory()
	if err != nil {
		return nil, fmt.Errorf("cannot read change history: %w", err)
	}

	var (
		in   = rebuildInput{old: opened.Document, authors: map[gid.GID]author{}}
		skip string
	)

	err = pgClient.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			record := &coredata.CollaborationDocument{}
			if err := record.LoadByDocumentID(ctx, conn, scope, documentID); err != nil {
				return fmt.Errorf("cannot load collaboration document: %w", err)
			}

			if in.versions, err = loadVersions(ctx, conn, documentID); err != nil {
				return err
			}

			if in.threads, err = loadAnchors(ctx, conn, "document_comment_threads", documentID); err != nil {
				return err
			}

			if in.suggestions, err = loadAnchors(ctx, conn, "document_suggestions", documentID); err != nil {
				return err
			}

			if in.oldActors, err = loadOldActors(ctx, conn, scope, documentID, changes); err != nil {
				return err
			}

			if in.legacy, skip = legacyVersions(in.versions, changes); skip != "" {
				return nil
			}

			// Every version, not only the legacy ones: a change of the old
			// history nobody is credited with takes the author of the
			// version on it, and a minor version can fall back on the
			// author of an earlier one.
			for _, v := range in.versions {
				a, err := legacyAuthor(ctx, conn, scope, documentID, record.OrganizationID, v)
				if err != nil {
					return fmt.Errorf("cannot find author of version %d.%d: %w", v.major, v.minor, err)
				}

				in.authors[v.id] = a
			}

			inheritAuthors(in.versions, in.authors)

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	if skip != "" {
		return &rebuildResult{skipReason: skip}, nil
	}

	result, err := rebuild(in)
	if err != nil || result.skipReason != "" {
		return result, err
	}

	defer func() { _ = result.document.Close() }()

	if dryRun {
		return result, nil
	}

	snapshot, err := result.document.Save()
	if err != nil {
		return nil, fmt.Errorf("cannot save rebuilt document: %w", err)
	}

	if len(snapshot) > 8*1024*1024 {
		result.skipReason = fmt.Sprintf("rebuilt document is too large (%d bytes)", len(snapshot))
		return result, nil
	}

	oldSnapshot, err := opened.Document.Save()
	if err != nil {
		return nil, fmt.Errorf("cannot save old document: %w", err)
	}

	b := backup{
		DocumentID:   documentID.String(),
		Snapshot:     oldSnapshot,
		Heads:        collaboration.EncodeHeads(result.oldHeads),
		RebuiltHeads: collaboration.EncodeHeads(result.newHeads),
		VersionHeads: make(map[string][]byte, len(in.versions)),
		Threads:      in.threads,
		Suggestions:  in.suggestions,
	}

	for _, v := range in.versions {
		b.VersionHeads[v.id.String()] = v.heads
	}

	path, err := writeBackup(backupDir, b)
	if err != nil {
		return nil, err
	}

	if err := storeRebuild(ctx, pgClient, scope, documentID, opened, in, result, snapshot); err != nil {
		_ = os.Remove(path)

		if errors.Is(err, errMoved) {
			result.skipReason = "document was edited during the rebuild"
			return result, nil
		}

		return nil, err
	}

	fmt.Printf("backup of %s written to %s\n", documentID, path)

	return result, nil
}

func listDocumentIDs(ctx context.Context, pgClient *pg.Client) ([]gid.GID, error) {
	var ids []gid.GID

	err := pgClient.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		rows, err := conn.Query(
			ctx,
			`
SELECT DISTINCT document_id::text
FROM document_versions
WHERE collaboration_heads IS NULL
ORDER BY document_id;
`,
		)
		if err != nil {
			return fmt.Errorf("cannot list documents with unlinked versions: %w", err)
		}
		defer rows.Close()

		for rows.Next() {
			var raw string
			if err := rows.Scan(&raw); err != nil {
				return fmt.Errorf("cannot scan document id: %w", err)
			}

			id, err := gid.ParseGID(raw)
			if err != nil {
				return fmt.Errorf("invalid document id %q: %w", raw, err)
			}

			ids = append(ids, id)
		}

		return rows.Err()
	})
	if err != nil {
		return nil, err
	}

	return ids, nil
}
