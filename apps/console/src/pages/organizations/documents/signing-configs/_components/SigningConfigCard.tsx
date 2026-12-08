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

import { formatError, type GraphQLError } from "@probo/helpers";
import { Badge, Button, useConfirm } from "@probo/ui";
import useToast from "@probo/ui/src/v2/Toaster/useToast";
import { useTranslation } from "react-i18next";
import { useFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { SigningConfigCard_signingConfig$key } from "#/__generated__/core/SigningConfigCard_signingConfig.graphql";
import type { SigningConfigCard_activateMutation } from "#/__generated__/core/SigningConfigCard_activateMutation.graphql";
import type { SigningConfigCard_archiveMutation } from "#/__generated__/core/SigningConfigCard_archiveMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

import { CopyField } from "./CopyField";
import { ClickwrapAcceptancesList } from "./ClickwrapAcceptancesList";
import { IntegrationHealthPanel } from "./IntegrationHealthPanel";

const signingConfigFragment = graphql`
  fragment SigningConfigCard_signingConfig on DocumentSigningConfig {
    id
    publishableKey
    state
    mode
    kind
    reacceptancePolicy
    canActivate: permission(action: "core:document-signing-config:activate")
    canArchive: permission(action: "core:document-signing-config:archive")
    ...ClickwrapAcceptancesList_signingConfig
    ...IntegrationHealthPanel_signingConfig
  }
`;

const activateMutation = graphql`
  mutation SigningConfigCard_activateMutation($id: ID!) {
    activateDocumentSigningConfig(id: $id) {
      documentSigningConfig {
        id
        state
        canActivate: permission(action: "core:document-signing-config:activate")
        canArchive: permission(action: "core:document-signing-config:archive")
      }
    }
  }
`;

const archiveMutation = graphql`
  mutation SigningConfigCard_archiveMutation($id: ID!) {
    archiveDocumentSigningConfig(id: $id) {
      documentSigningConfig {
        id
        state
        canActivate: permission(action: "core:document-signing-config:activate")
        canArchive: permission(action: "core:document-signing-config:archive")
      }
    }
  }
`;

function stateVariant(state: string): "positive" | "neutral" | "negative" {
  if (state === "ACTIVE") return "positive";
  if (state === "ARCHIVED") return "negative";
  return "neutral";
}

function kindLabel(kind: string, t: (k: string) => string): string {
  const map: Record<string, string> = {
    TERMS_OF_SERVICE: t("signingConfigs.kind.termsOfService"),
    ACCEPTABLE_USE_POLICY: t("signingConfigs.kind.acceptableUsePolicy"),
    OTHER: t("signingConfigs.kind.other"),
  };
  return map[kind] ?? kind;
}

function reacceptancePolicyLabel(policy: string, t: (k: string) => string): string {
  const map: Record<string, string> = {
    ON_MAJOR: t("signingConfigs.reacceptancePolicy.onMajor"),
    ON_ANY: t("signingConfigs.reacceptancePolicy.onAny"),
    NEVER: t("signingConfigs.reacceptancePolicy.never"),
  };
  return map[policy] ?? policy;
}

export function SigningConfigCard(props: {
  signingConfigKey: SigningConfigCard_signingConfig$key;
  onRefetch: () => void;
}) {
  const { signingConfigKey, onRefetch } = props;
  const { t } = useTranslation();
  const toast = useToast();
  const confirm = useConfirm();

  const config = useFragment<SigningConfigCard_signingConfig$key>(
    signingConfigFragment,
    signingConfigKey,
  );

  const [activateSigningConfig, isActivating] =
    useMutation<SigningConfigCard_activateMutation>(activateMutation);
  const [archiveSigningConfig, isArchiving] =
    useMutation<SigningConfigCard_archiveMutation>(archiveMutation);

  const handleActivate = () => {
    activateSigningConfig({
      variables: { id: config.id },
      successMessage: t("signingConfigs.messages.activated"),
      onCompleted: onRefetch,
    });
  };

  const handleArchive = () => {
    confirm(
      () =>
        new Promise<void>((resolve) => {
          archiveSigningConfig({
            variables: { id: config.id },
            onCompleted() {
              toast.add({
                title: t("signingConfigs.messages.archived"),
                type: "success",
              });
              onRefetch();
              resolve();
            },
            onError(error) {
              toast.add({
                title: t("common.error"),
                description: formatError(
                  t("signingConfigs.errors.archive"),
                  error as GraphQLError,
                ),
                type: "error",
              });
              resolve();
            },
          });
        }),
      { message: t("signingConfigs.confirmArchive") },
    );
  };

  return (
    <div className="border border-border-solid rounded-3 p-5 space-y-5">
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-3">
          <Badge variant={stateVariant(config.state)}>
            {t(`signingConfigs.state.${config.state.toLowerCase()}`)}
          </Badge>
          <Badge variant="neutral">
            {kindLabel(config.kind, t)}
          </Badge>
          <Badge variant={config.mode === "TEST" ? "warning" : "neutral"}>
            {config.mode === "TEST"
              ? t("signingConfigs.mode.test")
              : t("signingConfigs.mode.live")}
          </Badge>
        </div>
        <div className="flex gap-2">
          {config.canActivate && config.state === "DRAFT" && (
            <Button
              variant="secondary"
              size="sm"
              onClick={handleActivate}
              disabled={isActivating}
            >
              {t("signingConfigs.actions.activate")}
            </Button>
          )}
          {config.canArchive && config.state === "ACTIVE" && (
            <Button
              variant="secondary"
              size="sm"
              onClick={handleArchive}
              disabled={isArchiving}
            >
              {t("signingConfigs.actions.archive")}
            </Button>
          )}
        </div>
      </div>

      <div className="grid grid-cols-2 gap-4 text-sm">
        <div>
          <div className="text-txt-secondary mb-1">
            {t("signingConfigs.fields.reacceptancePolicy")}
          </div>
          <div className="text-txt-primary">
            {reacceptancePolicyLabel(config.reacceptancePolicy, t)}
          </div>
        </div>
      </div>

      <div>
        <div className="text-sm text-txt-secondary mb-2">
          {t("signingConfigs.fields.publishableKey")}
        </div>
        <CopyField value={config.publishableKey} />
      </div>

      <ClickwrapAcceptancesList signingConfigKey={config} />
      <IntegrationHealthPanel signingConfigKey={config} />
    </div>
  );
}
