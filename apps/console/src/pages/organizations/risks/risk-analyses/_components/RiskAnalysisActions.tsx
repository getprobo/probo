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

import { DotsThreeIcon, GitForkIcon, PencilSimpleIcon, TrashIcon } from "@phosphor-icons/react";
import { ConfirmDialog } from "@probo/ui/src/v2/Dialog/ConfirmDialog";
import { Dropdown } from "@probo/ui/src/v2/Dropdown/Dropdown";
import { DropdownItem } from "@probo/ui/src/v2/Dropdown/DropdownItem";
import { DropdownPopup } from "@probo/ui/src/v2/Dropdown/DropdownPopup";
import { DropdownTrigger } from "@probo/ui/src/v2/Dropdown/DropdownTrigger";
import { IconButton } from "@probo/ui/src/v2/IconButton/IconButton";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { RiskAnalysisActions_riskAnalysis$key } from "#/__generated__/core/RiskAnalysisActions_riskAnalysis.graphql";
import type { RiskAnalysisActionsDeleteMutation } from "#/__generated__/core/RiskAnalysisActionsDeleteMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

import { ForkRiskAnalysisDialog } from "./ForkRiskAnalysisDialog";
import { UpdateRiskAnalysisDialog } from "./UpdateRiskAnalysisDialog";

const riskAnalysisActionsFragment = graphql`
  fragment RiskAnalysisActions_riskAnalysis on RiskAnalysis {
    id
    name
    canUpdate: permission(action: "risk-management:risk-analysis:update")
    canDelete: permission(action: "risk-management:risk-analysis:delete")
    organization {
      id
      canCreateRiskAnalysis: permission(action: "risk-management:risk-analysis:create")
    }
    ...ForkRiskAnalysisDialog_riskAnalysis
    ...UpdateRiskAnalysisDialog_riskAnalysis
  }
`;

const deleteMutation = graphql`
  mutation RiskAnalysisActionsDeleteMutation(
    $input: DeleteRiskAnalysisInput!
    $connections: [ID!]!
  ) {
    deleteRiskAnalysis(input: $input) {
      deletedRiskAnalysisId @deleteEdge(connections: $connections)
    }
  }
`;

interface RiskAnalysisActionsProps {
  riskAnalysisKey: RiskAnalysisActions_riskAnalysis$key;
  connectionId: string;
  // "ghost" in a table row, "soft" next to other header buttons.
  variant?: "ghost" | "soft";
  onDeleted?: () => void;
}

export function RiskAnalysisActions(props: RiskAnalysisActionsProps) {
  const { riskAnalysisKey, connectionId, variant = "ghost", onDeleted } = props;
  const { t } = useTranslation();
  const [openDialog, setOpenDialog] = useState<"fork" | "edit" | "delete" | null>(null);
  const riskAnalysis = useFragment(riskAnalysisActionsFragment, riskAnalysisKey);
  const [deleteRiskAnalysis, isDeleting] = useMutation<RiskAnalysisActionsDeleteMutation>(deleteMutation, {
    successMessage: t("riskAnalysisDetailPage.messages.deleted"),
    errorToast: t("riskAnalysisDetailPage.errors.delete"),
  });
  const canFork = riskAnalysis.organization?.canCreateRiskAnalysis ?? false;

  if (!canFork && !riskAnalysis.canUpdate && !riskAnalysis.canDelete) {
    return null;
  }

  const dialogProps = (dialog: NonNullable<typeof openDialog>) => ({
    open: openDialog === dialog,
    onOpenChange: (open: boolean) => setOpenDialog(open ? dialog : null),
  });

  function handleDelete() {
    void deleteRiskAnalysis({
      variables: {
        input: { riskAnalysisId: riskAnalysis.id },
        connections: [connectionId],
      },
    }).then(
      () => {
        setOpenDialog(null);
        onDeleted?.();
      },
      () => {},
    );
  }

  return (
    <>
      <Dropdown>
        <DropdownTrigger
          render={(
            <IconButton
              variant={variant}
              color="neutral"
              aria-label={t("riskAnalysisDetailPage.actions.menu", { name: riskAnalysis.name })}
            >
              <DotsThreeIcon weight="bold" />
            </IconButton>
          )}
        />
        <DropdownPopup align="end">
          {riskAnalysis.canUpdate && (
            <DropdownItem iconStart={<PencilSimpleIcon />} onClick={() => setOpenDialog("edit")}>
              {t("riskAnalysisDetailPage.actions.edit")}
            </DropdownItem>
          )}
          {canFork && (
            <DropdownItem iconStart={<GitForkIcon />} onClick={() => setOpenDialog("fork")}>
              {t("riskAnalysisDetailPage.actions.fork")}
            </DropdownItem>
          )}
          {riskAnalysis.canDelete && (
            <DropdownItem color="error" iconStart={<TrashIcon />} onClick={() => setOpenDialog("delete")}>
              {t("riskAnalysisDetailPage.actions.delete")}
            </DropdownItem>
          )}
        </DropdownPopup>
      </Dropdown>
      {canFork && (
        <ForkRiskAnalysisDialog
          {...dialogProps("fork")}
          riskAnalysisKey={riskAnalysis}
          connectionId={connectionId}
        />
      )}
      {riskAnalysis.canUpdate && (
        <UpdateRiskAnalysisDialog {...dialogProps("edit")} riskAnalysisKey={riskAnalysis} />
      )}
      {riskAnalysis.canDelete && (
        <ConfirmDialog
          {...dialogProps("delete")}
          title={t("riskAnalysisDetailPage.deleteTitle", { name: riskAnalysis.name })}
          description={t("riskAnalysisDetailPage.deleteConfirmation")}
          cancelLabel={t("common.actions.cancel")}
          confirmLabel={t("riskAnalysisDetailPage.actions.delete")}
          confirmIcon={<TrashIcon />}
          loading={isDeleting}
          onConfirm={handleDelete}
        />
      )}
    </>
  );
}
