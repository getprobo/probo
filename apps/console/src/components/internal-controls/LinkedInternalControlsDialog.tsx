// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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

import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { useState } from "react";
import { useTranslation } from "react-i18next";

import { LinkDialog } from "#/components/linked-items/LinkDialog";
import { LinkDialogCategoryFilter } from "#/components/linked-items/LinkDialogCategoryFilter";
import { LinkDialogList } from "#/components/linked-items/LinkDialogList";
import { LinkDialogListItem } from "#/components/linked-items/LinkDialogListItem";
import { matchesSearch } from "#/components/linked-items/matchesSearch";
import { useLinkPages } from "#/components/linked-items/useLinkPages";
import { usePaginatedInternalControls } from "#/hooks/graph/usePaginatedInternalControls";
import { useOrganizationId } from "#/hooks/useOrganizationId";

interface LinkedInternalControlsDialogResultsProps {
  linkedInternalControls: readonly { id: string }[];
  // Items with a link or unlink request in flight.
  pendingIds?: ReadonlySet<string>;
  canUnlink?: boolean;
  onLink: (id: string) => void;
  onUnlink: (id: string) => void;
}

interface LinkedInternalControlsDialogProps extends LinkedInternalControlsDialogResultsProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

export function LinkedInternalControlsDialog({ open, onOpenChange, ...results }: LinkedInternalControlsDialogProps) {
  const { t } = useTranslation();

  return (
    <LinkDialog
      open={open}
      title={t("linkedInternalControlsDialog.title")}
      searchPlaceholder={t("linkedInternalControlsDialog.searchPlaceholder")}
      linkedCount={results.linkedInternalControls.length}
      onOpenChange={onOpenChange}
    >
      {(search, fetchKey) => (
        <LinkedInternalControlsDialogResults search={search} fetchKey={fetchKey} {...results} />
      )}
    </LinkDialog>
  );
}

function LinkedInternalControlsDialogResults(
  props: LinkedInternalControlsDialogResultsProps & { search: string; fetchKey: number },
) {
  const { search, fetchKey, linkedInternalControls, pendingIds, canUnlink = true, onLink, onUnlink } = props;
  const organizationId = useOrganizationId();
  const [category, setCategory] = useState<string | null>(null);
  const { data, loadNext, hasNext, isLoadingNext } = usePaginatedInternalControls(
    organizationId,
    { fetchKey },
  );
  const filtered = search.trim() !== "" || category != null;
  const pages = useLinkPages({ filtered, hasNext, isLoadingNext, loadNext });
  const linkedIds = new Set(linkedInternalControls.map(internalControl => internalControl.id));
  const internalControls = data.internalControls.edges.map(edge => edge.node);
  const categories = Array.from(new Set(internalControls.map(internalControl => internalControl.category)));
  const matches = internalControls.filter(internalControl =>
    (category == null || internalControl.category === category)
    && matchesSearch(search, internalControl.name, internalControl.description),
  );

  return (
    <LinkDialogList
      filtered={filtered}
      filters={<LinkDialogCategoryFilter categories={categories} value={category} onValueChange={setCategory} />}
      pages={pages}
    >
      {matches.map(internalControl => (
        <LinkDialogListItem
          key={internalControl.id}
          name={internalControl.name}
          meta={<Badge>{internalControl.category}</Badge>}
          linked={linkedIds.has(internalControl.id)}
          pending={pendingIds?.has(internalControl.id) ?? false}
          canUnlink={canUnlink}
          onLink={() => onLink(internalControl.id)}
          onUnlink={() => onUnlink(internalControl.id)}
        />
      ))}
    </LinkDialogList>
  );
}
