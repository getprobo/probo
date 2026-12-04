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

import { useCallback, useState, useTransition } from "react";
import { useTranslation } from "react-i18next";
import { useRefetchableFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { CompliancePortalFrameworkList_compliancePortalFragment$key } from "#/__generated__/core/CompliancePortalFrameworkList_compliancePortalFragment.graphql";
import type { CompliancePortalFrameworkList_compliancePortalRefetchQuery } from "#/__generated__/core/CompliancePortalFrameworkList_compliancePortalRefetchQuery.graphql";
import type { CompliancePortalFrameworkList_updateRankMutation } from "#/__generated__/core/CompliancePortalFrameworkList_updateRankMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

import { CompliancePortalFrameworkListItem } from "./CompliancePortalFrameworkListItem";

const compliancePortalFragment = graphql`
  fragment CompliancePortalFrameworkList_compliancePortalFragment on CompliancePortal
  @refetchable(queryName: "CompliancePortalFrameworkList_compliancePortalRefetchQuery")
  @argumentDefinitions(
    first: { type: Int, defaultValue: 100 }
    after: { type: CursorKey, defaultValue: null }
    order: { type: "[ComplianceFrameworkOrder!]", defaultValue: { field: RANK, direction: ASC } }
  ) {
    canUpdate: permission(action: "compliance-portal:portal:update")
    ...CompliancePortalFrameworkListItem_compliancePortal
    complianceFrameworks(first: $first, after: $after, orderBy: $order)
    @connection(key: "CompliancePortalFrameworkList_complianceFrameworks", filters: ["orderBy"]) @required(action: THROW) {
      __id
      edges {
        node {
          id
          rank
          visibility
          framework @required(action: THROW) {
            id
          }
          ...CompliancePortalFrameworkListItem_complianceFramework
        }
      }
    }
  }
`;

const updateRankMutation = graphql`
  mutation CompliancePortalFrameworkList_updateRankMutation($input: UpdateComplianceFrameworkInput!) {
    updateComplianceFramework(input: $input) {
      complianceFramework {
        id
        rank
      }
    }
  }
`;

export interface CompliancePortalFrameworkListProps {
  compliancePortalRef: CompliancePortalFrameworkList_compliancePortalFragment$key;
}

export function CompliancePortalFrameworkList(props: CompliancePortalFrameworkListProps) {
  const { t } = useTranslation("organizations/compliance-portals");
  const [, startTransition] = useTransition();
  const [draggedIndex, setDraggedIndex] = useState<number | null>(null);
  const [dragOverIndex, setDragOverIndex] = useState<number | null>(null);

  const [compliancePortal, refetch] = useRefetchableFragment<
    CompliancePortalFrameworkList_compliancePortalRefetchQuery,
    CompliancePortalFrameworkList_compliancePortalFragment$key
  >(compliancePortalFragment, props.compliancePortalRef);

  const [updateRank, isUpdatingRank] = useMutation<CompliancePortalFrameworkList_updateRankMutation>(
    updateRankMutation,
    {
      successMessage: t("frameworkList.messages.orderUpdated"),
      errorToast: t("frameworkList.errors.orderUpdate"),
    },
  );

  const edges = compliancePortal.complianceFrameworks.edges;
  const canUpdate = compliancePortal.canUpdate;
  const connectionId = compliancePortal.complianceFrameworks.__id;
  const publicIndices = edges.reduce<number[]>((acc, edge, index) => {
    if (edge.node.visibility === "PUBLIC") {
      acc.push(index);
    }
    return acc;
  }, []);
  const publicCount = publicIndices.length;

  const handleRefetch = useCallback(() => {
    startTransition(() => {
      refetch({}, { fetchPolicy: "store-and-network" });
    });
  }, [refetch, startTransition]);

  const reorderFrameworks = useCallback(
    async (fromIndex: number, toIndex: number) => {
      if (
        isUpdatingRank
        || fromIndex === toIndex
        || !canUpdate
        || edges[fromIndex]?.node.visibility !== "PUBLIC"
        || edges[toIndex]?.node.visibility !== "PUBLIC"
      ) {
        return;
      }

      const draggedId = edges[fromIndex].node.id;
      const targetId = edges[toIndex].node.id;
      const targetRank = edges[toIndex].node.rank;

      await updateRank({
        variables: {
          input: {
            id: draggedId,
            rank: targetRank,
          },
        },
        updater: (store) => {
          const connection = store.get(connectionId);
          if (!connection) return;
          const storeEdges = connection.getLinkedRecords("edges");
          if (!storeEdges) return;
          const fromIdx = storeEdges.findIndex(e => e.getLinkedRecord("node")?.getDataID() === draggedId);
          const toIdx = storeEdges.findIndex(e => e.getLinkedRecord("node")?.getDataID() === targetId);
          if (fromIdx === -1 || toIdx === -1) return;
          const reordered = [...storeEdges];
          const [moved] = reordered.splice(fromIdx, 1);
          reordered.splice(toIdx, 0, moved);
          connection.setLinkedRecords(reordered, "edges");
        },
        onCompleted: (_, errors) => {
          startTransition(() => {
            refetch({}, { fetchPolicy: errors?.length ? "network-only" : "store-and-network" });
          });
        },
      });
    },
    [isUpdatingRank, canUpdate, edges, connectionId, updateRank, refetch, startTransition],
  );

  const handleDragOver = (e: React.DragEvent, index: number) => {
    if (isUpdatingRank || draggedIndex === null || edges[index]?.node.visibility !== "PUBLIC") {
      return;
    }
    e.preventDefault();
    if (draggedIndex !== index) {
      setDragOverIndex(index);
    }
  };

  const handleDrop = useCallback(
    async (targetIndex: number) => {
      const fromIndex = draggedIndex;
      setDraggedIndex(null);
      setDragOverIndex(null);

      if (fromIndex === null) {
        return;
      }

      await reorderFrameworks(fromIndex, targetIndex);
    },
    [draggedIndex, reorderFrameworks],
  );

  if (edges.length === 0) {
    return (
      <p className="text-sm text-txt-secondary">
        {t("frameworkList.empty")}
      </p>
    );
  }

  return (
    <div className="space-y-3">
      <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4">
        {edges.map((edge, index) => {
          const publicPos = publicIndices.indexOf(index);
          const prevPublicIndex = publicPos > 0 ? publicIndices[publicPos - 1] : null;
          const nextPublicIndex = publicPos !== -1 && publicPos < publicCount - 1
            ? publicIndices[publicPos + 1]
            : null;

          return (
            <CompliancePortalFrameworkListItem
              key={edge.node.framework.id}
              complianceFrameworkKey={edge.node}
              compliancePortalKey={compliancePortal}
              onRefetch={handleRefetch}
              isReordering={isUpdatingRank}
              showReorderControls={publicCount > 1}
              canMovePrevious={prevPublicIndex !== null}
              canMoveNext={nextPublicIndex !== null}
              onMovePrevious={() => {
                if (prevPublicIndex !== null) {
                  void reorderFrameworks(index, prevPublicIndex).catch(() => {});
                }
              }}
              onMoveNext={() => {
                if (nextPublicIndex !== null) {
                  void reorderFrameworks(index, nextPublicIndex).catch(() => {});
                }
              }}
              isDragging={draggedIndex === index}
              isDropTarget={dragOverIndex === index && draggedIndex !== index}
              onDragStart={() => {
                if (!isUpdatingRank) {
                  setDraggedIndex(index);
                }
              }}
              onDragOver={e => handleDragOver(e, index)}
              onDrop={() => void handleDrop(index).catch(() => {})}
              onDragEnd={() => {
                setDraggedIndex(null);
                setDragOverIndex(null);
              }}
            />
          );
        })}
      </div>

      {publicCount > 1 && canUpdate && (
        <p className="text-sm text-txt-tertiary">
          {t("frameworkList.dragHint")}
        </p>
      )}
    </div>
  );
}
