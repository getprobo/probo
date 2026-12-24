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

import { CheckIcon, LinkBreakIcon, LinkIcon } from "@phosphor-icons/react";
import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { ListItem } from "@probo/ui/src/v2/List/ListItem";
import { ListItemContent } from "@probo/ui/src/v2/List/ListItemContent";
import { Text } from "@probo/ui/src/v2/typography/Text";
import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";

import { PendingButton } from "./PendingButton";
import { linkDialog } from "./variants";

interface LinkDialogListItemProps {
  name: string;
  // Secondary line, next to the linked state.
  meta?: ReactNode;
  linked: boolean;
  pending: boolean;
  canUnlink: boolean;
  onLink: () => void;
  onUnlink: () => void;
}

export function LinkDialogListItem(props: LinkDialogListItemProps) {
  const { name, meta, linked, pending, canUnlink, onLink, onUnlink } = props;
  const { t } = useTranslation();
  const { itemName, itemMeta } = linkDialog();

  return (
    <ListItem>
      <ListItemContent>
        <Text size={2} weight="medium" highContrast className={itemName()}>{name}</Text>
        <div className={itemMeta()}>
          {meta}
          {linked && (
            <Badge color="green" iconStart={<CheckIcon />}>{t("linkedItems.linked")}</Badge>
          )}
        </div>
      </ListItemContent>
      {(!linked || canUnlink) && (
        <PendingButton
          variant={linked ? "ghost" : "soft"}
          color="neutral"
          iconStart={linked ? <LinkBreakIcon /> : <LinkIcon />}
          pending={pending}
          aria-label={linked
            ? t("linkedItems.actions.unlinkNamed", { name })
            : t("linkedItems.actions.linkNamed", { name })}
          onClick={linked ? onUnlink : onLink}
        >
          {linked ? t("linkedItems.actions.unlink") : t("linkedItems.actions.link")}
        </PendingButton>
      )}
    </ListItem>
  );
}
