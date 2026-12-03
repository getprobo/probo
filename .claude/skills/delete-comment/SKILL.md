---
name: delete-comment
description: Classify code comments into tautologies (delete), excuses (FIX:), decision records (FTR:, only for a choice among alternatives) and documentation (left untagged), and lint TS/JS comments with an ESLint rule. Use when cleaning up comments in an area, when the ESLint comment-check rule fails, or when asked to rerun the comment inventory.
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

These comments are never deleted, never tagged, and never reported. The ESLint rule and the scripts skip the ones that apply to TS/JS.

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
| `probo/comment-check` | `packages/eslint-config/src/commentConfigs.ts` | ESLint rule for TS/TSX/JS in the ESLint-linted packages, run by `make lint-js` and CI |
| Extraction and review scripts | `.claude/skills/delete-comment/scripts/` | TS/JS inventory (`extract_ts.mjs`), heuristic classification, review batches, apply, comment-only verification |

### Findings

Untagged documentation is never a finding. The ESLint rule reports three
things on every non-exempt comment:

| Finding | When | Fix |
|---|---|---|
| `invalidTag` | The first line looks like a tag but is not exactly `FTR: <text>` or `FIX: <text>` (`ftr:`, `FIX:x`, `FTR` without colon, empty tag) | Write the tag correctly |
| `excuse` | An untagged comment starts with `TODO`, `FIXME`, `XXX` or `HACK` | Replace the marker with `FIX:` |
| `tautology` | A one-line comment of at most six significant words, every one of which appears in the line it annotates (`// Create user` above `createUser(...)`, `// 30 seconds` next to `30 * time.Second`) | Delete the comment |

The tautology check is deliberately narrow so that it almost never fires
on a useful comment; it cannot catch paraphrases, which stay a review
matter. Only TS/TSX/JS is enforced. Go, SQL, YAML, shell and the other
languages follow the same four outcomes but nothing checks them
automatically; apply the table above in review.

## Writing a new comment

First ask whether the code can say it instead (a better name, a smaller
function, a typed constant). If a comment is still needed, write it as
plain documentation, as `FTR:` when it records why the code that follows
was written this way rather than another, or as `FIX:` when it marks a
shortcut. Do not write a comment that restates the code. See
[`.cursor/rules/code-comments.mdc`](../../../.cursor/rules/code-comments.mdc).

## Cleaning up an area

Run everything from the repository root. The scripts extract and verify
TS/TSX/JS. Pick a scope (`apps/console`, `packages/ui`, or nothing for
every tracked TS/JS file) and a scratch directory outside the repository.
For another language, write JSON lines in the shape documented at the top
of `scripts/extract_ts.mjs` into `raw.jsonl` and continue from
`classify.py`; `apply.py` understands `//`, `#`, `--`, `/* */`, `<!-- -->`
and template comment markers.

1. **Extract and classify.**

   ```bash
   .claude/skills/delete-comment/scripts/run.sh /tmp/comments "" apps/console
   ```

   This dumps every comment as JSON lines (`extract_ts.mjs`), then
   `classify.py` assigns a heuristic category to each non-exempt comment
   (tagged ones keep their tag as category) and writes `comments.json` and
   a summary. The second argument is an optional CSV of manual labels
   (`key,category`) that override the heuristic. Keys are
   `sha1(file + "\n" + text)[:12]`, stable as long as the comment text and
   file do not change.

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
   node .claude/skills/delete-comment/scripts/extract_ts.mjs --verify HEAD
   ```

   This compares the TypeScript token stream of every TS/JS file modified
   since `HEAD` with its version at `HEAD` and must report zero files with
   code changes. Then run `make lint-js` and the tests of touched packages.
   For other languages, `git diff` is the check: build, run the linters
   and the tests. Removing a comment line can trip `wsl` in Go when the
   comment was separating two statements, which a blank line fixes.
