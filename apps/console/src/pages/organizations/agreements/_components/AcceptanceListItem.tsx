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

import { dateTimeFormat } from "@probo/i18n";
import { useConfirm } from "@probo/ui";
import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { TableCell } from "@probo/ui/src/v2/Table/TableCell";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import { useFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { AcceptanceListItem_clickwrapAcceptance$key } from "#/__generated__/core/AcceptanceListItem_clickwrapAcceptance.graphql";
import type { AcceptanceListItemRevokeMutation } from "#/__generated__/core/AcceptanceListItemRevokeMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

import { acceptanceColumnWidth } from "./variants";

const acceptanceListItemFragment = graphql`
  fragment AcceptanceListItem_clickwrapAcceptance on ClickwrapAcceptance {
    id
    acceptedEmail
    acceptedAt
    revokedAt
    canRevoke: permission(action: "core:clickwrap-acceptance:revoke")
    subject {
      externalUserId
    }
    documentVersion {
      id
      major
      minor
    }
  }
`;

const revokeAcceptanceMutation = graphql`
  mutation AcceptanceListItemRevokeMutation($id: ID!) {
    revokeClickwrapAcceptance(id: $id) {
      acceptance {
        id
        revokedAt
      }
    }
  }
`;

interface AcceptanceListItemProps {
  acceptanceKey: AcceptanceListItem_clickwrapAcceptance$key;
}

export function AcceptanceListItem({ acceptanceKey }: AcceptanceListItemProps) {
  const { i18n, t } = useTranslation("organizations/agreements");
  const confirm = useConfirm();
  const acceptance = useFragment(acceptanceListItemFragment, acceptanceKey);
  const [revokeAcceptance, isRevoking] = useMutation<AcceptanceListItemRevokeMutation>(
    revokeAcceptanceMutation,
    {
      successMessage: t("acceptances.messages.revoked"),
      errorToast: t("acceptances.errors.revoke"),
    },
  );

  const revoked = acceptance.revokedAt != null;
  const version = acceptance.documentVersion;
  const versionLabel = version != null
    ? `${version.major}.${version.minor}`
    : "—";

  function handleRevoke() {
    confirm(
      async () => {
        await revokeAcceptance({
          variables: { id: acceptance.id },
        });
      },
      {
        message: t("acceptances.revokeConfirmation", {
          email: acceptance.acceptedEmail,
        }),
        label: t("acceptances.actions.revoke"),
      },
    );
  }

  return (
    <TableRow align="start">
      <TableCell minWidth={acceptanceColumnWidth.email}>
        <Text size={2}>{acceptance.acceptedEmail}</Text>
      </TableCell>
      <TableCell minWidth={acceptanceColumnWidth.externalUserId}>
        <Text size={2}>{acceptance.subject?.externalUserId ?? "—"}</Text>
      </TableCell>
      <TableCell width={acceptanceColumnWidth.acceptedAt}>
        <Text size={2}>
          {dateTimeFormat(i18n.language, acceptance.acceptedAt)}
        </Text>
      </TableCell>
      <TableCell width={acceptanceColumnWidth.version}>
        <Text size={2}>{versionLabel}</Text>
      </TableCell>
      <TableCell width={acceptanceColumnWidth.status}>
        <Badge variant="soft" color={revoked ? "neutral" : "green"}>
          {revoked
            ? t("acceptances.status.revoked")
            : t("acceptances.status.active")}
        </Badge>
      </TableCell>
      <TableCell interactive justify="end" width={acceptanceColumnWidth.actions}>
        {acceptance.canRevoke && !revoked && (
          <Button
            variant="soft"
            color="red"
            size={1}
            loading={isRevoking}
            onClick={handleRevoke}
          >
            {t("acceptances.actions.revoke")}
          </Button>
        )}
      </TableCell>
    </TableRow>
  );
}
