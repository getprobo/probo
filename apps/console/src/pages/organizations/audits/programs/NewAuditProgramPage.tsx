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

import { CaretLeftIcon } from "@phosphor-icons/react";
import { formatDatetime, toPeriod } from "@probo/helpers";
import { usePageTitle } from "@probo/hooks";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Card } from "@probo/ui/src/v2/Card/Card";
import { DateField } from "@probo/ui/src/v2/form/DateField";
import { Field } from "@probo/ui/src/v2/form/Field";
import { TextField } from "@probo/ui/src/v2/form/TextField";
import { Link } from "@probo/ui/src/v2/Link/Link";
import { SelectSkeleton } from "@probo/ui/src/v2/Select/SelectSkeleton";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Suspense } from "react";
import { Controller } from "react-hook-form";
import { useTranslation } from "react-i18next";
import { useNavigate } from "react-router";
import { ConnectionHandler } from "relay-runtime";

import { useFormWithSchema } from "#/hooks/useFormWithSchema";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { z } from "#/lib/zod";

import { AuditProgramFrameworkSelect } from "./_components/AuditProgramFrameworkSelect";
import { useCreateAuditProgram } from "./_lib/auditProgramMutations";

export default function NewAuditProgramPage() {
  const { i18n, t } = useTranslation("organizations/audits/programs");
  const navigate = useNavigate();
  const organizationId = useOrganizationId();

  usePageTitle(t("auditPrograms.create.breadcrumb.new"));

  const programsBase = `/organizations/${organizationId}/governance/audits/programs`;
  const connectionId = ConnectionHandler.getConnectionID(
    organizationId,
    "AuditProgramsPage_auditPrograms",
  );

  const schema = z.object({
    name: z.string().trim().min(1, t("auditPrograms.create.validation.nameRequired")),
    frameworkId: z.string().min(1, t("auditPrograms.create.validation.frameworkRequired")),
    validFrom: z.string().optional(),
    validUntil: z.string().optional(),
  });
  const { control, handleSubmit, register, formState }
    = useFormWithSchema(schema, {
      defaultValues: {
        name: "",
        frameworkId: "",
        validFrom: "",
        validUntil: "",
      },
    });
  const [createAuditProgram] = useCreateAuditProgram();

  const onSubmit = async (data: z.infer<typeof schema>) => {
    let createdId: string | undefined;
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
      onCompleted: (response) => {
        createdId = response.createAuditProgram?.auditProgramEdge?.node?.id;
      },
    });
    void navigate(createdId ? `${programsBase}/${createdId}` : programsBase);
  };

  return (
    <form
      noValidate
      className="flex flex-col gap-6"
      onSubmit={e => void handleSubmit(onSubmit)(e).catch(() => {})}
    >
      <Link
        to={programsBase}
        size={2}
        color="neutral"
        underline={false}
        iconStart={<CaretLeftIcon />}
        className="self-start"
      >
        {t("auditPrograms.list.title")}
      </Link>

      <div className="flex flex-wrap items-start justify-between gap-4">
        <Heading level={1} size={6} weight="medium" highContrast>
          {t("auditPrograms.create.breadcrumb.new")}
        </Heading>
        <Button type="submit" disabled={formState.isSubmitting}>
          {t("auditPrograms.create.actions.create")}
        </Button>
      </div>

      <Card size={2}>
        <div className="grid grid-cols-1 gap-6 md:grid-cols-2">
          <Field
            label={t("auditPrograms.create.fields.name")}
            error={formState.errors.name?.message}
            required
          >
            <TextField
              {...register("name")}
              placeholder={t("auditPrograms.create.fields.namePlaceholder")}
            />
          </Field>
          <Suspense
            fallback={(
              <Field
                label={t("auditPrograms.create.fields.framework")}
                error={formState.errors.frameworkId?.message}
                required
              >
                <SelectSkeleton className="w-full" />
              </Field>
            )}
          >
            <Controller
              control={control}
              name="frameworkId"
              render={({ field }) => (
                <Field
                  label={t("auditPrograms.create.fields.framework")}
                  error={formState.errors.frameworkId?.message}
                  required
                >
                  <AuditProgramFrameworkSelect
                    organizationId={organizationId}
                    value={field.value}
                    onValueChange={field.onChange}
                  />
                </Field>
              )}
            />
          </Suspense>
          <Controller
            control={control}
            name="validFrom"
            render={({ field }) => (
              <Field label={t("auditPrograms.create.fields.validFrom")}>
                <DateField
                  value={field.value ?? ""}
                  onValueChange={field.onChange}
                  locale={i18n.language}
                  nullable
                />
              </Field>
            )}
          />
          <Controller
            control={control}
            name="validUntil"
            render={({ field }) => (
              <Field label={t("auditPrograms.create.fields.validUntil")}>
                <DateField
                  value={field.value ?? ""}
                  onValueChange={field.onChange}
                  locale={i18n.language}
                  nullable
                />
              </Field>
            )}
          />
        </div>
      </Card>
    </form>
  );
}
