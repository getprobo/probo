// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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

import { describe, it, expect } from "vitest";
import { clampUtf8, emptyToNull, equalsIgnoringCase, matchesSearch, sprintf } from "./string";

describe("strings", () => {
    it("should format a string", () => {
        expect(sprintf("Hello %s", "world")).toBe("Hello world");
        expect(sprintf("Hello %s %s", "John", "Doe")).toBe("Hello John Doe");
        expect(sprintf("%2s %1s", "world", "Hello")).toBe("Hello world");
    });

    it("should stop before a character that would pass the byte limit", () => {
        expect(clampUtf8("ab", 1)).toBe("a");
        expect(clampUtf8("éé", 2)).toBe("é");
        expect(clampUtf8("éé", 3)).toBe("é");
        expect(clampUtf8("ok", 8)).toBe("ok");
    });

    it("should treat empty and blank strings as null", () => {
        expect(emptyToNull(null)).toBeNull();
        expect(emptyToNull(undefined)).toBeNull();
        expect(emptyToNull("")).toBeNull();
        expect(emptyToNull("   ")).toBeNull();
        expect(emptyToNull("chrome")).toBe("chrome");
    });

    it("should match a search in any letter case", () => {
        expect(matchesSearch("Internal Controls", "internal")).toBe(true);
        expect(matchesSearch("SCIM", "scim")).toBe(true);
        expect(matchesSearch("Internal Controls", "risk")).toBe(false);
    });

    it("should match the Turkish capitals İ and I when typed in lower case", () => {
        expect(matchesSearch("İspanya", "isp")).toBe(true);
        expect(matchesSearch("Irak", "ırak")).toBe(true);
    });

    it("should treat a name in another letter case as the same name", () => {
        expect(equalsIgnoringCase("Access Control", "access control")).toBe(true);
        expect(equalsIgnoringCase("İş Sürekliliği", "iş sürekliliği")).toBe(true);
    });

    it("should ignore the dot of an İ but not of other letters", () => {
        // Both written as two characters, the letter and a combining dot.
        expect(equalsIgnoringCase("I\u0307ş", "iş")).toBe(true);
        expect(equalsIgnoringCase("Z\u0307", "z")).toBe(false);
    });

    it("should tell apart Turkish words that differ in ı and i", () => {
        expect(equalsIgnoringCase("Sınır", "sinir")).toBe(false);
    });
});
