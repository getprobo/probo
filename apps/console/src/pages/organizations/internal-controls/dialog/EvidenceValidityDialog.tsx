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

import { formatDatetime, toDateInput } from "@probo/helpers";
import {
  Breadcrumb,
  Button,
  Dialog,
  DialogContent,
  DialogFooter,
  Field,
  Input,
  type useDialogRef,
} from "@probo/ui";
import { useForm } from "react-hook-form";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { EvidenceValidityDialog_evidence$key } from "#/__generated__/core/EvidenceValidityDialog_evidence.graphql";
import type { EvidenceValidityDialogMutation } from "#/__generated__/core/EvidenceValidityDialogMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

const evidenceValidityDialogFragment = graphql`
  fragment EvidenceValidityDialog_evidence on Evidence {
    id
    period {
      start
      end
    }
    validUntil
  }
`;

const updateEvidenceMutation = graphql`
  mutation EvidenceValidityDialogMutation($input: UpdateEvidenceInput!) {
    updateEvidence(input: $input) {
      evidence {
        id
        period {
          start
          end
        }
        validUntil
        updatedAt
      }
    }
  }
`;

type FormData = {
  periodStart: string;
  periodEnd: string;
  validUntil: string;
};

interface EvidenceValidityDialogProps {
  evidenceKey: EvidenceValidityDialog_evidence$key;
  dialogRef: ReturnType<typeof useDialogRef>;
}

export function EvidenceValidityDialog({
  evidenceKey,
  dialogRef,
}: EvidenceValidityDialogProps) {
  const { t } = useTranslation();
  const evidence = useFragment(evidenceValidityDialogFragment, evidenceKey);
  const [updateEvidence, isUpdating]
    = useMutation<EvidenceValidityDialogMutation>(updateEvidenceMutation);
  const { register, handleSubmit, formState } = useForm<FormData>({
    values: {
      periodStart: toDateInput(evidence.period?.start),
      periodEnd: toDateInput(evidence.period?.end),
      validUntil: toDateInput(evidence.validUntil),
    },
  });

  const onSubmit = async (data: FormData) => {
    try {
      await updateEvidence({
        variables: {
          input: {
            id: evidence.id,
            period: {
              start: formatDatetime(data.periodStart) ?? null,
              end: formatDatetime(data.periodEnd) ?? null,
            },
            validUntil: formatDatetime(data.validUntil) ?? null,
          },
        },
      });
      dialogRef.current?.close();
    } catch {
      // Error toast is handled by useMutation.
    }
  };

  return (
    <Dialog
      ref={dialogRef}
      title={(
        <Breadcrumb
          items={[
            t("evidenceValidityDialog.breadcrumb.evidences"),
            t("evidenceValidityDialog.title"),
          ]}
        />
      )}
    >
      <form onSubmit={e => void handleSubmit(onSubmit)(e)}>
        <DialogContent padded className="space-y-4">
          <Field label={t("evidenceValidityDialog.fields.periodStart")}>
            <Input {...register("periodStart")} type="date" />
          </Field>
          <Field
            label={t("evidenceValidityDialog.fields.periodEnd")}
            error={formState.errors.periodEnd?.message}
          >
            <Input
              {...register("periodEnd", {
                validate: (value, formValues) =>
                  !value
                  || !formValues.periodStart
                  || value >= formValues.periodStart
                  || t("evidenceValidityDialog.validation.periodEndBeforeStart"),
              })}
              type="date"
            />
          </Field>
          <Field
            label={t("evidenceValidityDialog.fields.validUntil")}
            help={t("evidenceValidityDialog.help.validUntil")}
          >
            <Input {...register("validUntil")} type="date" />
          </Field>
        </DialogContent>
        <DialogFooter>
          <Button type="submit" disabled={isUpdating}>
            {t("evidenceValidityDialog.actions.save")}
          </Button>
        </DialogFooter>
      </form>
    </Dialog>
  );
}
