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

import { useLayoutEffect } from "react";
import { useTranslation } from "react-i18next";
import { Outlet, useParams } from "react-router";

import {
  isUrlLocale,
  urlLocaleToLanguage,
} from "#/lib/i18n/locale";

// Syncs i18next and <html lang dir> with the `/:lang` route param. Locale validation
// and unprefixed redirects happen in the route loader before this mounts.
export function LocaleLayout() {
  const { lang } = useParams();
  const { i18n } = useTranslation();

  const validLang = isUrlLocale(lang) ? lang : null;
  const language = validLang ? urlLocaleToLanguage(validLang) : null;
  const dir = language ? i18n.dir(language) : undefined;

  useLayoutEffect(() => {
    if (!validLang || !language || !dir) {
      return;
    }
    if (i18n.language !== language) {
      void i18n.changeLanguage(language);
    }
    document.documentElement.lang = validLang;
    document.documentElement.dir = dir;
  }, [validLang, language, dir, i18n]);

  // Remount the subtree when crossing LTR <-> RTL so the browser recomputes
  // bidi levels and mirrored glyphs on unchanged text nodes (e.g. " (0)").
  return <Outlet key={dir} />;
}
