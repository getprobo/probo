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

import { describe, expect, it } from "vitest";

import {
  addDurationToDateInput,
  addMonthsToDateInput,
  documentReviewDueState,
  reviewFrequencyMonths,
  todayUTCDateInput,
} from "./documentReviewCycle";

describe("reviewFrequencyMonths", () => {
  it("reads years and months", () => {
    expect(reviewFrequencyMonths("P1Y")).toBe(12);
    expect(reviewFrequencyMonths("P6M")).toBe(6);
    expect(reviewFrequencyMonths("P1Y6M")).toBe(18);
  });

  it("returns null for durations that are not whole months", () => {
    expect(reviewFrequencyMonths("P30D")).toBeNull();
    expect(reviewFrequencyMonths("PT1H")).toBeNull();
    expect(reviewFrequencyMonths("P")).toBeNull();
  });
});

describe("addMonthsToDateInput", () => {
  it("adds months across a year", () => {
    expect(addMonthsToDateInput("2026-12-02", 6)).toBe("2027-06-02");
  });

  it("keeps the day within the target month", () => {
    expect(addMonthsToDateInput("2026-08-31", 6)).toBe("2027-02-28");
  });
});

describe("addDurationToDateInput", () => {
  it("adds years and months, keeping the day within the month", () => {
    expect(addDurationToDateInput("2026-12-02", "P1Y")).toBe("2027-12-02");
    expect(addDurationToDateInput("2026-08-31", "P6M")).toBe("2027-02-28");
  });

  it("adds weeks and days", () => {
    expect(addDurationToDateInput("2026-12-02", "P90D")).toBe("2027-03-02");
    expect(addDurationToDateInput("2026-12-02", "P2W")).toBe("2026-12-16");
    expect(addDurationToDateInput("2026-12-02", "P1M15D")).toBe("2027-01-17");
  });

  it("returns null for durations with a time part", () => {
    expect(addDurationToDateInput("2026-12-02", "P1DT12H")).toBeNull();
    expect(addDurationToDateInput("2026-12-02", "P")).toBeNull();
  });
});

describe("todayUTCDateInput", () => {
  it("takes the UTC day", () => {
    expect(todayUTCDateInput(new Date("2026-12-02T23:30:00-05:00"))).toBe("2026-12-03");
  });
});

describe("documentReviewDueState", () => {
  it("is null without a date", () => {
    expect(documentReviewDueState(null, "2026-12-02")).toBeNull();
  });

  it("is overdue before today", () => {
    expect(documentReviewDueState("2026-12-01T00:00:00Z", "2026-12-02")).toBe("overdue");
  });

  it("is due soon within 30 days, today included", () => {
    expect(documentReviewDueState("2026-12-02T00:00:00Z", "2026-12-02")).toBe("dueSoon");
    expect(documentReviewDueState("2027-01-01T00:00:00Z", "2026-12-02")).toBe("dueSoon");
  });

  it("is scheduled after 30 days", () => {
    expect(documentReviewDueState("2027-01-02T00:00:00Z", "2026-12-02")).toBe("scheduled");
  });
});
