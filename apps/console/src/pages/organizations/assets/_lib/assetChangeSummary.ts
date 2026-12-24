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
  // label is the text the sentence uses for this clause. A tag change
  // carries the tag name so the added and removed sentences can name it.
  label?: string;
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
  "acknowledged_at",
  "acknowledged_by_profile_id",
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

export interface AssetTagChangeTable {
  added: string[];
  removed: string[];
}

// assetTagChangeTable is the added and removed names on a tag history row.
// Each name stays separate so the sentence can show them in a table.
export function assetTagChangeTable(
  summary: AssetChangeSentence,
): AssetTagChangeTable | null {
  if (summary.kind !== "updated" && summary.kind !== "deactivated") {
    return null;
  }

  const added: string[] = [];
  const removed: string[] = [];

  for (const clause of summary.clauses) {
    if (clause.field !== "tags" || clause.label == null || clause.label === "") {
      continue;
    }

    if (clause.change === "added") {
      added.push(clause.label);
    }

    if (clause.change === "removed") {
      removed.push(clause.label);
    }
  }

  if (added.length === 0 && removed.length === 0) {
    return null;
  }

  return { added, removed };
}

// assetChangeSummaryWithoutTags drops named tag clauses so the text sentence
// can sit beside the tag table without repeating those names.
export function assetChangeSummaryWithoutTags(
  summary: AssetChangeSentence,
): AssetChangeSentence {
  if (summary.kind !== "updated" && summary.kind !== "deactivated") {
    return summary;
  }

  return {
    kind: summary.kind,
    clauses: summary.clauses.filter(clause =>
      clause.field !== "tags" || clause.label == null || clause.label === "",
    ),
  };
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
  const tags = namedTagClauses(previous.tags, next.tags);

  for (const field of orderedFields(fields)) {
    if (field === "tags" && tags != null) {
      clauses.push(...tags);
      continue;
    }

    const change = fieldChange(previous[field], next[field], field in previous, field in next);
    if (change != null) {
      clauses.push({ field, change });
    }
  }

  return clauses;
}

function namedTagClauses(before: unknown, after: unknown): AssetChangeClause[] | null {
  const previous = tagNames(before);
  const next = tagNames(after);
  if (previous == null || next == null) {
    return null;
  }

  const beforeNames = new Set(previous);
  const afterNames = new Set(next);
  const clauses: AssetChangeClause[] = [];
  const seen = new Set<string>();

  for (const name of next) {
    if (beforeNames.has(name) || seen.has(name)) {
      continue;
    }

    seen.add(name);
    clauses.push({ field: "tags", change: "added", label: name });
  }

  for (const name of previous) {
    if (afterNames.has(name) || seen.has(`removed:${name}`)) {
      continue;
    }

    seen.add(`removed:${name}`);
    clauses.push({ field: "tags", change: "removed", label: name });
  }

  return clauses;
}

function tagNames(value: unknown): string[] | null {
  if (value == null) {
    return [];
  }

  if (typeof value === "string") {
    return value === "" ? [] : [value];
  }

  if (!Array.isArray(value)) {
    return null;
  }

  const names: string[] = [];
  for (const item of value) {
    if (typeof item !== "string") {
      return null;
    }

    if (item !== "") {
      names.push(item);
    }
  }

  return names;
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
