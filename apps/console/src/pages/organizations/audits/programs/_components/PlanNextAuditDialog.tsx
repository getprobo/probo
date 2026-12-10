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
import { DialogFooter } from "@probo/ui/src/v2/Dialog/DialogFooter";
import { DialogHeader } from "@probo/ui/src/v2/Dialog/DialogHeader";
import { DialogPopup } from "@probo/ui/src/v2/Dialog/DialogPopup";
import { DialogTitle } from "@probo/ui/src/v2/Dialog/DialogTitle";
import { Field } from "@probo/ui/src/v2/form/Field";
import { TextField } from "@probo/ui/src/v2/form/TextField";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useId } from "react";
import { useTranslation } from "react-i18next";

import { useFormWithSchema } from "#/hooks/useFormWithSchema";
import { z } from "#/lib/zod";

import { usePlanNextAudit } from "../_lib/auditProgramMutations";

interface PlanNextAuditDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  auditProgramId: string;
  connectionId: string;
  onPlanned: (auditId: string) => void;
}

export function PlanNextAuditDialog({
  open,
  onOpenChange,
  auditProgramId,
  connectionId,
  onPlanned,
}: PlanNextAuditDialogProps) {
  const { t } = useTranslation("organizations/audits/programs");
  const roleHelpId = useId();
  const schema = z.object({
    auditProgramRole: z.string().trim().max(1000, t("auditPrograms.cycle.plan.roleTooLong")),
  });
  const { handleSubmit, register, formState, reset }
    = useFormWithSchema(schema, {
      defaultValues: {
        auditProgramRole: "",
      },
    });
  const [planNextAudit] = usePlanNextAudit(auditProgramId, connectionId);

  const onSubmit = async (data: z.infer<typeof schema>) => {
    const auditId = await planNextAudit(data.auditProgramRole || null);
    onOpenChange(false);
    reset();
    if (auditId) {
      onPlanned(auditId);
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogPopup>
        <DialogHeader>
          <DialogTitle>{t("auditPrograms.cycle.plan.title")}</DialogTitle>
        </DialogHeader>
        <form noValidate onSubmit={e => void handleSubmit(onSubmit)(e).catch(() => {})}>
          <DialogBody className="space-y-4">
            <Field
              label={t("auditPrograms.cycle.plan.role")}
              error={formState.errors.auditProgramRole?.message}
            >
              <TextField
                {...register("auditProgramRole")}
                aria-describedby={roleHelpId}
                placeholder={t("auditPrograms.cycle.plan.rolePlaceholder")}
              />
            </Field>
            <Text id={roleHelpId} size={2} color="neutral">
              {t("auditPrograms.cycle.plan.roleHelp")}
            </Text>
          </DialogBody>
          <DialogFooter>
            <DialogClose
              render={(
                <Button type="button" variant="soft" color="neutral">
                  {t("common.actions.cancel")}
                </Button>
              )}
            />
            <Button disabled={formState.isSubmitting} type="submit">
              {t("auditPrograms.cycle.plan.submit")}
            </Button>
          </DialogFooter>
        </form>
      </DialogPopup>
    </Dialog>
  );
}
