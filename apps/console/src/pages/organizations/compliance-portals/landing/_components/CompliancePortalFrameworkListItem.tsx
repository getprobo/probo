// Copyright (c) 2026 Probo Inc <hello@probo.com>.
//
// Permission to use, copy, modify, and/or distribute this software for any
// purpose with or without fee is hereby granted, provided that the above
// copyright notice and this permission notice appear in all copies.
//
// THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES WITH
// REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF MERCHANTABILITY
// AND FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR ANY SPECIAL, DIRECT,
// INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES WHATSOEVER RESULTING FROM
// LOSS OF USE, DATA OR PROFITS, WHETHER IN AN ACTION OF CONTRACT, NEGLIGENCE OR
// OTHER TORTIOUS ACTION, ARISING OUT OF OR IN CONNECTION WITH THE USE OR
// PERFORMANCE OF THIS SOFTWARE.

import { FrameworkLogo, IconCheckmark1, IconChevronLeft, IconChevronRight, Spinner, Toggle } from "@probo/ui";
import { useCallback, useState } from "react";
import { useTranslation } from "react-i18next";
import { useFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { CompliancePortalFrameworkListItem_complianceFramework$key } from "#/__generated__/core/CompliancePortalFrameworkListItem_complianceFramework.graphql";
import type { CompliancePortalFrameworkListItem_compliancePortal$key } from "#/__generated__/core/CompliancePortalFrameworkListItem_compliancePortal.graphql";
import type { CompliancePortalFrameworkListItem_createMutation } from "#/__generated__/core/CompliancePortalFrameworkListItem_createMutation.graphql";
import type { CompliancePortalFrameworkListItem_deleteMutation } from "#/__generated__/core/CompliancePortalFrameworkListItem_deleteMutation.graphql";
import type { CompliancePortalFrameworkListItem_updateMutation } from "#/__generated__/core/CompliancePortalFrameworkListItem_updateMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

export const compliancePortalFrameworkListItemFragment = graphql`
  fragment CompliancePortalFrameworkListItem_complianceFramework on ComplianceFramework {
    id
    status
    visibility
    framework @required(action: THROW) {
      id
      name
      lightLogo {
        downloadUrl
      }
      darkLogo {
        downloadUrl
      }
    }
  }
`;

const compliancePortalFragment = graphql`
  fragment CompliancePortalFrameworkListItem_compliancePortal on CompliancePortal {
    id
    canUpdate: permission(action: "compliance-portal:portal:update")
  }
`;

const createMutation = graphql`
  mutation CompliancePortalFrameworkListItem_createMutation($input: CreateComplianceFrameworkInput!) {
    createComplianceFramework(input: $input) {
      complianceFrameworkEdge {
        node {
          id
          status
        }
      }
    }
  }
`;

const updateMutation = graphql`
  mutation CompliancePortalFrameworkListItem_updateMutation($input: UpdateComplianceFrameworkInput!) {
    updateComplianceFramework(input: $input) {
      complianceFramework {
        id
        status
      }
    }
  }
`;

const deleteMutation = graphql`
  mutation CompliancePortalFrameworkListItem_deleteMutation($input: DeleteComplianceFrameworkInput!) {
    deleteComplianceFramework(input: $input) {
      deletedComplianceFrameworkId
    }
  }
`;

export interface CompliancePortalFrameworkListItemProps {
  complianceFrameworkKey: CompliancePortalFrameworkListItem_complianceFramework$key;
  compliancePortalKey: CompliancePortalFrameworkListItem_compliancePortal$key;
  onRefetch: () => void;
  isReordering: boolean;
  showReorderControls: boolean;
  canMovePrevious: boolean;
  canMoveNext: boolean;
  onMovePrevious: () => void;
  onMoveNext: () => void;
  isDragging: boolean;
  isDropTarget: boolean;
  onDragStart: () => void;
  onDragOver: (e: React.DragEvent) => void;
  onDrop: () => void;
  onDragEnd: () => void;
}

export function CompliancePortalFrameworkListItem(props: CompliancePortalFrameworkListItemProps) {
  const {
    complianceFrameworkKey,
    compliancePortalKey,
    onRefetch,
    isReordering,
    showReorderControls,
    canMovePrevious,
    canMoveNext,
    onMovePrevious,
    onMoveNext,
    isDragging,
    isDropTarget,
    onDragStart,
    onDragOver,
    onDrop,
    onDragEnd,
  } = props;

  const { t } = useTranslation("organizations/compliance-portals");
  const [optimisticPublic, setOptimisticPublic] = useState<boolean | null>(null);

  const complianceFramework = useFragment(
    compliancePortalFrameworkListItemFragment,
    complianceFrameworkKey,
  );
  const compliancePortal = useFragment(compliancePortalFragment, compliancePortalKey);
  const canUpdate = compliancePortal.canUpdate;
  const compliancePortalId = compliancePortal.id;
  const { id, status, visibility, framework } = complianceFramework;

  const serverPublic = visibility === "PUBLIC";

  if (optimisticPublic !== null && optimisticPublic === serverPublic) {
    setOptimisticPublic(null);
  }

  const isPublic = optimisticPublic ?? serverPublic;

  const [createComplianceFramework, isCreating] = useMutation<CompliancePortalFrameworkListItem_createMutation>(
    createMutation,
    {
      successMessage: t("frameworkList.messages.visibilityUpdated"),
      errorToast: t("frameworkList.errors.visibilityUpdate"),
    },
  );

  const [updateComplianceFramework, isUpdating] = useMutation<CompliancePortalFrameworkListItem_updateMutation>(
    updateMutation,
    {
      successMessage: t("frameworkList.messages.statusUpdated"),
      errorToast: t("frameworkList.errors.statusUpdate"),
    },
  );

  const [deleteComplianceFramework, isDeleting] = useMutation<CompliancePortalFrameworkListItem_deleteMutation>(
    deleteMutation,
    {
      successMessage: t("frameworkList.messages.visibilityUpdated"),
      errorToast: t("frameworkList.errors.visibilityUpdate"),
    },
  );

  const isLoading = isCreating || isUpdating || isDeleting;

  const handleToggle = useCallback(async () => {
    if (!canUpdate || isLoading) return;

    const nextPublic = !isPublic;
    setOptimisticPublic(nextPublic);

    try {
      if (isPublic) {
        await deleteComplianceFramework({
          variables: { input: { id } },
          onCompleted: (_, errors) => {
            if (errors?.length) {
              setOptimisticPublic(null);
              return;
            }
            onRefetch();
          },
        });
      } else {
        await createComplianceFramework({
          variables: {
            input: {
              compliancePortalId,
              frameworkId: framework.id,
              status: "COMPLIANT",
            },
          },
          onCompleted: (_, errors) => {
            if (errors?.length) {
              setOptimisticPublic(null);
              return;
            }
            onRefetch();
          },
        });
      }
    } catch {
      setOptimisticPublic(null);
    }
  }, [
    canUpdate,
    isLoading,
    isPublic,
    deleteComplianceFramework,
    id,
    onRefetch,
    createComplianceFramework,
    compliancePortalId,
    framework.id,
  ]);

  const handleToggleStatus = useCallback(async () => {
    if (!canUpdate || isLoading || !serverPublic) return;

    const nextStatus = status === "IN_PROGRESS" ? "COMPLIANT" : "IN_PROGRESS";

    await updateComplianceFramework({
      variables: {
        input: {
          id,
          status: nextStatus,
        },
      },
      onCompleted: (_, errors) => {
        if (!errors?.length) {
          onRefetch();
        }
      },
    });
  }, [canUpdate, isLoading, serverPublic, status, updateComplianceFramework, id, onRefetch]);

  const draggable = canUpdate && serverPublic && !isLoading && !isReordering;

  const className = [
    "relative flex flex-col items-center gap-3 rounded-lg border p-4 text-center",
    "transition-[background-color,border-color,box-shadow,opacity] duration-200 ease-in-out",
    isPublic
      ? "border-primary-500 bg-primary-50 ring-2 ring-primary-500"
      : "border-border-solid bg-surface-secondary hover:border-border-medium hover:bg-surface-primary",
    draggable && !isDragging && "cursor-grab",
    isDragging && "opacity-50 cursor-grabbing",
    isDropTarget && "ring-offset-2",
    isLoading && "pointer-events-none",
  ]
    .filter(Boolean)
    .join(" ");

  return (
    <div
      className={className}
      aria-busy={isLoading || isReordering}
      draggable={draggable}
      onDragStart={draggable ? onDragStart : undefined}
      onDragOver={onDragOver}
      onDrop={onDrop}
      onDragEnd={onDragEnd}
    >
      {serverPublic && canUpdate && showReorderControls && (
        <div
          className="absolute top-2 left-2 flex items-center gap-0.5"
          onClick={e => e.stopPropagation()}
        >
          <button
            type="button"
            disabled={!canMovePrevious || isLoading || isReordering}
            aria-label={t("frameworkList.actions.movePrevious", { name: framework.name })}
            onClick={onMovePrevious}
            className="flex size-5 items-center justify-center rounded text-txt-tertiary hover:bg-surface-secondary hover:text-txt-primary disabled:cursor-not-allowed disabled:opacity-30"
          >
            <IconChevronLeft size={14} />
          </button>
          <button
            type="button"
            disabled={!canMoveNext || isLoading || isReordering}
            aria-label={t("frameworkList.actions.moveNext", { name: framework.name })}
            onClick={onMoveNext}
            className="flex size-5 items-center justify-center rounded text-txt-tertiary hover:bg-surface-secondary hover:text-txt-primary disabled:cursor-not-allowed disabled:opacity-30"
          >
            <IconChevronRight size={14} />
          </button>
        </div>
      )}
      <button
        type="button"
        disabled={!canUpdate}
        aria-pressed={isPublic}
        aria-label={framework.name}
        onClick={() => void handleToggle()}
        className={[
          "flex w-full flex-col items-center gap-3",
          canUpdate && !isLoading ? "cursor-pointer" : "cursor-default",
        ].join(" ")}
      >
        <span
          className={[
            "absolute top-2 right-2 flex size-5 items-center justify-center rounded-full bg-primary-500 text-white",
            "transition-[opacity,transform] duration-200 ease-in-out",
            isPublic ? "scale-100 opacity-100" : "scale-75 opacity-0",
          ].join(" ")}
          aria-hidden={!isPublic}
        >
          <IconCheckmark1 size={12} />
        </span>

        <div
          className={[
            "flex flex-col items-center gap-3 transition-opacity duration-200 ease-in-out",
            isLoading ? "opacity-50" : "opacity-100",
          ].join(" ")}
        >
          <FrameworkLogo
            className="size-12"
            lightLogoURL={framework.lightLogo?.downloadUrl}
            darkLogoURL={framework.darkLogo?.downloadUrl}
            name={framework.name}
          />

          <span className="text-sm font-medium">{framework.name}</span>
        </div>
      </button>

      {isPublic && (
        <div
          className="flex w-full items-center justify-between gap-2 border-t border-border-low pt-3"
          onClick={e => e.stopPropagation()}
        >
          <span className="text-xs text-txt-secondary">
            {t("frameworkList.status.inProgress")}
          </span>
          <Toggle
            size="sm"
            checked={status === "IN_PROGRESS"}
            disabled={!canUpdate || isLoading || !serverPublic}
            aria-label={t("frameworkList.status.inProgress")}
            onChange={() => void handleToggleStatus().catch(() => {})}
          />
        </div>
      )}

      {isLoading && (
        <span className="absolute inset-0 flex items-center justify-center rounded-lg">
          <Spinner size={24} />
        </span>
      )}
    </div>
  );
}
