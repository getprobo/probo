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

import type { AuditLogChangeType } from "#/__generated__/iam/AuditLogEntryChangesQuery.graphql";

import type { AuditLogActorType, AuditLogOutcome } from "./useAuditLogListFilters";

export function auditLogActorLabel(entry: {
  actorEmail: string | null | undefined;
  actorName: string | null | undefined;
  actorId: string;
}): string {
  if (entry.actorEmail != null && entry.actorEmail !== "") {
    return entry.actorEmail;
  }
  if (entry.actorName != null && entry.actorName !== "") {
    return entry.actorName;
  }
  return entry.actorId;
}

export function auditLogActorColor(
  actorType: AuditLogActorType,
): "sky" | "amber" | "neutral" {
  switch (actorType) {
    case "USER":
      return "sky";
    case "API_KEY":
      return "amber";
    case "SYSTEM":
      return "neutral";
  }
}

export function auditLogOutcomeColor(
  outcome: AuditLogOutcome,
): "green" | "red" {
  switch (outcome) {
    case "ALLOWED":
      return "green";
    case "DENIED":
      return "red";
  }
}

export function auditLogChangeColor(
  changeType: AuditLogChangeType,
): "green" | "sky" | "red" {
  switch (changeType) {
    case "CREATED":
      return "green";
    case "UPDATED":
      return "sky";
    case "DELETED":
      return "red";
  }
}
