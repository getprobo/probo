#!/usr/bin/env python3
#
# Copyright (c) 2026 Probo Inc <hello@probo.com>.
#
# Permission is hereby granted, free of charge, to any person obtaining a copy
# of this software and associated documentation files (the "Software"), to deal
# in the Software without restriction, including without limitation the rights
# to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
# copies of the Software, and to permit persons to whom the Software is
# furnished to do so, subject to the following conditions:
#
# The above copyright notice and this permission notice shall be included in
# all copies or substantial portions of the Software.
#
# THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
# IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
# FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
# AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
# LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
# OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
# SOFTWARE.

"""Heuristic classification of extracted comments.

Categories (exactly one per comment):
  Tautology        restates what the adjacent code already says
  Excuse           lets a hacky/incomplete implementation slide (TODO, hack, ...)
  Stale            references code that no longer exists or no longer matches
  Decision Record  documents a non-obvious why / trade-off / constraint

Precedence: Excuse > Stale > Decision Record vs Tautology (scored).
Exempt comments (license, directives, codegen, exported Go doc, migrations,
...) are not classified. Comments that already carry FTR: or FIX: keep
their tag as category.

Usage: python3 classify.py --repo <repo> --raw raw.jsonl --out <dir> [--labels labels.csv]
"""
import argparse
import bisect
import hashlib
import collections
import csv
import json
import os
import re
import subprocess

STOP = set("""
a an the and or of to in on for by with from at as is are be been being this that these those it its
we our us you your they them their he she his her i me my not no nor but if then else when which who whom
whose what where why how all any each every some such only own same so than too very can will just do does
did doing done has have had having into out up down over under again further once here there both few more
most other s t was were should would could may might must also via per e g eg ie etc one two new given
returns return value values true false nil null none used use uses using based whether
""".split())

EXCUSE_RE = re.compile(
    r"\b(TODO|FIXME|HACK|KLUDGE)\b|(?<![-\w])XXX(?![-\w])"
    r"|(?i:\bwork[- ]?around(s|ed)?\b|\btemporary (migration|fix|workaround|hack|solution|measure|code|entrypoint)"
    r"|\btemporarily (disabl|skip|hard-?cod|bypass|ignor)\w*|\bfor now\b|\bfor the time being\b"
    r"|\bquick[- ](and[- ]dirty|fix|hack)\b|\bhack(y|ish)?\b|\bnot (yet )?implemented\b|\bunimplemented\b"
    r"|\bremove (this|these|it|the \w+|\w+)\b.{0,80}\b(once|after|when)\b.{0,60}\b(migrat|install|client|version|release|rollout|deploy|removed|done|support)|\bcan be (removed|dropped|deleted) (once|when|after)\b"
    r"|\bshould be removed\b|\bto be removed\b|\buntil (we|upstream)\b.{0,60}\b(fix|support|land|migrat|ship|remov|replac|implement)"
    r"|\bnot ideal\b|\bugly\b|\bstop-?gap\b|\bband-?aid\b|\bfollow[- ]up (pr|change|commit|ticket|issue)\b"
    r"|\bshould (eventually|probably|really)\b|\bideally,? (we|this|it|the)\b|\bdeprecated:"
    r"|\bonce .{0,60}\b(is|are|has been|have been) (merged|fixed|removed|migrated|supported|shipped)\b)"
)

