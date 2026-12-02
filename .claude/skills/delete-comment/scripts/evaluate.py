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

"""Precision of the heuristic labels and stratified estimates of true counts.

Reads comments.json and a labels CSV (key,file,start,auto_category,manual_category,sample,note). Only rows whose sample tag starts
with taut-/dr-/excuse-/stale- are used for precision: those are uniform random
draws (or full censuses) from one heuristic bucket. Estimates scale each
bucket's sample composition up to the bucket size.

Usage: python3 evaluate.py --out <dir> --labels labels.csv
"""
import argparse
import collections
import csv
import json
import math
import os

ap = argparse.ArgumentParser()
ap.add_argument("--out", required=True)
ap.add_argument("--labels", required=True)
a = ap.parse_args()

recs = json.load(open(os.path.join(a.out, "comments.json")))
by_key = {r["key"]: r for r in recs}
auto_sizes = collections.Counter(r["auto_category"] for r in recs if r["auto_category"])
labels = [row for row in csv.DictReader(open(a.labels)) if row["sample"].split("-")[0] in ("taut", "dr", "excuse", "stale")]

samples = collections.defaultdict(list)
for row in labels:
    r = by_key.get(row["key"])
    if r is None:
        continue
    samples[row["auto_category"]].append((row["manual_category"], r["lines"], r["lines_shed"]))

result = {"buckets": {}, "estimated": collections.defaultdict(lambda: [0.0, 0.0])}
correct_weighted = 0.0
total = sum(auto_sizes.values())
for bucket, n in auto_sizes.items():
    s = samples.get(bucket, [])
    if not s:
        continue
    k = sum(1 for m, _, _ in s if m == bucket)
    p = k / len(s)
    census = len(s) >= n
    se = 0.0 if census else math.sqrt(p * (1 - p) / len(s)) * math.sqrt(max(0.0, (n - len(s)) / max(1, n - 1)))
    result["buckets"][bucket] = {
        "size": n, "sampled": len(s), "correct": k, "precision": round(p, 3),
        "ci95": [round(max(0, p - 1.96 * se), 3), round(min(1, p + 1.96 * se), 3)], "census": census,
        "confusion": dict(collections.Counter(m for m, _, _ in s)),
    }
    correct_weighted += p * n
    for m, lines, shed in s:
        result["estimated"][m][0] += n / len(s)
        result["estimated"][m][1] += n / len(s) * shed

result["overall_accuracy"] = round(correct_weighted / total, 3)
result["estimated"] = {k: {"comments": round(v[0]), "lines_shed": round(v[1])} for k, v in result["estimated"].items()}
json.dump(result, open(os.path.join(a.out, "evaluation.json"), "w"), indent=1)
print(json.dumps(result, indent=1))
