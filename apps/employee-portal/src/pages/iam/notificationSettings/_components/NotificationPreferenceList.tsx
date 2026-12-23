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

import { Card } from "@probo/ui/src/v2/Card/Card";
import { Link } from "@probo/ui/src/v2/Link/Link";
import { List } from "@probo/ui/src/v2/List/List";
import { SlackLogo } from "@probo/ui/src/v2/SlackLogo/SlackLogo";
import { Code } from "@probo/ui/src/v2/typography/Code";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { Trans, useTranslation } from "react-i18next";

import type { NotificationSettingsPageQuery } from "#/__generated__/iam/NotificationSettingsPageQuery.graphql";
import { useEmployeePortalRoute } from "#/pages/iam/_lib/EmployeePortalRouteContext";

import { notificationPreferenceList } from "../variants";

import {
  type EmailDelivery,
  emailOptions,
  NotificationPreferenceRow,
} from "./NotificationPreferenceRow";

const NS = "iam/notificationSettings";

type Preference
  = NotificationSettingsPageQuery["response"]["viewer"]["notificationPreferences"][number];

export interface NotificationPreferenceListProps {
  preferences: ReadonlyArray<Preference>;
  slackEnabled: boolean;
  onEmailChange: (preference: Preference, email: EmailDelivery) => void;
  onSlackChange: (preference: Preference, slack: EmailDelivery) => void;
}

export function NotificationPreferenceList({
  preferences,
  slackEnabled,
  onEmailChange,
  onSlackChange,
}: NotificationPreferenceListProps) {
  const { t } = useTranslation(NS);
  const { employeePortalId } = useEmployeePortalRoute();
  const {
    root,
    heading,
    headingCopy,
    columnHeaders,
    columnHeader,
    body,
    slackNotice,
    slackNoticeContent,
    slackLogo,
    legend,
    legendItem,
  } = notificationPreferenceList();
  const slackBindingsPath = `/${employeePortalId}/bindings`;

  return (
    <section className={root()}>
      <div className={heading()}>
        <div className={headingCopy()}>
          <Heading level={2} size={2} weight="medium" highContrast>
            {t("email.heading")}
          </Heading>
          <Text size={2} color="faint">
            {t("email.description")}
          </Text>
        </div>
        {slackEnabled && (
          <Link to={slackBindingsPath} size={2} color="neutral">
            {t("slack.manageLink")}
          </Link>
        )}
      </div>
      <div className={body()}>
        <div className={columnHeaders()}>
          <Text size={2} weight="medium" color="neutral" className={columnHeader()}>
            {t("columns.email")}
          </Text>
          <Text size={2} weight="medium" color="neutral" className={columnHeader()}>
            {t("columns.slack")}
          </Text>
        </div>
        <List>
          {preferences.map(preference => (
            <NotificationPreferenceRow
              key={preference.type}
              preference={preference}
              slackEnabled={slackEnabled}
              onEmailChange={email => onEmailChange(preference, email)}
              onSlackChange={slack => onSlackChange(preference, slack)}
            />
          ))}
        </List>
        <dl className={legend()}>
          {emailOptions.map(option => (
            <div key={option} className={legendItem()}>
              <dt>
                <Text size={1} weight="medium" color="neutral" highContrast>
                  {t(`emailOptions.${option}.label`)}
                </Text>
              </dt>
              <dd>
                <Text size={1} color="neutral">
                  {t(`emailOptions.${option}.description`)}
                </Text>
              </dd>
            </div>
          ))}
        </dl>
      </div>
      {!slackEnabled && (
        <Card variant="surface" size={2} className={slackNotice()}>
          <div className={slackNoticeContent()}>
            <SlackLogo className={slackLogo()} />
            <Text size={2} color="neutral">
              <Trans
                ns={NS}
                i18nKey="slack.disabledHint"
                components={{ cmd: <Code size={2} /> }}
              />
            </Text>
          </div>
        </Card>
      )}
    </section>
  );
}
