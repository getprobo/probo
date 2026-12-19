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

import { Badge, Checkbox, Td, Tr } from "@probo/ui";
import { InternalControlBadge } from "@probo/ui/src/Molecules/Badge/InternalControlBadge";
import { useCallback, useState } from "react";
import { useTranslation } from "react-i18next";
import { useFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type {
  CompliancePortalInternalControlListItem_compliancePortal$key,
} from "#/__generated__/core/CompliancePortalInternalControlListItem_compliancePortal.graphql";
import type {
  CompliancePortalInternalControlListItem_internalControl$key,
} from "#/__generated__/core/CompliancePortalInternalControlListItem_internalControl.graphql";
import type {
  CompliancePortalInternalControlListItem_linkMutation,
} from "#/__generated__/core/CompliancePortalInternalControlListItem_linkMutation.graphql";
import type {
  CompliancePortalInternalControlListItem_removeMutation,
} from "#/__generated__/core/CompliancePortalInternalControlListItem_removeMutation.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { useMutation } from "#/lib/relay/useMutation";

const compliancePortalFragment = graphql`
  fragment CompliancePortalInternalControlListItem_compliancePortal on CompliancePortal {
    id
    canUpdate: permission(action: "compliance-portal:portal:update")
  }
`;

const internalControlFragment = graphql`
  fragment CompliancePortalInternalControlListItem_internalControl on InternalControl
  @argumentDefinitions(compliancePortalId: { type: "ID!" }) {
    id
    name
    category
    implementationStatus
    compliancePortalInternalControl(compliancePortalId: $compliancePortalId) {
      id
    }
  }
`;

const linkInternalControlMutation = graphql`
  mutation CompliancePortalInternalControlListItem_linkMutation(
    $input: UpdateCompliancePortalInternalControlPublishedInput!
    $compliancePortalId: ID!
  ) {
    updateCompliancePortalInternalControlPublished(input: $input) {
      catalogInternalControl {
        id
      }
      internalControl {
        id
        compliancePortalInternalControl(compliancePortalId: $compliancePortalId) {
          id
        }
      }
    }
  }
`;

const removeInternalControlMutation = graphql`
  mutation CompliancePortalInternalControlListItem_removeMutation(
    $input: DeleteCompliancePortalInternalControlInput!
    $compliancePortalId: ID!
  ) {
    deleteCompliancePortalInternalControl(input: $input) {
      deletedCompliancePortalInternalControlId @deleteRecord
      internalControl {
        id
        compliancePortalInternalControl(compliancePortalId: $compliancePortalId) {
          id
        }
      }
    }
  }
`;

export function CompliancePortalInternalControlListItem(props: {
  compliancePortalKey: CompliancePortalInternalControlListItem_compliancePortal$key;
  internalControlKey: CompliancePortalInternalControlListItem_internalControl$key;
}) {
  const organizationId = useOrganizationId();
  const { t } = useTranslation("organizations/compliance-portals");

  const compliancePortal = useFragment<CompliancePortalInternalControlListItem_compliancePortal$key>(
    compliancePortalFragment,
    props.compliancePortalKey,
  );
  const internalControl = useFragment<CompliancePortalInternalControlListItem_internalControl$key>(
    internalControlFragment,
    props.internalControlKey,
  );
  const catalogInternalControl = internalControl.compliancePortalInternalControl;
  const serverLinked = catalogInternalControl !== null;
  const [pendingLinked, setPendingLinked] = useState<boolean | null>(null);
  const isLinked = pendingLinked ?? serverLinked;

  const [linkInternalControl, isLinking]
    = useMutation<CompliancePortalInternalControlListItem_linkMutation>(
      linkInternalControlMutation,
      {
        successMessage: t("internalControlListItem.messages.linked"),
        errorToast: t("internalControlListItem.errors.link"),
      },
    );

  const [removeInternalControl, isRemoving]
    = useMutation<CompliancePortalInternalControlListItem_removeMutation>(
      removeInternalControlMutation,
      {
        successMessage: t("internalControlListItem.messages.removed"),
        errorToast: t("internalControlListItem.errors.remove"),
      },
    );

  const handleLinkedChange = useCallback(
    async (checked: boolean) => {
      if (!compliancePortal.canUpdate || checked === isLinked) {
        return;
      }

      setPendingLinked(checked);

      try {
        if (checked) {
          await linkInternalControl({
            variables: {
              input: {
                compliancePortalId: compliancePortal.id,
                internalControlId: internalControl.id,
                published: true,
              },
              compliancePortalId: compliancePortal.id,
            },
          });
          setPendingLinked(null);
          return;
        }

        if (!catalogInternalControl) {
          setPendingLinked(null);
          return;
        }

        await removeInternalControl({
          variables: {
            input: {
              id: catalogInternalControl.id,
            },
            compliancePortalId: compliancePortal.id,
          },
        });
        setPendingLinked(null);
      } catch {
        setPendingLinked(null);
      }
    },
    [
      catalogInternalControl,
      compliancePortal.canUpdate,
      compliancePortal.id,
      internalControl.id,
      isLinked,
      linkInternalControl,
      removeInternalControl,
    ],
  );

  const isMutating = isLinking || isRemoving;

  return (
    <Tr to={`/organizations/${organizationId}/governance/internal-controls/${internalControl.id}`}>
      <Td noLink>
        <Checkbox
          checked={isLinked}
          onChange={checked => void handleLinkedChange(checked)}
          disabled={isMutating || !compliancePortal.canUpdate}
          aria-label={t("internalControlListItem.actions.toggle", {
            title: internalControl.name,
          })}
        />
      </Td>
      <Td>
        <div className="flex gap-4 items-center">{internalControl.name}</div>
      </Td>
      <Td>
        <Badge variant="neutral">{internalControl.category}</Badge>
      </Td>
      <Td>
        <InternalControlBadge state={internalControl.implementationStatus} />
      </Td>
    </Tr>
  );
}
