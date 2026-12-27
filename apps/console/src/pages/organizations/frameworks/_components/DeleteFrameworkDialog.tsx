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
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Dialog } from "@probo/ui/src/v2/Dialog/Dialog";
import { DialogClose } from "@probo/ui/src/v2/Dialog/DialogClose";
import { DialogDescription } from "@probo/ui/src/v2/Dialog/DialogDescription";
import { DialogFooter } from "@probo/ui/src/v2/Dialog/DialogFooter";
import { DialogHeader } from "@probo/ui/src/v2/Dialog/DialogHeader";
import { DialogPopup } from "@probo/ui/src/v2/Dialog/DialogPopup";
import { DialogTitle } from "@probo/ui/src/v2/Dialog/DialogTitle";
import { useTranslation } from "react-i18next";
import { useFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { DeleteFrameworkDialog_deleteMutation } from "#/__generated__/core/DeleteFrameworkDialog_deleteMutation.graphql";
import type { DeleteFrameworkDialog_framework$key } from "#/__generated__/core/DeleteFrameworkDialog_framework.graphql";
import { useMutation } from "#/lib/relay/useMutation";

const fragment = graphql`
  fragment DeleteFrameworkDialog_framework on Framework {
    id
    name
  }
`;

const deleteFrameworkMutation = graphql`
  mutation DeleteFrameworkDialog_deleteMutation(
    $input: DeleteFrameworkInput!
    $connections: [ID!]!
  ) {
    deleteFramework(input: $input) {
      deletedFrameworkId @deleteEdge(connections: $connections)
    }
  }
`;

interface DeleteFrameworkDialogProps {
  frameworkKey: DeleteFrameworkDialog_framework$key;
  connectionId: string;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onDeleted?: () => void;
}

export function DeleteFrameworkDialog({
  frameworkKey,
  connectionId,
  open,
  onOpenChange,
  onDeleted,
}: DeleteFrameworkDialogProps) {
  const { t } = useTranslation();
  const framework = useFragment(fragment, frameworkKey);
  const [deleteFramework, isDeleting] = useMutation<DeleteFrameworkDialog_deleteMutation>(
    deleteFrameworkMutation,
    {
      successMessage: t("frameworkGraph.messages.deleted"),
      errorToast: t("frameworkGraph.errors.delete"),
    },
  );

  function handleDelete() {
    void deleteFramework({
      variables: {
        input: {
          frameworkId: framework.id,
        },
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
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogPopup>
        <DialogHeader>
          <DialogTitle>{t("frameworksPage.actions.delete")}</DialogTitle>
          <DialogDescription>
            {t("frameworkGraph.deleteConfirmation", { name: framework.name })}
          </DialogDescription>
        </DialogHeader>
        <DialogFooter>
          <DialogClose
            render={(
              <Button type="button" variant="soft" color="neutral">
                {t("common.actions.cancel")}
              </Button>
            )}
          />
          <Button
            type="button"
            variant="solid"
            color="red"
            loading={isDeleting}
            iconStart={<TrashIcon />}
            onClick={handleDelete}
          >
            {t("frameworksPage.actions.delete")}
          </Button>
        </DialogFooter>
      </DialogPopup>
    </Dialog>
  );
}
