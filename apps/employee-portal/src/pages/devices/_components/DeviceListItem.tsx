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

import { CaretDownIcon } from "@phosphor-icons/react";
import { dateFormat, relativeDateFormat } from "@probo/i18n";
import { Collapsible } from "@probo/ui/src/v2/Collapsible/Collapsible";
import { CollapsiblePanel } from "@probo/ui/src/v2/Collapsible/CollapsiblePanel";
import { CollapsibleTrigger } from "@probo/ui/src/v2/Collapsible/CollapsibleTrigger";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { TableRowHeaderCell } from "@probo/ui/src/v2/Table/TableRowHeaderCell";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { DeviceListItem_device$key } from "#/__generated__/core/DeviceListItem_device.graphql";
import {
  type DeviceTone,
  deviceTone,
  formatDeviceOs,
  postureLines,
} from "#/pages/devices/_lib/deviceDisplay";

import { deviceListItem } from "./variants";

const deviceListItemFragment = graphql`
  fragment DeviceListItem_device on Device @throwOnFieldError {
    hostname
    platform
    osVersion
    lastSeenAt
    revokedAt
    state
    latestPostures @required(action: THROW) {
      checkKey
      status
      value {
        kind
        text
        number
      }
    }
  }
`;

export interface DeviceListItemProps {
  deviceKey: DeviceListItem_device$key;
}

function statusLabel(t: (key: string) => string, tone: DeviceTone): string {
  switch (tone) {
    case "connected":
      return t("list.connected");
    case "attention":
      return t("list.attention");
    case "revoked":
      return t("list.revoked");
    default:
      return t("list.pending");
  }
}

export function DeviceListItem({ deviceKey }: DeviceListItemProps) {
  const { t, i18n } = useTranslation("devices");
  const device = useFragment(deviceListItemFragment, deviceKey);
  const postures = device.latestPostures.map(posture => ({
    checkKey: posture.checkKey,
    status: posture.status,
    value: {
      kind: posture.value.kind,
      text: posture.value.text,
      number: posture.value.number,
    },
  }));
  const tone = deviceTone(device.state, postures);
  const platformLabel = device.platform === undefined || device.platform === null
    ? null
    : t(`list.platforms.${device.platform}`);
  const os = formatDeviceOs(platformLabel, device.osVersion);
  const lastActive = device.lastSeenAt === undefined || device.lastSeenAt === null
    ? t("list.never")
    : relativeDateFormat(i18n.language, device.lastSeenAt) || t("list.justNow");
  const hostname = device.hostname === undefined
    || device.hostname === null
    || device.hostname === ""
    ? t("list.pendingHostname")
    : device.hostname;
  const lines = postureLines(t, postures);
  const revokedDetail = tone === "revoked"
    && device.revokedAt !== undefined
    && device.revokedAt !== null
    ? t("list.revokedOn", {
        date: dateFormat(i18n.language, device.revokedAt, {
          year: "numeric",
          month: "short",
          day: "numeric",
        }),
      })
    : null;
  const hasChecks = lines.length > 0 || revokedDetail !== null;
  const slots = deviceListItem({ tone });

  return (
    <TableRow align="center">
      <TableRowHeaderCell className={slots.cell()} colSpan={2} style={{ padding: 0 }}>
        <Collapsible>
          <div className={slots.row()}>
            <div className={slots.identity()}>
              <Text size={2} weight="medium" highContrast className={slots.title()}>
                {hostname}
              </Text>
            </div>
            <div className={slots.meta()}>
              <span className={slots.timestamp()}>
                <Text size={1} color="current" className={slots.timestampLabel()}>
                  {t("list.lastActive")}
                </Text>
                <Text size={1} color="current" className={slots.timestampValue()}>
                  {lastActive}
                </Text>
              </span>
              <Text size={1} color="current" className={slots.os()}>
                {os ?? ""}
              </Text>
              <span className={slots.status()}>
                <span className={slots.pipWrap()}>
                  <span className={slots.pip()} />
                </span>
                <Text size={1} color="current" className={slots.statusLabel()}>
                  {statusLabel(t, tone)}
                </Text>
              </span>
              <span className={slots.toggle()}>
                {hasChecks
                  ? (
                      <CollapsibleTrigger
                        className={slots.trigger()}
                        aria-label={t("list.lastChecks")}
                      >
                        <CaretDownIcon className={slots.caret()} aria-hidden />
                      </CollapsibleTrigger>
                    )
                  : null}
              </span>
            </div>
          </div>
          {hasChecks
            ? (
                <CollapsiblePanel>
                  <div className={slots.checks()}>
                    <ul className={slots.checkList()}>
                      {revokedDetail === null
                        ? null
                        : (
                            <li className={slots.checkItem()}>
                              <Text size={1} color="red">
                                {revokedDetail}
                              </Text>
                            </li>
                          )}
                      {lines.map((line) => {
                        const lineSlots = deviceListItem({ check: line.tone });
                        return (
                          <li key={line.key} className={lineSlots.checkItem()}>
                            <span className={lineSlots.checkPip()} aria-hidden />
                            <Text size={1} highContrast className={lineSlots.checkLabel()}>
                              {line.label}
                            </Text>
                            <Text size={1} color="current" className={lineSlots.checkValue()}>
                              {line.value}
                            </Text>
                            <Text size={1} color="current" className={lineSlots.checkStatus()}>
                              {line.status}
                            </Text>
                          </li>
                        );
                      })}
                    </ul>
                  </div>
                </CollapsiblePanel>
              )
            : null}
        </Collapsible>
      </TableRowHeaderCell>
    </TableRow>
  );
}
