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

import { languageToLocale, storeLocale } from "@probo/i18n";
import { useEffect } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { useViewerLocale_identity$key } from "#/__generated__/iam/useViewerLocale_identity.graphql";
import type { useViewerLocaleUpdateMutation } from "#/__generated__/iam/useViewerLocaleUpdateMutation.graphql";
import { resolveLanguage } from "#/lib/i18n/resolveLanguage";
import { useMutation } from "#/lib/relay/useMutation";

const viewerLocaleFragment = graphql`
  fragment useViewerLocale_identity on Identity {
    id
    locale
  }
`;

const updateLocaleMutation = graphql`
  mutation useViewerLocaleUpdateMutation($input: UpdateLocaleInput!) {
    updateLocale(input: $input) {
      identity {
        id
        locale
      }
    }
  }
`;

// Shows the app in the viewer's language, and keeps their locale for the next
// page load. Returns how to change it, and whether a change is being saved.
// Call it outside the menu's popup, which unmounts when it closes: a second
// change could then start before the first is saved.
export function useViewerLocale(identityKey: useViewerLocale_identity$key) {
  const { t, i18n } = useTranslation();
  const { id, locale = null } = useFragment(viewerLocaleFragment, identityKey);
  const [updateLocale, isUpdating] = useMutation<useViewerLocaleUpdateMutation>(
    updateLocaleMutation,
    { errorToast: t("locale.updateFailed") },
  );

  useEffect(() => {
    storeLocale(locale);

    const language = resolveLanguage(locale);
    if (language !== i18n.language) {
      void i18n.changeLanguage(language);
    }
  }, [i18n, locale]);

  function changeLanguage(language: string) {
    const newLocale = languageToLocale(language);

    void updateLocale({
      variables: { input: { locale: newLocale } },
      // The page changes at once, and goes back if the save fails.
      optimisticResponse: { updateLocale: { identity: { id, locale: newLocale } } },
    }).catch(() => {
      // errorToast already handles user-facing feedback.
    });
  }

  return [changeLanguage, isUpdating] as const;
}
