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

import { useCallback } from "react";
import { useNavigate } from "react-router";

import { localizedPath } from "#/lib/i18n/locale";
import { useLocale } from "#/lib/i18n/useLocale";

import {
  REQUEST_DOCUMENT_PARAM,
  REQUEST_FILE_PARAM,
  REQUEST_REPORT_PARAM,
} from "./continueUrl";

interface NdaPromptPortal {
  nonDisclosureAgreement?: {
    viewerSignature?: { status: string } | null;
  } | null;
}

// Sends a visitor to the NDA page right after they request access, so signing
// is part of the request instead of a separate step they have to discover.
// No-ops when the portal has no NDA or the viewer already signed it.
export function useNdaPrompt() {
  const navigate = useNavigate();
  const locale = useLocale();

  return useCallback(
    (portal: NdaPromptPortal | null | undefined) => {
      const signature = portal?.nonDisclosureAgreement?.viewerSignature;
      if (signature == null || signature.status === "COMPLETED") {
        return;
      }

      const returnUrl = new URL(window.location.href);
      returnUrl.searchParams.delete(REQUEST_DOCUMENT_PARAM);
      returnUrl.searchParams.delete(REQUEST_REPORT_PARAM);
      returnUrl.searchParams.delete(REQUEST_FILE_PARAM);

      void navigate(
        `${localizedPath(locale, "/nda")}?continue=${encodeURIComponent(returnUrl.toString())}`,
      );
    },
    [navigate, locale],
  );
}
