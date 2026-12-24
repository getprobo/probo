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

import { useEffect, useState } from "react";
import type { LoadMoreFn } from "react-relay";
import type { OperationType } from "relay-runtime";

const DEFAULT_PAGE_SIZE = 20;
const FILTERED_PAGE_SIZE = 100;

interface UseLinkPagesOptions {
  // True while every item is needed, such as during a search.
  filtered: boolean;
  hasNext: boolean;
  isLoadingNext: boolean;
  loadNext: LoadMoreFn<OperationType>;
  pageSize?: number;
}

/**
 * The link dialogs filter in the browser, so an active filter has to load
 * every page or it would miss the items that are not loaded yet.
 */
export function useLinkPages(options: UseLinkPagesOptions) {
  const { filtered, hasNext, isLoadingNext, loadNext, pageSize = DEFAULT_PAGE_SIZE } = options;
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    if (!filtered || failed || !hasNext || isLoadingNext) {
      return;
    }
    loadNext(FILTERED_PAGE_SIZE, { onComplete: error => setFailed(error != null) });
  }, [failed, filtered, hasNext, isLoadingNext, loadNext]);

  return {
    hasNext,
    failed,
    isLoading: isLoadingNext || (filtered && hasNext && !failed),
    loadMore: () => {
      setFailed(false);
      loadNext(filtered ? FILTERED_PAGE_SIZE : pageSize, {
        onComplete: error => setFailed(error != null),
      });
    },
  };
}
