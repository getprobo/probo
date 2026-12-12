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

import { ArrowsClockwiseIcon } from "@phosphor-icons/react";
import { DropdownItem } from "@probo/ui/src/v2/Dropdown/DropdownItem";
import { useTranslation } from "react-i18next";
import { graphql } from "relay-runtime";

import type { RefreshAssetInventoryItemMutation } from "#/__generated__/core/RefreshAssetInventoryItemMutation.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { useMutation } from "#/lib/relay/useMutation";

const refreshAssetInventoryMutation = graphql`
  mutation RefreshAssetInventoryItemMutation($input: RefreshAssetInventoryInput!) {
    refreshAssetInventory(input: $input) {
      organization {
        id
      }
    }
  }
`;

export function RefreshAssetInventoryItem(props: { onQueued: () => void }) {
  const { t } = useTranslation("organizations/assets");
  const organizationId = useOrganizationId();
  const [refresh, isRefreshing] = useMutation<RefreshAssetInventoryItemMutation>(
    refreshAssetInventoryMutation,
    { errorToast: t("list.errors.refresh") },
  );

  return (
    <DropdownItem
      iconStart={<ArrowsClockwiseIcon />}
      disabled={isRefreshing}
      onClick={() => {
        void refresh({
          variables: { input: { organizationId } },
        }).then(() => {
          props.onQueued();
        }).catch(() => {});
      }}
    >
      {t("list.actions.refresh")}
    </DropdownItem>
  );
}
