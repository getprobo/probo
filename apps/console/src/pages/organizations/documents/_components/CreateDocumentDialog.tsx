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

import { formatError } from "@probo/helpers";
import {
  Badge,
  Breadcrumb,
  Button,
  Dialog,
  DialogContent,
  DialogFooter,
  Input,
  Label,
  PropertyRow,
  useDialogRef,
} from "@probo/ui";
import useToast from "@probo/ui/src/v2/Toaster/useToast";
import { type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { useMutation } from "react-relay";
import { graphql } from "relay-runtime";

import type { CreateDocumentDialogMutation } from "#/__generated__/core/CreateDocumentDialogMutation.graphql";
import { ControlledField } from "#/components/form/ControlledField";
import { DocumentClassificationOptions } from "#/components/form/DocumentClassificationOptions";
import { DocumentTypeOptions } from "#/components/form/DocumentTypeOptions";
import { PeopleMultiSelectField } from "#/components/form/PeopleMultiSelectField";
import { useFormWithSchema } from "#/hooks/useFormWithSchema";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { z } from "#/lib/zod";

type CreateDocumentDialogProps = {
  trigger?: ReactNode;
  connection: string;
};

const createDocumentMutation = graphql`
  mutation CreateDocumentDialogMutation(
    $input: CreateDocumentInput!
    $connections: [ID!]!
  ) {
    createDocument(input: $input) {
      documentEdge @prependEdge(connections: $connections) {
        node {
          id
          canUpdate: permission(action: "core:document:update")
          canDelete: permission(action: "core:document:delete")
          canRequestSignatures: permission(action: "core:document-version-signature:request")
          canArchive: permission(action: "core:document:archive")
          canUnarchive: permission(action: "core:document:unarchive")
          ...DocumentListItemFragment
        }
      }
    }
  }
`;

// Each part is one to four digits, and 0.0 is not a version the first publish can take.
function isStartingVersion(value: string): boolean {
  const match = /^(\d{1,4})\.(\d{1,4})$/.exec(value);
  if (match == null) {
    return false;
  }

  return Number(match[1]) + Number(match[2]) > 0;
}

/**
 * Dialog to create or update a document
 */
export function CreateDocumentDialog({ trigger, connection }: CreateDocumentDialogProps) {
  const { t } = useTranslation();
  const organizationId = useOrganizationId();
  const toast = useToast();
  const documentSchema = z.object({
    title: z.string().min(1, t("createDocumentDialog.validation.titleRequired")),
    documentType: z.enum(["OTHER", "GOVERNANCE", "POLICY", "PROCEDURE", "PLAN", "REGISTER", "RECORD", "REPORT", "TEMPLATE"]),
    classification: z.enum(["PUBLIC", "INTERNAL", "CONFIDENTIAL", "SECRET"]),
    defaultApproverIds: z.array(z.string()),
    startingVersion: z.string().refine(
      value => value === "" || isStartingVersion(value),
      t("createDocumentDialog.validation.startingVersionFormat"),
    ),
  });

  const { control, handleSubmit, register, formState, reset } = useFormWithSchema(
    documentSchema,
    {
      defaultValues: {
        documentType: "POLICY",
        classification: "INTERNAL",
        defaultApproverIds: [],
        startingVersion: "",
      },
    },
  );
  const errors = formState.errors ?? {};
  const [createDocument, isLoading]
    = useMutation<CreateDocumentDialogMutation>(createDocumentMutation);

  const onSubmit = ({ startingVersion, ...data }: z.infer<typeof documentSchema>) => {
    const [startingMajor, startingMinor] = startingVersion === ""
      ? [null, null]
      : startingVersion.split(".").map(Number);

    createDocument({
      variables: {
        input: {
          ...data,
          startingMajor,
          startingMinor,
          organizationId,
        },
        connections: [connection],
      },
      onCompleted(_, errors) {
        if (errors?.length) {
          toast.add({
            title: t("createDocumentDialog.errors.title"),
            description: formatError(t("createDocumentDialog.errors.create"), errors),
            type: "error",
          });
          return;
        }
        toast.add({
          title: t("createDocumentDialog.messages.successTitle"),
          description: t("createDocumentDialog.messages.created"),
          type: "success",
        });
        dialogRef.current?.close();
        reset();
      },
      onError(error) {
        toast.add({
          title: t("createDocumentDialog.errors.title"),
          description: error.message,
          type: "error",
        });
      },
    });
  };

  const dialogRef = useDialogRef();

  return (
    <Dialog
      ref={dialogRef}
      trigger={trigger}
      title={(
        <Breadcrumb
          items={[
            t("createDocumentDialog.breadcrumbs.documents"),
            t("createDocumentDialog.breadcrumbs.new"),
          ]}
        />
      )}
    >
      <form onSubmit={e => void handleSubmit(onSubmit)(e)}>
        <DialogContent className="grid grid-cols-[1fr_420px]">
          <div className="py-8 px-10 space-y-4">
            <Input
              id="title"
              aria-label={t("createDocumentDialog.fields.title")}
              required
              variant="title"
              placeholder={t("createDocumentDialog.fields.titlePlaceholder")}
              {...register("title")}
            />
          </div>
          {/* Properties form */}
          <div className="py-5 px-6 bg-subtle">
            <Label>{t("createDocumentDialog.properties.title")}</Label>
            <PropertyRow label={t("createDocumentDialog.properties.status")}>
              <Badge variant="neutral" size="md">
                {t("createDocumentDialog.status.draft")}
              </Badge>
            </PropertyRow>

            <PropertyRow
              id="documentType"
              label={t("createDocumentDialog.properties.type")}
              error={errors.documentType?.message}
            >
              <ControlledField
                control={control}
                name="documentType"
                type="select"
              >
                <DocumentTypeOptions />
              </ControlledField>
            </PropertyRow>

            <PropertyRow
              id="classification"
              label={t("createDocumentDialog.properties.classification")}
              error={errors.classification?.message}
            >
              <ControlledField
                control={control}
                name="classification"
                type="select"
              >
                <DocumentClassificationOptions />
              </ControlledField>
            </PropertyRow>

            <PropertyRow label={t("createDocumentDialog.properties.approvers")}>
              <PeopleMultiSelectField
                name="defaultApproverIds"
                control={control}
                organizationId={organizationId}
                placeholder={t("createDocumentDialog.fields.approversPlaceholder")}
              />
            </PropertyRow>

            <PropertyRow
              id="startingVersion"
              label={t("createDocumentDialog.properties.startingVersion")}
              error={errors.startingVersion?.message}
            >
              <Input
                id="startingVersion"
                inputMode="decimal"
                placeholder={t("createDocumentDialog.fields.startingVersionPlaceholder")}
                {...register("startingVersion")}
              />
            </PropertyRow>

          </div>
        </DialogContent>
        <DialogFooter>
          <Button type="submit" disabled={isLoading}>
            {t("createDocumentDialog.actions.create")}
          </Button>
        </DialogFooter>
      </form>
    </Dialog>
  );
}
