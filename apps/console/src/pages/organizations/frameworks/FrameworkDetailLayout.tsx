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

import {
  CaretLeftIcon,
  ExportIcon,
  ListChecksIcon,
  PlusIcon,
  TrashIcon,
} from "@phosphor-icons/react";
import { usePageTitle } from "@probo/hooks";
import { InfiniteScrollTrigger } from "@probo/ui";
import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Card } from "@probo/ui/src/v2/Card/Card";
import { IconButton } from "@probo/ui/src/v2/IconButton/IconButton";
import { Link } from "@probo/ui/src/v2/Link/Link";
import { Separator } from "@probo/ui/src/v2/Separator/Separator";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useCallback, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { type PreloadedQuery, usePaginationFragment, usePreloadedQuery } from "react-relay";
import { Navigate, Outlet, useNavigate, useParams } from "react-router";
import { ConnectionHandler, graphql } from "relay-runtime";

import type { FrameworkDetailLayout_exportMutation } from "#/__generated__/core/FrameworkDetailLayout_exportMutation.graphql";
import type { FrameworkDetailLayout_updateMutation } from "#/__generated__/core/FrameworkDetailLayout_updateMutation.graphql";
import type { FrameworkDetailLayoutControlsQuery } from "#/__generated__/core/FrameworkDetailLayoutControlsQuery.graphql";
import type { FrameworkDetailLayoutFragment$key } from "#/__generated__/core/FrameworkDetailLayoutFragment.graphql";
import type { FrameworkDetailLayoutQuery } from "#/__generated__/core/FrameworkDetailLayoutQuery.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { NotFoundError } from "#/lib/relay/errors";
import { useMutation } from "#/lib/relay/useMutation";

import { DeleteFrameworkDialog } from "./_components/DeleteFrameworkDialog";
import { FrameworkControlDialog } from "./_components/FrameworkControlDialog";
import { FrameworkControlListItem } from "./_components/FrameworkControlListItem";
import { FrameworkLogo } from "./_components/FrameworkLogo";
import { FRAMEWORKS_CONNECTION_KEY } from "./_components/FrameworksList";
import { InlineTextField } from "./_components/InlineTextField";
import { frameworkDetailLayout } from "./variants";

export const FRAMEWORK_CONTROLS_CONNECTION_KEY = "FrameworkDetailLayout_controls";

const controlsPageSize = 100;

export const frameworkDetailLayoutQuery = graphql`
  query FrameworkDetailLayoutQuery($frameworkId: ID!) {
    framework: node(id: $frameworkId) @required(action: THROW) {
      __typename
      ... on Framework {
        ...FrameworkDetailLayoutFragment
      }
    }
  }
`;

const frameworkDetailFragment = graphql`
  fragment FrameworkDetailLayoutFragment on Framework
  @refetchable(queryName: "FrameworkDetailLayoutControlsQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 100 }
    after: { type: "CursorKey", defaultValue: null }
  ) {
    id
    name
    description
    lightLogo {
      downloadUrl
    }
    darkLogo {
      downloadUrl
    }
    canExport: permission(action: "core:framework:export")
    canUpdate: permission(action: "core:framework:update")
    canDelete: permission(action: "core:framework:delete")
    canCreateControl: permission(action: "core:control:create")
    ...DeleteFrameworkDialog_framework
    allControls: controls(first: 0) @required(action: THROW) {
      totalCount @required(action: THROW)
    }
    controls(
      first: $first
      after: $after
      orderBy: { field: SECTION_TITLE, direction: ASC }
    )
      @connection(key: "FrameworkDetailLayout_controls", filters: [])
      @required(action: THROW) {
      __id
      edges {
        node {
          id
          sectionTitle
          ...FrameworkControlListItem_control
        }
      }
    }
  }
`;

const exportFrameworkMutation = graphql`
  mutation FrameworkDetailLayout_exportMutation($frameworkId: ID!) {
    exportFramework(input: { frameworkId: $frameworkId }) {
      exportJobId
    }
  }
`;

const updateFrameworkMutation = graphql`
  mutation FrameworkDetailLayout_updateMutation($input: UpdateFrameworkInput!) {
    updateFramework(input: $input) {
      framework {
        id
        name
        description
      }
    }
  }
`;

interface FrameworkDetailLayoutProps {
  queryRef: PreloadedQuery<FrameworkDetailLayoutQuery>;
}

