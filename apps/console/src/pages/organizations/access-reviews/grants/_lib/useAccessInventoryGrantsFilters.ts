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

import { useCallback, useMemo } from "react";
import { useSearchParams } from "react-router";

export const accessInventoryGrantPresences = [
  "PRESENT",
  "DISAPPEARED",
  "ALL",
] as const;

export type AccessInventoryGrantPresenceFilter
  = (typeof accessInventoryGrantPresences)[number];

export const defaultAccessInventoryGrantPresence
  = "PRESENT" satisfies AccessInventoryGrantPresenceFilter;

const presenceParam = {
  PRESENT: "present",
  DISAPPEARED: "disappeared",
  ALL: "all",
} as const;

function isPresenceFilter(
  value: string,
): value is AccessInventoryGrantPresenceFilter {
  return (accessInventoryGrantPresences as readonly string[]).includes(value);
}

function preserveLegacyIncludeDisappeared(next: URLSearchParams) {
  if (
    next.get("presence") == null
    && next.get("includeDisappeared") === "1"
  ) {
    next.set("presence", "all");
  }
  next.delete("includeDisappeared");
}

export function presenceFromSearchParams(
  searchParams: URLSearchParams,
): AccessInventoryGrantPresenceFilter {
  const value = searchParams.get("presence") ?? "";
  if (value === "disappeared") {
    return "DISAPPEARED";
  }
  if (value === "all") {
    return "ALL";
  }
  if (value === "present") {
    return "PRESENT";
  }
  // Legacy Include disappeared toggle bookmark → All presence.
  if (value === "" && searchParams.get("includeDisappeared") === "1") {
    return "ALL";
  }
  // Absent or unknown → Present (default hides disappeared).
  return "PRESENT";
}

export function accessInventoryGrantsGraphqlFilter(filters: {
  sourceId: string | null;
  presence: AccessInventoryGrantPresenceFilter;
}) {
  switch (filters.presence) {
    case "DISAPPEARED":
      return {
        accessReviewSourceId: filters.sourceId,
        principalId: null,
        resourceId: null,
        presence: "DISAPPEARED" as const,
        includeDisappeared: null,
      };
    case "ALL":
      return {
        accessReviewSourceId: filters.sourceId,
        principalId: null,
        resourceId: null,
        presence: null,
        includeDisappeared: null,
      };
    case "PRESENT":
      return {
        accessReviewSourceId: filters.sourceId,
        principalId: null,
        resourceId: null,
        presence: "PRESENT" as const,
        includeDisappeared: null,
      };
  }
}

export type AccessInventoryGrantsGraphqlFilter = ReturnType<
  typeof accessInventoryGrantsGraphqlFilter
>;

export function accessInventoryGrantsFilterKey(
  filter: object | null | undefined,
): string {
  if (filter == null) {
    return "";
  }
  return JSON.stringify(
    Object.entries(filter).sort(([left], [right]) => left.localeCompare(right)),
  );
}

export interface AccessInventoryGrantsFilters {
  sourceId: string | null;
  presence: AccessInventoryGrantPresenceFilter;
  graphqlFilter: AccessInventoryGrantsGraphqlFilter;
  hasActiveFilters: boolean;
  setSourceId: (value: string | null) => void;
  setPresence: (value: AccessInventoryGrantPresenceFilter) => void;
  clearFilters: () => void;
}

export function useAccessInventoryGrantsFilters(): AccessInventoryGrantsFilters {
  const [searchParams, setSearchParams] = useSearchParams();
  const sourceId = searchParams.get("source") || null;
  const presence = presenceFromSearchParams(searchParams);

  const graphqlFilter = useMemo(
    () => accessInventoryGrantsGraphqlFilter({
      sourceId,
      presence,
    }),
    [sourceId, presence],
  );

  const setSourceId = useCallback((value: string | null) => {
    setSearchParams((previous) => {
      const next = new URLSearchParams(previous);
      if (value) {
        next.set("source", value);
      } else {
        next.delete("source");
      }
      preserveLegacyIncludeDisappeared(next);
      return next;
    }, { replace: true });
  }, [setSearchParams]);

  const setPresence = useCallback((value: AccessInventoryGrantPresenceFilter) => {
    setSearchParams((previous) => {
      const next = new URLSearchParams(previous);
      if (!isPresenceFilter(value) || value === defaultAccessInventoryGrantPresence) {
        next.delete("presence");
      } else {
        next.set("presence", presenceParam[value]);
      }
      next.delete("includeDisappeared");
      return next;
    }, { replace: true });
  }, [setSearchParams]);

  const clearFilters = useCallback(() => {
    setSearchParams((previous) => {
      const next = new URLSearchParams(previous);
      next.delete("source");
      next.delete("presence");
      next.delete("includeDisappeared");
      return next;
    }, { replace: true });
  }, [setSearchParams]);

  return {
    sourceId,
    presence,
    graphqlFilter,
    hasActiveFilters:
      sourceId != null || presence !== defaultAccessInventoryGrantPresence,
    setSourceId,
    setPresence,
    clearFilters,
  };
}
