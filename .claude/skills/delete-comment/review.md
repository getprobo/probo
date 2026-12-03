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
  the symbol name or the signature already makes obvious. Typical cases:
  - step/section labels that name what the next lines obviously do
    (`// Create user`, `// Get`, `// List`, `// Arrange`, `// Helpers`,
    `# Install dependencies` above `npm ci`);
  - a doc comment that paraphrases the function/type name
    (`// newFoo creates a new Foo`, `// isValid checks whether it is valid`);
  - restating a literal (`// Limit read to 5MB` above `5*1024*1024`,
    `// 30 seconds` next to `30 * time.Second`);
  - restating a test assertion (`// Should return an error` above
    `require.Error(t, err)`).
  Also use `DELETE` for a **stale** comment that clearly describes code that
  is not there (wrong function name, removed behaviour) — add note `stale`.
- `FIX` — the comment admits a shortcut that should be fixed later: TODO,
  FIXME, XXX, HACK, workaround to remove, temporary code, "for now", known
  bug or limitation, "remove once …".
- `FTR` — a **decision record**: the implementer faced a real choice among
  alternatives and the comment reports it: "we picked X over Y, and why".
  The comment must state or clearly imply the alternative (it names a
  rejected option, says "instead of", "rather than", "chose", "decided",
  "not X because", weighs a trade-off) or record an explicitly weighed
  decision. It must apply to the implementation right after the comment.
  A constraint, invariant or mechanism that merely explains *how* or *why
  it works* is not a decision, even when it is essential: "do X so that Y"
  explains a mechanism, it does not record a choice.
- `DOC` — **documentation**: the comment explains or describes the code —
  what it does, how it works, what a value means, a summary of an algorithm,
  context for the reader, units, an invariant stated as a fact, a pointer to
  related code — without recording a choice between alternatives. This is
  fine and stays as it is, untagged.

Rules of thumb:

- "X does Y", "returns Z when W", "this map holds…", "the protocol sends…",
  "steps: 1) … 2) …" → `DOC`, even when long, useful or non-obvious.
- "X instead of Y because Z", "we chose X over Y", "X rather than Y,
  because Z", "not X: it would Z", "kept as X, a Y would trade A for B" →
  `FTR`, but only when the choice applies to the code that immediately
  follows the comment.
- "Use UTC so the reference year is stable regardless of the viewer's
  timezone", "must run before X, otherwise Y breaks", "Vendor A rejects B",
  "kept separate so that…", "the order matters", "required by the RFC",
  "do X so that Y" → `DOC`: they explain a mechanism, constraint, invariant
  or rationale for how the code works, without naming a choice among
  alternatives. A single reason with no alternative is documentation.
- **When in doubt between `FTR` and `DOC`, choose `DOC`.** Keep `FTR` only
  if you can name the alternative the implementer rejected.
- **When in doubt between `DELETE` and anything else, do not delete.** Only
  delete obvious restatements.

If the 3 lines of context are not enough to decide, open the file at the given
line (read-only) — do this for borderline entries rather than guessing.

## Output

Write a CSV file (no header, one line per entry, in batch order) to the output
path you were given:

```
<key>,<DELETE|FTR|FIX|DOC>[,<short note>]
```

Every key in the batch must appear exactly once. Notes are optional, keep them
under 10 words, and do not use commas inside notes. When you are done, reply
with only the counts per decision and the output path.
