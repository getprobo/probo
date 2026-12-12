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
# The scan is lexical: whitespace, comments, and strings are not definitions,
# and a brace inside a string does not open or close a type body.
python3 - "$schema_body" <<'PY'
import pathlib
import sys

path = pathlib.Path(sys.argv[1])
source = path.read_text()


def lex(text):
    tokens = []
    i = 0
    n = len(text)
    while i < n:
        c = text[i]
        if c in " \t\r\n,":
            i += 1
            continue
        if c == "#":
            i += 1
            while i < n and text[i] != "\n":
                i += 1
            continue
        if text.startswith('"""', i):
            j = i + 3
            while j < n:
                if text.startswith('\\"""', j):
                    j += 4
                    continue
                if text.startswith('"""', j):
                    j += 3
                    break
                j += 1
            else:
                raise SystemExit("unclosed block string")
            tokens.append(("string", i, j))
            i = j
            continue
        if c == '"':
            j = i + 1
            while j < n:
                if text[j] == "\\":
                    if j + 1 >= n:
                        raise SystemExit("unclosed string")
                    j += 2
                    continue
                if text[j] == '"':
                    j += 1
                    break
                if text[j] in "\n\r":
                    raise SystemExit("unclosed string")
                j += 1
            else:
                raise SystemExit("unclosed string")
            tokens.append(("string", i, j))
            i = j
            continue
        if c == "{":
            tokens.append(("lbrace", i, i + 1))
            i += 1
            continue
        if c == "}":
            tokens.append(("rbrace", i, i + 1))
            i += 1
            continue
        if c == "@":
            tokens.append(("at", i, i + 1))
            i += 1
            continue
        if c in "()[]:!$=&|.":
            tokens.append(("punct", i, i + 1))
            i += 1
            continue
        if c.isalpha() or c == "_":
            j = i + 1
            while j < n and (text[j].isalnum() or text[j] == "_"):
                j += 1
            tokens.append(("name", i, j))
            i = j
            continue
        if c == "-" or c.isdigit():
            j = i + 1
            while j < n and text[j] in "0123456789.eE+-":
                j += 1
            tokens.append(("number", i, j))
            i = j
            continue
        raise SystemExit(f"unexpected character {c!r} at {i}")
    return tokens


def text_of(text, token):
    return text[token[1]:token[2]]


def is_name(text, token, word):
    return token[0] == "name" and text_of(text, token) == word


def is_punct(text, token, word):
    return token[0] == "punct" and text_of(text, token) == word


def skip_value(text, tokens, i):
    kind = tokens[i][0]
    if kind == "lbrace":
        depth = 1
        i += 1
        while depth:
            if tokens[i][0] == "lbrace":
                depth += 1
            elif tokens[i][0] == "rbrace":
                depth -= 1
            i += 1
        return i
    if is_punct(text, tokens[i], "["):
        depth = 1
        i += 1
        while depth:
            if is_punct(text, tokens[i], "["):
                depth += 1
                i += 1
            elif is_punct(text, tokens[i], "]"):
                depth -= 1
                i += 1
            elif tokens[i][0] == "lbrace":
                i = skip_value(text, tokens, i)
            else:
                i += 1
        return i
    return i + 1


def skip_directives(text, tokens, i):
    while i < len(tokens) and tokens[i][0] == "at":
        i += 2  # @ Name
        if i < len(tokens) and is_punct(text, tokens[i], "("):
            i += 1
            while not is_punct(text, tokens[i], ")"):
                i += 2  # Name :
                i = skip_value(text, tokens, i)
            i += 1
    return i


def skip_implements(text, tokens, i):
    if i >= len(tokens) or not is_name(text, tokens[i], "implements"):
        return i
    i += 1
    if is_punct(text, tokens[i], "&"):
        i += 1
    i += 1  # first implemented type
    while i < len(tokens) and is_punct(text, tokens[i], "&"):
        i += 2
    return i


def join_bodies(bodies):
    """Keep fields apart when compact definitions have no whitespace between them."""
    parts = []
    for body in bodies:
        if parts and body and not parts[-1][-1].isspace() and not body[0].isspace():
            parts.append("\n")
        parts.append(body)
    return "".join(parts)


def fields_body(text, tokens, name_at):
    """Return (open, close, next) for the { } body after a type name, or None."""
    i = skip_implements(text, tokens, name_at + 1)
    i = skip_directives(text, tokens, i)
    if i >= len(tokens) or tokens[i][0] != "lbrace":
        return None
    open_tok = tokens[i]
    depth = 1
    i += 1
    while depth:
        if i >= len(tokens):
            raise SystemExit("unclosed type body")
        if tokens[i][0] == "lbrace":
            depth += 1
        elif tokens[i][0] == "rbrace":
            depth -= 1
        i += 1
    return open_tok, tokens[i - 1], i


tokens = lex(source)
extensions = {}
remove_spans = []
index = 0
while index < len(tokens):
    desc_start = None
    look = index
    if tokens[look][0] == "string":
        desc_start = tokens[look][1]
        look += 1
    if (
        look + 2 < len(tokens)
        and is_name(source, tokens[look], "extend")
        and is_name(source, tokens[look + 1], "type")
        and tokens[look + 2][0] == "name"
    ):
        name = text_of(source, tokens[look + 2])
        body = fields_body(source, tokens, look + 2)
        if body is not None:
            open_tok, close_tok, next_index = body
            extensions.setdefault(name, []).append(source[open_tok[2]:close_tok[1]])
            span_start = desc_start if desc_start is not None else tokens[look][1]
            span_end = close_tok[2]
            if span_end < len(source) and source[span_end] == "\n":
                span_end += 1
            remove_spans.append((span_start, span_end))
            index = next_index
            continue
    index += 1

merged = source
for start, end in sorted(remove_spans, reverse=True):
    merged = merged[:start] + merged[end:]

if extensions:
    merged_tokens = lex(merged)
    insertions = []
    depth = 0
    index = 0
    while index < len(merged_tokens):
        token = merged_tokens[index]
        if token[0] == "lbrace":
            depth += 1
            index += 1
            continue
        if token[0] == "rbrace":
            depth -= 1
            index += 1
            continue
        if depth == 0 and is_name(merged, token, "type") and index + 1 < len(merged_tokens):
            name = text_of(merged, merged_tokens[index + 1])
            body = fields_body(merged, merged_tokens, index + 1)
            if body is None:
                index += 1
                continue
            _open_tok, close_tok, next_index = body
            if name in extensions:
                fields = join_bodies(extensions.pop(name))
                if fields and not merged[close_tok[1] - 1].isspace() and not fields[0].isspace():
                    fields = "\n" + fields
                insertions.append((close_tok[1], fields))
            index = next_index
            continue
        index += 1
    if extensions:
        missing = ", ".join(sorted(extensions))
        raise SystemExit(f"extend type has no type to inline: {missing}")
    for at, fields in sorted(insertions, reverse=True):
        merged = merged[:at] + fields + merged[at:]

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
