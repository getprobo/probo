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

import { toDateInput } from "@probo/helpers";

// Review frequencies offered in the console. The API takes any ISO-8601
// duration between one day and five years.
export const documentReviewFrequencies = ["P3M", "P6M", "P1Y", "P2Y"] as const;

// Days before the next review date when a review counts as due soon.
export const documentReviewDueSoonDays = 30;

export type DocumentReviewDueState = "overdue" | "dueSoon" | "scheduled";

// Whole months in an ISO-8601 duration such as P1Y or P6M, or null when the
// duration is not a whole number of months.
export function reviewFrequencyMonths(frequency: string): number | null {
  const match = /^P(?:(\d+)Y)?(?:(\d+)M)?$/.exec(frequency);
  if (match == null || (match[1] == null && match[2] == null)) {
    return null;
  }

  return Number(match[1] ?? 0) * 12 + Number(match[2] ?? 0);
}

// Today's UTC calendar day. The server keeps and compares review dates as
// UTC days, so the badges change at UTC midnight like the server does.
export function todayUTCDateInput(now: Date = new Date()): string {
  return now.toISOString().slice(0, 10);
}

// Adds whole months to a YYYY-MM-DD date, keeping the day within the month.
export function addMonthsToDateInput(dateInput: string, months: number): string {
  const [year, month, day] = dateInput.split("-").map(Number);
  const target = new Date(Date.UTC(year, month - 1 + months, 1));
  const lastDay = new Date(Date.UTC(target.getUTCFullYear(), target.getUTCMonth() + 1, 0)).getUTCDate();
  target.setUTCDate(Math.min(day, lastDay));

  return target.toISOString().slice(0, 10);
}

// Adds the calendar part of an ISO-8601 duration (P1Y, P6M, P2W, P90D) to a
// YYYY-MM-DD date. Years and months keep the day within the month. Null when
// the duration has a time part or is not a duration.
export function addDurationToDateInput(dateInput: string, duration: string): string | null {
  const match = /^P(?:(\d+)Y)?(?:(\d+)M)?(?:(\d+)W)?(?:(\d+)D)?$/.exec(duration);
  if (match == null || match.slice(1).every(part => part == null)) {
    return null;
  }

  const [years, months, weeks, days] = match.slice(1).map(part => Number(part ?? 0));
  const target = new Date(`${addMonthsToDateInput(dateInput, years * 12 + months)}T00:00:00Z`);
  target.setUTCDate(target.getUTCDate() + weeks * 7 + days);

  return target.toISOString().slice(0, 10);
}

// Where the next review date stands against today: overdue, due within
// documentReviewDueSoonDays, or later. Null when the document has no date.
export function documentReviewDueState(
  nextReviewDate: string | null | undefined,
  today: string = todayUTCDateInput(),
): DocumentReviewDueState | null {
  const day = toDateInput(nextReviewDate);
  if (day === "") {
    return null;
  }
  if (day < today) {
    return "overdue";
  }

  const dueSoonEnd = new Date(`${today}T00:00:00Z`);
  dueSoonEnd.setUTCDate(dueSoonEnd.getUTCDate() + documentReviewDueSoonDays);

  return day <= dueSoonEnd.toISOString().slice(0, 10) ? "dueSoon" : "scheduled";
}
