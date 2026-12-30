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

import { LinkBreakIcon, LinkIcon, PlusIcon } from "@phosphor-icons/react";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { IconButton } from "@probo/ui/src/v2/IconButton/IconButton";
import { Link } from "@probo/ui/src/v2/Link/Link";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useFragment, usePaginationFragment } from "react-relay";

import type { TreatmentPlanInternalControlList_internalControl$key } from "#/__generated__/core/TreatmentPlanInternalControlList_internalControl.graphql";
import type { TreatmentPlanInternalControlList_meta$key } from "#/__generated__/core/TreatmentPlanInternalControlList_meta.graphql";
import type { TreatmentPlanInternalControlList_treatmentPlan$key } from "#/__generated__/core/TreatmentPlanInternalControlList_treatmentPlan.graphql";
import type { TreatmentPlanInternalControlListCreateMutation } from "#/__generated__/core/TreatmentPlanInternalControlListCreateMutation.graphql";
import type { TreatmentPlanInternalControlListDetachMutation } from "#/__generated__/core/TreatmentPlanInternalControlListDetachMutation.graphql";
import type { TreatmentPlanInternalControlListPaginationQuery } from "#/__generated__/core/TreatmentPlanInternalControlListPaginationQuery.graphql";
import { InternalControlStatusBadge } from "#/components/internal-controls/InternalControlStatusBadge";
import { LinkedInternalControlsDialog } from "#/components/internal-controls/LinkedInternalControlsDialog";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { useMutation } from "#/lib/relay/useMutation";
import InternalControlFormDialog from "#/pages/organizations/internal-controls/dialog/InternalControlFormDialog";

import { treatmentPlanInternalControls } from "../variants";

const PAGE_SIZE = 50;

export const mitigationInternalControlListMetaFragment = graphql`
  fragment TreatmentPlanInternalControlList_meta on Mitigation {
    id
    treatment
    canUpdate: permission(action: "risk-management:mitigation:update")
    organization @required(action: THROW) {
      canCreateInternalControl: permission(action: "core:internal-control:create")
    }
  }
`;

export const mitigationInternalControlListFragment = graphql`
  fragment TreatmentPlanInternalControlList_treatmentPlan on Mitigation
  @refetchable(queryName: "TreatmentPlanInternalControlListPaginationQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 50 }
    after: { type: "CursorKey", defaultValue: null }
    asOf: { type: "Datetime", defaultValue: null }
  ) {
    id
    internalControls(first: $first, after: $after, asOf: $asOf)
      @connection(key: "TreatmentPlanInternalControlList_internalControls", filters: ["asOf"]) @required(action: THROW) {
      __id
      asOf
      edges {
        node {
          id
          ...TreatmentPlanInternalControlList_internalControl
        }
      }
    }
  }
`;

const internalControlFragment = graphql`
  fragment TreatmentPlanInternalControlList_internalControl on InternalControl {
    id
    name
    implementationStatus
  }
`;

const attachInternalControlMutation = graphql`
  mutation TreatmentPlanInternalControlListCreateMutation(
    $input: CreateMitigationInternalControlMappingInput!
    $connections: [ID!]!
  ) {
    createMitigationInternalControlMapping(input: $input) {
      internalControlEdge @prependEdge(connections: $connections) {
        node {
          id
          ...TreatmentPlanInternalControlList_internalControl
        }
      }
      mitigationEdge {
        node {
          id
          netLikelihood
          netImpact
          netRiskScore
          internalControlCount: internalControls(first: 0) {
            totalCount
          }
          implementedInternalControls: internalControls(
            first: 0
            filter: { state: IMPLEMENTED }
          ) {
            totalCount
          }
          inProgressInternalControls: internalControls(
            first: 0
            filter: { state: IN_PROGRESS }
          ) {
            totalCount
          }
          notImplementedInternalControls: internalControls(
            first: 0
            filter: { state: NOT_IMPLEMENTED }
          ) {
            totalCount
          }
        }
      }
    }
  }
`;

const detachInternalControlMutation = graphql`
  mutation TreatmentPlanInternalControlListDetachMutation(
    $input: DeleteMitigationInternalControlMappingInput!
    $connections: [ID!]!
  ) {
    deleteMitigationInternalControlMapping(input: $input) {
      deletedInternalControlId @deleteEdge(connections: $connections)
      deletedMitigationId
      mitigation {
        id
        netLikelihood
        netImpact
        netRiskScore
        internalControlCount: internalControls(first: 0) {
          totalCount
        }
        implementedInternalControls: internalControls(first: 0, filter: { state: IMPLEMENTED }) {
          totalCount
        }
        inProgressInternalControls: internalControls(first: 0, filter: { state: IN_PROGRESS }) {
          totalCount
        }
        notImplementedInternalControls: internalControls(
          first: 0
          filter: { state: NOT_IMPLEMENTED }
        ) {
          totalCount
        }
      }
    }
  }
`;

interface TreatmentPlanInternalControlListProps {
  treatmentPlanKey: TreatmentPlanInternalControlList_treatmentPlan$key & TreatmentPlanInternalControlList_meta$key;
  onChanged?: () => void;
}

