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

import { readdirSync } from "node:fs";

import { languageToLocale } from "@probo/i18n";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { resolveLanguage, SUPPORTED_LANGUAGES, TRANSLATED_LANGUAGES } from "./resolveLanguage";

describe("TRANSLATED_LANGUAGES", () => {
  it("lists the languages the console has texts in", () => {
    const catalogs = readdirSync(new URL("../../_locales", import.meta.url));

    expect(TRANSLATED_LANGUAGES.map(language => `${language}.json`).sort())
      .toEqual(catalogs.sort());
  });
});

describe("resolveLanguage", () => {
  beforeEach(() => {
    vi.stubGlobal("navigator", { languages: ["sv-SE", "fr-CA", "en"] });
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("follows the browser while the viewer has no locale", () => {
    expect(resolveLanguage(null)).toBe("fr-FR");
  });

  it("puts the viewer's locale before the browser", () => {
    expect(resolveLanguage("tr")).toBe("tr-TR");
  });

  it("follows the browser when the console has no texts in the viewer's locale", () => {
    const untranslated = SUPPORTED_LANGUAGES
      .filter(language => !TRANSLATED_LANGUAGES.includes(language))
      .map(languageToLocale);

    for (const locale of ["ar", ...untranslated]) {
      expect(resolveLanguage(locale), locale).toBe("fr-FR");
    }
  });
});
