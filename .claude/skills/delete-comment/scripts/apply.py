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

"""Apply review decisions to the working tree.

Reads comments.json (from classify.py) and one or more decision CSVs
(key,decision[,note]) and rewrites the files in place:

  DELETE  remove the comment, and the line when nothing else is on it
  FTR     prefix the first line with "FTR: "
  FIX     prefix the first line with "FIX: ", replacing a leading
          TODO/FIXME/XXX/HACK/NOTE marker
  DOC     plain documentation: leave an untagged comment alone and remove
          the "FTR: " prefix from a tagged one
  KEEP    leave the comment alone

With --agree (the default), a decision only applies when the heuristic
agrees: DELETE needs Tautology or Stale, FTR needs Decision Record, and FIX
needs Excuse or Decision Record. A decision written as "!FTR" (any action
with a leading "!") records a hand-verified override and skips that check.
Exempt comments are never touched, already tagged comments are only
touched by DOC, and JSX comments are never deleted. A run of trailing comments on consecutive lines (a table of
annotated cases, say) is left alone unless every comment in it gets the same
action, so the column stays consistent.

Usage: python3 apply.py --comments comments.json --decisions a.csv [b.csv ...]
                        [--no-agree] [--only DELETE,FTR,FIX,DOC] [--paths PREFIX ...]
                        [--report actions.csv]
"""
import argparse
import collections
import csv
import json
import re

AGREE = {
    "DELETE": {"Tautology", "Stale"},
    "FTR": {"Decision Record"},
    "FIX": {"Excuse", "Decision Record"},
}
OPENERS = [b"{{- /*", b"{{/*", b"{/*", b"/**", b"/*", b"<!--", b"<#"]
LINE_MARKERS = [b"///", b"//", b"--", b"#"]
FIX_MARKER = re.compile(rb"^(TODO|FIXME|XXX|HACK|NOTE)\b\s*(\([^)]*\))?\s*:?\s*")
OPEN_BLOCK = re.compile(rb"[{(\[]\s*$|^\s*(case\b.*|default\s*):\s*$")
CLOSE_BLOCK = re.compile(rb"^\s*[})\]]")


def load_decisions(paths):
    out = {}
    for p in paths:
        with open(p, newline="") as fh:
            for row in csv.reader(fh):
                if len(row) >= 2 and row[0] and not row[0].startswith("#"):
                    out[row[0].strip()] = row[1].strip().upper()
    return out


def line_bounds(data, start, end):
    ls = data.rfind(b"\n", 0, start) + 1
    le = data.find(b"\n", end)
    if le < 0:
        le = len(data)
    return ls, le


def delete(data, start, end):
    ls, le = line_bounds(data, start, end)
    prefix, suffix = data[ls:start], data[end:le]
    if prefix.strip() == b"" and suffix.strip() == b"":
        cut_end = min(le + 1, len(data))
        data = data[:ls] + data[cut_end:]
        return tidy_blank_lines(data, ls)
    if suffix.strip() == b"":
        cut = start - (len(prefix) - len(prefix.rstrip()))
        return data[:cut] + data[end:]
    if prefix.endswith(b" ") and suffix.startswith(b" "):
        end += 1
    return data[:start] + data[end:]


def tidy_blank_lines(data, pos):
    """Collapse blank lines left around a removed comment line at pos."""
    prev_end = pos - 1
    prev_start = data.rfind(b"\n", 0, max(prev_end, 0)) + 1 if pos > 0 else 0
    prev = data[prev_start:prev_end] if pos > 0 else None
    next_end = data.find(b"\n", pos)
    if next_end < 0:
        next_end = len(data)
    nxt = data[pos:next_end]
    next_blank = nxt.strip() == b"" and next_end < len(data)
    if next_blank and (prev is None or prev.strip() == b"" or OPEN_BLOCK.search(prev)):
        return data[:pos] + data[next_end + 1 :]
    if prev is not None and prev.strip() == b"" and pos > 0 and CLOSE_BLOCK.match(nxt):
        return data[:prev_start] + data[pos:]
    return data


def content_start(data, start, end):
    i = start
    for op in OPENERS:
        if data.startswith(op, start):
            i = start + len(op)
            while i < end and data[i : i + 1] in (b" ", b"\t", b"\n", b"\r", b"*"):
                if data[i : i + 1] == b"*" and data[i : i + 2] == b"*/":
                    break
                i += 1
            return i, False
    for m in LINE_MARKERS:
        if data.startswith(m, start):
            i = start + len(m)
            while data[i : i + 1] == m[-1:]:
                i += 1
            if data[i : i + 1] == b" ":
                return i + 1, False
            return i, True
    return i, False


