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
import { useConfirm } from "@probo/ui";
import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Link } from "@probo/ui/src/v2/Link/Link";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { useTranslation } from "react-i18next";
import { type PreloadedQuery, usePreloadedQuery } from "react-relay";
import { Outlet, useLocation, useParams } from "react-router";
import { graphql } from "relay-runtime";

import type { AgreementDetailsLayoutActivateMutation } from "#/__generated__/core/AgreementDetailsLayoutActivateMutation.graphql";
import type { AgreementDetailsLayoutArchiveMutation } from "#/__generated__/core/AgreementDetailsLayoutArchiveMutation.graphql";
import type { AgreementDetailsLayoutQuery } from "#/__generated__/core/AgreementDetailsLayoutQuery.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { NotFoundError } from "#/lib/relay/errors";
import { useMutation } from "#/lib/relay/useMutation";

import { AgreementDetailsTabs } from "./_components/AgreementDetailsTabs";
import { agreementsPage } from "./_components/variants";
import {
  agreementModeColor,
  agreementOptionKey,
  agreementStateColor,
} from "./_lib/agreementOptions";
import { agreementListPath } from "./_lib/agreementPath";

export const agreementDetailsLayoutQuery = graphql`
  query AgreementDetailsLayoutQuery($agreementId: ID!) {
    node(id: $agreementId) @required(action: THROW) {
      __typename
      ... on DocumentSigningConfig {
        id
        name
        state
        mode
        canActivate: permission(action: "core:document-signing-config:activate")
        canArchive: permission(action: "core:document-signing-config:archive")
        canUpdate: permission(action: "core:document-signing-config:update")
      }
    }
  }
`;

const activateAgreementMutation = graphql`
  mutation AgreementDetailsLayoutActivateMutation($id: ID!) {
    activateDocumentSigningConfig(id: $id) {
      documentSigningConfig {
        id
        state
        mode
      }
    }
  }
`;

const archiveAgreementMutation = graphql`
  mutation AgreementDetailsLayoutArchiveMutation($id: ID!) {
    archiveDocumentSigningConfig(id: $id) {
      documentSigningConfig {
        id
        state
      }
    }
  }
`;

interface AgreementDetailsLayoutProps {
  queryRef: PreloadedQuery<AgreementDetailsLayoutQuery>;
}

export function AgreementDetailsLayout({ queryRef }: AgreementDetailsLayoutProps) {
  const { agreementId } = useParams<{ agreementId: string }>();
  const { t } = useTranslation("organizations/agreements");
  const organizationId = useOrganizationId();
  const location = useLocation();
  const confirm = useConfirm();
  const data = usePreloadedQuery<AgreementDetailsLayoutQuery>(
    agreementDetailsLayoutQuery,
    queryRef,
  );
  const { root, back, header, intro, title, actions, badges, tabs } = agreementsPage();
  const [activateAgreement, isActivating] = useMutation<AgreementDetailsLayoutActivateMutation>(
    activateAgreementMutation,
    {
      successMessage: t("list.messages.activated"),
      errorToast: t("list.errors.activate"),
    },
  );
  const [archiveAgreement, isArchiving] = useMutation<AgreementDetailsLayoutArchiveMutation>(
    archiveAgreementMutation,
    {
      successMessage: t("list.messages.archived"),
      errorToast: t("list.errors.archive"),
    },
  );

  if (data.node.__typename !== "DocumentSigningConfig") {
    throw new NotFoundError("invalid type for agreement node");
  }
  if (agreementId == null) {
    throw new NotFoundError("missing agreement id");
  }

  const agreement = data.node;
  usePageTitle(agreement.name);

  function handleActivate() {
    confirm(
      async () => {
        await activateAgreement({ variables: { id: agreement.id } });
      },
      {
        message: t("details.activateConfirmation", {
          mode: t(`list.modes.${agreementOptionKey(agreement.mode)}`),
        }),
        label: t("details.actions.activate"),
      },
    );
  }

  function handleArchive() {
    confirm(
      async () => {
        await archiveAgreement({ variables: { id: agreement.id } });
      },
      {
        message: t("details.archiveConfirmation"),
        label: t("details.actions.archive"),
      },
    );
  }

  const showActivate = agreement.canActivate && agreement.state === "DRAFT";
  const showArchive = agreement.canArchive && agreement.state !== "ARCHIVED";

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
        {t("details.back")}
      </Link>
      <div className={header()}>
        <div className={intro()}>
          <div className={title()}>
            <Heading level={1} size={6} weight="medium" highContrast>
              {agreement.name}
            </Heading>
          </div>
          <div className={badges()}>
            <Badge variant="soft" color={agreementStateColor(agreement.state)}>
              {t(`list.states.${agreementOptionKey(agreement.state)}`)}
            </Badge>
            <Badge variant="soft" color={agreementModeColor(agreement.mode)}>
              {t(`list.modes.${agreementOptionKey(agreement.mode)}`)}
            </Badge>
          </div>
        </div>
        <div className={actions()}>
          {showActivate && (
            <Button
              variant="solid"
              color="neutral"
              highContrast
              loading={isActivating}
              onClick={handleActivate}
            >
              {t("details.actions.activate")}
            </Button>
          )}
          {showArchive && (
            <Button
              variant="soft"
              color="neutral"
              loading={isArchiving}
              onClick={handleArchive}
            >
              {t("details.actions.archive")}
            </Button>
          )}
        </div>
      </div>
      <div className={tabs()}>
        <AgreementDetailsTabs agreementId={agreement.id} />
        <Outlet />
      </div>
    </div>
  );
}
