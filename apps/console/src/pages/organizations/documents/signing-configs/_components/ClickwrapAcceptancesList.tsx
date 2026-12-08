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

import { formatDate } from "@probo/helpers";
import { Badge, Button, useConfirm } from "@probo/ui";
import useToast from "@probo/ui/src/v2/Toaster/useToast";
import { useTransition } from "react";
import { useTranslation } from "react-i18next";
import { usePaginationFragment, useFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { ClickwrapAcceptancesList_signingConfig$key } from "#/__generated__/core/ClickwrapAcceptancesList_signingConfig.graphql";
import type { ClickwrapAcceptancesList_acceptanceItem$key } from "#/__generated__/core/ClickwrapAcceptancesList_acceptanceItem.graphql";
import type { ClickwrapAcceptancesList_revokeMutation } from "#/__generated__/core/ClickwrapAcceptancesList_revokeMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

const signingConfigFragment = graphql`
  fragment ClickwrapAcceptancesList_signingConfig on DocumentSigningConfig
  @refetchable(queryName: "ClickwrapAcceptancesListRefetchQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 20 }
    after: { type: "String", defaultValue: null }
  ) {
    acceptances(first: $first, after: $after)
    @connection(key: "ClickwrapAcceptancesList_acceptances", filters: []) {
      edges {
        node {
          id
          ...ClickwrapAcceptancesList_acceptanceItem
        }
      }
      pageInfo {
        hasNextPage
      }
    }
  }
`;

const acceptanceItemFragment = graphql`
  fragment ClickwrapAcceptancesList_acceptanceItem on ClickwrapAcceptance {
    id
    acceptedEmail
    acceptedFullName
    acceptedAt
    mode
    sealed
    revokedAt
    subject {
      externalUserId
    }
    documentVersion {
      id
    }
    canRevoke: permission(action: "core:clickwrap-acceptance:revoke")
  }
`;

const revokeAcceptanceMutation = graphql`
  mutation ClickwrapAcceptancesList_revokeMutation($id: ID!) {
    revokeClickwrapAcceptance(id: $id) {
      acceptance {
        id
        revokedAt
        canRevoke: permission(action: "core:clickwrap-acceptance:revoke")
      }
    }
  }
`;

function ClickwrapAcceptanceListItem(props: {
  acceptanceKey: ClickwrapAcceptancesList_acceptanceItem$key;
}) {
  const { acceptanceKey } = props;
  const { t } = useTranslation();
  const toast = useToast();
  const confirm = useConfirm();

  const acceptance = useFragment<ClickwrapAcceptancesList_acceptanceItem$key>(
    acceptanceItemFragment,
    acceptanceKey,
  );

  const [revokeClickwrapAcceptance, isRevoking] =
    useMutation<ClickwrapAcceptancesList_revokeMutation>(revokeAcceptanceMutation);

  const handleRevoke = () => {
    confirm(
      () =>
        new Promise<void>((resolve) => {
          revokeClickwrapAcceptance({
            variables: { id: acceptance.id },
            onCompleted() {
              toast.add({
                title: t("signingConfigs.acceptances.messages.revoked"),
                type: "success",
              });
              resolve();
            },
            onError() {
              resolve();
            },
          });
        }),
      { message: t("signingConfigs.acceptances.confirmRevoke") },
    );
  };

  const isRevoked = acceptance.revokedAt != null;

  return (
    <tr className="border-b border-border-solid last:border-0">
      <td className="py-2 pr-4">
        <div className="text-sm font-medium text-txt-primary">
          {acceptance.acceptedEmail}
        </div>
        {acceptance.acceptedFullName && (
          <div className="text-xs text-txt-secondary">
            {acceptance.acceptedFullName}
          </div>
        )}
      </td>
      <td className="py-2 pr-4 text-sm text-txt-secondary">
        {acceptance.subject.externalUserId}
      </td>
      <td className="py-2 pr-4 text-sm text-txt-secondary">
        {formatDate(acceptance.acceptedAt)}
      </td>
      <td className="py-2 pr-4">
        <div className="flex gap-2">
          {acceptance.mode === "TEST" && (
            <Badge variant="warning">{t("signingConfigs.mode.test")}</Badge>
          )}
          {isRevoked ? (
            <Badge variant="negative">
              {t("signingConfigs.acceptances.status.revoked")}
            </Badge>
          ) : (
            <Badge variant="positive">
              {t("signingConfigs.acceptances.status.accepted")}
            </Badge>
          )}
          {acceptance.sealed && (
            <Badge variant="neutral">
              {t("signingConfigs.acceptances.status.sealed")}
            </Badge>
          )}
        </div>
      </td>
      <td className="py-2 text-right">
        {acceptance.canRevoke && !isRevoked && (
          <Button
            variant="ghost"
            size="sm"
            onClick={handleRevoke}
            disabled={isRevoking}
          >
            {t("signingConfigs.acceptances.actions.revoke")}
          </Button>
        )}
      </td>
    </tr>
  );
}

export function ClickwrapAcceptancesList(props: {
  signingConfigKey: ClickwrapAcceptancesList_signingConfig$key;
}) {
  const { signingConfigKey } = props;
  const { t } = useTranslation();
  const [isPending, startTransition] = useTransition();

  const { data, loadNext, hasNext, isLoadingNext } = usePaginationFragment(
    signingConfigFragment,
    signingConfigKey,
  );

  const acceptances = data.acceptances.edges.map((e) => e.node);

  if (acceptances.length === 0) {
    return (
      <div>
        <h3 className="text-sm font-medium text-txt-primary mb-3">
          {t("signingConfigs.acceptances.title")}
        </h3>
        <p className="text-sm text-txt-secondary">
          {t("signingConfigs.acceptances.empty")}
        </p>
      </div>
    );
  }

  return (
    <div>
      <h3 className="text-sm font-medium text-txt-primary mb-3">
        {t("signingConfigs.acceptances.title")}
      </h3>
      <div
        aria-busy={isPending}
        className={`transition-opacity ${isPending ? "opacity-60" : ""}`}
      >
        <table className="w-full text-left">
          <thead>
            <tr className="border-b border-border-solid text-xs text-txt-secondary">
              <th className="pb-2 pr-4 font-medium">
                {t("signingConfigs.acceptances.columns.email")}
              </th>
              <th className="pb-2 pr-4 font-medium">
                {t("signingConfigs.acceptances.columns.externalUserId")}
              </th>
              <th className="pb-2 pr-4 font-medium">
                {t("signingConfigs.acceptances.columns.acceptedAt")}
              </th>
              <th className="pb-2 pr-4 font-medium">
                {t("signingConfigs.acceptances.columns.status")}
              </th>
              <th className="pb-2" />
            </tr>
          </thead>
          <tbody>
            {acceptances.map((acceptance) => (
              <ClickwrapAcceptanceListItem
                key={acceptance.id}
                acceptanceKey={acceptance}
              />
            ))}
          </tbody>
        </table>
        {hasNext && (
          <div className="mt-3">
            <Button
              variant="ghost"
              size="sm"
              onClick={() => startTransition(() => loadNext(20))}
              disabled={isLoadingNext}
            >
              {t("common.loadMore")}
            </Button>
          </div>
        )}
      </div>
    </div>
  );
}
