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

import { ShieldCheckIcon, UploadSimpleIcon } from "@phosphor-icons/react";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Card } from "@probo/ui/src/v2/Card/Card";
import useToast from "@probo/ui/src/v2/Toaster/useToast";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { type ChangeEventHandler, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { useFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { FrameworksList_importMutation } from "#/__generated__/core/FrameworksList_importMutation.graphql";
import type { FrameworksList_organization$key } from "#/__generated__/core/FrameworksList_organization.graphql";
import { useMutation } from "#/lib/relay/useMutation";

import { frameworksList, frameworksPage } from "../variants";

import { FrameworkFormDialog } from "./FrameworkFormDialog";
import { FrameworkListItem } from "./FrameworkListItem";
import { FrameworkSelectorMenu } from "./FrameworkSelectorMenu";

export const FRAMEWORKS_CONNECTION_KEY = "FrameworksList_frameworks";

const fragment = graphql`
  fragment FrameworksList_organization on Organization {
    id
    canCreateFramework: permission(action: "core:framework:create")
    frameworks(first: 100)
      @connection(key: "FrameworksList_frameworks")
      @required(action: THROW) {
      __id
      edges {
        node {
          id
          ...FrameworkListItem_framework
        }
      }
    }
  }
`;

const importFrameworkMutation = graphql`
  mutation FrameworksList_importMutation(
    $input: ImportFrameworkInput!
    $connections: [ID!]!
  ) {
    importFramework(input: $input) {
      frameworkEdge @prependEdge(connections: $connections) {
        node {
          id
          ...FrameworkListItem_framework
        }
      }
    }
  }
`;

interface FrameworksListProps {
  organizationKey: FrameworksList_organization$key;
}

export function FrameworksList({ organizationKey }: FrameworksListProps) {
  const { t } = useTranslation();
  const toast = useToast();
  const organization = useFragment(fragment, organizationKey);
  const [createOpen, setCreateOpen] = useState(false);
  const [isUploading, setUploading] = useState(false);
  const fileInputRef = useRef<HTMLInputElement>(null);

  const [commitImport, isImporting] = useMutation<FrameworksList_importMutation>(
    importFrameworkMutation,
    {
      successMessage: t("frameworksPage.messages.imported"),
      errorToast: t("frameworksPage.errors.import"),
    },
  );

  const connectionId = organization.frameworks.__id;
  const edges = organization.frameworks.edges;
  const isLoading = isUploading || isImporting;

  const { header, intro, actions, fileInput } = frameworksPage();
  const { grid, empty, emptyIcon } = frameworksList();

  function importFile(file: File) {
    return commitImport({
      variables: {
        input: {
          organizationId: organization.id,
          file: null,
        },
        connections: [connectionId],
      },
      uploadables: {
        "input.file": file,
      },
    }).catch(() => {});
  }

  async function importNamedFramework(name: string) {
    if (name === "custom") {
      setCreateOpen(true);
      return;
    }

    try {
      setUploading(true);
      const fileName = `${name}.json`;
      const response = await fetch(`/data/frameworks/${fileName}`);
      if (!response.ok) {
        throw new Error(`HTTP ${response.status}`);
      }
      const json = await response.text();
      const file = new File([json], fileName, {
        type: "application/json",
      });
      await importFile(file);
    } catch {
      toast.add({
        title: t("frameworksPage.errors.import"),
        type: "error",
      });
    } finally {
      setUploading(false);
    }
  }

  const handleUpload: ChangeEventHandler<HTMLInputElement> = (event) => {
    const input = event.currentTarget;
    const file = input.files?.[0];
    if (!file) {
      return;
    }
    void importFile(file).finally(() => {
      input.value = "";
    });
  };

  return (
    <>
      <div className={header()}>
        <div className={intro()}>
          <Heading level={1} size={6} weight="medium" highContrast>
            {t("frameworksPage.title")}
          </Heading>
          <Text size={2} color="faint">
            {t("frameworksPage.description")}
          </Text>
        </div>
        {organization.canCreateFramework && (
          <div className={actions()}>
            <input
              ref={fileInputRef}
              type="file"
              accept=".json,application/json"
              tabIndex={-1}
              aria-hidden="true"
              className={fileInput()}
              onChange={handleUpload}
              disabled={isLoading}
            />
            <Button
              type="button"
              variant="surface"
              color="neutral"
              size={2}
              iconStart={<UploadSimpleIcon />}
              loading={isLoading}
              onClick={() => fileInputRef.current?.click()}
            >
              {t("frameworksPage.actions.import")}
            </Button>
            {edges.length > 0 && (
              <FrameworkSelectorMenu
                disabled={isLoading}
                onSelect={name => void importNamedFramework(name)}
              />
            )}
          </div>
        )}
      </div>

      {edges.length === 0
        ? (
            <Card variant="soft" size={2}>
              <div className={empty()}>
                <ShieldCheckIcon size={32} weight="duotone" className={emptyIcon()} />
                <Text size={2} color="faint">
                  {t("frameworksPage.empty")}
                </Text>
                {organization.canCreateFramework && (
                  <FrameworkSelectorMenu
                    disabled={isLoading}
                    onSelect={name => void importNamedFramework(name)}
                  />
                )}
              </div>
            </Card>
          )
        : (
            <div className={grid()}>
              {edges.map(({ node }) => (
                <FrameworkListItem
                  key={node.id}
                  organizationId={organization.id}
                  connectionId={connectionId}
                  frameworkKey={node}
                />
              ))}
            </div>
          )}

      {organization.canCreateFramework && (
        <FrameworkFormDialog
          open={createOpen}
          onOpenChange={setCreateOpen}
          organizationId={organization.id}
          connectionId={connectionId}
        />
      )}
    </>
  );
}
