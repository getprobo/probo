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

import { useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, type PreloadedQuery, usePreloadedQuery } from "react-relay";

import type { NotificationSettingsPageQuery } from "#/__generated__/iam/NotificationSettingsPageQuery.graphql";
import type { NotificationSettingsPageUpdateMutation } from "#/__generated__/iam/NotificationSettingsPageUpdateMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";
import { PageHeader } from "#/pages/_components/PageHeader";

import {
  NotificationPreferenceList,
} from "./_components/NotificationPreferenceList";
import type { EmailDelivery } from "./_components/NotificationPreferenceRow";

const NS = "iam/notificationSettings";

export const notificationSettingsPageQuery = graphql`
  query NotificationSettingsPageQuery($organizationId: ID!) {
    viewer @required(action: THROW) {
      slackConnected(organizationId: $organizationId)
      notificationPreferences(organizationId: $organizationId) {
        type
        email
        slack
      }
    }
  }
`;

const updateNotificationPreferenceMutation = graphql`
  mutation NotificationSettingsPageUpdateMutation($input: UpdateNotificationPreferenceInput!) {
    updateNotificationPreference(input: $input) {
      preference {
        type
        email
        slack
      }
    }
  }
`;

type Preference
  = NotificationSettingsPageQuery["response"]["viewer"]["notificationPreferences"][number];

interface NotificationSettingsPageProps {
  organizationId: string;
  queryRef: PreloadedQuery<NotificationSettingsPageQuery>;
}

export function NotificationSettingsPage({
  organizationId,
  queryRef,
}: NotificationSettingsPageProps) {
  const { t } = useTranslation(NS);
  const { t: tApp } = useTranslation();
  const data = usePreloadedQuery<NotificationSettingsPageQuery>(
    notificationSettingsPageQuery,
    queryRef,
  );
  const [preferences, setPreferences] = useState(data.viewer.notificationPreferences);
  const confirmedRef = useRef<Map<string, EmailDelivery>>(
    new Map(
      data.viewer.notificationPreferences.flatMap(item => [
        [`${item.type}:email`, item.email],
        [`${item.type}:slack`, item.slack],
      ]),
    ),
  );
  const requestSeqRef = useRef<Map<string, number>>(new Map());
  const pendingChainRef = useRef<Map<string, Promise<void>>>(new Map());
  const [updatePreference] = useMutation<NotificationSettingsPageUpdateMutation>(
    updateNotificationPreferenceMutation,
  );

  function saveChannel(
    preference: Preference,
    channel: "email" | "slack",
    value: EmailDelivery,
  ) {
    const key = `${preference.type}:${channel}`;
    const seq = (requestSeqRef.current.get(key) ?? 0) + 1;
    requestSeqRef.current.set(key, seq);

    setPreferences(current => current.map(item => (
      item.type === preference.type ? { ...item, [channel]: value } : item
    )));

    const previous = pendingChainRef.current.get(key) ?? Promise.resolve();
    const next = previous.then(async () => {
      try {
        const response = await updatePreference({
          variables: {
            input: {
              organizationId,
              type: preference.type,
              [channel]: value,
            },
          },
        });
        const confirmed = response.updateNotificationPreference.preference[channel];
        confirmedRef.current.set(key, confirmed);

        if (requestSeqRef.current.get(key) === seq) {
          setPreferences(current => current.map(item => (
            item.type === preference.type ? { ...item, [channel]: confirmed } : item
          )));
        }
      } catch {
        if (requestSeqRef.current.get(key) === seq) {
          const fallback = confirmedRef.current.get(key) ?? preference[channel];
          setPreferences(current => current.map(item => (
            item.type === preference.type ? { ...item, [channel]: fallback } : item
          )));
        }
      }
    });

    pendingChainRef.current.set(key, next);
  }

  function saveEmail(preference: Preference, email: EmailDelivery) {
    saveChannel(preference, "email", email);
  }

  function saveSlack(preference: Preference, slack: EmailDelivery) {
    saveChannel(preference, "slack", slack);
  }

  return (
    <main className="mx-auto flex w-full max-w-5xl flex-col gap-10 px-8 pt-8">
      <PageHeader
        homeLabel={tApp("homePage.breadcrumb")}
        currentLabel={t("breadcrumb")}
        title={t("title")}
      />
      <NotificationPreferenceList
        preferences={preferences}
        slackEnabled={data.viewer.slackConnected}
        onEmailChange={saveEmail}
        onSlackChange={saveSlack}
      />
    </main>
  );
}
