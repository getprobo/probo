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

"""Split comments into review batches.

Each batch is a text file listing comments by key with the code that
follows them, without the heuristic label so the review stays
independent. Reviewers answer with a CSV of key,decision[,note] where
decision is DELETE, FTR, FIX or DOC (see review.md).

By default the batches hold the untagged, non-exempt comments. With
--tagged FTR (or FIX) they hold the comments already carrying that tag,
shown without it, to re-check earlier tagging.

Usage: python3 batches.py --out <dir> [--size 450] [--area PREFIX] [--tagged FTR|FIX]
"""
import argparse
import itertools
import json
import os
import re

ap = argparse.ArgumentParser()
ap.add_argument("--out", required=True)
ap.add_argument("--size", type=int, default=450)
ap.add_argument("--area", default="")
ap.add_argument("--tagged", default="")
a = ap.parse_args()

recs = json.load(open(os.path.join(a.out, "comments.json")))
if a.tagged:
    recs = [r for r in recs if r["tag"] == a.tagged]
else:
    recs = [r for r in recs if r["category"] and not r["tag"]]
recs = [r for r in recs if r["file"].startswith(a.area)]
recs.sort(key=lambda r: (r["area"], r["file"], r["start"]))

batches, cur = [], []
for _, group in itertools.groupby(recs, key=lambda r: r["area"]):
    group = list(group)
    if cur and len(cur) + len(group) > a.size:
        batches.append(cur)
        cur = []
    while len(group) > a.size:
        batches.append(group[: a.size])
        group = group[a.size :]
    cur.extend(group)
if cur:
    batches.append(cur)

os.makedirs(os.path.join(a.out, "batches"), exist_ok=True)
for i, batch in enumerate(batches, 1):
    path = os.path.join(a.out, "batches", f"batch-{i:02d}.txt")
    with open(path, "w") as fh:
        for r in batch:
            owner = f" doc of {r['owner']}" if r.get("owner") else ""
            fh.write(f"### key={r['key']} | {r['file']}:{r['start']} | {r['lang']} {r['kind']}{owner}\n")
            text = r["text"]
            if a.tagged:
                text = re.sub(r"^(\W*?)" + a.tagged + r": ?", r"\1", text, count=1)
            for line in text.split("\n"):
                fh.write(f"    {line}\n")
            for line in (r["next"] or "").split("\n")[:3]:
                if line:
                    fh.write(f">>  {line[:160]}\n")
            fh.write("\n")
    print(f"{path}: {len(batch)} comments, areas {sorted({r['area'] for r in batch})}")
