---
name: delete-comment
description: Classify code comments into tautologies (delete), excuses (FIX:), decision records (FTR:, only for a choice among alternatives) and documentation (left untagged), and keep the comment-finding ratchet going down. Use when cleaning up comments in an area, when commentlint or the ESLint comment-check rule fails, or when asked to rerun the comment inventory.
---

# delete-comment

Every comment in this repository gets one of four outcomes.

| Category | What it is | Action |
|---|---|---|
| Tautology / Stale | Restates the code, the symbol name or the signature (`// Create user`, `// newFoo creates a new Foo`, `// 30 seconds`), or describes code that is not there any more | Delete (or fix the reference when only a name drifted) |
| Excuse | A shortcut to fix later: TODO, FIXME, HACK, workaround, "for now", "remove once" | Keep, prefix with `FIX:` (replacing the TODO/FIXME/NOTE marker) |
| Decision Record | A decision made by the implementer: a real choice among alternatives for the code right after the comment ("we picked X over Y, and why"). The comment states or clearly implies the rejected option or the trade-off (`instead of`, `rather than`, `chose`, `not X because`) | Keep, prefix with `FTR:` |
| Documentation | Says what a block does, how it works, what a value or unit means, summarises logic, gives context or points to related code. Also explains a mechanism, constraint, invariant or rationale without a weighed alternative ("use UTC so the year is stable", "the vendor rejects X", "must run before Y") | Keep as is, no tag |

`FTR:` is strict: a comment that explains *what*, *how* or *why it works*
is documentation, even when essential. A single reason with no alternative
is not a decision. When in doubt between the two, leave it untagged.
When in doubt about deleting, keep it.

Use the comment syntax of the language: `// FTR: ...`, `# FIX: ...`,
`-- FTR: ...`, `/* FTR: ... */`, `{{/* FTR: ... */}}`. In a JSDoc block the
tag goes on the first content line (`/**\n * FTR: ...`). In a group of
adjacent line comments only the first line carries the tag.

## Exemptions

These comments are never deleted, never tagged, and never reported. Both `commentlint` and the ESLint rule skip them.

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
| `probo/comment-check` | `packages/eslint-config/src/commentConfigs.ts` | Same checks for TS/TSX/JS in the ESLint-linted packages |
| Go/other baseline | `internal/commentlint/baseline.json` | Findings allowed per area (`pkg/iam`, `apps/console`, `.github`, ...) |
| ESLint baseline | `eslint-suppressions.json` | Bulk suppressions of `probo/comment-check`, per file |
| Extraction and review scripts | `.claude/skills/delete-comment/scripts/` | Inventory, heuristic classification, review batches, apply |

### Findings

Untagged documentation is never a finding. Both tools report three things,
on every non-exempt comment:

| Finding | When | Fix |
|---|---|---|
| `invalid_tag` | The first line looks like a tag but is not exactly `FTR: <text>` or `FIX: <text>` (`ftr:`, `FIX:x`, `FTR` without colon, empty tag) | Write the tag correctly |
| `excuse` | An untagged comment starts with `TODO`, `FIXME`, `XXX` or `HACK` | Replace the marker with `FIX:` |
| `tautology` | A one-line comment of at most six significant words, every one of which appears in the line it annotates (`// Create user` above `createUser(...)`, `// 30 seconds` next to `30 * time.Second`) | Delete the comment |

The tautology check is deliberately narrow so that it almost never fires
on a useful comment; it cannot catch paraphrases, which stay a review
matter.

### Ratchet

- `make lint-comments` fails when an area holds more findings than its
  baseline, and also when it holds fewer (so the baseline is lowered in
  the same change). With `COMMENTS_DIFF=<rev>` it also fails on any
  finding that touches a line added since `<rev>`; CI passes the pull
  request base.
- ESLint fails on a new finding in a file that has no suppression left,
  and on stale suppressions ("There are suppressions left that do not
  occur anymore").
- After fixing findings run `make comments-baseline`. It
  rewrites `baseline.json` and prunes `eslint-suppressions.json`. It refuses
  to raise an area; `go run ./internal/cmd/commentlint update
  -allow-increase` exists for moving code between areas, and should be
  rare and explained in the commit message.
- `go run ./internal/cmd/commentlint list [path...]` prints the findings
  of a path, `list -all` prints every comment with its tag or exemption.

## Writing a new comment

First ask whether the code can say it instead (a better name, a smaller
function, a typed constant). If a comment is still needed, write it as
plain documentation, as `FTR:` when it records why the code that follows
was written this way rather than another, or as `FIX:` when it marks a
shortcut. Do not write a comment that restates the code. See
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
   assigns a heuristic category to each non-exempt comment (tagged ones
   keep their tag as category) and writes `comments.json` and a summary. The second argument is an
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
   `key,DELETE|FTR|FIX|DOC[,note]`. To re-review comments that already
   carry a tag, pass `--tagged FTR` (or `FIX`): the batch shows them
   without the tag, and a `DOC` decision removes it. Use two independent
   reviewers, then a third pass that must name the rejected alternative of
   each remaining `FTR`, and only keep `FTR` where all agree. `sample.py` and `evaluate.py`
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
   FIX needs Excuse or Decision Record). Disagreements stay untouched. `DOC`
   always applies: it removes `FTR:` from a tagged comment and leaves an
   untagged one alone. JSX comments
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
