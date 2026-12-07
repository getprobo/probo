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

import { formatDatetime, toPeriod } from "@probo/helpers";
import {
  Breadcrumb,
  Button,
  Dialog,
  DialogContent,
  DialogFooter,
  Field,
  Input,
  Select,
  useDialogRef,
} from "@probo/ui";
import { type ReactNode, Suspense } from "react";
import { Controller } from "react-hook-form";
import { useTranslation } from "react-i18next";

import { useFormWithSchema } from "#/hooks/useFormWithSchema";
import { z } from "#/lib/zod";

import { useCreateAuditProgram } from "../_lib/auditProgramMutations";

import { AuditProgramFrameworkSelect } from "./AuditProgramFrameworkSelect";

interface CreateAuditProgramDialogProps {
  children: ReactNode;
  connectionId: string;
  organizationId: string;
}

export function CreateAuditProgramDialog({
  children,
  connectionId,
  organizationId,
}: CreateAuditProgramDialogProps) {
  const { t } = useTranslation("organizations/audits/programs");
  const schema = z.object({
    name: z.string().trim().min(1, t("auditPrograms.create.validation.nameRequired")),
    frameworkId: z.string().min(1, t("auditPrograms.create.validation.frameworkRequired")),
    validFrom: z.string().optional(),
    validUntil: z.string().optional(),
  });
  const { control, handleSubmit, register, formState, reset }
    = useFormWithSchema(schema, {
      defaultValues: {
        name: "",
        frameworkId: "",
        validFrom: "",
        validUntil: "",
      },
    });
  const ref = useDialogRef();
  const [createAuditProgram] = useCreateAuditProgram();

  const onSubmit = async (data: z.infer<typeof schema>) => {
    await createAuditProgram({
      variables: {
        input: {
          organizationId,
          frameworkId: data.frameworkId,
          name: data.name,
          validity: toPeriod(
            formatDatetime(data.validFrom),
            formatDatetime(data.validUntil),
          ),
        },
        connections: [connectionId],
      },
    });
    ref.current?.close();
    reset();
  };

  return (
    <Dialog
      ref={ref}
      trigger={children}
      title={(
        <Breadcrumb
          items={[
            t("auditPrograms.create.breadcrumb.programs"),
            t("auditPrograms.create.breadcrumb.new"),
          ]}
        />
      )}
    >
      <form onSubmit={e => void handleSubmit(onSubmit)(e).catch(() => {})} className="space-y-4">
        <DialogContent padded className="space-y-4">
          <Field
            label={t("auditPrograms.create.fields.name")}
            error={formState.errors.name?.message}
          >
            <Input
              {...register("name")}
              placeholder={t("auditPrograms.create.fields.namePlaceholder")}
            />
          </Field>
          <Field
            label={t("auditPrograms.create.fields.framework")}
            error={formState.errors.frameworkId?.message}
          >
            <Suspense
              fallback={(
                <Select
                  variant="editor"
                  disabled
                  placeholder={t("auditPrograms.create.loading")}
                />
              )}
            >
              <Controller
                control={control}
                name="frameworkId"
                render={({ field }) => (
                  <AuditProgramFrameworkSelect
                    organizationId={organizationId}
                    value={field.value}
                    onValueChange={field.onChange}
                  />
                )}
              />
            </Suspense>
          </Field>
          <Field label={t("auditPrograms.create.fields.validFrom")}>
            <Input {...register("validFrom")} type="date" />
          </Field>
          <Field label={t("auditPrograms.create.fields.validUntil")}>
            <Input {...register("validUntil")} type="date" />
          </Field>
        </DialogContent>
        <DialogFooter>
          <Button disabled={formState.isSubmitting} type="submit">
            {t("auditPrograms.create.actions.create")}
          </Button>
        </DialogFooter>
      </form>
    </Dialog>
  );
}
