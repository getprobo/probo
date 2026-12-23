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

import { Badge, Button, Checkbox, Dialog, DialogContent, DialogFooter, Td, Textarea, Tr, useDialogRef } from "@probo/ui";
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

import soc2Descriptions from "../_lib/soc2Descriptions.json";

const descriptions = new Map(Object.entries(soc2Descriptions));

const compliancePortalFragment = graphql`
  fragment CompliancePortalControlListItem_compliancePortal on CompliancePortal {
    id
    canUpdate: permission(action: "compliance-portal:portal:update")
  }
`;

const controlFragment = graphql`
  fragment CompliancePortalControlListItem_control on Control
  @argumentDefinitions(compliancePortalId: { type: "ID!" }) {
    id
    name
    sectionTitle
    framework @required(action: THROW) {
      id
      name
    }
    compliancePortalControl(compliancePortalId: $compliancePortalId) {
      id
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
        publicDescription
      }
      control {
        id
        compliancePortalControl(compliancePortalId: $compliancePortalId) {
          id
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
      control {
        id
        compliancePortalControl(compliancePortalId: $compliancePortalId) {
          id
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
    const suggestion = control.framework.name === "SOC 2"
      ? descriptions.get(control.sectionTitle)
      : undefined;
    setDraft(catalogControl ? catalogControl.publicDescription ?? "" : suggestion ?? "");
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
              controlId: control.id,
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
    <Tr to={`/organizations/${organizationId}/governance/frameworks/${control.framework.id}/controls/${control.id}`}>
      <Td noLink>
        <Checkbox
          checked={catalogControl !== null}
          onChange={checked => openDialog(!checked)}
          disabled={isMutating || !compliancePortal.canUpdate}
          aria-label={t("controlListItem.actions.toggle", {
            title: control.sectionTitle,
          })}
        />
      </Td>
      <Td>{control.sectionTitle}</Td>
      <Td><Badge variant="neutral">{control.framework.name}</Badge></Td>
      <Td>
        <div className="max-w-lg truncate" title={control.name}>{control.name}</div>
      </Td>
      <Td noLink>
        {catalogControl && (
          <Button
            variant="secondary"
            disabled={isMutating || !compliancePortal.canUpdate}
            onClick={() => openDialog(false)}
          >
            {catalogControl.publicDescription
              ? t("controlListItem.actions.edit")
              : t("controlListItem.actions.add")}
          </Button>
        )}
        <Dialog ref={dialog} title={`${control.framework.name} · ${control.sectionTitle}`}>
          <DialogContent padded className="space-y-3">
            {removing
              ? <p>{t("controlListItem.confirmRemove")}</p>
              : (
                  <>
                    <p>{t("controlListItem.help")}</p>
                    <Textarea
                      aria-label={t("controlList.columns.publicDescription")}
                      value={draft}
                      onChange={event => setDraft(event.target.value)}
                      maxLength={5000}
                      rows={4}
                      disabled={isMutating}
                    />
                  </>
                )}
          </DialogContent>
          <DialogFooter>
            <Button
              variant={removing ? "danger" : "primary"}
              disabled={isMutating || !compliancePortal.canUpdate}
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