DR_STRONG = re.compile(
    r"(?i)\b(because|otherwise|so that|in order to|intentional(ly)?|deliberate(ly)?|on purpose|rather than|instead of"
    r"|trade-?offs?|invariant|guarantee[sd]?|caveat|beware|careful|important|warning|note:|nb:|why|reason"
    r"|race|deadlock|idempoten\w*|atomic(ally)?|concurren\w*|reentran\w*|security|attacker|malicious|leak\w*|ssrf|csrf|xss"
    r"|injection|timing attack|constant[- ]time|rfc ?\d+|spec(ification)?\b|upstream|quirk\w*|edge case|corner case"
    r"|compat\w*|safari|firefox|chrom(e|ium)|webkit|ios|android|keep .{0,40} in sync|must match|mirrors?|matches the"
    r"|expects?|assum\w+|unless|even (if|though|when)|although|though|however|whereas|regardless|ordering|order matters"
    r"|must|never|cannot|can't|can not|don't|do not|does not|doesn't|won't|isn't|aren't|shouldn't|mustn't|avoid\w*|prevent\w*"
    r"|ensur\w+|requir\w+|forbid\w*|reject\w*|prefer\w*|fallback|fall back|best[- ]effort|tolerat\w+|on failure"
    r"|limit(ed|s)?|cap(ped|s)?\b|at most|at least|max(imum)?|min(imum)?|timeout|ttl|retr(y|ies)|backoff|throttl\w*"
    r"|so we|so it|so the|so a|so they|so that|which means|this means|since (the|we|it|a|an|there|this|they|that)"
    r"|see (https?://|the |also)|https?://|per (the |)(spec|rfc|docs?)|documented|sync with|kept|keeps?|preserv\w+"
    r"|stable|deterministic|non-?obvious|surpris\w+|counter-?intuitive|subtle|explicitly|only (when|if|for|after|before)"
    r"|would|might|could|may)\b"
)

GO_DOC_TAUT_VERB = re.compile(
    r"^(returns?|creates?|is|are|represents?|sets?|gets?|implements?|holds?|contains?|defines?|handles?|checks?"
    r"|loads?|lists?|updates?|deletes?|counts?|builds?|constructs?|initializ\w+|registers?|converts?|parses?|renders?"
    r"|validates?|stores?|reads?|writes?|adds?|removes?|runs?|starts?|stops?|closes?|opens?|fetches|fetch|finds?"
    r"|describes?|wraps?|provides?|configures?|maps?|resolves?|encodes?|decodes?|marshals?|unmarshals?|serializ\w+"
    r"|tests?|verif\w+|ensures?|computes?|calculates?|generates?|produces?|emits?|sends?|receives?|exposes?|specifies"
    r"|indicates?|reports?|tracks?)$",
    re.I,
)

SECTION_RE = re.compile(r"^[A-Z][\w /&()'-]{0,40}:?$")
CODE_LINE_RE = re.compile(
    r"(;\s*$|\{\s*$|^\s*\}\)?;?\s*$|\w := \w|=>|\bfunc\s*\(|\bfunc \w+\(|^\s*return \w|^\s*(const|let|var) \w+ =|^\s*(import|export) [{\w]"
    r"|err != nil|^\s*if \(|^\s*<\w+[ />]|^\s*[\w.]+\.\w+\([^)]*\)[;,]?\s*$"
    r"|^\s*(SELECT \S|INSERT INTO|UPDATE \w+ SET|DELETE FROM|ALTER TABLE|CREATE (TABLE|INDEX|UNIQUE)|DROP (TABLE|INDEX|COLUMN))\b)"
)
GENERIC = set("""
function method helper value values given new list used use check checks handle handles get gets set sets create creates
make makes data item items object field fields type struct string number property implementation provided specified current
corresponding respective associated related relevant appropriate correct proper returns return call calls called simple basic
test tests verify verifies case cases ensure ensures result results default
""".split())
YAML_KEY_RE = re.compile(r"^\s*-?\s*[\w.\-\"']+:\s*(\S.*)?$")

IDENT_RE = re.compile(r"[A-Za-z_][A-Za-z0-9_]*")
CAMEL_SPLIT = re.compile(r"[A-Z]+(?=[A-Z][a-z])|[A-Z]?[a-z]+|[A-Z]+|\d+")
MIXED_IDENT = re.compile(r"\b([a-z]+[A-Z][A-Za-z0-9]*|[A-Z][a-z0-9]+[A-Z][A-Za-z0-9]*|[a-z0-9]+_[a-z0-9_]+)\b")
BACKTICK = re.compile(r"`([A-Za-z_][\w.]*)(\(\))?`")
CALL_REF = re.compile(r"\b([A-Za-z_][\w]*(?:\.[A-Za-z_]\w*)*)\(\)")
PATH_REF = re.compile(
    r"(?<![\w/.-])((?:pkg|apps|packages|cmd|e2e|contrib|internal|compose)/[\w/-]+(?:\.(?:go|tsx?|sql|ya?ml|json|md|sh|graphql|css|mjs|js|tmpl|html))?)(?![\w/-])"
)


