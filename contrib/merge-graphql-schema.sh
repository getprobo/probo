#!/bin/sh
# Merge split GraphQL schema files into a single file for Relay.
# Strips "type Mutation" and "extend type Mutation { ... }" blocks,
# then appends a single "type Mutation { ... }" with all collected fields.
# Other "extend type" blocks are inlined into the type they extend.
# Relay treats a leftover extend as a client schema extension and then
# omits those fields from network queries.
#
# Usage: merge-graphql-schema.sh <output> <graphql-dir>

set -eu

output="$1"
graphql_dir="$2"
base="$graphql_dir/base.graphql"

mutation_fields=$(mktemp)
schema_body=$(mktemp)
trap 'rm -f "$mutation_fields" "$schema_body"' EXIT

process_file() {
  awk -v mf="$mutation_fields" '
    /^type Mutation$/ { next }
    /^(extend )?type Mutation \{/ { skip=1; depth=1; next }
    skip {
        if (/\{/) depth++
        if (/\}/) { depth--; if (depth==0) { skip=0; next } }
        if (skip) { print >> mf; next }
    }
    { print }
    ' "$1"
}

{
  process_file "$base"
  for f in "$graphql_dir"/*.graphql; do
    [ "$f" = "$base" ] && continue
    process_file "$f"
  done
} >"$schema_body"

# Relay's schema parser treats `extend type` as a client extension.
# Fold those fields into the server type before the compiler reads them.
python3 - "$schema_body" <<'PY'
import pathlib
import sys

path = pathlib.Path(sys.argv[1])
text = path.read_text()

def matching_brace(source, open_at):
    depth = 0
    in_block = False
    in_line = False
    p = open_at
    n = len(source)
    while p < n:
        if in_block:
            if source.startswith('"""', p):
                in_block = False
                p += 3
                continue
            p += 1
            continue
        if in_line:
            if source[p] == "\n":
                in_line = False
            p += 1
            continue
        if source.startswith('"""', p):
            in_block = True
            p += 3
            continue
        if source[p] == "#":
            in_line = True
            p += 1
            continue
        if source[p] == "{":
            depth += 1
        elif source[p] == "}":
            depth -= 1
            if depth == 0:
                return p
        p += 1
    raise SystemExit("unclosed brace")

extensions = {}
out = []
i = 0
n = len(text)
while i < n:
    at_line = i == 0 or text[i - 1] == "\n"
    if at_line and text.startswith("extend type ", i):
        j = i + len("extend type ")
        k = j
        while k < n and (text[k].isalnum() or text[k] == "_"):
            k += 1
        name = text[j:k]
        brace = text.find("{", k)
        if brace == -1 or "\n\n" in text[k:brace]:
            out.append(text[i])
            i += 1
            continue
        end = matching_brace(text, brace)
        extensions.setdefault(name, []).append(text[brace + 1:end])
        i = end + 1
        if i < n and text[i] == "\n":
            i += 1
        continue
    out.append(text[i])
    i += 1

merged = "".join(out)
if extensions:
    rebuilt = []
    i = 0
    n = len(merged)
    while i < n:
        at_line = i == 0 or merged[i - 1] == "\n"
        if at_line and merged.startswith("type ", i):
            j = i + len("type ")
            k = j
            while k < n and (merged[k].isalnum() or merged[k] == "_"):
                k += 1
            name = merged[j:k]
            if name in extensions:
                brace = merged.find("{", k)
                end = matching_brace(merged, brace)
                rebuilt.append(merged[i:end])
                rebuilt.append("".join(extensions.pop(name)))
                rebuilt.append(merged[end])
                i = end + 1
                continue
        rebuilt.append(merged[i])
        i += 1
    if extensions:
        missing = ", ".join(sorted(extensions))
        raise SystemExit(f"extend type has no type to inline: {missing}")
    merged = "".join(rebuilt)

path.write_text(merged)
PY

{
  cat "$schema_body"
  printf '\ntype Mutation {\n'
  cat "$mutation_fields"
  printf '}\n'
  # Relay validates queries against this merged file. @defer is a spec
  # directive the server prelude already accepts; without it here the
  # compiler rejects deferred fragment spreads.
  printf '\ndirective @defer(if: Boolean = true, label: String) on FRAGMENT_SPREAD | INLINE_FRAGMENT\n'
} >"$output"