export function FrameworkDetailLayout({ queryRef }: FrameworkDetailLayoutProps) {
  const { t } = useTranslation();
  const { controlId } = useParams<{ controlId?: string }>();
  const organizationId = useOrganizationId();
  const navigate = useNavigate();

  const { framework: frameworkNode } = usePreloadedQuery<FrameworkDetailLayoutQuery>(
    frameworkDetailLayoutQuery,
    queryRef,
  );
  if (frameworkNode.__typename !== "Framework") {
    throw new NotFoundError(t("frameworksPage.title"));
  }

  const {
    data: framework,
    hasNext,
    isLoadingNext,
    loadNext,
  } = usePaginationFragment<
    FrameworkDetailLayoutControlsQuery,
    FrameworkDetailLayoutFragment$key
  >(frameworkDetailFragment, frameworkNode);

  const [deleteOpen, setDeleteOpen] = useState(false);
  const [addControlOpen, setAddControlOpen] = useState(false);

  const [exportFramework, isExporting] = useMutation<FrameworkDetailLayout_exportMutation>(
    exportFrameworkMutation,
    {
      successMessage: t("frameworkDetailPage.messages.exportStarted"),
      errorToast: t("frameworkDetailPage.errors.export"),
    },
  );
  const [updateFramework] = useMutation<FrameworkDetailLayout_updateMutation>(
    updateFrameworkMutation,
    {
      successMessage: "",
      errorToast: t("frameworkFormDialog.errors.update"),
    },
  );

  const controls = framework.controls.edges.map(edge => edge.node);
  const selectedControl = controlId
    ? controls.find(control => control.id === controlId)
    : controls[0] ?? null;

  // Relay reports a failed page through onComplete and leaves hasNext true.
  // Remember the failure so neither the effect below nor the scroll trigger
  // asks again until the user does.
  const [hasLoadFailed, setHasLoadFailed] = useState(false);
  const loadMoreControls = useCallback(() => {
    loadNext(controlsPageSize, {
      onComplete: (error) => {
        if (error) {
          setHasLoadFailed(true);
        }
      },
    });
  }, [loadNext]);
  const retryLoadMoreControls = () => {
    setHasLoadFailed(false);
    loadMoreControls();
  };

  // A control opened by URL can sit past the pages loaded so far. Keep paging
  // until it shows up so the sidebar can highlight it.
  const isSelectedControlMissing = !!controlId && !selectedControl;
  useEffect(() => {
    if (
      isSelectedControlMissing
      && hasNext
      && !isLoadingNext
      && !hasLoadFailed
    ) {
      loadMoreControls();
    }
  }, [
    isSelectedControlMissing,
    hasNext,
    isLoadingNext,
    hasLoadFailed,
    loadMoreControls,
  ]);

  usePageTitle(
    selectedControl
      ? `${framework.name} | ${selectedControl.sectionTitle}`
      : framework.name,
  );

  if (!controlId && controls.length > 0) {
    return (
      <Navigate
        replace
        to={`controls/${controls[0].id}`}
      />
    );
  }

  const frameworksConnectionId = ConnectionHandler.getConnectionID(
    organizationId,
    FRAMEWORKS_CONNECTION_KEY,
  );
  const controlsConnectionId = framework.controls.__id;
  const hasToolbarActions = framework.canExport || framework.canDelete;

  const {
    root,
    back,
    header,
    identity,
    heading,
    title,
    nameInput,
    description,
    descriptionInput,
    actions,
    workspace,
    sidebar,
    sidebarHeader,
    sidebarList,
    sidebarLoadError,
    sidebarFooter,
    addControlButton,
    content,
    empty,
    emptyIcon,
    emptyCopy,
  } = frameworkDetailLayout();

  return (
    <div className={root()}>
      <Link
        to=".."
        size={2}
        color="neutral"
        underline={false}
        iconStart={<CaretLeftIcon />}
        className={back()}
      >
        {t("frameworksPage.title")}
      </Link>

      <div className={header()}>
        <div className={identity()}>
          <FrameworkLogo
            name={framework.name}
            lightLogoURL={framework.lightLogo?.downloadUrl}
            darkLogoURL={framework.darkLogo?.downloadUrl}
            size="lg"
          />
          <div className={heading()}>
            {framework.canUpdate
              ? (
                  <>
                    <h1 className={title()}>
                      <InlineTextField
                        key={`framework-name-${framework.id}`}
                        value={framework.name}
                        required
                        maxLength={255}
                        ariaLabel={t("frameworkFormDialog.fields.title")}
                        className={nameInput()}
                        onSave={name =>
                          updateFramework({
                            variables: {
                              input: {
                                id: framework.id,
                                name,
                              },
                            },
                          })}
                      />
                    </h1>
                    <InlineTextField
                      key={`framework-description-${framework.id}`}
                      value={framework.description ?? ""}
                      multiline
                      rows={1}
                      maxLength={255}
                      ariaLabel={t("frameworkFormDialog.fields.description")}
                      placeholder={t("frameworkFormDialog.fields.description")}
                      className={descriptionInput()}
                      onSave={nextDescription =>
                        updateFramework({
                          variables: {
                            input: {
                              id: framework.id,
                              description: nextDescription || null,
                            },
                          },
                        })}
                    />
                  </>
                )
              : (
                  <>
                    <Heading level={1} size={6} weight="medium" highContrast className={title()}>
                      {framework.name}
                    </Heading>
                    {framework.description && (
                      <Text size={2} color="faint" className={description()}>
                        {framework.description}
                      </Text>
                    )}
                  </>
                )}
          </div>
        </div>
        {hasToolbarActions && (
          <div className={actions()}>
            {framework.canExport && (
              <Button
                type="button"
                size={2}
                variant="surface"
                color="neutral"
                iconStart={<ExportIcon />}
                loading={isExporting}
                onClick={() => {
                  void exportFramework({
                    variables: { frameworkId: framework.id },
                  }).catch(() => {});
                }}
              >
                {t("frameworkDetailPage.actions.export")}
              </Button>
            )}
            {framework.canDelete && (
              <IconButton
                type="button"
                size={2}
                variant="surface"
                color="red"
                aria-label={t("frameworkDetailPage.actions.delete")}
                onClick={() => setDeleteOpen(true)}
              >
                <TrashIcon />
              </IconButton>
            )}
          </div>
        )}
      </div>

      <div className={workspace()}>
        <Card variant="soft" size={2} padding="none" className={sidebar()}>
          <div className={sidebarHeader()}>
            <Text size={2} weight="medium" highContrast>
              {t("frameworkDetailPage.requirementCategories")}
            </Text>
            <Badge variant="soft" color="neutral" size={1}>
              {framework.allControls.totalCount}
            </Badge>
          </div>
          <Separator />
          <div className={sidebarList()}>
            {controls.map(control => (
              <FrameworkControlListItem
                key={control.id}
                controlKey={control}
                to={`controls/${control.id}`}
                active={selectedControl?.id === control.id}
              />
            ))}
            {hasNext && !hasLoadFailed && (
              <InfiniteScrollTrigger
                loading={isLoadingNext}
                onView={loadMoreControls}
              />
            )}
            {hasNext && hasLoadFailed && (
              <div className={sidebarLoadError()}>
                <Text size={2} color="faint">
                  {t("frameworkDetailPage.errors.loadControls")}
                </Text>
                <Button
                  type="button"
                  variant="surface"
                  color="neutral"
                  size={2}
                  onClick={retryLoadMoreControls}
                >
                  {t("common.actions.tryAgain")}
                </Button>
              </div>
            )}
          </div>
          {framework.canCreateControl && (
            <>
              <Separator />
              <div className={sidebarFooter()}>
                <Button
                  type="button"
                  variant="ghost"
                  color="neutral"
                  size={2}
                  iconStart={<PlusIcon />}
                  className={addControlButton()}
                  onClick={() => setAddControlOpen(true)}
                >
                  {t("frameworkDetailPage.actions.addControl")}
                </Button>
              </div>
            </>
          )}
        </Card>

        <div className={content()}>
          {controls.length === 0
            ? (
                <Card variant="soft" size={2}>
                  <div className={empty()}>
                    <ListChecksIcon size={32} weight="duotone" className={emptyIcon()} />
                    <div className={emptyCopy()}>
                      <Heading level={2} size={3} weight="medium" highContrast>
                        {t("frameworkDetailPage.requirementCategories")}
                      </Heading>
                    </div>
                    {framework.canCreateControl && (
                      <Button
                        type="button"
                        variant="solid"
                        size={2}
                        iconStart={<PlusIcon />}
                        onClick={() => setAddControlOpen(true)}
                      >
                        {t("frameworkDetailPage.actions.addControl")}
                      </Button>
                    )}
                  </div>
                </Card>
              )
            : <Outlet />}
        </div>
      </div>

      {framework.canDelete && (
        <DeleteFrameworkDialog
          frameworkKey={framework}
          connectionId={frameworksConnectionId}
          open={deleteOpen}
          onOpenChange={setDeleteOpen}
          onDeleted={() => {
            void navigate("..");
          }}
        />
      )}
      {framework.canCreateControl && (
        <FrameworkControlDialog
          open={addControlOpen}
          onOpenChange={setAddControlOpen}
          frameworkId={framework.id}
          connectionId={controlsConnectionId}
        />
      )}
    </div>
  );
}
