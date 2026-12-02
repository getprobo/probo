# Comment review instructions

You are hand-reviewing code comments from this repository (read-only: do
NOT edit any repository file, do NOT run git commands that change
anything). Each entry of your batch file looks like:

```
### key=<12 hex> | <file>:<line> | <lang> <kind> [doc of <symbol>]
    <the comment, verbatim>
>>  <up to 3 lines of code that follow the comment (or the code before a trailing comment)>
```

For EVERY entry decide exactly one of:

- `DELETE` — the comment is a **tautology**: it only repeats what the code,
  the symbol name, or the signature already makes obvious. Typical cases:
  - step/section labels that name what the next lines obviously do
    (`// Create user`, `// Get`, `// List`, `// Arrange`, `// Helpers`,
    `-- Rename priority to rank` above `RENAME COLUMN priority TO rank`,
    `# Install dependencies` above `npm ci`);
  - a doc comment that paraphrases the function/type name
    (`// newFoo creates a new Foo`, `// isValid checks whether it is valid`);
  - restating a literal (`// Limit read to 5MB` above `5*1024*1024`,
    `// 30 seconds` next to `30 * time.Second`);
  - restating a test assertion (`// Should return an error` above
    `require.Error(t, err)`).
  Also use `DELETE` for a **stale** comment that clearly describes code that is
  not there (wrong function name, removed behaviour) — add note `stale`.
- `FTR` — the comment carries information a reader could NOT get quickly from
  the code itself: the *why* behind a choice, a trade-off, an invariant or
  precondition, an external/vendor/API quirk, a spec/RFC/security/performance
  constraint, units or nil/zero semantics, ordering requirements, the meaning
  of a magic value, a non-obvious contract for callers, a pointer to related
  code that must stay in sync, or a summary of genuinely complex logic
  (algorithm steps that are not evident from a quick read).
- `FIX` — the comment admits a shortcut that should be fixed later: TODO,
  FIXME, XXX, HACK, workaround, temporary code, "for now", known bug or
  limitation, "remove once …".
- `KEEP` — you are not sure, it is borderline, or it fits none of the above
  (commented-out code, ASCII diagrams, example snippets, license-like text,
  tool-readable comments, text that is not actually a comment). When in doubt
  between DELETE and anything else, choose KEEP: deletions must be confident.
  When in doubt between FTR and KEEP, pick FTR only if a reviewer would agree
  the comment explains something non-obvious.

Be strict about DELETE (only obvious restatements) and reasonably strict about
FTR (real information, not a paraphrase with extra words). A short comment can
be FTR (`// Provider returns transient 503s during nightly maintenance.`); a
long comment can be DELETE if every sentence restates the code.

If the 3 lines of context are not enough to decide, open the file at the given
line (read-only) — do this for borderline entries rather than guessing.

## Output

Write a CSV file (no header, one line per entry, in batch order) to the output
path you were given:

```
<key>,<DELETE|FTR|FIX|KEEP>[,<short note>]
```

Every key in the batch must appear exactly once. Notes are optional, keep them
under 10 words, and do not use commas inside notes. When you are done, reply
with only the counts per decision and the output path.
