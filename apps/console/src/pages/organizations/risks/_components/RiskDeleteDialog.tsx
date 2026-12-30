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

import { TrashIcon } from "@phosphor-icons/react";
import { ConfirmDialog } from "@probo/ui/src/v2/Dialog/ConfirmDialog";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { RiskDeleteDialog_risk$key } from "#/__generated__/core/RiskDeleteDialog_risk.graphql";
import type { RiskDeleteDialogMutation } from "#/__generated__/core/RiskDeleteDialogMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

const riskFragment = graphql`
  fragment RiskDeleteDialog_risk on Risk {
    id
    referenceId
    name
    riskAnalysisHistoryCount @required(action: THROW)
  }
`;

const deleteRiskMutation = graphql`
  mutation RiskDeleteDialogMutation(
    $input: DeleteRiskInput!
    $connections: [ID!]!
  ) {
    deleteRisk(input: $input) {
      deletedRiskId @deleteEdge(connections: $connections)
    }
  }
`;

interface RiskDeleteDialogProps {
  riskKey: RiskDeleteDialog_risk$key;
  connectionId: string;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onDeleted?: () => void;
}

export function RiskDeleteDialog(props: RiskDeleteDialogProps) {
  const { riskKey, connectionId, open, onOpenChange, onDeleted } = props;
  const { t } = useTranslation();
  const risk = useFragment(riskFragment, riskKey);
  const [deleteRisk, isDeleting] = useMutation<RiskDeleteDialogMutation>(deleteRiskMutation, {
    successMessage: t("riskDeleteDialog.messages.deleted"),
    errorToast: t("riskDeleteDialog.errors.delete"),
  });

  function handleConfirm() {
    void deleteRisk({
      variables: {
        input: { riskId: risk.id },
        connections: [connectionId],
      },
    }).then(
      () => {
        onOpenChange(false);
        onDeleted?.();
      },
      () => {},
    );
  }

  return (
    <ConfirmDialog
      open={open}
      onOpenChange={onOpenChange}
      title={t("riskDeleteDialog.title")}
      description={t(
        risk.riskAnalysisHistoryCount > 0
          ? "riskDeleteDialog.confirmationWithHistory"
          : "riskDeleteDialog.confirmation",
        {
          name: risk.name,
          referenceId: risk.referenceId,
          count: risk.riskAnalysisHistoryCount,
        },
      )}
      cancelLabel={t("common.actions.cancel")}
      confirmLabel={t("riskDeleteDialog.actions.delete")}
      confirmIcon={<TrashIcon />}
      loading={isDeleting}
      onConfirm={handleConfirm}
    />
  );
}
