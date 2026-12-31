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

// The console and the employee portal share an origin, and so this copy of the
// viewer's Identity.locale. With it a page starts in the viewer's language
// before the API has answered.
const STORAGE_KEY = "probo:locale";

export function readStoredLocale(): string | null {
  try {
    return window.localStorage.getItem(STORAGE_KEY);
  } catch {
    // Reading throws when the browser blocks storage.
    return null;
  }
}

export function storeLocale(locale: string | null): void {
  try {
    if (locale == null) {
      window.localStorage.removeItem(STORAGE_KEY);
    } else {
      window.localStorage.setItem(STORAGE_KEY, locale);
    }
  } catch {
    // Storage may be blocked or full: pages then start in the browser's language.
  }
}

// The short tag Identity.locale holds for a language, e.g. "fr" for "fr-FR".
export function languageToLocale(language: string): string {
  return language.split("-")[0];
}

// A language in its own words, e.g. "Français", for a language menu.
export function languageName(language: string): string {
  const name = new Intl.DisplayNames(language, { type: "language" })
    .of(languageToLocale(language)) ?? language;

  return name.charAt(0).toLocaleUpperCase(language) + name.slice(1);
}