export function TreatmentPlanInternalControlList({
  treatmentPlanKey,
  onChanged,
}: TreatmentPlanInternalControlListProps) {
  const { t } = useTranslation();
  const meta = useFragment(
    mitigationInternalControlListMetaFragment,
    treatmentPlanKey as TreatmentPlanInternalControlList_meta$key,
  );
  const { data: treatmentPlan, hasNext, isLoadingNext, loadNext }
    = usePaginationFragment<
      TreatmentPlanInternalControlListPaginationQuery,
      TreatmentPlanInternalControlList_treatmentPlan$key
    >(
      mitigationInternalControlListFragment,
      treatmentPlanKey as TreatmentPlanInternalControlList_treatmentPlan$key,
    );
  const internalControls = treatmentPlan.internalControls?.edges?.map(edge => edge.node) ?? [];
  const connectionId = treatmentPlan.internalControls?.__id ?? "";
  const [attachInternalControl] = useMutation<TreatmentPlanInternalControlListCreateMutation>(
    attachInternalControlMutation,
    { errorToast: t("mitigationInternalControlList.errors.link") },
  );
  const [detachInternalControl] = useMutation<TreatmentPlanInternalControlListDetachMutation>(
    detachInternalControlMutation,
    { errorToast: t("mitigationInternalControlList.errors.unlink") },
  );
  const [pendingIds, setPendingIds] = useState<ReadonlySet<string>>(new Set());
  const [linkOpen, setLinkOpen] = useState(false);
  const accepted = meta.treatment === "ACCEPTED";
  const hasAsOf = treatmentPlan.internalControls?.asOf != null;
  const readOnly = !meta.canUpdate || accepted || hasAsOf;
  const canCreateInternalControl = meta.organization.canCreateInternalControl;

  async function change(internalControlId: string, mutate: () => Promise<unknown>) {
    if (pendingIds.has(internalControlId)) {
      return;
    }

    setPendingIds(ids => new Set(ids).add(internalControlId));
    try {
      await mutate();
      onChanged?.();
    } catch {
      // useMutation shows the error.
    } finally {
      setPendingIds(ids => new Set([...ids].filter(id => id !== internalControlId)));
    }
  }

  function variables(internalControlId: string) {
    return {
      input: { internalControlId, mitigationId: treatmentPlan.id },
      connections: [connectionId],
    };
  }

  function handleLink(internalControlId: string) {
    return change(internalControlId, () => attachInternalControl({ variables: variables(internalControlId) }));
  }

  function handleUnlink(internalControlId: string) {
    return change(internalControlId, () => detachInternalControl({ variables: variables(internalControlId) }));
  }

  const { root, header, actions, list, loadMore } = treatmentPlanInternalControls();

  return (
    <div className={root()}>
      <div className={header()}>
        <Heading level={3} size={2} weight="medium" highContrast>
          {t("mitigationInternalControlList.title")}
        </Heading>
        {!readOnly && (
          <div className={actions()}>
            {canCreateInternalControl && (
              <InternalControlFormDialog onCreated={handleLink}>
                <Button variant="soft" color="neutral" iconStart={<PlusIcon />}>
                  {t("mitigationInternalControlList.actions.create")}
                </Button>
              </InternalControlFormDialog>
            )}
            <Button variant="soft" color="neutral" iconStart={<LinkIcon />} onClick={() => setLinkOpen(true)}>
              {t("mitigationInternalControlList.actions.link")}
            </Button>
            <LinkedInternalControlsDialog
              open={linkOpen}
              onOpenChange={setLinkOpen}
              linkedInternalControls={internalControls}
              pendingIds={pendingIds}
              onLink={id => void handleLink(id)}
              onUnlink={id => void handleUnlink(id)}
            />
          </div>
        )}
      </div>
      {internalControls.length === 0
        ? (
            <Text size={2}>
              {accepted
                ? t("mitigationInternalControlList.acceptedEmpty")
                : t("mitigationInternalControlList.empty")}
            </Text>
          )
        : (
            <ul className={list()}>
              {internalControls.map(internalControl => (
                <TreatmentPlanInternalControlListItem
                  key={internalControl.id}
                  internalControlKey={internalControl}
                  readOnly={readOnly}
                  hasAsOf={hasAsOf}
                  disabled={pendingIds.has(internalControl.id)}
                  onDetach={id => void handleUnlink(id)}
                />
              ))}
            </ul>
          )}
      {hasNext && (
        <Button
          variant="ghost"
          color="neutral"
          className={loadMore()}
          loading={isLoadingNext}
          onClick={() => loadNext(PAGE_SIZE)}
        >
          {t("common.actions.loadMore")}
        </Button>
      )}
    </div>
  );
}

function TreatmentPlanInternalControlListItem({
  internalControlKey,
  readOnly,
  hasAsOf,
  disabled,
  onDetach,
}: {
  internalControlKey: TreatmentPlanInternalControlList_internalControl$key;
  readOnly: boolean;
  hasAsOf: boolean;
  disabled: boolean;
  onDetach: (internalControlId: string) => void;
}) {
  const { t } = useTranslation();
  const organizationId = useOrganizationId();
  const internalControl = useFragment(internalControlFragment, internalControlKey);
  const deleted = internalControl.name === "";
  const label = deleted ? t("mitigationInternalControlList.deleted") : internalControl.name;
  const { item, name, status } = treatmentPlanInternalControls();

  return (
    <li className={item()}>
      {deleted || hasAsOf
        ? <Text size={2} highContrast={!deleted} className={name()}>{label}</Text>
        : (
            <Link
              highContrast
              underline={false}
              to={`/organizations/${organizationId}/governance/internal-controls/${internalControl.id}`}
              className={name()}
            >
              {label}
            </Link>
          )}
      <div className={status()}>
        <InternalControlStatusBadge status={internalControl.implementationStatus} />
        {!readOnly && (
          <IconButton
            variant="ghost"
            color="neutral"
            disabled={disabled}
            aria-label={t("mitigationInternalControlList.actions.unlink", { name: label })}
            onClick={() => onDetach(internalControl.id)}
          >
            <LinkBreakIcon />
          </IconButton>
        )}
      </div>
    </li>
  );
}
