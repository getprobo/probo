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

import useToast from "@probo/ui/src/v2/Toaster/useToast";
import { useLayoutEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { type LoadMoreFn, useRelayEnvironment } from "react-relay";
import { commitLocalUpdate, type OperationType, type PayloadError } from "relay-runtime";

import { useLinkPages } from "./useLinkPages";

const PAGE_SIZE = 50;

export type LinkMutation<Input> = (config: {
  variables: {
    input: Input;
    connections: string[];
  };
  onCompleted?: (response: unknown, errors: PayloadError[] | null) => void;
  onError?: (error: Error) => void;
}) => void;

export interface LinkedItemsPagination {
  // The server total. The connection must select `totalCount`.
  totalCount: number | null | undefined;
  hasNext: boolean;
  isLoadingNext: boolean;
  loadNext: LoadMoreFn<OperationType>;
}

interface UseLinkedItemsOptions<Item, Input> {
  // The items loaded so far.
  items: readonly Item[];
  pagination: LinkedItemsPagination;
  // Shows only the first items until the user asks for the rest.
  previewCount?: number;
  connectionId: string;
  toInput: (id: string) => Input;
  onAttach: LinkMutation<Input>;
  onDetach: LinkMutation<Input>;
}

/**
 * State shared by the linked item cards: the pages and the preview limit, the
 * link dialog, which items have a link or unlink request in flight, and where
 * focus goes when an unlinked row disappears.
 */
export function useLinkedItems<Item extends { id: string }, Input>(options: UseLinkedItemsOptions<Item, Input>) {
  const { items, pagination, previewCount, connectionId, toInput, onAttach, onDetach } = options;
  const { t } = useTranslation();
  const toast = useToast();
  const environment = useRelayEnvironment();
  const [expanded, setExpanded] = useState(false);
  const [dialogOpen, setDialogOpen] = useState(false);
  const [pendingIds, setPendingIds] = useState<ReadonlySet<string>>(new Set());
  const sectionRef = useRef<HTMLElement>(null);
  const previousIdsRef = useRef<string[]>([]);
  const unlinkingIdsRef = useRef(new Set<string>());

  // The dialog needs every linked item, or it would offer to link one again.
  // An empty first page can also have items after it, once its rows are unlinked.
  const pages = useLinkPages({
    ...pagination,
    filtered: dialogOpen || items.length === 0,
    pageSize: PAGE_SIZE,
  });
  const visibleItems = expanded || previewCount == null ? items : items.slice(0, previewCount);

  // Removing a row that has focus moves focus to the body. Give it to the row
  // that took its place, else to the last row, else to the Link button.
  useLayoutEffect(() => {
    const previousIds = previousIdsRef.current;
    const ids = visibleItems.map(item => item.id);
    previousIdsRef.current = ids;

    const removedId = previousIds.find(id => unlinkingIdsRef.current.has(id) && !ids.includes(id));
    if (removedId != null) {
      unlinkingIdsRef.current.delete(removedId);
    }
    const section = sectionRef.current;
    if (removedId == null || section == null || document.activeElement !== document.body) {
      return;
    }
    const position = previousIds
      .slice(0, previousIds.indexOf(removedId))
      .filter(id => ids.includes(id))
      .length;
    const unlinkButtons = section.querySelectorAll<HTMLElement>("[data-unlink-button]");
    const target = unlinkButtons[Math.min(position, unlinkButtons.length - 1)]
      ?? section.querySelector("button")
      ?? section;
    target.focus();
    // A disabled button refuses focus.
    if (document.activeElement === document.body) {
      section.focus();
    }
  });

  function commit(mutation: LinkMutation<Input>, id: string, change: 1 | -1, onSuccess?: () => void) {
    const settle = () => {
      setPendingIds(current => new Set([...current].filter(pendingId => pendingId !== id)));
    };

    setPendingIds(current => new Set(current).add(id));
    mutation({
      variables: { input: toInput(id), connections: [connectionId] },
      onCompleted: (_response, errors) => {
        settle();
        if (!errors?.length) {
          commitLocalUpdate(environment, (store) => {
            const connection = store.get(connectionId);
            const totalCount: unknown = connection?.getValue("totalCount");
            if (typeof totalCount === "number") {
              connection?.setValue(totalCount + change, "totalCount");
            }
          });
          onSuccess?.();
        }
      },
      onError: settle,
    });
  }

  return {
    sectionRef,
    totalCount: pagination.totalCount ?? items.length,
    pages,
    isEmpty: items.length === 0 && !pages.hasNext,
    visibleItems,
    hiddenCount: items.length - visibleItems.length,
    showAll: () => setExpanded(true),
    dialogOpen,
    setDialogOpen,
    pendingIds,
    link: (id: string) => commit(onAttach, id, 1),
    // `name` is given when the row disappears with the link, so the user gets
    // a confirmation. In the dialog the row stays and shows its new state.
    unlink: (id: string, name?: string) => {
      unlinkingIdsRef.current.add(id);
      commit(onDetach, id, -1, () => {
        if (name != null) {
          toast.add({ title: t("linkedItems.messages.unlinked", { name }), type: "success" });
        }
      });
    },
  };
}
