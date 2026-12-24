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

import { TrashIcon } from "@phosphor-icons/react";
import { type ControlMaturityLevel, controlMaturityLevels, formatError } from "@probo/helpers";
import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { Callout } from "@probo/ui/src/v2/Callout/Callout";
import { Card } from "@probo/ui/src/v2/Card/Card";
import { Checkbox } from "@probo/ui/src/v2/Checkbox/Checkbox";
import { IconButton } from "@probo/ui/src/v2/IconButton/IconButton";
import { Select } from "@probo/ui/src/v2/Select/Select";
import { SelectItem } from "@probo/ui/src/v2/Select/SelectItem";
import { SelectPopup } from "@probo/ui/src/v2/Select/SelectPopup";
import { SelectTrigger } from "@probo/ui/src/v2/Select/SelectTrigger";
import { Separator } from "@probo/ui/src/v2/Separator/Separator";
import useToast from "@probo/ui/src/v2/Toaster/useToast";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import {
  type PreloadedQuery,
  useMutation as useRelayMutation,
  type UseMutationConfig,
  usePaginationFragment,
  usePreloadedQuery,
} from "react-relay";
import { useNavigate, useParams } from "react-router";
import { ConnectionHandler, graphql, type MutationParameters } from "relay-runtime";

import type { FrameworkControlPage_documents$key } from "#/__generated__/core/FrameworkControlPage_documents.graphql";
import type { FrameworkControlPage_internalControls$key } from "#/__generated__/core/FrameworkControlPage_internalControls.graphql";
import type { FrameworkControlPage_obligations$key } from "#/__generated__/core/FrameworkControlPage_obligations.graphql";
import type { FrameworkControlPage_updateMutation } from "#/__generated__/core/FrameworkControlPage_updateMutation.graphql";
import type { FrameworkControlPageDocumentsRefetchQuery } from "#/__generated__/core/FrameworkControlPageDocumentsRefetchQuery.graphql";
import type { FrameworkControlPageInternalControlsRefetchQuery } from "#/__generated__/core/FrameworkControlPageInternalControlsRefetchQuery.graphql";
import type { FrameworkControlPageObligationsRefetchQuery } from "#/__generated__/core/FrameworkControlPageObligationsRefetchQuery.graphql";
import type { FrameworkControlPageQuery } from "#/__generated__/core/FrameworkControlPageQuery.graphql";
import { LinkedAuditsCard } from "#/components/audits/LinkedAuditsCard";
import { LinkedDocumentsCard } from "#/components/documents/LinkedDocumentsCard";
import { LinkedInternalControlsCard } from "#/components/internal-controls/LinkedInternalControlsCard";
import { LinkedObligationsCard } from "#/components/obligations/LinkedObligationsCard";
import { NotFoundError } from "#/lib/relay/errors";
import { useMutation } from "#/lib/relay/useMutation";

import { DeleteControlDialog } from "./_components/DeleteControlDialog";
import { InlineTextField } from "./_components/InlineTextField";
import { FRAMEWORK_CONTROLS_CONNECTION_KEY } from "./FrameworkDetailLayout";
import { frameworkControlPage } from "./variants";

export const frameworkControlPageQuery = graphql`
  query FrameworkControlPageQuery($controlId: ID!) {
    control: node(id: $controlId) @required(action: THROW) {
      __typename
      ... on Control {
        id
        name
        sectionTitle
        description
        bestPractice
        notImplementedJustification
        maturityLevel
        canUpdate: permission(action: "core:control:update")
        canDelete: permission(action: "core:control:delete")
        canCreateInternalControlMapping: permission(
          action: "core:control:create-internal-control-mapping"
        )
        canDeleteInternalControlMapping: permission(
          action: "core:control:delete-internal-control-mapping"
        )
        canCreateDocumentMapping: permission(
          action: "core:control:create-document-mapping"
        )
        canDeleteDocumentMapping: permission(
          action: "core:control:delete-document-mapping"
        )
        canCreateAuditMapping: permission(
          action: "core:control:create-audit-mapping"
        )
        canDeleteAuditMapping: permission(
          action: "core:control:delete-audit-mapping"
        )
        canCreateObligationMapping: permission(
          action: "core:control:create-obligation-mapping"
        )
        canDeleteObligationMapping: permission(
          action: "core:control:delete-obligation-mapping"
        )
        ...DeleteControlDialog_control
        ...FrameworkControlPage_internalControls
        ...FrameworkControlPage_documents
        audits(first: 100)
          @connection(key: "FrameworkControlPage_audits")
          @required(action: THROW) {
          __id
          edges {
            node {
              id
              ...LinkedAuditsCardFragment
            }
          }
        }
        ...FrameworkControlPage_obligations
      }
    }
  }
`;

