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

import { dateFormat } from "@probo/i18n";
import { Badge, Button, IconChevronDown, IconTrashCan, Spinner, Table, Tbody, Td, Th, Thead, Tr } from "@probo/ui";
import { useTranslation } from "react-i18next";
import { usePaginationFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type {
  CompliancePortalMailingListDeleteMutation,
} from "#/__generated__/core/CompliancePortalMailingListDeleteMutation.graphql";
import type {
  CompliancePortalMailingListFragment$key,
} from "#/__generated__/core/CompliancePortalMailingListFragment.graphql";
import type { CompliancePortalMailingListQuery } from "#/__generated__/core/CompliancePortalMailingListQuery.graphql";
import { useMutation } from "#/lib/relay/useMutation";

const deleteMutation = graphql`
  mutation CompliancePortalMailingListDeleteMutation(
    $input: DeleteMailingListSubscriberInput!
    $connections: [ID!]!
  ) {
    deleteMailingListSubscriber(input: $input) {
      deletedMailingListSubscriberId @deleteEdge(connections: $connections)
    }
  }
`;

const fragment = graphql`
  fragment CompliancePortalMailingListFragment on CompliancePortal
  @argumentDefinitions(
    first: { type: Int, defaultValue: 20 }
    after: { type: CursorKey, defaultValue: null }
  )
  @refetchable(queryName: "CompliancePortalMailingListQuery") {
    mailingList {
      id
      subscribers(
        first: $first
        after: $after
      ) @connection(key: "CompliancePortalMailingList_subscribers") @required(action: THROW) {
        __id
        pageInfo {
          hasNextPage
          endCursor
        }
        edges {
          node {
            id
            fullName
            email
            status
            createdAt
          }
        }
      }
    }
  }
`;

export function CompliancePortalMailingList(props: {
  fragmentRef: CompliancePortalMailingListFragment$key;
}) {
  const { fragmentRef } = props;
  const { t, i18n } = useTranslation("organizations/compliance-portals");

  const {
    data,
    hasNext,
    loadNext,
    isLoadingNext,
  } = usePaginationFragment<CompliancePortalMailingListQuery, CompliancePortalMailingListFragment$key>(
    fragment,
    fragmentRef,
  );

  const subscribers = data.mailingList?.subscribers;

  const [deleteSubscriber, isDeleting] = useMutation<CompliancePortalMailingListDeleteMutation>(
    deleteMutation,
    {
      successMessage: t("mailingList.messages.deleted"),
      errorToast: t("mailingList.errors.delete"),
    },
  );

  const handleDelete = (id: string) => {
    if (!subscribers) return;
    void deleteSubscriber({
      variables: {
        input: { id },
        connections: [subscribers.__id],
      },
    });
  };

  return (
    <>
      {!subscribers || subscribers.edges.length === 0
        ? (
            <Table>
              <Tbody>
                <Tr>
                  <Td className="text-center text-txt-tertiary py-8">
                    {t("mailingList.empty")}
                  </Td>
                </Tr>
              </Tbody>
            </Table>
          )
        : (
            <>
              <Table>
                <Thead>
                  <Tr>
                    <Th>{t("mailingList.columns.name")}</Th>
                    <Th>{t("mailingList.columns.email")}</Th>
                    <Th>{t("mailingList.columns.status")}</Th>
                    <Th>{t("mailingList.columns.subscribedOn")}</Th>
                    <Th />
                  </Tr>
                </Thead>
                <Tbody>
                  {subscribers.edges.map(({ node: subscriber }) => (
                    <Tr key={subscriber.id}>
                      <Td>{subscriber.fullName}</Td>
                      <Td>{subscriber.email}</Td>
                      <Td>
                        <Badge
                          variant={subscriber.status === "CONFIRMED" ? "success" : "warning"}
                        >
                          {subscriber.status === "CONFIRMED" ? t("mailingList.status.confirmed") : t("mailingList.status.pending")}
                        </Badge>
                      </Td>
                      <Td className="text-txt-tertiary text-sm">
                        {dateFormat(i18n.language, subscriber.createdAt)}
                      </Td>
                      <Td className="w-10">
                        <Button
                          variant="tertiary"
                          icon={IconTrashCan}
                          disabled={isDeleting}
                          onClick={() => handleDelete(subscriber.id)}
                          aria-label={t("mailingList.actions.delete")}
                        />
                      </Td>
                    </Tr>
                  ))}
                </Tbody>
              </Table>
              {hasNext && (
                <Button
                  variant="tertiary"
                  onClick={() => loadNext(10)}
                  disabled={isLoadingNext}
                  className="mt-3 mx-auto"
                  icon={IconChevronDown}
                >
                  {isLoadingNext && <Spinner />}
                  {t("mailingList.actions.showMore")}
                </Button>
              )}
            </>
          )}
    </>
  );
}
