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

import { CaretLeftIcon } from "@phosphor-icons/react";
import { usePageTitle } from "@probo/hooks";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { ButtonLink } from "@probo/ui/src/v2/Button/ButtonLink";
import { Card } from "@probo/ui/src/v2/Card/Card";
import { Field } from "@probo/ui/src/v2/form/Field";
import { TextField } from "@probo/ui/src/v2/form/TextField";
import { Link } from "@probo/ui/src/v2/Link/Link";
import { Select } from "@probo/ui/src/v2/Select/Select";
import { SelectItem } from "@probo/ui/src/v2/Select/SelectItem";
import { SelectPopup } from "@probo/ui/src/v2/Select/SelectPopup";
import { SelectTrigger } from "@probo/ui/src/v2/Select/SelectTrigger";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { type FormEvent, useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, type PreloadedQuery, usePreloadedQuery } from "react-relay";
import { Navigate, useLocation, useNavigate } from "react-router";

import type { NewAgreementPageCreateMutation } from "#/__generated__/core/NewAgreementPageCreateMutation.graphql";
import type { NewAgreementPageQuery } from "#/__generated__/core/NewAgreementPageQuery.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { NotFoundError } from "#/lib/relay/errors";
import { useMutation } from "#/lib/relay/useMutation";

import {
  AgreementDocumentCombobox,
  type AgreementDocumentOption,
} from "./_components/AgreementDocumentCombobox";
import { agreementsPage } from "./_components/variants";
import {
  type AgreementKind,
  agreementKinds,
  type AgreementMode,
  agreementModes,
  agreementOptionKey,
  agreementReacceptancePolicies,
  type AgreementReacceptancePolicy,
  isAgreementKind,
  isAgreementMode,
  isAgreementReacceptancePolicy,
} from "./_lib/agreementOptions";
import { agreementDetailsPath, agreementListPath } from "./_lib/agreementPath";

const createAgreementMutation = graphql`
  mutation NewAgreementPageCreateMutation($input: CreateDocumentSigningConfigInput!) {
    createDocumentSigningConfig(input: $input) {
      documentSigningConfig {
        id
      }
    }
  }
`;

export const newAgreementPageQuery = graphql`
  query NewAgreementPageQuery($organizationId: ID!) {
    organization: node(id: $organizationId) @required(action: THROW) {
      __typename
      ... on Organization {
        canCreateDocumentSigningConfig: permission(
          action: "core:document-signing-config:create"
        )
      }
    }
  }
`;

interface NewAgreementPageProps {
  queryRef: PreloadedQuery<NewAgreementPageQuery>;
}

