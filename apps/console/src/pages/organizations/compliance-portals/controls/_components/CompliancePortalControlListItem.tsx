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

import { Badge, Button, Checkbox, Dialog, DialogContent, DialogFooter, Input, Td, Textarea, Tr, useDialogRef } from "@probo/ui";
import { InternalControlBadge } from "@probo/ui/src/Molecules/Badge/InternalControlBadge";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { useFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type {
  CompliancePortalControlListItem_compliancePortal$key,
} from "#/__generated__/core/CompliancePortalControlListItem_compliancePortal.graphql";
import type {
  CompliancePortalControlListItem_control$key,
} from "#/__generated__/core/CompliancePortalControlListItem_control.graphql";
import type {
  CompliancePortalControlListItem_linkMutation,
} from "#/__generated__/core/CompliancePortalControlListItem_linkMutation.graphql";
import type {
  CompliancePortalControlListItem_removeMutation,
} from "#/__generated__/core/CompliancePortalControlListItem_removeMutation.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { useMutation } from "#/lib/relay/useMutation";

const compliancePortalFragment = graphql`
  fragment CompliancePortalControlListItem_compliancePortal on CompliancePortal {
    id
    canUpdate: permission(action: "compliance-portal:portal:update")
  }
`;

const controlFragment = graphql`
  fragment CompliancePortalControlListItem_control on InternalControl
  @argumentDefinitions(compliancePortalId: { type: "ID!" }) {
    id
    name
    category
    implementationStatus
    compliancePortalControl(compliancePortalId: $compliancePortalId) {
      id
      publicName
      publicCategory
      showStatus
      publicDescription
    }
  }
`;

const linkControlMutation = graphql`
  mutation CompliancePortalControlListItem_linkMutation(
    $input: UpdateCompliancePortalControlPublishedInput!
    $compliancePortalId: ID!
  ) {
    updateCompliancePortalControlPublished(input: $input) {
      catalogControl {
        id
        publicName
        publicCategory
        showStatus
        publicDescription
      }
      internalControl {
        id
        compliancePortalControl(compliancePortalId: $compliancePortalId) {
          id
          publicName
          publicCategory
          showStatus
          publicDescription
        }
      }
    }
  }
`;

const removeControlMutation = graphql`
  mutation CompliancePortalControlListItem_removeMutation(
    $input: DeleteCompliancePortalControlInput!
    $compliancePortalId: ID!
  ) {
    deleteCompliancePortalControl(input: $input) {
      deletedCompliancePortalControlId @deleteRecord
      internalControl {
        id
        compliancePortalControl(compliancePortalId: $compliancePortalId) {
          id
          publicName
          publicCategory
          showStatus
          publicDescription
        }
      }
    }
  }
`;

export function CompliancePortalControlListItem(props: {
  compliancePortalKey: CompliancePortalControlListItem_compliancePortal$key;
  controlKey: CompliancePortalControlListItem_control$key;
}) {
  const organizationId = useOrganizationId();
  const { t } = useTranslation("organizations/compliance-portals");

  const compliancePortal = useFragment<CompliancePortalControlListItem_compliancePortal$key>(
    compliancePortalFragment,
    props.compliancePortalKey,
  );
  const control = useFragment<CompliancePortalControlListItem_control$key>(
    controlFragment,
    props.controlKey,
  );
  const catalogControl = control.compliancePortalControl;
  const dialog = useDialogRef();
  const [name, setName] = useState("");
  const [category, setCategory] = useState("");
  const [showStatus, setShowStatus] = useState(false);
  const [draft, setDraft] = useState("");
  const [removing, setRemoving] = useState(false);

  const [linkControl, isLinking]
    = useMutation<CompliancePortalControlListItem_linkMutation>(
      linkControlMutation,
      {
        successMessage: t("controlListItem.messages.saved"),
        errorToast: t("controlListItem.errors.save"),
      },
    );

  const [removeControl, isRemoving]
    = useMutation<CompliancePortalControlListItem_removeMutation>(
      removeControlMutation,
      {
        successMessage: t("controlListItem.messages.removed"),
        errorToast: t("controlListItem.errors.remove"),
      },
    );

  const isMutating = isLinking || isRemoving;

  const openDialog = (remove: boolean) => {
    setRemoving(remove);
    setName(catalogControl?.publicName ?? "");
    setCategory(catalogControl?.publicCategory ?? "");
    setShowStatus(catalogControl?.showStatus ?? false);
    setDraft(catalogControl?.publicDescription ?? "");
    dialog.current?.open();
  };

  const save = async () => {
    if (!compliancePortal.canUpdate || isMutating) {
      return;
    }

    try {
      if (removing) {
        if (!catalogControl) {
          return;
        }
        await removeControl({
          variables: {
            input: { id: catalogControl.id },
            compliancePortalId: compliancePortal.id,
          },
        });
      } else {
        await linkControl({
          variables: {
            input: {
              compliancePortalId: compliancePortal.id,
              internalControlId: control.id,
              publicName: name.trim(),
              publicCategory: category.trim(),
              showStatus,
              published: true,
              publicDescription: draft.trim(),
            },
            compliancePortalId: compliancePortal.id,
          },
        });
      }
      dialog.current?.close();
    } catch {
      // useMutation shows the error. Keep the draft open for a retry.
    }
  };

  return (
    <Tr to={`/organizations/${organizationId}/governance/internal-controls/${control.id}`}>
      <Td noLink>
        <Checkbox
          checked={catalogControl !== null}
          onChange={checked => openDialog(!checked)}
          disabled={isMutating || !compliancePortal.canUpdate}
          aria-label={t("controlListItem.actions.toggle", {
            title: control.name,
          })}
        />
      </Td>
      <Td>{control.name}</Td>
      <Td><Badge variant="neutral">{control.category}</Badge></Td>
      <Td><InternalControlBadge state={control.implementationStatus} /></Td>
      <Td noLink>
        {catalogControl && (
          <Button
            variant="secondary"
            disabled={isMutating || !compliancePortal.canUpdate}
            onClick={() => openDialog(false)}
          >
            {catalogControl.publicName}
          </Button>
        )}
        <Dialog ref={dialog} title={control.name}>
          <DialogContent padded className="space-y-3">
            {removing
              ? <p>{t("controlListItem.confirmRemove")}</p>
              : (
                  <>
                    <p>{t("controlListItem.help")}</p>
                    <label className="block space-y-1">
                      {t("controlList.columns.publicName")}
                      <Input
                        value={name}
                        onValueChange={setName}
                        maxLength={160}
                        disabled={isMutating}
                        required
                      />
                    </label>
                    <label className="block space-y-1">
                      {t("controlList.columns.publicCategory")}
                      <Input
                        value={category}
                        onValueChange={setCategory}
                        maxLength={100}
                        disabled={isMutating}
                        required
                      />
                    </label>
                    <label className="block space-y-1">
                      {t("controlList.columns.publicDescription")}
                      <Textarea
                        value={draft}
                        onChange={event => setDraft(event.target.value)}
                        maxLength={5000}
                        rows={4}
                        disabled={isMutating}
                      />
                    </label>
                    <label className="flex items-center gap-2">
                      <Checkbox checked={showStatus} onChange={setShowStatus} disabled={isMutating} />
                      {t("controlListItem.showStatus")}
                    </label>
                  </>
                )}
          </DialogContent>
          <DialogFooter>
            <Button
              variant={removing ? "danger" : "primary"}
              disabled={isMutating || !compliancePortal.canUpdate || (!removing && (!name.trim() || !category.trim()))}
              onClick={() => void save()}
            >
              {removing
                ? t("controlListItem.actions.remove")
                : t("controlListItem.actions.publish")}
            </Button>
          </DialogFooter>
        </Dialog>
      </Td>
    </Tr>
  );
}