TAGGED = {"FTR": "Decision Record", "FIX": "Excuse"}


def strip_markers(text):
    out = []
    for line in text.split("\n"):
        s = line.strip()
        s = re.sub(r"^(\{\{-?\s*/\*|/\*\*?|<!--|<#|//+|--|#+|\*/|\*)", "", s)
        s = re.sub(r"(\*/\s*-?\}\}|\*/\}?|-->|#>)\s*$", "", s)
        s = re.sub(r"^\s*\*\s?", "", s)
        out.append(s.strip())
    while out and not out[0]:
        out.pop(0)
    while out and not out[-1]:
        out.pop()
    return out


def stem(w):
    w = w.lower()
    for suf in ("ations", "ation", "ings", "ing", "ers", "er", "ied", "ies", "ed", "es", "ly", "s"):
        if len(w) > len(suf) + 2 and w.endswith(suf):
            return w[: -len(suf)]
    return w


def words(s):
    return [w for w in re.findall(r"[A-Za-z][A-Za-z0-9]*", s)]


def ident_tokens(code):
    toks = set()
    for ident in IDENT_RE.findall(code):
        toks.add(stem(ident))
        for part in CAMEL_SPLIT.findall(ident):
            toks.add(stem(part))
        for part in ident.split("_"):
            if part:
                toks.add(stem(part))
    return toks


def area_of(path):
    parts = path.split("/")
    if parts[0] in ("pkg", "apps", "packages", "cmd", "e2e", "internal", "contrib") and len(parts) > 2:
        return parts[0] + "/" + parts[1]
    return parts[0] if len(parts) > 1 else "(root)"


