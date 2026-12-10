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

import { CaretLeftIcon, CopyIcon } from "@phosphor-icons/react";
import { usePageTitle } from "@probo/hooks";
import { dateTimeFormat } from "@probo/i18n";
import { useConfirm } from "@probo/ui";
import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Card } from "@probo/ui/src/v2/Card/Card";
import { Dialog } from "@probo/ui/src/v2/Dialog/Dialog";
import { DialogBody } from "@probo/ui/src/v2/Dialog/DialogBody";
import { DialogClose } from "@probo/ui/src/v2/Dialog/DialogClose";
import { DialogDescription } from "@probo/ui/src/v2/Dialog/DialogDescription";
import { DialogFooter } from "@probo/ui/src/v2/Dialog/DialogFooter";
import { DialogHeader } from "@probo/ui/src/v2/Dialog/DialogHeader";
import { DialogPopup } from "@probo/ui/src/v2/Dialog/DialogPopup";
import { DialogTitle } from "@probo/ui/src/v2/Dialog/DialogTitle";
import { IconButton } from "@probo/ui/src/v2/IconButton/IconButton";
import { Link } from "@probo/ui/src/v2/Link/Link";
import useToast from "@probo/ui/src/v2/Toaster/useToast";
import { Code } from "@probo/ui/src/v2/typography/Code";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import {
  fetchQuery,
  graphql,
  type PreloadedQuery,
  usePreloadedQuery,
  useRelayEnvironment,
} from "react-relay";
import { Navigate } from "react-router";

import type { SigningSecretPageQuery } from "#/__generated__/core/SigningSecretPageQuery.graphql";
import type { SigningSecretPageRotateMutation } from "#/__generated__/core/SigningSecretPageRotateMutation.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { NotFoundError } from "#/lib/relay/errors";
import { useMutation } from "#/lib/relay/useMutation";

import { agreementsPage } from "./_components/variants";
import {
  type AgreementMode,
  agreementOptionKey,
  isAgreementMode,
} from "./_lib/agreementOptions";
import { agreementListPath } from "./_lib/agreementPath";

export const signingSecretPageQuery = graphql`
  query SigningSecretPageQuery($organizationId: ID!) {
    organization: node(id: $organizationId) @required(action: THROW) {
      __typename
      ... on Organization {
        canGetOrganizationSigningSecret: permission(
          action: "core:organization-signing-secret:get"
        )
        canRotateOrganizationSigningSecret: permission(
          action: "core:organization-signing-secret:rotate"
        )
        signingSecret {
          exists
          lastRotatedAt
          mode
        }
      }
    }
  }
`;

const rotateSigningSecretMutation = graphql`
  mutation SigningSecretPageRotateMutation(
    $organizationId: ID!
    $mode: DocumentSigningConfigMode
  ) {
    rotateOrganizationSigningSecret(organizationId: $organizationId, mode: $mode) {
      secretKeyPlaintext
    }
  }
`;

interface SigningSecretPageProps {
  queryRef: PreloadedQuery<SigningSecretPageQuery>;
}