def tag(data, start, end, label):
    i, needs_space = content_start(data, start, end)
    eol = data.find(b"\n", start)
    line_style = any(data.startswith(m, start) for m in LINE_MARKERS)
    if line_style and -1 < eol < end and data[i:eol].strip() == b"":
        nxt = eol + 1
        while data[nxt : nxt + 1] in (b" ", b"\t"):
            nxt += 1
        return tag(data[:start] + data[nxt:], start, end - (nxt - start), label)
    if data[i:].startswith(label + b":"):
        return data
    if label == b"FIX":
        m = FIX_MARKER.match(data[i:end])
        if m:
            return data[:i] + (b" " if needs_space else b"") + b"FIX: " + data[i + m.end() :]
    return data[:i] + (b" " if needs_space else b"") + label + b": " + data[i:]


def untag(data, start, end, label):
    i, _ = content_start(data, start, end)
    for prefix in (label + b": ", label + b":"):
        if data[i:end].startswith(prefix):
            return data[:i] + data[i + len(prefix) :]
    raise SystemExit(f"no {label.decode()}: prefix at offset {start}; re-run run.sh")


def drop_mixed_trailing_runs(recs, actions):
    by_file = collections.defaultdict(list)
    for r in recs:
        if r.get("trailing"):
            by_file[r["file"]].append(r)
    for file, trailing in by_file.items():
        planned = {x[3]["start"]: x[2] for x in actions.get(file, [])}
        trailing.sort(key=lambda r: r["start"])
        runs, run = [], [trailing[0]]
        for r in trailing[1:]:
            if r["start"] == run[-1]["start"] + 1:
                run.append(r)
            else:
                runs.append(run)
                run = [r]
        runs.append(run)
        skip = set()
        for run in runs:
            if len(run) > 1 and len({planned.get(r["start"]) for r in run}) > 1:
                skip.update(r["start"] for r in run)
        if skip:
            actions[file] = [x for x in actions[file] if x[3]["start"] not in skip]


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--comments", required=True)
    ap.add_argument("--decisions", nargs="+", required=True)
    ap.add_argument("--no-agree", action="store_true")
    ap.add_argument("--only", default="DELETE,FTR,FIX,DOC")
    ap.add_argument("--paths", nargs="*", default=[])
    ap.add_argument("--report", default="")
    a = ap.parse_args()

    decisions = load_decisions(a.decisions)
    only = set(a.only.split(","))
    recs = json.load(open(a.comments))

    actions = collections.defaultdict(list)
    for r in recs:
        if not r.get("category") or r.get("excluded"):
            continue
        if a.paths and not any(r["file"].startswith(p) for p in a.paths):
            continue
        d = decisions.get(r["key"], "")
        forced = d.startswith("!")
        d = d.lstrip("!")
        if d not in only:
            continue
        if d == "DOC":
            if r.get("tag") != "FTR":
                continue
        elif r.get("tag"):
            continue
        elif not (a.no_agree or forced) and r["auto_category"] not in AGREE[d]:
            continue
        if d == "DELETE" and r["style"] == "jsx":
            continue
        actions[r["file"]].append((r["start_offset"], r["end_offset"], d, r))

    drop_mixed_trailing_runs(recs, actions)

    report = []
    for file, acts in sorted(actions.items()):
        with open(file, "rb") as fh:
            data = fh.read()
        for start, end, d, r in sorted(acts, key=lambda x: -x[0]):
            if data[start:end].split(b"\n")[0].strip() != r["text"].split("\n")[0].strip().encode():
                raise SystemExit(f"{file}:{r['start']}: comment moved since extraction; re-run run.sh")
            if d == "DELETE":
                data = delete(data, start, end)
            elif d == "DOC":
                data = untag(data, start, end, b"FTR")
            else:
                data = tag(data, start, end, d.encode())
            report.append((file, r["start"], d, r["lines"] if d == "DELETE" else 0, r["text"].split("\n")[0][:100]))
        with open(file, "wb") as fh:
            fh.write(data)

    counts = collections.Counter(x[2] for x in report)
    print(f"applied {dict(counts)} in {len(actions)} files")
    if a.report:
        with open(a.report, "w", newline="") as fh:
            w = csv.writer(fh)
            w.writerow(["file", "line", "action", "comment_lines", "first_line"])
            w.writerows(sorted(report))


if __name__ == "__main__":
    main()
