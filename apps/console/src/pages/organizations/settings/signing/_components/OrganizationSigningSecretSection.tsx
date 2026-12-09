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

import { formatDate } from "@probo/helpers";
import { Badge, Button, Dialog, DialogPopup, DialogTitle, useConfirm } from "@probo/ui";
import useToast from "@probo/ui/src/v2/Toaster/useToast";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { useFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { OrganizationSigningSecretSection_organization$key } from "#/__generated__/core/OrganizationSigningSecretSection_organization.graphql";
import type { OrganizationSigningSecretSection_rotateMutation } from "#/__generated__/core/OrganizationSigningSecretSection_rotateMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

import { CopyField } from "../../../documents/signing-configs/_components/CopyField";

const organizationFragment = graphql`
  fragment OrganizationSigningSecretSection_organization on Organization {
    id
    signingSecret {
      exists
      lastRotatedAt
      mode
    }
    canRotateSigningSecret: permission(action: "core:organization-signing-secret:rotate")
  }
`;

const rotateMutation = graphql`
  mutation OrganizationSigningSecretSection_rotateMutation(
    $organizationId: ID!
    $mode: DocumentSigningConfigMode
  ) {
    rotateOrganizationSigningSecret(
      organizationId: $organizationId
      mode: $mode
    ) {
      secretKeyPlaintext
    }
  }
`;

export function OrganizationSigningSecretSection(props: {
  organizationKey: OrganizationSigningSecretSection_organization$key;
  onRefetch: () => void;
}) {
  const { organizationKey, onRefetch } = props;
  const { t } = useTranslation();
  const toast = useToast();
  const confirm = useConfirm();
  const [newSecret, setNewSecret] = useState<string | null>(null);
  const [showSecretDialog, setShowSecretDialog] = useState(false);

  const organization = useFragment<OrganizationSigningSecretSection_organization$key>(
    organizationFragment,
    organizationKey,
  );

  const [rotateOrganizationSigningSecret, isRotating] =
    useMutation<OrganizationSigningSecretSection_rotateMutation>(rotateMutation);

  const handleRotate = () => {
    confirm(
      () =>
        new Promise<void>((resolve) => {
          rotateOrganizationSigningSecret({
            variables: {
              organizationId: organization.id,
              mode: organization.signingSecret.mode ?? "LIVE",
            },
            onCompleted(data) {
              const plaintext =
                data.rotateOrganizationSigningSecret?.secretKeyPlaintext;
              if (plaintext) {
                setNewSecret(plaintext);
                setShowSecretDialog(true);
                onRefetch();
              }
              resolve();
            },
            onError() {
              resolve();
            },
          });
        }),
      {
        message: organization.signingSecret.exists
          ? t("signingSettings.secret.confirmRotate")
          : t("signingSettings.secret.confirmCreate"),
      },
    );
  };

  return (
    <div className="border border-border-solid rounded-3 p-5 space-y-4">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-sm font-medium text-txt-primary">
            {t("signingSettings.secret.title")}
          </h2>
          <p className="text-xs text-txt-secondary mt-0.5">
            {t("signingSettings.secret.description")}
          </p>
        </div>
        {organization.canRotateSigningSecret && (
          <Button
            variant="secondary"
            size="sm"
            onClick={handleRotate}
            disabled={isRotating}
          >
            {organization.signingSecret.exists
              ? t("signingSettings.secret.actions.rotate")
              : t("signingSettings.secret.actions.create")}
          </Button>
        )}
      </div>

      <div className="flex items-center gap-4 text-sm">
        <div className="flex items-center gap-2">
          <span className="text-txt-secondary">
            {t("signingSettings.secret.fields.status")}
          </span>
          {organization.signingSecret.exists ? (
            <Badge variant="positive">
              {t("signingSettings.secret.status.active")}
            </Badge>
          ) : (
            <Badge variant="neutral">
              {t("signingSettings.secret.status.notConfigured")}
            </Badge>
          )}
        </div>
        {organization.signingSecret.lastRotatedAt && (
          <div className="flex items-center gap-2">
            <span className="text-txt-secondary">
              {t("signingSettings.secret.fields.lastRotated")}
            </span>
            <span className="text-txt-primary">
              {formatDate(organization.signingSecret.lastRotatedAt)}
            </span>
          </div>
        )}
      </div>

      {organization.signingSecret.exists && (
        <div>
          <div className="text-xs text-txt-secondary mb-1">
            {t("signingSettings.secret.fields.preview")}
          </div>
          <CopyField
            value={
              organization.signingSecret.mode === "TEST"
                ? "sk_test_••••••••••••••••"
                : "sk_live_••••••••••••••••"
            }
            masked
          />
        </div>
      )}

      <Dialog open={showSecretDialog} onOpenChange={(open) => {
        if (!open) {
          setShowSecretDialog(false);
          setNewSecret(null);
        }
      }}>
        <DialogPopup>
          <DialogTitle>{t("signingSettings.secret.newSecretDialog.title")}</DialogTitle>
          <div className="mt-3 space-y-3">
            <div className="text-sm text-warning-11 bg-warning-3 rounded-2 px-3 py-2">
              {t("signingSettings.secret.newSecretDialog.warning")}
            </div>
            {newSecret && (
              <div>
                <div className="text-xs text-txt-secondary mb-1">
                  {t("signingSettings.secret.newSecretDialog.yourSecret")}
                </div>
                <CopyField value={newSecret} />
              </div>
            )}
          </div>
          <div className="mt-5 flex justify-end">
            <Button
              onClick={() => {
                setShowSecretDialog(false);
                setNewSecret(null);
                toast.add({
                  title: t("signingSettings.secret.messages.rotated"),
                  type: "success",
                });
              }}
            >
              {t("signingSettings.secret.newSecretDialog.done")}
            </Button>
          </div>
        </DialogPopup>
      </Dialog>
    </div>
  );
}
