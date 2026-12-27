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
import { Textarea } from "@probo/ui/src/v2/form/Textarea";
import { TextField } from "@probo/ui/src/v2/form/TextField";
import { useEffect } from "react";
import { useTranslation } from "react-i18next";
import { useFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { FrameworkFormDialog_createMutation } from "#/__generated__/core/FrameworkFormDialog_createMutation.graphql";
import type { FrameworkFormDialog_framework$key } from "#/__generated__/core/FrameworkFormDialog_framework.graphql";
import type { FrameworkFormDialog_updateMutation } from "#/__generated__/core/FrameworkFormDialog_updateMutation.graphql";
import { useFormWithSchema } from "#/hooks/useFormWithSchema";
import { useMutation } from "#/lib/relay/useMutation";
import { z } from "#/lib/zod";

import { frameworkFormDialog } from "../variants";

const frameworkFragment = graphql`
  fragment FrameworkFormDialog_framework on Framework {
    id
    name
    description
  }
`;

const createFrameworkMutation = graphql`
  mutation FrameworkFormDialog_createMutation(
    $input: CreateFrameworkInput!
    $connections: [ID!]!
  ) {
    createFramework(input: $input) {
      frameworkEdge @prependEdge(connections: $connections) {
        node {
          id
          ...FrameworkListItem_framework
        }
      }
    }
  }
`;

const updateFrameworkMutation = graphql`
  mutation FrameworkFormDialog_updateMutation($input: UpdateFrameworkInput!) {
    updateFramework(input: $input) {
      framework {
        id
        name
        description
      }
    }
  }
`;

const schema = z.object({
  name: z.string().min(1).max(255),
  description: z.string().max(255).optional().nullable(),
});

interface FrameworkFormDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  organizationId: string;
  connectionId?: string;
  frameworkKey?: FrameworkFormDialog_framework$key;
}

export function FrameworkFormDialog({
  open,
  onOpenChange,
  organizationId,
  connectionId,
  frameworkKey,
}: FrameworkFormDialogProps) {
  const { t } = useTranslation();
  const framework = useFragment(frameworkFragment, frameworkKey ?? null);
  const { fields } = frameworkFormDialog();

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors },
  } = useFormWithSchema(schema, {
    defaultValues: {
      name: framework?.name ?? "",
      description: framework?.description ?? "",
    },
  });

  useEffect(() => {
    if (open) {
      reset({
        name: framework?.name ?? "",
        description: framework?.description ?? "",
      });
    }
  }, [open, framework?.name, framework?.description, reset]);

  const [createFramework, isCreating] = useMutation<FrameworkFormDialog_createMutation>(
    createFrameworkMutation,
    {
      successMessage: t("frameworkFormDialog.messages.created"),
      errorToast: t("frameworkFormDialog.errors.create"),
    },
  );
  const [updateFramework, isUpdating] = useMutation<FrameworkFormDialog_updateMutation>(
    updateFrameworkMutation,
    {
      successMessage: t("frameworkFormDialog.messages.updated"),
      errorToast: t("frameworkFormDialog.errors.update"),
    },
  );

  const isEditing = framework != null;
  const isSubmitting = isCreating || isUpdating;

  function onSubmit(data: z.infer<typeof schema>) {
    if (framework) {
      void updateFramework({
        variables: {
          input: {
            id: framework.id,
            name: data.name,
            description: data.description || null,
          },
        },
      }).then(
        () => {
          onOpenChange(false);
        },
        () => {},
      );
      return;
    }

    if (!connectionId) {
      return;
    }

    void createFramework({
      variables: {
        input: {
          organizationId,
          name: data.name,
          description: data.description || null,
        },
        connections: [connectionId],
      },
    }).then(
      () => {
        reset();
        onOpenChange(false);
      },
      () => {},
    );
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogPopup>
        <form onSubmit={e => void handleSubmit(onSubmit)(e)}>
          <DialogHeader>
            <DialogTitle>
              {isEditing
                ? t("frameworkFormDialog.actions.update")
                : t("frameworkFormDialog.breadcrumb.newFramework")}
            </DialogTitle>
          </DialogHeader>
          <DialogBody>
            <div className={fields()}>
              <Field
                label={t("frameworkFormDialog.fields.title")}
                required
                error={errors.name?.message}
              >
                <TextField
                  {...register("name")}
                  placeholder={t("frameworkFormDialog.fields.title")}
                />
              </Field>
              <Field error={errors.description?.message}>
                <Textarea
                  {...register("description")}
                  aria-label={t("frameworkFormDialog.fields.description")}
                  placeholder={t("frameworkFormDialog.fields.description")}
                  rows={3}
                />
              </Field>
            </div>
          </DialogBody>
          <DialogFooter>
            <DialogClose
              render={(
                <Button type="button" variant="soft" color="neutral">
                  {t("common.actions.cancel")}
                </Button>
              )}
            />
            <Button type="submit" variant="solid" loading={isSubmitting}>
              {isEditing
                ? t("frameworkFormDialog.actions.update")
                : t("frameworkFormDialog.actions.create")}
            </Button>
          </DialogFooter>
        </form>
      </DialogPopup>
    </Dialog>
  );
}
