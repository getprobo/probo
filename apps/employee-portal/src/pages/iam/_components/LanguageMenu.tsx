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

import { GlobeIcon } from "@phosphor-icons/react";
import { languageName, languageToLocale } from "@probo/i18n";
import { DropdownPopup } from "@probo/ui/src/v2/Dropdown/DropdownPopup";
import { DropdownRadioGroup } from "@probo/ui/src/v2/Dropdown/DropdownRadioGroup";
import { DropdownRadioItem } from "@probo/ui/src/v2/Dropdown/DropdownRadioItem";
import { DropdownSubmenu } from "@probo/ui/src/v2/Dropdown/DropdownSubmenu";
import { DropdownSubmenuTrigger } from "@probo/ui/src/v2/Dropdown/DropdownSubmenuTrigger";
import { useTranslation } from "react-i18next";
import { graphql } from "react-relay";

import type { LanguageMenuUpdateLocaleMutation } from "#/__generated__/iam/LanguageMenuUpdateLocaleMutation.graphql";
import { TRANSLATED_LANGUAGES } from "#/lib/i18n/resolveLanguage";
import { useMutation } from "#/lib/relay/useMutation";

const updateLocaleMutation = graphql`
  mutation LanguageMenuUpdateLocaleMutation($input: UpdateLocaleInput!) {
    updateLocale(input: $input) {
      identity {
        id
        locale
      }
    }
  }
`;

// Stores the language the viewer picks. useViewerLocale then shows the app in it.
export function LanguageMenu() {
  const { t, i18n } = useTranslation();
  const [updateLocale] = useMutation<LanguageMenuUpdateLocaleMutation>(
    updateLocaleMutation,
    { errorToast: t("locale.updateFailed") },
  );

  function handleLanguageChange(language: string) {
    void updateLocale({
      variables: { input: { locale: languageToLocale(language) } },
    }).catch(() => {
      // errorToast already handles user-facing feedback.
    });
  }

  return (
    <DropdownSubmenu>
      <DropdownSubmenuTrigger iconStart={<GlobeIcon />}>
        {t("locale.label")}
      </DropdownSubmenuTrigger>
      <DropdownPopup side="right" align="start">
        <DropdownRadioGroup
          value={i18n.resolvedLanguage}
          onValueChange={handleLanguageChange}
        >
          {TRANSLATED_LANGUAGES.map(language => (
            <DropdownRadioItem key={language} value={language} closeOnClick>
              {languageName(language)}
            </DropdownRadioItem>
          ))}
        </DropdownRadioGroup>
      </DropdownPopup>
    </DropdownSubmenu>
  );
}
