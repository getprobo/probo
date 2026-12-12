// Copyright (c) 2026 Probo Inc <hello@probo.com>.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

import {
  type AssetChangeClause,
  type AssetChangeSentence,
} from "./assetChangeSummary";
import { joinPhrases } from "./joinPhrases";

type Translate = (key: string, values?: Record<string, string>) => string;

// assetChangeSentence turns a change summary into the history row text.
// Several clauses go through the catalog join keys.
export function assetChangeSentence(
  summary: AssetChangeSentence,
  translate: Translate,
): string {
  if (summary.kind === "created") {
    return translate("details.history.sentences.created");
  }

  if (summary.kind === "recorded") {
    return translate("details.history.sentences.recorded");
  }

  const clauses = summary.clauses.map(clause => clauseSentence(clause, translate));
  const changes = joinPhrases(
    (key, values) => translate(key, values),
    clauses,
  );
  if (summary.kind === "deactivated") {
    return changes === ""
      ? translate("details.history.sentences.deactivated")
      : translate("details.history.sentences.deactivatedMore", { changes });
  }

  return changes;
}

function clauseSentence(clause: AssetChangeClause, translate: Translate): string {
  const field = clause.label
    ?? translate(`details.history.fields.${clause.field}`, { defaultValue: "" });
  if (field === "") {
    return translate(`details.history.sentences.${clause.change}Unknown`);
  }

  return translate(`details.history.sentences.${clause.change}`, { field });
}