def looks_like_code(lines, lang):
    if not lines:
        return False
    if lang in ("yaml", "config", "makefile", "docker", "toml", "terraform", "template"):
        return False
    hits = sum(1 for l in lines if l and CODE_LINE_RE.search(l) and not re.search(r"[a-z]{2,},? [a-z]{2,} [a-z]{2,} [a-z]{2,}", l))
    prose = sum(1 for l in lines if re.search(r"[a-z]{2,},? [a-z]{2,} [a-z]{2,}", l) and not CODE_LINE_RE.search(l))
    return hits >= max(1, (len(lines) + 1) // 2) and hits > prose


def build_code_tokens(repo, files, comment_lines):
    """Identifier tokens appearing outside comments anywhere in tracked text files."""
    toks = set()
    for rel in files:
        try:
            with open(os.path.join(repo, rel), encoding="utf-8") as fh:
                lines = fh.read().split("\n")
        except (UnicodeDecodeError, OSError, IsADirectoryError):
            continue
        skip = comment_lines.get(rel, set())
        for i, line in enumerate(lines, 1):
            if i in skip:
                continue
            for t in IDENT_RE.findall(line):
                toks.add(t)
        base = os.path.basename(rel)
        toks.add(base.split(".")[0])
        for part in rel.split("/"):
            toks.add(part.split(".")[0])
    return toks


def external_tokens(repo, candidates):
    """Which candidate identifiers exist in dependency sources (node_modules .d.ts, Go module cache)."""
    found = set()
    if not candidates:
        return found
    cands = sorted(candidates)
    try:
        gomod = subprocess.run(["go", "env", "GOMODCACHE"], capture_output=True, text=True, cwd=repo).stdout.strip()
    except OSError:
        gomod = ""
    roots = [os.path.join(repo, "node_modules")]
    if gomod:
        roots.append(gomod)
    for i in range(0, len(cands), 400):
        chunk = cands[i : i + 400]
        pat = r"\b(" + "|".join(re.escape(c) for c in chunk) + r")\b"
        for root in roots:
            if not os.path.isdir(root):
                continue
            globs = ["-g", "*.d.ts"] if root.endswith("node_modules") else ["-g", "*.go", "-g", "!*_test.go"]
            r = subprocess.run(["rg", "-o", "--no-filename", "-I", "-N", *globs, pat, root], capture_output=True, text=True)
            found.update(r.stdout.split())
    return found


def classify(r, ctx):
    lines = strip_markers(r["text"])
    body = " ".join(lines)
    lang = r["lang"]
    content = [w for w in words(body) if w.lower() not in STOP and len(w) > 2]
    nwords = len(words(body))
    is_migration = "/migrations/" in r["file"] and lang == "sql"

    # Excuse
    if EXCUSE_RE.search(body):
        tok = EXCUSE_RE.search(body).group(0)
        return "Excuse", "keyword:" + tok.lower()[:40]

    # Stale: commented-out code / config
    if lang in ("yaml", "config") and lines and sum(1 for l in lines if YAML_KEY_RE.match(l) or re.match(r"^[A-Z_]+=", l)) * 2 > len(lines):
        if re.search(r"(\.example$|values[\w-]*\.ya?ml$|\.env)", r["file"]):
            return "Decision Record", "config_example"
        return "Stale", "commented_out_config"
    if lang not in ("yaml", "config", "makefile", "template", "docker", "toml") and looks_like_code(lines, lang):
        if not re.search(r"(?i)\b(e\.g\.|example|for instance|usage|i\.e\.)", body) and r["kind"] not in ("doc_exported", "doc_unexported", "package_doc"):
            return "Stale", "commented_out_code"

    if not is_migration:
        # Stale: Go doc names a different symbol
        if lang == "go" and r["kind"] in ("doc_exported", "doc_unexported") and r.get("owner") and lines:
            toks = lines[0].split(" ")
            first = toks[0].rstrip(",.:")
            second = toks[1] if len(toks) > 1 else ""
            bare = r["owner"].split(".")[-1]
            if (
                first != bare
                and re.fullmatch(r"[A-Za-z_]\w*", first or "")
                and (re.search(r"[a-z][A-Z]", first) or re.fullmatch(r"(New|Must|Is|Has|With|Get|Set|Test)[A-Z]\w*", first))
                and first.lower() not in bare.lower()
                and bare.lower() not in first.lower()
                and (second in ("is", "are", "was") or GO_DOC_TAUT_VERB.match(second) or (second.endswith("s") and second.islower()))
                and nwords >= 3
            ):
                return "Stale", "doc_names_other_symbol:" + first

        # Stale: referenced repo path no longer exists
        for p in PATH_REF.findall(body):
            p = p.rstrip(".")
            if ctx["ignored"](p):
                continue
            top = r["file"].split("/")[0]
            if not any(
                q in ctx["paths"] or q in ctx["dirs"] or os.path.exists(os.path.join(ctx["repo"], q)) or ctx["has_prefix"](q + ".")
                for q in (p, top + "/" + p)
            ):
                return "Stale", "missing_path:" + p

        # Stale: referenced local-looking identifier absent from code and deps,
        # limited to renamed tests and case drift so vendor API names do not count.
        refs = set()
        for m in BACKTICK.finditer(body):
            refs.add(m.group(1).split(".")[-1])
        for m in CALL_REF.finditer(body):
            refs.add(m.group(1).split(".")[-1])
        for m in MIXED_IDENT.finditer(body):
            refs.add(m.group(1))
        missing = [x for x in refs if len(x) > 3 and x not in ctx["code_tokens"] and x not in ctx["ext_tokens"]]
        suspicious = [x for x in missing if re.match(r"Test[A-Z_]", x) or x.lower() in ctx["code_tokens_lower"]]
        if suspicious:
            return "Stale", "missing_ident:" + ",".join(sorted(suspicious)[:3])

    if lang == "go" and r.get("owner", "").startswith("Test") and re.search(r"\b(reproduces|ports|mirrors|matches)\b.*\b[a-z0-9]+_[a-z0-9_]+", body):
        return "Decision Record", "upstream_traceability"

    # Decision Record vs Tautology: count words that carry information the
    # adjacent code (next lines, documented symbol) does not already state.
    nxt = r.get("next") or ""
    code_toks = ident_tokens(nxt + " " + (r.get("owner") or ""))
    novel = [w for w in content if w.lower() not in GENERIC and stem(w) not in code_toks]
    n_novel = len(set(w.lower() for w in novel))
    dr_hits = [m.group(0).lower() for m in DR_STRONG.finditer(body)]
    dr_hits = [h for h in dr_hits if stem(h.split()[0]) not in code_toks]
    dr = len(dr_hits)
    single = len(lines) == 1

    if single and nwords <= 4 and not dr and (SECTION_RE.match(lines[0]) or n_novel <= 2):
        return "Tautology", "section_or_label"

    if lang == "go" and r["kind"] in ("doc_exported", "doc_unexported", "field_doc", "doc_group"):
        toks = lines[0].split(" ") if lines else []
        verb = toks[1] if len(toks) > 1 and toks[0].rstrip(",") == (r.get("owner") or "").split(".")[-1] else (toks[0] if toks else "")
        if not dr and len(lines) <= 2 and nwords <= 14 and n_novel <= 3 and GO_DOC_TAUT_VERB.match(verb or ""):
            return "Tautology", "doc_restates_signature"

    if r["kind"] == "package_doc" and nwords <= 10 and not dr:
        return "Tautology", "short_package_doc"

    sig = ",".join(sorted(set(dr_hits))[:4])
    if dr >= 2 or (dr >= 1 and nwords >= 6):
        return "Decision Record", "signals:" + sig
    if n_novel >= 4:
        return "Decision Record", "novel_info:%d" % n_novel
    if n_novel <= 1:
        return "Tautology", "restates_code:%d" % n_novel
    if single and nwords <= 10:
        return "Tautology", "short_low_info:%d" % n_novel
    return "Decision Record", "novel_info:%d" % n_novel


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", required=True)
    ap.add_argument("--raw", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--labels", default="")
    a = ap.parse_args()
    labels = {}
    if a.labels and os.path.exists(a.labels):
        with open(a.labels, newline="") as fh:
            for row in csv.DictReader(fh):
                labels[row["key"]] = row

    recs = [json.loads(l) for l in open(a.raw)]
    for r in recs:
        r["excluded"] = r.get("exempt", "")
    files = subprocess.run(["git", "-C", a.repo, "ls-files"], capture_output=True, text=True).stdout.split()
    paths = set(files)
    sorted_files = sorted(files)
    dirs = set()
    for f in files:
        p = f.split("/")
        for i in range(1, len(p)):
            dirs.add("/".join(p[:i]))

    comment_lines = collections.defaultdict(set)
    for r in recs:
        if not r.get("trailing"):
            for i in range(r["start"], r["end"] + 1):
                comment_lines[r["file"]].add(i)
    text_files = [f for f in files if not re.search(r"\.(png|ico|wasm|gz|bundle|automerge|svg|lock)$|package-lock\.json$|go\.sum$", f)]
    code_tokens = build_code_tokens(a.repo, text_files, comment_lines)

    cand = set()
    for r in recs:
        if r.get("excluded") or r.get("tag"):
            continue
        body = " ".join(strip_markers(r["text"]))
        for m in BACKTICK.finditer(body):
            cand.add(m.group(1).split(".")[-1])
        for m in CALL_REF.finditer(body):
            cand.add(m.group(1).split(".")[-1])
        for m in MIXED_IDENT.finditer(body):
            cand.add(m.group(1))
    cand = {c for c in cand if c not in code_tokens and len(c) > 3}
    ext_tokens = external_tokens(a.repo, cand)
    ctx = {"code_tokens": code_tokens, "code_tokens_lower": {t.lower() for t in code_tokens}, "ext_tokens": ext_tokens, "paths": paths, "dirs": dirs, "repo": a.repo,
           "ignored": lambda q: subprocess.run(["git", "-C", a.repo, "check-ignore", "-q", q]).returncode == 0,
           "has_prefix": lambda pre: any(f.startswith(pre) for f in sorted_files[bisect.bisect_left(sorted_files, pre):][:1])}

    out = []
    for idx, r in enumerate(recs):
        r["id"] = idx
        r["area"] = area_of(r["file"])
        r["top"] = r["file"].split("/")[0] if "/" in r["file"] else "(root)"
        r["lines"] = r["end"] - r["start"] + 1
        r["lines_shed"] = 0 if r.get("trailing") else r["lines"]
        r["test"] = bool(re.search(r"(_test\.go|\.test\.tsx?|\.spec\.tsx?)$|^e2e/|/testsupport/|internal/test/", r["file"]))
        r["key"] = hashlib.sha1((r["file"] + "\n" + r["text"]).encode()).hexdigest()[:12]
        if r.get("excluded") == "license":
            r["text"], r["next"] = "[MIT license header]", ""
        if r.get("excluded"):
            r["category"], r["reason"] = "", "exempt:" + r["excluded"]
            r["auto_category"] = ""
        elif r.get("tag"):
            r["category"] = r["auto_category"] = TAGGED[r["tag"]]
            r["reason"] = "tagged:" + r["tag"]
        else:
            r["category"], r["reason"] = classify(r, ctx)
            r["auto_category"] = r["category"]
            lab = labels.get(r["key"])
            if lab and lab.get("manual_category") == "NOT_A_COMMENT":
                r["category"], r["reason"], r["excluded"] = "", "excluded:not_a_comment (manual)", "not_a_comment"
            elif lab and lab.get("manual_category"):
                r["category"] = lab["manual_category"]
                r["reason"] = "manual:" + (lab.get("note") or "") + " (auto " + r["reason"] + ")"
                r["manual"] = True
        out.append(r)

    os.makedirs(a.out, exist_ok=True)
    fields = ["id", "key", "file", "start", "end", "start_offset", "end_offset", "lines", "lines_shed", "lang", "top", "area", "test",
              "kind", "style", "trailing", "owner", "excluded", "tag", "auto_category", "category", "reason", "text", "next"]
    with open(os.path.join(a.out, "comments.csv"), "w", newline="") as fh:
        w = csv.DictWriter(fh, fieldnames=fields, extrasaction="ignore")
        w.writeheader()
        for r in out:
            w.writerow({k: r.get(k, "") for k in fields})
    with open(os.path.join(a.out, "comments.json"), "w") as fh:
        json.dump([{k: r.get(k, "") for k in fields} for r in out], fh)

    inc = [r for r in out if r["category"]]
    stats = {"included": len(inc), "excluded": collections.Counter(r["excluded"] for r in out if r.get("excluded"))}

    def agg(key):
        d = collections.defaultdict(lambda: collections.defaultdict(lambda: [0, 0, 0]))
        for r in inc:
            k = key(r)
            for c in (r["category"], "ALL"):
                d[k][c][0] += 1
                d[k][c][1] += r["lines"]
                d[k][c][2] += r["lines_shed"]
        return {k: dict(v) for k, v in d.items()}

    stats["by_category"] = agg(lambda r: "ALL")["ALL"]
    stats["by_lang"] = agg(lambda r: r["lang"])
    stats["by_top"] = agg(lambda r: r["top"])
    stats["by_area"] = agg(lambda r: r["area"])
    stats["by_kind"] = agg(lambda r: r["kind"])
    stats["by_reason"] = collections.Counter(r["reason"].split(":")[0] + ":" + r["category"] for r in inc)
    stats["by_test"] = agg(lambda r: "test" if r["test"] else "non-test")
    with open(os.path.join(a.out, "stats.json"), "w") as fh:
        json.dump(stats, fh, indent=1, default=dict)
    for c, v in sorted(stats["by_category"].items()):
        print(f"{c:16} comments={v[0]:6} lines={v[1]:6} shed={v[2]:6}")


if __name__ == "__main__":
    main()