const internalControlsFragment = graphql`
  fragment FrameworkControlPage_internalControls on Control
  @refetchable(queryName: "FrameworkControlPageInternalControlsRefetchQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 50 }
    after: { type: "CursorKey", defaultValue: null }
  ) {
    internalControls(first: $first, after: $after)
      @connection(key: "FrameworkControlPage_internalControls") @required(action: THROW) {
      __id
      totalCount
      edges {
        node {
          id
          ...LinkedInternalControlsCardFragment
        }
      }
    }
  }
`;

const documentsFragment = graphql`
  fragment FrameworkControlPage_documents on Control
  @refetchable(queryName: "FrameworkControlPageDocumentsRefetchQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 50 }
    after: { type: "CursorKey", defaultValue: null }
  ) {
    documents(first: $first, after: $after)
      @connection(key: "FrameworkControlPage_documents") @required(action: THROW) {
      __id
      totalCount
      edges {
        node {
          id
          ...LinkedDocumentsCardFragment
        }
      }
    }
  }
`;

const obligationsFragment = graphql`
  fragment FrameworkControlPage_obligations on Control
  @refetchable(queryName: "FrameworkControlPageObligationsRefetchQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 50 }
    after: { type: "CursorKey", defaultValue: null }
  ) {
    obligations(first: $first, after: $after)
      @connection(key: "FrameworkControlPage_obligations") @required(action: THROW) {
      __id
      totalCount
      edges {
        node {
          id
          ...LinkedObligationsCardFragment
        }
      }
    }
  }
`;

const updateControlMutation = graphql`
  mutation FrameworkControlPage_updateMutation($input: UpdateControlInput!) {
    updateControl(input: $input) {
      control {
        id
        sectionTitle
        name
        description
        bestPractice
        maturityLevel
        notImplementedJustification
      }
    }
  }
`;

const attachInternalControlMutation = graphql`
  mutation FrameworkControlPageAttachMutation(
    $input: CreateControlInternalControlMappingInput!
    $connections: [ID!]!
  ) {
    createControlInternalControlMapping(input: $input) {
      internalControlEdge @prependEdge(connections: $connections) {
        node {
          id
          ...LinkedInternalControlsCardFragment
        }
      }
    }
  }
`;

const detachInternalControlMutation = graphql`
  mutation FrameworkControlPageDetachMutation(
    $input: DeleteControlInternalControlMappingInput!
    $connections: [ID!]!
  ) {
    deleteControlInternalControlMapping(input: $input) {
      deletedInternalControlId @deleteEdge(connections: $connections)
    }
  }
`;

const attachDocumentMutation = graphql`
  mutation FrameworkControlPageAttachDocumentMutation(
    $input: CreateControlDocumentMappingInput!
    $connections: [ID!]!
  ) {
    createControlDocumentMapping(input: $input) {
      documentEdge @prependEdge(connections: $connections) {
        node {
          id
          ...LinkedDocumentsCardFragment
        }
      }
    }
  }
`;

const detachDocumentMutation = graphql`
  mutation FrameworkControlPageDetachDocumentMutation(
    $input: DeleteControlDocumentMappingInput!
    $connections: [ID!]!
  ) {
    deleteControlDocumentMapping(input: $input) {
      deletedDocumentId @deleteEdge(connections: $connections)
    }
  }
`;

const attachAuditMutation = graphql`
  mutation FrameworkControlPageAttachAuditMutation(
    $input: CreateControlAuditMappingInput!
    $connections: [ID!]!
  ) {
    createControlAuditMapping(input: $input) {
      auditEdge @prependEdge(connections: $connections) {
        node {
          id
          ...LinkedAuditsCardFragment
        }
      }
    }
  }
`;

const detachAuditMutation = graphql`
  mutation FrameworkControlPageDetachAuditMutation(
    $input: DeleteControlAuditMappingInput!
    $connections: [ID!]!
  ) {
    deleteControlAuditMapping(input: $input) {
      deletedAuditId @deleteEdge(connections: $connections)
    }
  }
`;

const attachObligationMutation = graphql`
  mutation FrameworkControlPageAttachObligationMutation(
    $input: CreateControlObligationMappingInput!
    $connections: [ID!]!
  ) {
    createControlObligationMapping(input: $input) {
      obligationEdge @prependEdge(connections: $connections) {
        node {
          id
          ...LinkedObligationsCardFragment
        }
      }
    }
  }
`;