export function SigningSecretPage({ queryRef }: SigningSecretPageProps) {
  const { i18n, t } = useTranslation("organizations/agreements");
  const organizationId = useOrganizationId();
  const confirm = useConfirm();
  const toast = useToast();
  const environment = useRelayEnvironment();
  const [plaintext, setPlaintext] = useState<string | null>(null);
  const data = usePreloadedQuery<SigningSecretPageQuery>(
    signingSecretPageQuery,
    queryRef,
  );
  const {
    root,
    back,
    header,
    intro,
    actions,
    section,
    fieldRow,
    secretValue,
    secretActions,
  } = agreementsPage();
  const [rotateSecret, isRotating] = useMutation<SigningSecretPageRotateMutation>(
    rotateSigningSecretMutation,
    {
      successMessage: t("signingSecret.messages.rotated"),
      errorToast: t("signingSecret.errors.rotate"),
    },
  );

  usePageTitle(t("signingSecret.title"));

  if (data.organization.__typename !== "Organization") {
    throw new NotFoundError("invalid type for organization node");
  }

  if (!data.organization.canGetOrganizationSigningSecret) {
    return <Navigate to={agreementListPath(organizationId)} replace />;
  }

  const secret = data.organization.signingSecret;
  const rawMode = secret.mode ?? null;
  const mode: AgreementMode | null = isAgreementMode(rawMode) ? rawMode : null;
  const masked = t("signingSecret.values.masked", {
    mode: (mode ?? "test").toLowerCase(),
  });

  function handleRotate() {
    confirm(
      async () => {
        const response = await rotateSecret({
          variables: {
            organizationId,
            mode: mode ?? "TEST",
          },
        });
        const next = response.rotateOrganizationSigningSecret?.secretKeyPlaintext;
        if (next != null && next !== "") {
          setPlaintext(next);
        }
        await fetchQuery<SigningSecretPageQuery>(
          environment,
          signingSecretPageQuery,
          { organizationId },
          { fetchPolicy: "network-only" },
        ).toPromise();
      },
      {
        message: t("signingSecret.rotateConfirmation"),
        label: t("signingSecret.actions.rotate"),
      },
    );
  }

  async function handleCopyPlaintext() {
    if (plaintext == null) {
      return;
    }
    try {
      await navigator.clipboard.writeText(plaintext);
      toast.add({
        title: t("signingSecret.messages.copied"),
        description: t("signingSecret.fields.secret"),
        type: "success",
      });
    } catch {
      toast.add({
        title: t("signingSecret.errors.copy"),
        type: "error",
      });
    }
  }

  return (
    <div className={root()}>
      <Link
        to={agreementListPath(organizationId)}
        size={2}
        color="neutral"
        underline={false}
        iconStart={<CaretLeftIcon />}
        className={back()}
      >
        {t("signingSecret.back")}
      </Link>
      <div className={header()}>
        <div className={intro()}>
          <Heading level={1} size={6} weight="medium" highContrast>
            {t("signingSecret.title")}
          </Heading>
          <Text size={2} color="faint">{t("signingSecret.description")}</Text>
        </div>
        <div className={actions()}>
          {data.organization.canRotateOrganizationSigningSecret && (
            <Button
              variant="solid"
              color="neutral"
              highContrast
              loading={isRotating}
              onClick={handleRotate}
            >
              {t("signingSecret.actions.rotate")}
            </Button>
          )}
        </div>
      </div>
      <Card variant="soft" size={2}>
        <div className={section()}>
          <div className={fieldRow()}>
            <Text size={2} weight="medium">
              {t("signingSecret.fields.status")}
            </Text>
            <Badge variant="soft" color={secret.exists ? "green" : "amber"}>
              {secret.exists
                ? t("signingSecret.status.configured")
                : t("signingSecret.status.missing")}
            </Badge>
          </div>
          <div className={fieldRow()}>
            <Text size={2} weight="medium">
              {t("signingSecret.fields.lastRotated")}
            </Text>
            <Text size={2}>
              {secret.lastRotatedAt != null
                ? dateTimeFormat(i18n.language, secret.lastRotatedAt)
                : t("signingSecret.values.neverRotated")}
            </Text>
          </div>
          {mode != null && (
            <div className={fieldRow()}>
              <Text size={2} weight="medium">
                {t("signingSecret.fields.mode")}
              </Text>
              <Text size={2}>{t(`list.modes.${agreementOptionKey(mode)}`)}</Text>
            </div>
          )}
          {secret.exists && (
            <div className={fieldRow()}>
              <Text size={2} weight="medium">
                {t("signingSecret.fields.secret")}
              </Text>
              <Code variant="ghost" className={secretValue()}>
                {masked}
              </Code>
            </div>
          )}
        </div>
      </Card>

      <Dialog
        open={plaintext != null}
        onOpenChange={(open) => {
          if (!open) {
            setPlaintext(null);
          }
        }}
      >
        <DialogPopup>
          <DialogHeader>
            <DialogTitle>{t("signingSecret.rotateDialog.title")}</DialogTitle>
            <DialogDescription>
              {t("signingSecret.rotateDialog.description")}
            </DialogDescription>
          </DialogHeader>
          <DialogBody>
            <div className={secretActions()}>
              <Code variant="ghost" className={secretValue()}>
                {plaintext}
              </Code>
              <IconButton
                variant="ghost"
                color="neutral"
                size={1}
                aria-label={t("signingSecret.actions.copy")}
                onClick={() => {
                  void handleCopyPlaintext();
                }}
              >
                <CopyIcon />
              </IconButton>
            </div>
          </DialogBody>
          <DialogFooter>
            <DialogClose
              render={<Button variant="solid" color="neutral" highContrast />}
            >
              {t("signingSecret.actions.done")}
            </DialogClose>
          </DialogFooter>
        </DialogPopup>
      </Dialog>
    </div>
  );
}
