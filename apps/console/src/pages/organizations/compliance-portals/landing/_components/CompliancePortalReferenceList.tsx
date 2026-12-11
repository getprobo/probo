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

import { Table, Tbody, Td, Th, Thead, Tr } from "@probo/ui";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { useRefetchableFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { CompliancePortalReferenceListFragment$key } from "#/__generated__/core/CompliancePortalReferenceListFragment.graphql";
import type { CompliancePortalReferenceListItemFragment$data } from "#/__generated__/core/CompliancePortalReferenceListItemFragment.graphql";
import type { CompliancePortalReferenceListQuery } from "#/__generated__/core/CompliancePortalReferenceListQuery.graphql";
import { useUpdateCompliancePortalReferenceRankMutation } from "#/pages/organizations/compliance-portals/_lib/compliancePortalReferenceMutations";

import { CompliancePortalReferenceListItem } from "./CompliancePortalReferenceListItem";

const fragment = graphql`
  fragment CompliancePortalReferenceListFragment on CompliancePortal
  @refetchable(queryName: "CompliancePortalReferenceListQuery")
  @argumentDefinitions (
    first: { type: Int defaultValue: 100 }
    after: { type: CursorKey defaultValue: null }
    order: { type: "[CompliancePortalReferenceOrder!]", defaultValue: { field: RANK, direction: ASC } }
  ) {
    references(first: $first, after: $after, orderBy: $order)
    @connection(key: "CompliancePortalReferenceList_references", filters: ["orderBy"]) @required(action: THROW) {
      __id
      edges {
        node {
          id
          rank
          ...CompliancePortalReferenceListItemFragment
        }
      }
    }
  }
`;

export function CompliancePortalReferenceList(props: {
  fragmentRef: CompliancePortalReferenceListFragment$key;
  onEdit: (r: CompliancePortalReferenceListItemFragment$data, rank: number) => void;
}) {
  const { fragmentRef, onEdit } = props;

  const { t } = useTranslation("organizations/compliance-portals");

  const [{ references }, refetch] = useRefetchableFragment<
    CompliancePortalReferenceListQuery,
    CompliancePortalReferenceListFragment$key
  >(fragment, fragmentRef);
  const [updateRank] = useUpdateCompliancePortalReferenceRankMutation();

  const [draggedIndex, setDraggedIndex] = useState<number | null>(null);
  const [dragOverIndex, setDragOverIndex] = useState<number | null>(null);

  const handleDragStart = (index: number) => {
    setDraggedIndex(index);
  };

  const handleDragOver = (e: React.DragEvent, index: number) => {
    e.preventDefault();
    if (draggedIndex !== index) {
      setDragOverIndex(index);
    }
  };

  const handleDrop = async (targetIndex: number) => {
    if (draggedIndex === null || draggedIndex === targetIndex) {
      setDraggedIndex(null);
      setDragOverIndex(null);
      return;
    }

    const draggedRef = references.edges[draggedIndex];
    const targetRank = references.edges[targetIndex].node.rank;

    await updateRank({
      variables: {
        input: {
          id: draggedRef.node.id,
          rank: targetRank,
        },
      },
      onCompleted: (_, errors) => {
        if (errors?.length) {
          return;
        }

        refetch({});
      },
    });

    setDraggedIndex(null);
    setDragOverIndex(null);
  };

  return (
    <>
      <Table>
        <Thead>
          <Tr>
            <Th>{t("referenceList.columns.name")}</Th>
            <Th>{t("referenceList.columns.description")}</Th>
            <Th></Th>
          </Tr>
        </Thead>
        <Tbody>
          {references.edges.length === 0 && (
            <Tr>
              <Td colSpan={3} className="text-center text-txt-secondary">
                {t("referenceList.empty")}
              </Td>
            </Tr>
          )}
          {references.edges.map(({ node: reference }, index: number) => (
            <CompliancePortalReferenceListItem
              key={reference.id}
              fragmentRef={reference}
              index={index}
              isDragging={draggedIndex === index}
              isDropTarget={dragOverIndex === index && draggedIndex !== index}
              onEdit={(r: CompliancePortalReferenceListItemFragment$data) => onEdit(r, reference.rank)}
              connectionId={references.__id}
              onDragStart={() => handleDragStart(index)}
              onDragOver={e => handleDragOver(e, index)}
              onDrop={() => void handleDrop(index)}
            />
          ))}
        </Tbody>
      </Table>

      <p className="text-sm text-txt-tertiary">
        {t("referenceList.dragHint")}
      </p>
    </>
  );
}