const detachObligationMutation = graphql`
  mutation FrameworkControlPageDetachObligationMutation(
    $input: DeleteControlObligationMappingInput!
    $connections: [ID!]!
  ) {
    deleteControlObligationMapping(input: $input) {
      deletedObligationId @deleteEdge(connections: $connections)
    }
  }
`;

// Four lists share this page, so each one starts short.
const LINKED_PREVIEW_COUNT = 4;

interface FrameworkControlPageProps {
  queryRef: PreloadedQuery<FrameworkControlPageQuery>;
}

export function FrameworkControlPage({ queryRef }: FrameworkControlPageProps) {
  const { t } = useTranslation();
  const toast = useToast();
  const navigate = useNavigate();
  const { frameworkId } = useParams<{ frameworkId: string }>();

  const { control } = usePreloadedQuery<FrameworkControlPageQuery>(
    frameworkControlPageQuery,
    queryRef,
  );
  if (control.__typename !== "Control" || !frameworkId) {
    throw new NotFoundError(t("frameworkControlDialog.breadcrumb.controls"));
  }

  const internalControlsList = usePaginationFragment<
    FrameworkControlPageInternalControlsRefetchQuery,
    FrameworkControlPage_internalControls$key
  >(internalControlsFragment, control);
  const internalControls = internalControlsList.data.internalControls;
  const documentsList = usePaginationFragment<
    FrameworkControlPageDocumentsRefetchQuery,
    FrameworkControlPage_documents$key
  >(documentsFragment, control);
  const documents = documentsList.data.documents;
  const obligationsList = usePaginationFragment<
    FrameworkControlPageObligationsRefetchQuery,
    FrameworkControlPage_obligations$key
  >(obligationsFragment, control);
  const obligations = obligationsList.data.obligations;

  const [deleteOpen, setDeleteOpen] = useState(false);
  const updateQueueRef = useRef<Promise<unknown>>(Promise.resolve());

  const [updateControlMutationFn, isUpdatingControl] = useMutation<FrameworkControlPage_updateMutation>(
    updateControlMutation,
    {
      successMessage: "",
      errorToast: t("frameworkControlDialog.errors.update"),
    },
  );

  function updateControl(
    config: Parameters<typeof updateControlMutationFn>[0],
  ) {
    const next = updateQueueRef.current
      .catch(() => {})
      .then(() => updateControlMutationFn(config));
    updateQueueRef.current = next;
    return next;
  }

  const [detachInternalControl] = useRelayMutation(
    detachInternalControlMutation,
  );
  const [attachInternalControl] = useRelayMutation(
    attachInternalControlMutation,
  );
  const [detachDocument] = useRelayMutation(
    detachDocumentMutation,
  );
  const [attachDocument] = useRelayMutation(
    attachDocumentMutation,
  );
  const [detachAudit, isDetachingAudit] = useRelayMutation(detachAuditMutation);
  const [attachAudit, isAttachingAudit] = useRelayMutation(attachAuditMutation);
  const [attachObligation] = useRelayMutation(
    attachObligationMutation,
  );
  const [detachObligation] = useRelayMutation(
    detachObligationMutation,
  );

  const controlsConnectionId = ConnectionHandler.getConnectionID(
    frameworkId,
    FRAMEWORK_CONTROLS_CONNECTION_KEY,
  );

  const auditsReadOnly = !control.canCreateAuditMapping && !control.canDeleteAuditMapping;

  const withErrorHandling
    = <T extends MutationParameters>(
      mutationFn: (config: UseMutationConfig<T>) => void,
      errorMessage: string,
    ) =>
      (options: UseMutationConfig<T>) => {
        mutationFn({
          ...options,
          onCompleted: (response, error) => {
            if (error) {
              toast.add({
                title: t("frameworkControlPage.messages.error"),
                description: formatError(errorMessage, error),
                type: "error",
              });
            }
            options.onCompleted?.(response, error);
          },
          onError: (error) => {
            toast.add({
              title: t("frameworkControlPage.messages.error"),
              description: formatError(errorMessage, error),
              type: "error",
            });
            options.onError?.(error);
          },
        });
      };

  const {
    root,
    header,
    heading,
    titleRow,
    sectionBadge,
    sectionInput,
    title,
    nameInput,
    description,
    descriptionInput,
    actions,
    properties,
    propertiesGrid,
    property,
    checkboxRow,
    checkboxLabel,
    maturitySelect,
    justification,
    justificationBody,
    links,
  } = frameworkControlPage();

  const currentMaturity: ControlMaturityLevel = control.maturityLevel ?? "NONE";
  const showJustification = currentMaturity === "NONE" && (control.canUpdate || Boolean(control.notImplementedJustification));

  return (
    <div className={root()}>
      <div className={header()}>
        <div className={heading()}>
          <div className={titleRow()}>
            {control.canUpdate
              ? (
                  <>
                    <InlineTextField
                      key={`control-section-${control.id}`}
                      value={control.sectionTitle}
                      required
                      ariaLabel={t("frameworkControlDialog.fields.sectionTitle")}
                      className={sectionInput()}
                      onSave={sectionTitle =>
                        updateControl({
                          variables: {
                            input: {
                              id: control.id,
                              sectionTitle,
                            },
                          },
                        })}
                    />
                    <InlineTextField
                      key={`control-name-${control.id}`}
                      value={control.name}
                      required
                      ariaLabel={t("frameworkControlDialog.fields.name")}
                      className={nameInput()}
                      onSave={name =>
                        updateControl({
                          variables: {
                            input: {
                              id: control.id,
                              name,
                            },
                          },
                        })}
                    />
                  </>
                )
              : (
                  <>
                    <Badge variant="soft" color="neutral" size={2} className={sectionBadge()}>
                      {control.sectionTitle}
                    </Badge>
                    <Heading level={2} size={5} weight="medium" highContrast className={title()}>
                      {control.name}
                    </Heading>
                  </>
                )}
          </div>
          {control.canUpdate
            ? (
                <InlineTextField
                  key={`control-description-${control.id}`}
                  value={control.description ?? ""}
                  multiline
                  rows={2}
                  ariaLabel={t("frameworkControlDialog.fields.description")}
                  placeholder={t("frameworkControlDialog.fields.description")}
                  className={descriptionInput()}
                  onSave={nextDescription =>
                    updateControl({
                      variables: {
                        input: {
                          id: control.id,
                          description: nextDescription || null,
                        },
                      },
                    })}
                />
              )
            : control.description && (
              <Text size={2} color="faint" className={description()}>
                {control.description}
              </Text>
            )}
        </div>
        {control.canDelete && (
          <div className={actions()}>
            <IconButton
              type="button"
              variant="surface"
              color="red"
              size={2}
              aria-label={t("frameworkControlPage.actions.delete")}
              onClick={() => setDeleteOpen(true)}
            >
              <TrashIcon />
            </IconButton>
          </div>
        )}
      </div>

      <Card variant="soft" size={2}>
        <div className={properties()}>
          <div className={propertiesGrid()}>
            <div className={property()}>
              <Text size={1} color="faint">
                {t("frameworkControlPage.fields.bestPractice")}
              </Text>
              {control.canUpdate
                ? (
                    <div className={checkboxRow()}>
                      <Checkbox
                        id={`control-best-practice-${control.id}`}
                        checked={control.bestPractice}
                        disabled={isUpdatingControl}
                        onCheckedChange={(checked) => {
                          void updateControl({
                            variables: {
                              input: {
                                id: control.id,
                                bestPractice: checked,
                              },
                            },
                          }).catch(() => {});
                        }}
                      />
                      <label
                        htmlFor={`control-best-practice-${control.id}`}
                        className={checkboxLabel()}
                      >
                        <Text size={2}>
                          {control.bestPractice
                            ? t("frameworkControlPage.answers.yes")
                            : t("frameworkControlPage.answers.no")}
                        </Text>
                      </label>
                    </div>
                  )
                : (
                    <div>
                      <Badge
                        variant="soft"
                        color={control.bestPractice ? "green" : "neutral"}
                        size={1}
                      >
                        {control.bestPractice
                          ? t("frameworkControlPage.answers.yes")
                          : t("frameworkControlPage.answers.no")}
                      </Badge>
                    </div>
                  )}
            </div>
            <div className={property()}>
              <Text size={1} color="faint">
                {t("frameworkControlPage.fields.maturityLevel")}
              </Text>
              {control.canUpdate
                ? (
                    <div className={maturitySelect()}>
                      <Select
                        value={currentMaturity}
                        disabled={isUpdatingControl}
                        onValueChange={(value) => {
                          if (!value) {
                            return;
                          }
                          void updateControl({
                            variables: {
                              input: {
                                id: control.id,
                                maturityLevel: value,
                              },
                            },
                          }).catch(() => {});
                        }}
                      >
                        <SelectTrigger size={1}>
                          {(value: ControlMaturityLevel | null) =>
                            value
                              ? t(`frameworkControlPage.maturityLevels.${value.toLowerCase()}`)
                              : null}
                        </SelectTrigger>
                        <SelectPopup>
                          {controlMaturityLevels.map(level => (
                            <SelectItem key={level} value={level}>
                              {t(`frameworkControlPage.maturityLevels.${level.toLowerCase()}`)}
                            </SelectItem>
                          ))}
                        </SelectPopup>
                      </Select>
                    </div>
                  )
                : (
                    <div>
                      <Badge variant="soft" color="neutral" size={1}>
                        {t(`frameworkControlPage.maturityLevels.${currentMaturity.toLowerCase()}`)}
                      </Badge>
                    </div>
                  )}
            </div>
          </div>
          {showJustification && (
            <>
              <Separator />
              <div className={justification()}>
                <Text size={1} color="faint">
                  {t("frameworkControlPage.fields.notImplementedJustification")}
                </Text>
                {control.canUpdate
                  ? (
                      <InlineTextField
                        key={`control-justification-${control.id}`}
                        value={control.notImplementedJustification ?? ""}
                        multiline
                        rows={2}
                        ariaLabel={t("frameworkControlPage.fields.notImplementedJustification")}
                        placeholder={t("frameworkControlDialog.fields.notImplementedJustification")}
                        className={descriptionInput()}
                        onSave={nextJustification =>
                          updateControl({
                            variables: {
                              input: {
                                id: control.id,
                                notImplementedJustification: nextJustification || null,
                              },
                            },
                          })}
                      />
                    )
                  : (
                      <Callout color="amber">
                        <Text size={2} className={justificationBody()}>
                          {control.notImplementedJustification}
                        </Text>
                      </Callout>
                    )}
              </div>
            </>
          )}
        </div>
      </Card>

      <div className={links()}>
        <LinkedInternalControlsCard
          previewCount={LINKED_PREVIEW_COUNT}
          internalControls={internalControls.edges.map(edge => edge.node)}
          params={{ controlId: control.id }}
          connectionId={internalControls.__id}
          pagination={{ ...internalControlsList, totalCount: internalControls.totalCount }}
          onAttach={withErrorHandling(
            attachInternalControl,
            t("frameworkControlPage.errors.linkInternalControl"),
          )}
          onDetach={withErrorHandling(
            detachInternalControl,
            t("frameworkControlPage.errors.unlinkInternalControl"),
          )}
          canLink={control.canCreateInternalControlMapping}
          canUnlink={control.canDeleteInternalControlMapping}
        />
        <LinkedDocumentsCard
          previewCount={LINKED_PREVIEW_COUNT}
          documents={documents.edges.map(edge => edge.node)}
          params={{ controlId: control.id }}
          connectionId={documents.__id}
          pagination={{ ...documentsList, totalCount: documents.totalCount }}
          onAttach={withErrorHandling(
            attachDocument,
            t("frameworkControlPage.errors.linkDocument"),
          )}
          onDetach={withErrorHandling(
            detachDocument,
            t("frameworkControlPage.errors.unlinkDocument"),
          )}
          canLink={control.canCreateDocumentMapping}
          canUnlink={control.canDeleteDocumentMapping}
        />
        <LinkedAuditsCard
          variant="card"
          audits={control.audits.edges.map(edge => edge.node)}
          params={{ controlId: control.id }}
          connectionId={control.audits.__id}
          onAttach={withErrorHandling(
            attachAudit,
            t("frameworkControlPage.errors.linkAudit"),
          )}
          onDetach={withErrorHandling(
            detachAudit,
            t("frameworkControlPage.errors.unlinkAudit"),
          )}
          disabled={isAttachingAudit || isDetachingAudit}
          readOnly={auditsReadOnly}
        />
        <LinkedObligationsCard
          previewCount={LINKED_PREVIEW_COUNT}
          obligations={obligations.edges.map(edge => edge.node)}
          params={{ controlId: control.id }}
          connectionId={obligations.__id}
          pagination={{ ...obligationsList, totalCount: obligations.totalCount }}
          onAttach={withErrorHandling(
            attachObligation,
            t("frameworkControlPage.errors.linkObligation"),
          )}
          onDetach={withErrorHandling(
            detachObligation,
            t("frameworkControlPage.errors.unlinkObligation"),
          )}
          canLink={control.canCreateObligationMapping}
          canUnlink={control.canDeleteObligationMapping}
        />
      </div>

      {control.canDelete && (
        <DeleteControlDialog
          controlKey={control}
          connectionId={controlsConnectionId}
          open={deleteOpen}
          onOpenChange={setDeleteOpen}
          onDeleted={() => {
            void navigate("..");
          }}
        />
      )}
    </div>
  );
}