export function NewAgreementPage({ queryRef }: NewAgreementPageProps) {
  const data = usePreloadedQuery<NewAgreementPageQuery>(newAgreementPageQuery, queryRef);
  const { t } = useTranslation("organizations/agreements");
  const organizationId = useOrganizationId();
  const navigate = useNavigate();
  const location = useLocation();
  const [name, setName] = useState("");
  const [document, setDocument] = useState<AgreementDocumentOption | null>(null);
  const [kind, setKind] = useState<AgreementKind>("OTHER");
  const [reacceptancePolicy, setReacceptancePolicy]
    = useState<AgreementReacceptancePolicy>("ON_MAJOR");
  const [mode, setMode] = useState<AgreementMode>("TEST");
  const [nameError, setNameError] = useState<string | null>(null);
  const [documentError, setDocumentError] = useState<string | null>(null);
  const { root, back, form, formActions } = agreementsPage();
  const [createAgreement, isCreating] = useMutation<NewAgreementPageCreateMutation>(
    createAgreementMutation,
    {
      successMessage: t("list.messages.created"),
      errorToast: t("list.errors.create"),
    },
  );

  usePageTitle(t("create.title"));

  if (data.organization.__typename !== "Organization") {
    throw new NotFoundError("invalid type for organization node");
  }

  if (!data.organization.canCreateDocumentSigningConfig) {
    return (
      <Navigate
        to={{ pathname: agreementListPath(organizationId), search: location.search }}
        replace
      />
    );
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const trimmedName = name.trim();
    const nextNameError = trimmedName === ""
      ? t("create.validation.nameRequired")
      : null;
    const nextDocumentError = document == null
      ? t("create.validation.documentRequired")
      : null;
    setNameError(nextNameError);
    setDocumentError(nextDocumentError);
    if (nextNameError != null || nextDocumentError != null || document == null) {
      return;
    }

    try {
      const response = await createAgreement({
        variables: {
          input: {
            documentId: document.id,
            name: trimmedName,
            kind,
            reacceptancePolicy,
            mode,
          },
        },
      });
      const agreementId = response.createDocumentSigningConfig?.documentSigningConfig.id;
      if (agreementId != null) {
        void navigate({
          pathname: agreementDetailsPath(organizationId, agreementId),
          search: location.search,
        });
      }
    } catch {
      // The mutation hook already reported the failure.
    }
  }

  return (
    <div className={root()}>
      <Link
        to={{ pathname: agreementListPath(organizationId), search: location.search }}
        size={2}
        color="neutral"
        underline={false}
        iconStart={<CaretLeftIcon />}
        className={back()}
      >
        {t("create.back")}
      </Link>
      <Heading level={1} size={6} weight="medium" highContrast>
        {t("create.title")}
      </Heading>
      <Card variant="soft" size={2}>
        <form className={form()} onSubmit={event => void submit(event)}>
          <Field
            label={t("create.fields.name")}
            required
            error={nameError ?? undefined}
          >
            <TextField
              value={name}
              required
              disabled={isCreating}
              placeholder={t("create.placeholders.name")}
              onChange={(event) => {
                setName(event.currentTarget.value);
                setNameError(null);
              }}
            />
          </Field>
          <Field
            label={t("create.fields.document")}
            required
            error={documentError ?? undefined}
          >
            <AgreementDocumentCombobox
              selected={document}
              disabled={isCreating}
              onSelect={(next) => {
                setDocument(next);
                setDocumentError(null);
              }}
            />
          </Field>
          <Field label={t("create.fields.kind")} required>
            <Select
              value={kind}
              disabled={isCreating}
              onValueChange={(value) => {
                if (isAgreementKind(value)) {
                  setKind(value);
                }
              }}
            >
              <SelectTrigger>
                {(value: string | null) =>
                  value == null
                    ? t("create.fields.kind")
                    : t(`list.kinds.${agreementOptionKey(value)}`)}
              </SelectTrigger>
              <SelectPopup>
                {agreementKinds.map(option => (
                  <SelectItem key={option} value={option}>
                    {t(`list.kinds.${agreementOptionKey(option)}`)}
                  </SelectItem>
                ))}
              </SelectPopup>
            </Select>
          </Field>
          <Field label={t("create.fields.reacceptance")} required>
            <Select
              value={reacceptancePolicy}
              disabled={isCreating}
              onValueChange={(value) => {
                if (isAgreementReacceptancePolicy(value)) {
                  setReacceptancePolicy(value);
                }
              }}
            >
              <SelectTrigger>
                {(value: string | null) =>
                  value == null
                    ? t("create.fields.reacceptance")
                    : t(`list.reacceptance.${agreementOptionKey(value)}`)}
              </SelectTrigger>
              <SelectPopup>
                {agreementReacceptancePolicies.map(option => (
                  <SelectItem key={option} value={option}>
                    {t(`list.reacceptance.${agreementOptionKey(option)}`)}
                  </SelectItem>
                ))}
              </SelectPopup>
            </Select>
          </Field>
          <Field label={t("create.fields.mode")} required>
            <Select
              value={mode}
              disabled={isCreating}
              onValueChange={(value) => {
                if (isAgreementMode(value)) {
                  setMode(value);
                }
              }}
            >
              <SelectTrigger>
                {(value: string | null) =>
                  value == null
                    ? t("create.fields.mode")
                    : t(`list.modes.${agreementOptionKey(value)}`)}
              </SelectTrigger>
              <SelectPopup>
                {agreementModes.map(option => (
                  <SelectItem key={option} value={option}>
                    {t(`list.modes.${agreementOptionKey(option)}`)}
                  </SelectItem>
                ))}
              </SelectPopup>
            </Select>
          </Field>
          <div className={formActions()}>
            <ButtonLink
              to={{ pathname: agreementListPath(organizationId), search: location.search }}
              variant="soft"
              color="neutral"
            >
              {t("create.actions.cancel")}
            </ButtonLink>
            <Button
              type="submit"
              variant="solid"
              color="neutral"
              highContrast
              loading={isCreating}
            >
              {t("create.actions.create")}
            </Button>
          </div>
        </form>
      </Card>
    </div>
  );
}
