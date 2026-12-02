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

"""Print a reproducible random sample of classified comments for manual review.

Filters apply to the heuristic label (auto_category), so samples measure the
classifier's precision even after manual labels override some rows.

Usage: python3 sample.py comments.json [--cat CAT] [--reason PREFIX] [--n N] [--seed S] [--grep RE]
"""
import argparse
import json
import random
import re

ap = argparse.ArgumentParser()
ap.add_argument("json")
ap.add_argument("--cat")
ap.add_argument("--reason")
ap.add_argument("--grep")
ap.add_argument("--n", type=int, default=30)
ap.add_argument("--seed", type=int, default=7)
ap.add_argument("--width", type=int, default=400)
a = ap.parse_args()

rs = [r for r in json.load(open(a.json)) if r["category"]]
if a.cat:
    rs = [r for r in rs if r["auto_category"] == a.cat]
if a.reason:
    rs = [r for r in rs if r["reason"].startswith(a.reason)]
if a.grep:
    rs = [r for r in rs if re.search(a.grep, r["text"])]
random.Random(a.seed).shuffle(rs)
print(f"# {len(rs)} matching")
for r in rs[: a.n]:
    nxt = r["next"].replace("\n", " | ")[:110]
    print(f"[{r['key']}] {r['file']}:{r['start']} {r['auto_category']} ({r['reason']}) kind={r['kind']}")
    print("   " + r["text"][: a.width].replace("\n", "\n   "))
    print(f"   >> {nxt}")
