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

import { Button } from "@probo/ui/src/v2/Button/Button";
import { Dialog } from "@probo/ui/src/v2/Dialog/Dialog";
import { DialogBody } from "@probo/ui/src/v2/Dialog/DialogBody";
import { DialogClose } from "@probo/ui/src/v2/Dialog/DialogClose";
import { DialogDescription } from "@probo/ui/src/v2/Dialog/DialogDescription";
import { DialogFooter } from "@probo/ui/src/v2/Dialog/DialogFooter";
import { DialogHeader } from "@probo/ui/src/v2/Dialog/DialogHeader";
import { DialogPopup } from "@probo/ui/src/v2/Dialog/DialogPopup";
import { DialogTitle } from "@probo/ui/src/v2/Dialog/DialogTitle";
import { Spinner } from "@probo/ui/src/v2/Spinner/Spinner";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { startTransition, Suspense, useEffect, useRef } from "react";
import { useTranslation } from "react-i18next";
import {
  type PreloadedQuery,
  usePreloadedQuery,
  useQueryLoader,
} from "react-relay";
import { graphql } from "relay-runtime";

import type { TreatmentPlanInternalControlsDialogQuery } from "#/__generated__/core/TreatmentPlanInternalControlsDialogQuery.graphql";
import { RiskScoreBadge } from "#/components/risks/RiskScoreBadge";

import { treatmentPlanDialog } from "../variants";

import { TreatmentPlanInternalControlList } from "./TreatmentPlanInternalControlList";

const mitigationInternalControlsDialogQuery = graphql`
  query TreatmentPlanInternalControlsDialogQuery($mitigationId: ID!) {
    node(id: $mitigationId) @required(action: THROW) {
      __typename
      ... on Mitigation {
        netLikelihood @required(action: THROW)
        netImpact @required(action: THROW)
        riskAnalysis @required(action: THROW) {
          matrixSize {
            rows
            cols
          }
          scoreLevels {
            level
            minScore
          }
        }
        ...TreatmentPlanInternalControlList_meta
        ...TreatmentPlanInternalControlList_treatmentPlan
      }
    }
  }
`;

interface TreatmentPlanInternalControlsDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  treatmentPlanId: string;
  riskAnalysisName: string;
}

export function TreatmentPlanInternalControlsDialog(props: TreatmentPlanInternalControlsDialogProps) {
  const { open, onOpenChange, treatmentPlanId, riskAnalysisName } = props;
  const { t } = useTranslation();
  const popupRef = useRef<HTMLDivElement>(null);

  return (
    <Dialog
      open={open}
      onOpenChange={(nextOpen, { event }) => {
        // The legacy "New internal control" dialog opens from this one. Closing
        // it must not also close this dialog.
        const target = event.target instanceof Element ? event.target : null;
        const source = target?.closest("[role=dialog]");
        const inNestedOverlay = target != null && target.closest("[data-state=open]") != null && !popupRef.current?.contains(target);
        if (!nextOpen && ((source != null && source !== popupRef.current) || inNestedOverlay)) {
          return;
        }
        onOpenChange(nextOpen);
      }}
    >
      <DialogPopup ref={popupRef}>
        <DialogHeader>
          <DialogTitle>{t("mitigationInternalControlsDialog.title")}</DialogTitle>
          <DialogDescription>{riskAnalysisName}</DialogDescription>
        </DialogHeader>
        <DialogBody>
          <TreatmentPlanInternalControlsLoader treatmentPlanId={treatmentPlanId} />
        </DialogBody>
        <DialogFooter>
          <DialogClose
            render={(
              <Button variant="soft" color="neutral">{t("common.actions.close")}</Button>
            )}
          />
        </DialogFooter>
      </DialogPopup>
    </Dialog>
  );
}

// Mounts with the popup, so each opening loads the current controls.
function TreatmentPlanInternalControlsLoader({ treatmentPlanId }: { treatmentPlanId: string }) {
  const { t } = useTranslation();
  const { loading } = treatmentPlanDialog();
  const [queryRef, loadQuery] = useQueryLoader<TreatmentPlanInternalControlsDialogQuery>(
    mitigationInternalControlsDialogQuery,
  );

  useEffect(() => {
    loadQuery({ mitigationId: treatmentPlanId }, { fetchPolicy: "store-and-network" });
  }, [loadQuery, treatmentPlanId]);

  const fallback = (
    <div role="status" aria-label={t("mitigationInternalControlsDialog.loading")} className={loading()}>
      <Spinner />
    </div>
  );

  if (!queryRef) {
    return fallback;
  }

  return (
    <Suspense fallback={fallback}>
      <TreatmentPlanInternalControlsContent
        queryRef={queryRef}
        onChanged={() => {
          // Keeps the list, and a dialog opened from it, on screen meanwhile.
          startTransition(() => {
            loadQuery({ mitigationId: treatmentPlanId }, { fetchPolicy: "network-only" });
          });
        }}
      />
    </Suspense>
  );
}

function TreatmentPlanInternalControlsContent({
  queryRef,
  onChanged,
}: {
  queryRef: PreloadedQuery<TreatmentPlanInternalControlsDialogQuery>;
  onChanged: () => void;
}) {
  const { t } = useTranslation();
  const { body, netRisk } = treatmentPlanDialog();
  const { node } = usePreloadedQuery<TreatmentPlanInternalControlsDialogQuery>(
    mitigationInternalControlsDialogQuery,
    queryRef,
  );
  if (node.__typename !== "Mitigation") {
    throw new Error("invalid node type");
  }

  return (
    <div className={body()}>
      <div className={netRisk()}>
        <Text size={2}>{t("ui.risk.net")}</Text>
        <RiskScoreBadge
          likelihood={node.netLikelihood}
          impact={node.netImpact}
          matrixSize={node.riskAnalysis.matrixSize ?? undefined}
          scoreLevels={node.riskAnalysis.scoreLevels}
        />
      </div>
      <TreatmentPlanInternalControlList treatmentPlanKey={node} onChanged={onChanged} />
    </div>
  );
}
