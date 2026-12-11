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

export type AssetChangeKind = "changed" | "added" | "removed";

export interface AssetChangeClause {
  field: string;
  change: AssetChangeKind;
}

export type AssetChangeSentence
  = | { kind: "created" }
    | { kind: "deactivated"; clauses: AssetChangeClause[] }
    | { kind: "updated"; clauses: AssetChangeClause[] }
    | { kind: "recorded" };

const fieldOrder = [
  "name",
  "amount",
  "asset_type",
  "owner_profile_id",
  "data_types_stored",
  "third_party_ids",
  "business_function_ids",
  "tags",
  "kind",
  "region",
  "external_id",
  "status",
  "last_seen_at",
  "configuration",
  "schema_version",
  "connector_id",
  "connector_account_id",
];

// assetChangeSummary turns a change payload into the sentence the history
// row says. The JSON diff stays available underneath that sentence.
export function assetChangeSummary(
  changeType: string,
  before: string | null | undefined,
  after: string | null | undefined,
): AssetChangeSentence {
  if (changeType === "CREATED") {
    return { kind: "created" };
  }

  const clauses = changeClauses(before, after);
  if (clauses == null) {
    return { kind: "recorded" };
  }

  if (changeType === "DEACTIVATED") {
    return {
      kind: "deactivated",
      clauses: clauses.filter(clause => clause.field !== "status"),
    };
  }

  if (changeType !== "UPDATED" || clauses.length === 0) {
    return { kind: "recorded" };
  }

  return { kind: "updated", clauses };
}

function changeClauses(
  before: string | null | undefined,
  after: string | null | undefined,
): AssetChangeClause[] | null {
  const previous = payload(before);
  const next = payload(after);
  if (previous == null || next == null) {
    return null;
  }

  const fields = new Set([...Object.keys(previous), ...Object.keys(next)]);
  const clauses: AssetChangeClause[] = [];

  for (const field of orderedFields(fields)) {
    const change = fieldChange(previous[field], next[field], field in previous, field in next);
    if (change != null) {
      clauses.push({ field, change });
    }
  }

  return clauses;
}

function orderedFields(fields: Set<string>): string[] {
  const known = fieldOrder.filter(field => fields.has(field));
  const rest = [...fields].filter(field => !fieldOrder.includes(field)).sort();
  return [...known, ...rest];
}

function fieldChange(
  before: unknown,
  after: unknown,
  hadBefore: boolean,
  hadAfter: boolean,
): AssetChangeKind | null {
  const beforeEmpty = !hadBefore || emptyValue(before);
  const afterEmpty = !hadAfter || emptyValue(after);
  if (beforeEmpty && afterEmpty) {
    return null;
  }
  if (!beforeEmpty && !afterEmpty && sameValue(before, after)) {
    return null;
  }
  if (beforeEmpty) {
    return "added";
  }
  if (afterEmpty) {
    return "removed";
  }
  return "changed";
}

function sameValue(before: unknown, after: unknown): boolean {
  return JSON.stringify(before) === JSON.stringify(after);
}

function emptyValue(value: unknown): boolean {
  if (value == null || value === "") {
    return true;
  }
  return Array.isArray(value) && value.length === 0;
}

function payload(value: string | null | undefined): Record<string, unknown> | null {
  if (value == null || value.trim() === "") {
    return {};
  }

  try {
    const parsed: unknown = JSON.parse(value);
    if (parsed != null && typeof parsed === "object" && !Array.isArray(parsed)) {
      return parsed as Record<string, unknown>;
    }
  } catch {
    return null;
  }

  return null;
}
