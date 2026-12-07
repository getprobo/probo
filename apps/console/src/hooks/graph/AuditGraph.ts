// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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

import { type Period, promisifyMutation } from "@probo/helpers";
import { useConfirm } from "@probo/ui";
import { useTranslation } from "react-i18next";
import { useMutation } from "react-relay";
import { graphql } from "relay-runtime";

import { auditFrameworkNames } from "#/components/audits/formatAuditFrameworkNames";

import { useMutationWithToasts } from "../useMutationWithToasts";

/* eslint-disable relay/unused-fields, relay/must-colocate-fragment-spreads */

export const auditsQuery = graphql`
  query AuditGraphListQuery($organizationId: ID!) {
    node(id: $organizationId) {
      ... on Organization {
        canCreateAudit: permission(action: "core:audit:create")
        ...AuditsPageFragment
        ...AuditsTabs_organization
      }
    }
  }
`;

export const auditFrameworksFragment = graphql`
  fragment AuditGraphFrameworks_audit on Audit
  @refetchable(queryName: "AuditGraphFrameworksPaginationQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 100 }
    after: { type: "CursorKey", defaultValue: null }
  ) {
    frameworks(first: $first, after: $after)
      @connection(key: "AuditGraph_frameworks") @required(action: THROW) {
      __id
      edges {
        cursor
        node {
          id
          name
          lightLogo {
            downloadUrl
          }
          darkLogo {
            downloadUrl
          }
        }
      }
    }
  }
`;

export const auditNodeQuery = graphql`
  query AuditGraphNodeQuery($auditId: ID!) {
    node(id: $auditId) {
      ... on Audit {
        id
        name
        firm
        validity {
          start
          end
        }
        auditDates {
          start
          end
        }
        reportFile {
          id
          fileName
          mimeType
          size
          downloadUrl
          createdAt
        }
        state
        auditProgram {
          id
          name
          framework @required(action: THROW) {
            id
            name
          }
        }
        auditProgramRole
        ...AuditGraphFrameworks_audit
        organization {
          id
          name
        }
        createdAt
        updatedAt
        canUpdate: permission(action: "core:audit:update")
        canDelete: permission(action: "core:audit:delete")
        canLinkFramework: permission(action: "core:audit:create-framework-mapping")
        canUnlinkFramework: permission(action: "core:audit:delete-framework-mapping")
      }
    }
  }
`;

export const createAuditMutation = graphql`
  mutation AuditGraphCreateMutation(
    $input: CreateAuditInput!
    $connections: [ID!]!
  ) {
    createAudit(input: $input) {
      auditEdge @prependEdge(connections: $connections) {
        node {
          id
          name
          firm
          validity {
            start
            end
          }
          auditDates {
            start
            end
          }
          reportFile {
            id
            fileName
          }
          state
          ...AuditFrameworkNames_audit
          createdAt
          canUpdate: permission(action: "core:audit:update")
          canDelete: permission(action: "core:audit:delete")
        }
      }
    }
  }
`;

export const updateAuditMutation = graphql`
  mutation AuditGraphUpdateMutation($input: UpdateAuditInput!) {
    updateAudit(input: $input) {
      audit {
        id
        name
        firm
        validity {
          start
          end
        }
        auditDates {
          start
          end
        }
        reportFile {
          id
          fileName
        }
        state
        auditProgram {
          id
          name
          framework {
            id
            name
          }
        }
        auditProgramRole
        updatedAt
      }
    }
  }
`;

export const deleteAuditMutation = graphql`
  mutation AuditGraphDeleteMutation(
    $input: DeleteAuditInput!
    $connections: [ID!]!
  ) {
    deleteAudit(input: $input) {
      deletedAuditId @deleteEdge(connections: $connections)
    }
  }
`;

export const useDeleteAudit = (
  audit: {
    id: string;
    frameworks?: Parameters<typeof auditFrameworkNames>[0];
  },
  connectionId: string,
  onSuccess?: () => void,
) => {
  const { t } = useTranslation();
  const [mutate] = useMutationWithToasts(deleteAuditMutation, {
    successMessage: t("auditGraph.messages.deleted"),
    errorMessage: t("auditGraph.errors.delete"),
  });
  const confirm = useConfirm();

  return () => {
    confirm(
      async () => {
        await mutate({
          variables: {
            input: {
              auditId: audit.id,
            },
            connections: [connectionId],
          },
        });
        onSuccess?.();
      },
      {
        message: t("auditGraph.deleteConfirmation", {
          frameworkName: auditFrameworkNames(audit.frameworks),
        }),
      },
    );
  };
};

export const useCreateAudit = (connectionId: string) => {
  // eslint-disable-next-line relay/generated-typescript-types
  const [mutate] = useMutation(createAuditMutation);
  const { t } = useTranslation();

  return (input: {
    organizationId: string;
    frameworkIds: string[];
    name?: string | null;
    firm?: string | null;
    validity?: Period | null;
    auditDates?: Period | null;
    reportKey?: string;
    state?: string;
    auditProgramId?: string | null;
    auditProgramRole?: string | null;
    file?: File | null;
  }) => {
    if (!input.organizationId) {
      return alert(t("auditGraph.errors.createOrganizationRequired"));
    }
    if (input.frameworkIds.length === 0) {
      return alert(t("auditGraph.errors.createFrameworkRequired"));
    }

    return promisifyMutation(mutate)({
      variables: {
        input: {
          organizationId: input.organizationId,
          frameworkIds: input.frameworkIds,
          name: input.name,
          firm: input.firm,
          validity: input.validity,
          auditDates: input.auditDates,
          reportKey: input.reportKey,
          state: input.state || "NOT_STARTED",
          auditProgramId: input.auditProgramId,
          auditProgramRole: input.auditProgramRole,
          file: input.file ? null : undefined,
        },
        connections: [connectionId],
      },
      ...(input.file ? { uploadables: { "input.file": input.file } } : {}),
    });
  };
};

