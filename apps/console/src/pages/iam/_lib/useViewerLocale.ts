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

import { storeLocale } from "@probo/i18n";
import { useEffect } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { useViewerLocale_identity$key } from "#/__generated__/iam/useViewerLocale_identity.graphql";
import { resolveLanguage } from "#/lib/i18n/resolveLanguage";

const viewerLocaleFragment = graphql`
  fragment useViewerLocale_identity on Identity {
    locale
  }
`;

// Shows the app in the viewer's language, and keeps their locale for the next
// page load.
export function useViewerLocale(identityKey: useViewerLocale_identity$key): void {
  const { i18n } = useTranslation();
  const locale = useFragment(viewerLocaleFragment, identityKey).locale ?? null;

  useEffect(() => {
    storeLocale(locale);

    const language = resolveLanguage(locale);
    if (language !== i18n.language) {
      void i18n.changeLanguage(language);
    }
  }, [i18n, locale]);
}
