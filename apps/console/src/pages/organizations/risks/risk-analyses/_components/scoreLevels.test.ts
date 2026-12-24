import { describe, expect, it } from "vitest";

import { scoreLevelRanges } from "./scoreLevels";

describe("scoreLevelRanges", () => {
  it("ends each range before the next level and the last range at the matrix maximum", () => {
    expect(scoreLevelRanges(
      [
        { level: "LOW", minScore: 1 },
        { level: "HIGH", minScore: 13 },
      ],
      25,
    )).toEqual([
      { level: "LOW", range: "1-12" },
      { level: "HIGH", range: "13-25" },
    ]);
  });

  it("shows a single number for a level that holds one score", () => {
    expect(scoreLevelRanges(
      [
        { level: "LOW", minScore: 1 },
        { level: "MEDIUM", minScore: 2 },
        { level: "CRITICAL", minScore: 9 },
      ],
      9,
    )).toEqual([
      { level: "LOW", range: "1" },
      { level: "MEDIUM", range: "2-8" },
      { level: "CRITICAL", range: "9" },
    ]);
  });
});