export const useUpdateAudit = () => {
  // eslint-disable-next-line relay/generated-typescript-types
  const [mutate] = useMutation(updateAuditMutation);
  const { t } = useTranslation();

  return (input: {
    id: string;
    name?: string | null;
    firm?: string | null;
    validity?: Period | null;
    auditDates?: Period | null;
    state?: string;
    auditProgramId?: string | null;
    auditProgramRole?: string | null;
  }) => {
    if (!input.id) {
      return alert(t("auditGraph.errors.updateIdRequired"));
    }

    return promisifyMutation(mutate)({
      variables: {
        input: {
          id: input.id,
          name: input.name,
          firm: input.firm,
          validity: input.validity,
          auditDates: input.auditDates,
          state: input.state,
          auditProgramId: input.auditProgramId,
          auditProgramRole: input.auditProgramRole,
        },
      },
    });
  };
};

export const uploadAuditReportMutation = graphql`
  mutation AuditGraphUploadReportMutation($input: UploadAuditReportInput!) {
    uploadAuditReport(input: $input) {
      audit {
        id
        reportFile {
          id
          fileName
          downloadUrl
          createdAt
        }
        updatedAt
      }
    }
  }
`;

export const useUploadAuditReport = () => {
  const { t } = useTranslation();
  const [mutate, isLoading] = useMutationWithToasts(uploadAuditReportMutation, {
    successMessage: t("auditGraph.messages.reportUploaded"),
    errorMessage: t("auditGraph.errors.uploadReport"),
  });

  const uploadAuditReport = (input: { auditId: string; file: File }) => {
    if (!input.auditId) {
      return alert(t("auditGraph.errors.uploadReportIdRequired"));
    }

    return mutate({
      variables: {
        input: {
          auditId: input.auditId,
          file: null,
        },
      },
      uploadables: {
        "input.file": input.file,
      },
    });
  };

  return [uploadAuditReport, isLoading] as const;
};

export const deleteAuditReportMutation = graphql`
  mutation AuditGraphDeleteReportMutation($input: DeleteAuditReportInput!) {
    deleteAuditReport(input: $input) {
      audit {
        id
        reportFile {
          id
          fileName
          downloadUrl
          createdAt
        }
        updatedAt
      }
    }
  }
`;

export const useDeleteAuditReport = () => {
  const { t } = useTranslation();
  const [mutate] = useMutationWithToasts(deleteAuditReportMutation, {
    successMessage: t("auditGraph.messages.reportDeleted"),
    errorMessage: t("auditGraph.errors.deleteReport"),
  });

  return (input: { auditId: string }) => {
    return mutate({
      variables: {
        input: {
          auditId: input.auditId,
        },
      },
    });
  };
};

export const linkAuditFrameworkMutation = graphql`
  mutation AuditGraphLinkFrameworkMutation(
    $input: CreateAuditFrameworkMappingInput!
    $connections: [ID!]!
  ) {
    createAuditFrameworkMapping(input: $input) {
      frameworkEdge @prependEdge(connections: $connections) {
        cursor
        node {
          id
          name
          lightLogo {
            downloadUrl
          }
          darkLogo {
            downloadUrl
          }
        }
      }
    }
  }
`;

export const useLinkAuditFramework = (connectionId: string) => {
  const { t } = useTranslation();
  const [mutate] = useMutationWithToasts(linkAuditFrameworkMutation, {
    successMessage: t("auditDetailsPage.frameworks.linked"),
    errorMessage: t("auditDetailsPage.frameworks.linkError"),
  });

  return (auditId: string, frameworkId: string) => {
    return mutate({
      variables: {
        input: {
          auditId,
          frameworkId,
        },
        connections: [connectionId],
      },
    });
  };
};

export const unlinkAuditFrameworkMutation = graphql`
  mutation AuditGraphUnlinkFrameworkMutation(
    $input: DeleteAuditFrameworkMappingInput!
    $connections: [ID!]!
  ) {
    deleteAuditFrameworkMapping(input: $input) {
      deletedFrameworkId @deleteEdge(connections: $connections)
    }
  }
`;

export const useUnlinkAuditFramework = (connectionId: string) => {
  const { t } = useTranslation();
  const [mutate] = useMutationWithToasts(unlinkAuditFrameworkMutation, {
    successMessage: t("auditDetailsPage.frameworks.unlinked"),
    errorMessage: t("auditDetailsPage.frameworks.unlinkError"),
  });

  return (auditId: string, frameworkId: string) => {
    return mutate({
      variables: {
        input: {
          auditId,
          frameworkId,
        },
        connections: [connectionId],
      },
    });
  };
};
