---
name: delete-comment
description: Classify, delete and tag code comments so every remaining comment is either a decision record (FTR:) or a known shortcut (FIX:), and keep the untagged-comment ratchet going down. Use when cleaning up comments in an area, when commentlint or the ESLint comment-tag rule fails, or when asked to rerun the comment inventory.
---

# delete-comment

Every comment in this repository falls in one of four categories. Only two
of them survive, and they carry a tag so readers and tools can tell them
apart.

| Category | What it is | Action |
|---|---|---|
| Tautology | Restates the code, the symbol name or the signature (`// Create user`, `// newFoo creates a new Foo`, `// 30 seconds`) | Delete |
| Stale | Describes code that is not there any more (renamed symbol, removed behaviour) | Delete, or fix the reference when only the name drifted |
| Decision Record | The why: a trade-off, invariant, vendor quirk, spec constraint, unit, ordering rule, pointer to code that must stay in sync | Keep, prefix with `FTR:` |
| Excuse | A shortcut to fix later: TODO, FIXME, HACK, workaround, "for now", "remove once" | Keep, prefix with `FIX:` (replacing the TODO/FIXME/NOTE marker) |

Use the comment syntax of the language: `// FTR: ...`, `# FIX: ...`,
`-- FTR: ...`, `/* FTR: ... */`, `{{/* FTR: ... */}}`. In a JSDoc block the
tag goes on the first content line (`/**\n * FTR: ...`). In a group of
adjacent line comments only the first line carries the tag.

## Exemptions

These comments are never deleted, never tagged, and not counted by the
ratchet. Both `commentlint` and the ESLint rule skip them.

- License headers.
- Directives and tool pragmas: `//go:`, `//nolint`, `// +build`, `#nosec`,
  `eslint-disable`, `@ts-expect-error`, `prettier-ignore`,
  `trufflehog:ignore`, `gitleaks:allow`, `nosemgrep`, `NOSONAR`,
  shellcheck, `yaml-language-server`, JSDoc blocks that open with a tag
  (`/** @internal */`, `/** @type ... */`), and similar.
- Generated code: files with a `Code generated ... DO NOT EDIT` or
  `@generated` header, gqlgen/mcpgen boilerplate in resolver files,
  `__generated__/`, `dist/`, `vendor/`, `node_modules/`, `testdata/`.
- SQL migrations (`**/migrations/*.sql`): never edited.
- The retired-entity-type placeholders of `pkg/gid` (comments on blank
  `_` constants, see [`contrib/claude/gid.md`](../../../contrib/claude/gid.md)).
- Go doc comments on exported identifiers and package docs, and JSDoc on
  exports. A prefix would break godoc and staticcheck conventions, so they
  are documentation, not commentary.
- `Deprecated:` / `@deprecated` notes.
- Config documentation: Helm `values*.yaml`, `.env*` and `*.example` files,
  ignore files (`.gitignore`, `.dockerignore`, ...), `Caddyfile`.
- Make help text (`target: ## description`).
- Go example output (`// Output:`).

## Tooling

| Piece | Where | What it does |
|---|---|---|
| `commentlint` | `internal/commentlint`, `internal/cmd/commentlint` | Scans Go (go/ast) and SQL, YAML, shell, Makefile, CSS, GraphQL, Terraform, templates, Swift, ... (line scanner). Ratchet check, baseline update, listing, comment-only verification |
| `probo/comment-tag` | `packages/eslint-config/src/commentConfigs.ts` | Same rule for TS/TSX/JS in the ESLint-linted packages |
| Go/other baseline | `internal/commentlint/baseline.json` | Untagged comments allowed per area (`pkg/iam`, `apps/console`, `.github`, ...) |
| ESLint baseline | `eslint-suppressions.json` | Bulk suppressions of `probo/comment-tag`, per file |
| Extraction and review scripts | `.claude/skills/delete-comment/scripts/` | Inventory, heuristic classification, review batches, apply |

### Ratchet

