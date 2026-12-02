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

import {
  ChatCircleTextIcon,
  CookieIcon,
  FileTextIcon,
  StorefrontIcon,
} from "@phosphor-icons/react";
import { dateTimeFormat } from "@probo/i18n";
import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { Switch } from "@probo/ui/src/v2/Switch/Switch";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { AiFeatureSettingListItem_organization$key } from "#/__generated__/core/AiFeatureSettingListItem_organization.graphql";
import type { AiFeature, AiFeatureSettingListItem_setting$key } from "#/__generated__/core/AiFeatureSettingListItem_setting.graphql";
import type { AiFeatureSettingListItemUpdateMutation } from "#/__generated__/core/AiFeatureSettingListItemUpdateMutation.graphql";
import { TonedCard } from "#/components/TonedCard/TonedCard";
import { useMutation } from "#/lib/relay/useMutation";

import { aiFeatureSettingListItem } from "../variants";

const settingFragment = graphql`
  fragment AiFeatureSettingListItem_setting on AiFeatureSetting {
    feature
    availableOnServer
    model
    configurable
    enabled
    updatedAt
    updatedBy {
      fullName
    }
  }
`;

const organizationFragment = graphql`
  fragment AiFeatureSettingListItem_organization on Organization {
    id
    canUpdateAiFeatureSettings: permission(action: "core:ai-feature-setting:update")
  }
`;

const updateMutation = graphql`
  mutation AiFeatureSettingListItemUpdateMutation(
    $input: UpdateAiFeatureSettingInput!
  ) {
    updateAiFeatureSetting(input: $input) {
      organization {
        id
        aiFeatureSettings {
          feature
          ...AiFeatureSettingListItem_setting
        }
      }
    }
  }
`;

const featureIcons = {
  THIRD_PARTY_VETTING: StorefrontIcon,
  EVIDENCE_DESCRIPTION: FileTextIcon,
  SLACK_ASSISTANT: ChatCircleTextIcon,
  COOKIE_TRACKER_MAPPING: CookieIcon,
} satisfies Record<AiFeature, unknown>;

interface AiFeatureSettingListItemProps {
  settingKey: AiFeatureSettingListItem_setting$key;
  organizationKey: AiFeatureSettingListItem_organization$key;
}

export function AiFeatureSettingListItem({
  settingKey,
  organizationKey,
}: AiFeatureSettingListItemProps) {
  const { t, i18n } = useTranslation("organizations/settings/ai");
  const setting = useFragment(settingFragment, settingKey);
  const organization = useFragment(organizationFragment, organizationKey);
  const [updateSetting, isUpdating] = useMutation<AiFeatureSettingListItemUpdateMutation>(
    updateMutation,
    {
      successMessage: t(setting.enabled ? "aiSettingsPage.messages.turnedOff" : "aiSettingsPage.messages.turnedOn"),
      errorToast: t("aiSettingsPage.errors.update"),
    },
  );
  const { meta } = aiFeatureSettingListItem();
  const Icon = featureIcons[setting.feature];
  const name = t(`aiSettingsPage.features.${setting.feature}.name`);
  const on = setting.availableOnServer && setting.enabled;

  function handleCheckedChange(next: boolean) {
    void updateSetting({
      variables: {
        input: {
          organizationId: organization.id,
          feature: setting.feature,
          enabled: next,
        },
      },
    }).catch(() => {
      // useMutation already shows the error toast.
    });
  }

  let control;
  if (!setting.availableOnServer) {
    control = (
      <Badge variant="soft" color="neutral" size={1}>
        {t("aiSettingsPage.status.notAvailable")}
      </Badge>
    );
  } else if (setting.configurable) {
    control = (
      <Switch
        size={2}
        checked={setting.enabled}
        color="green"
        disabled={isUpdating || !organization.canUpdateAiFeatureSettings}
        aria-label={name}
        onCheckedChange={handleCheckedChange}
      />
    );
  } else {
    control = (
      <Badge variant="soft" color="neutral" size={1}>
        {t("aiSettingsPage.status.serverManaged")}
      </Badge>
    );
  }

  return (
    <TonedCard
      tone={on ? "green" : "sand"}
      icon={<Icon size={20} weight="duotone" />}
      control={control}
    >
      <Text size={3} weight="medium" highContrast>
        {name}
      </Text>
      <Text size={2} color="neutral">
        {t(`aiSettingsPage.features.${setting.feature}.dataSent`)}
      </Text>
      <div className={meta()}>
        <Text size={1} color="faint">
          {setting.model == null
            ? t(`aiSettingsPage.features.${setting.feature}.requires`)
            : t("aiSettingsPage.model", { model: setting.model })}
        </Text>
        {setting.updatedAt != null && (
          <Text size={1} color="faint">
            {setting.updatedBy == null
              ? t("aiSettingsPage.changedAt", { date: dateTimeFormat(i18n.language, setting.updatedAt) })
              : t("aiSettingsPage.changedBy", {
                  date: dateTimeFormat(i18n.language, setting.updatedAt),
                  name: setting.updatedBy.fullName,
                })}
          </Text>
        )}
      </div>
    </TonedCard>
  );
}
