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

import { DotsThreeVerticalIcon, PencilSimpleIcon, TrashIcon } from "@phosphor-icons/react";
import { dateFormat } from "@probo/i18n";
import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { Card } from "@probo/ui/src/v2/Card/Card";
import { CardLink } from "@probo/ui/src/v2/Card/CardLink";
import { Dropdown } from "@probo/ui/src/v2/Dropdown/Dropdown";
import { DropdownItem } from "@probo/ui/src/v2/Dropdown/DropdownItem";
import { DropdownPopup } from "@probo/ui/src/v2/Dropdown/DropdownPopup";
import { DropdownTrigger } from "@probo/ui/src/v2/Dropdown/DropdownTrigger";
import { IconButton } from "@probo/ui/src/v2/IconButton/IconButton";
import { Separator } from "@probo/ui/src/v2/Separator/Separator";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { useFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { FrameworkListItem_framework$key } from "#/__generated__/core/FrameworkListItem_framework.graphql";

import { frameworkListItem } from "../variants";

import { DeleteFrameworkDialog } from "./DeleteFrameworkDialog";
import { FrameworkFormDialog } from "./FrameworkFormDialog";
import { FrameworkLogo } from "./FrameworkLogo";

const fragment = graphql`
  fragment FrameworkListItem_framework on Framework {
    id
    name
    description
    updatedAt
    lightLogo {
      downloadUrl
    }
    darkLogo {
      downloadUrl
    }
    controls(first: 0) {
      totalCount
    }
    canUpdate: permission(action: "core:framework:update")
    canDelete: permission(action: "core:framework:delete")
    ...FrameworkFormDialog_framework
    ...DeleteFrameworkDialog_framework
  }
`;

interface FrameworkListItemProps {
  organizationId: string;
  connectionId: string;
  frameworkKey: FrameworkListItem_framework$key;
}

export function FrameworkListItem({
  organizationId,
  connectionId,
  frameworkKey,
}: FrameworkListItemProps) {
  const { t, i18n } = useTranslation();
  const framework = useFragment(fragment, frameworkKey);
  const [editOpen, setEditOpen] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);

  const hasActions = framework.canUpdate || framework.canDelete;
  const controlCount = framework.controls?.totalCount ?? 0;
  const { card, body, logo, identity, title, description, meta, menu } = frameworkListItem();

  return (
    <Card variant="soft" size={2} padding="none" interactive className={card()}>
      <div className={body()}>
        <div className={logo()}>
          <FrameworkLogo
            name={framework.name}
            lightLogoURL={framework.lightLogo?.downloadUrl}
            darkLogoURL={framework.darkLogo?.downloadUrl}
            size="md"
          />
        </div>
        <div className={identity()}>
          <Heading level={2} size={3} weight="medium" highContrast className={title()}>
            <CardLink to={framework.id}>
              {framework.name}
            </CardLink>
          </Heading>
          {framework.description && (
            <Text size={2} color="faint" className={description()}>
              {framework.description}
            </Text>
          )}
        </div>
      </div>
      <Separator />
      <div className={meta()}>
        <Badge variant="soft" color="neutral" size={1}>
          {t("frameworkControlDialog.breadcrumb.controls")}
          {": "}
          {controlCount}
        </Badge>
        <Text size={1} color="faint">
          {dateFormat(i18n.language, framework.updatedAt)}
        </Text>
      </div>
      {hasActions && (
        <div className={menu()}>
          <Dropdown>
            <DropdownTrigger
              render={(
                <IconButton
                  variant="ghost"
                  color="neutral"
                  size={1}
                  aria-label={t("frameworksPage.actions.more")}
                >
                  <DotsThreeVerticalIcon />
                </IconButton>
              )}
            />
            <DropdownPopup align="end">
              {framework.canUpdate && (
                <DropdownItem
                  iconStart={<PencilSimpleIcon />}
                  onClick={() => setEditOpen(true)}
                >
                  {t("frameworksPage.actions.edit")}
                </DropdownItem>
              )}
              {framework.canDelete && (
                <DropdownItem
                  color="error"
                  iconStart={<TrashIcon />}
                  onClick={() => setDeleteOpen(true)}
                >
                  {t("frameworksPage.actions.delete")}
                </DropdownItem>
              )}
            </DropdownPopup>
          </Dropdown>
        </div>
      )}
      {framework.canUpdate && (
        <FrameworkFormDialog
          open={editOpen}
          onOpenChange={setEditOpen}
          organizationId={organizationId}
          frameworkKey={framework}
        />
      )}
      {framework.canDelete && (
        <DeleteFrameworkDialog
          frameworkKey={framework}
          connectionId={connectionId}
          open={deleteOpen}
          onOpenChange={setDeleteOpen}
        />
      )}
    </Card>
  );
}