- `make lint-comments` fails when an area holds more untagged comments than
  its baseline, and also when it holds fewer (so the baseline is lowered in
  the same change). With `COMMENTS_DIFF=<rev>` it also fails on any
  untagged comment that touches a line added since `<rev>`; CI passes the
  pull request base.
- ESLint fails on a new untagged comment in a file that has no suppression
  left, and on stale suppressions ("There are suppressions left that do
  not occur anymore").
- After deleting or tagging comments run `make comments-baseline`. It
  rewrites `baseline.json` and prunes `eslint-suppressions.json`. It refuses
  to raise an area; `go run ./internal/cmd/commentlint update
  -allow-increase` exists for moving code between areas, and should be
  rare and explained in the commit message.
- `go run ./internal/cmd/commentlint list [path...]` prints the untagged
  comments of a path, `list -all` includes exempt and tagged ones.

## Writing a new comment

First ask whether the code can say it instead (a better name, a smaller
function, a typed constant). If a comment is still needed, it is either a
decision record (`FTR:`) or a shortcut (`FIX:`). A comment that is
neither is a tautology: do not write it. See
[`.cursor/rules/code-comments.mdc`](../../../.cursor/rules/code-comments.mdc).

## Cleaning up an area

Run everything from the repository root. Pick a scope (`pkg/iam`,
`apps/console`, or nothing for the whole repository) and a scratch
directory outside the repository.

1. **Extract and classify.**

   ```bash
   .claude/skills/delete-comment/scripts/run.sh /tmp/comments "" pkg/iam
   ```

   This dumps every comment as JSON lines (`commentlint dump` for Go and
   other languages, `extract_ts.mjs` for TS/JS), then `classify.py`
   assigns a heuristic category to each untagged, non-exempt comment and
   writes `comments.json` and a summary. The second argument is an
   optional CSV of manual labels (`key,category`) that override the
   heuristic. Keys are `sha1(file + "\n" + text)[:12]`, stable as long as
   the comment text and file do not change.

2. **Review.** The heuristic is about 87% precise for Tautology and
   Decision Record and must not be applied alone.

   ```bash
   python3 .claude/skills/delete-comment/scripts/batches.py --out /tmp/comments --area pkg/iam
   ```

   writes `batches/batch-NN.txt` without the heuristic label. Give each
   batch, with [`review.md`](review.md), to a reviewer (a person or a
   subagent). Each reviewer writes `decisions/batch-NN.csv` with
   `key,DELETE|FTR|FIX|KEEP[,note]`. `sample.py` and `evaluate.py`
   measure the heuristic against a labelled sample when tuning
   `classify.py`.

3. **Hand-check what the tools cannot.** Stale comments need a person:
   confirm the referenced symbol is really gone (`rg`), then delete the
   comment, or fix the name when only the reference drifted. Write
   hand-verified overrides as `key,!ACTION` (for example `abc123def456,!FTR`).

4. **Apply.**

   ```bash
   python3 .claude/skills/delete-comment/scripts/apply.py \
     --comments /tmp/comments/comments.json \
     --decisions /tmp/comments/decisions/*.csv overrides.csv \
     --report /tmp/comments/actions.csv
   ```

   By default a decision only applies when the heuristic agrees with the
   reviewer (DELETE needs Tautology or Stale, FTR needs Decision Record,
   FIX needs Excuse or Decision Record). Disagreements stay untouched and
   untagged, so they remain in the baseline for a later pass. JSX comments
   are never deleted, and a column of trailing comments is only changed
   when every comment in it gets the same action.

5. **Verify that only comments changed.**

   ```bash
   go run ./internal/cmd/commentlint verify -rev HEAD
   node .claude/skills/delete-comment/scripts/extract_ts.mjs --verify HEAD
   ```

   The first compares Go token streams (and comment-stripped text or
   decoded YAML for other languages); the second compares TypeScript
   token streams. Both must report zero files with code changes. Then
   run `make go-fmt`, `make lint` and the tests of touched packages:
   removing a comment line can trip `wsl` when the comment was separating
   two statements, which a blank line fixes.

6. **Lower the baselines** with `make comments-baseline` and commit them
   with the cleanup.
