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

import { useConfirm } from "@probo/ui";
import { useTranslation } from "react-i18next";
import { graphql } from "relay-runtime";

import type { auditProgramMutationsCreateMutation } from "#/__generated__/core/auditProgramMutationsCreateMutation.graphql";
import type { auditProgramMutationsDeleteMutation } from "#/__generated__/core/auditProgramMutationsDeleteMutation.graphql";
import type { auditProgramMutationsPlanNextAuditMutation } from "#/__generated__/core/auditProgramMutationsPlanNextAuditMutation.graphql";
import type { auditProgramMutationsUpdateMutation } from "#/__generated__/core/auditProgramMutationsUpdateMutation.graphql";
import { useMutationWithToasts } from "#/hooks/useMutationWithToasts";

const createAuditProgramMutation = graphql`
  mutation auditProgramMutationsCreateMutation(
    $input: CreateAuditProgramInput!
    $connections: [ID!]!
  ) {
    createAuditProgram(input: $input) {
      auditProgramEdge @prependEdge(connections: $connections) {
        node {
          id
          ...AuditProgramListItem_auditProgram
        }
      }
    }
  }
`;

const updateAuditProgramMutation = graphql`
  mutation auditProgramMutationsUpdateMutation($input: UpdateAuditProgramInput!) {
    updateAuditProgram(input: $input) {
      auditProgram {
        id
        name
        validity {
          start
          end
        }
        framework {
          id
          name
        }
        updatedAt
        ...AuditProgramCycleCard_auditProgram
      }
    }
  }
`;

const deleteAuditProgramMutation = graphql`
  mutation auditProgramMutationsDeleteMutation(
    $input: DeleteAuditProgramInput!
    $connections: [ID!]!
  ) {
    deleteAuditProgram(input: $input) {
      deletedAuditProgramId @deleteEdge(connections: $connections)
    }
  }
`;

const planNextAuditMutation = graphql`
  mutation auditProgramMutationsPlanNextAuditMutation(
    $input: PlanNextAuditInput!
    $connections: [ID!]!
  ) {
    planNextAudit(input: $input) {
      auditEdge @prependEdge(connections: $connections) {
        node {
          id
          ...AuditProgramAuditListItem_audit
          auditProgram {
            id
            ...AuditProgramCycleCard_auditProgram
          }
        }
      }
    }
  }
`;

export function useCreateAuditProgram() {
  const { t } = useTranslation("organizations/audits/programs");

  return useMutationWithToasts<auditProgramMutationsCreateMutation>(
    createAuditProgramMutation,
    {
      successMessage: t("auditPrograms.messages.created"),
      errorMessage: t("auditPrograms.errors.create"),
    },
  );
}

export function useUpdateAuditProgram() {
  const { t } = useTranslation("organizations/audits/programs");

  return useMutationWithToasts<auditProgramMutationsUpdateMutation>(
    updateAuditProgramMutation,
    {
      successMessage: t("auditPrograms.messages.updated"),
      errorMessage: t("auditPrograms.errors.update"),
    },
  );
}

export function useDeleteAuditProgram(
  auditProgram: { id: string; name: string },
  connectionId: string,
  onSuccess?: () => void,
) {
  const { t } = useTranslation("organizations/audits/programs");
  const confirm = useConfirm();
  const [mutate] = useMutationWithToasts<auditProgramMutationsDeleteMutation>(
    deleteAuditProgramMutation,
    {
      successMessage: t("auditPrograms.messages.deleted"),
      errorMessage: t("auditPrograms.errors.delete"),
    },
  );

  return () => {
    confirm(
      async () => {
        await mutate({
          variables: {
            input: { auditProgramId: auditProgram.id },
            connections: [connectionId],
          },
        });
        onSuccess?.();
      },
      {
        message: t("auditPrograms.deleteConfirmation", {
          name: auditProgram.name,
        }),
      },
    );
  };
}

export function usePlanNextAudit(auditProgramId: string, connectionId: string) {
  const { t } = useTranslation("organizations/audits/programs");
  const [mutate, isPlanning] = useMutationWithToasts<auditProgramMutationsPlanNextAuditMutation>(
    planNextAuditMutation,
    {
      successMessage: t("auditPrograms.messages.planned"),
      errorMessage: t("auditPrograms.errors.plan"),
    },
  );

  const planNextAudit = async (auditProgramRole: string | null): Promise<string | null> => {
    let auditId: string | null = null;
    await mutate({
      variables: {
        input: { auditProgramId, auditProgramRole },
        connections: [connectionId],
      },
      onCompleted: (response) => {
        auditId = response.planNextAudit?.auditEdge?.node.id ?? null;
      },
    });

    return auditId;
  };

  return [planNextAudit, isPlanning] as const;
}
