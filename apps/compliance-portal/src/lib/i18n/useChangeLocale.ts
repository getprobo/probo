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

import { startTransition, useCallback } from "react";
import { useLocation, useNavigate } from "react-router";

import {
  replaceLocaleInPathname,
  type UrlLocale,
} from "./locale";
import { useLocale } from "./useLocale";
import { useUpdateLocale } from "./useUpdateLocale";

interface ChangeLocaleOptions {
  // When true, also persist the locale on the signed-in identity.
  persist?: boolean;
}

// Navigate to the same path under a new locale; optionally persist for signed-in users.
export function useChangeLocale() {
  const currentLocale = useLocale();
  const { pathname, search } = useLocation();
  const navigate = useNavigate();
  const [updateLocale, isUpdating] = useUpdateLocale();

  const changeLocale = useCallback((
    locale: UrlLocale,
    options: ChangeLocaleOptions = {},
  ) => {
    // FTR: Persist + navigate as one transition so React can keep the previous UI
    // until both have settled. Await-then-navigate painted a one-frame
    // Identity↔URL desync that flashed the mismatch callout.
    startTransition(() => {
      if (options.persist) {
        // FTR: Mutation notifier already toasts; swallow rejection to avoid noise.
        void updateLocale(locale).catch(() => {});
      }
      if (locale !== currentLocale) {
        void navigate(replaceLocaleInPathname(pathname, locale) + search);
      }
    });
  }, [currentLocale, navigate, pathname, search, updateLocale]);

  return [changeLocale, isUpdating] as const;
}
