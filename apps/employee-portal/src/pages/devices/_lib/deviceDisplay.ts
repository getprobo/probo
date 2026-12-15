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
  postureCheckLabel,
  type PostureTranslator,
  type PostureValue,
  postureValueLabel,
} from "@probo/helpers";

export function isDeviceConnected(state: string): boolean {
  return state === "ACTIVE";
}

export type DeviceTone = "connected" | "pending" | "attention" | "revoked";

export interface DevicePostureObservation {
  readonly checkKey: string;
  readonly status: string;
  readonly value: PostureValue;
}

type Translator = PostureTranslator;

const postureKeyPrefix = "list.postures";

// Revoked wins over a stale failing check. A failing check wins over a
// connected device so the row can explain what turned it red.
export function deviceTone(
  state: string,
  postures: readonly { status: string }[],
): DeviceTone {
  if (state === "REVOKED") {
    return "revoked";
  }
  if (postures.some(posture => posture.status === "FAIL")) {
    return "attention";
  }
  if (isDeviceConnected(state)) {
    return "connected";
  }
  return "pending";
}

export type PostureLineTone = "fail" | "unknown" | "pass" | "notApplicable";

export interface PostureLine {
  readonly key: string;
  readonly label: string;
  readonly value: string;
  readonly status: string;
  readonly tone: PostureLineTone;
}

const postureLineOrder: Record<PostureLineTone, number> = {
  fail: 0,
  unknown: 1,
  pass: 2,
  notApplicable: 3,
};

function postureLineTone(status: string): PostureLineTone {
  switch (status) {
    case "FAIL":
      return "fail";
    case "PASS":
      return "pass";
    case "NOT_APPLICABLE":
      return "notApplicable";
    default:
      return "unknown";
  }
}

// Failures first so the reason a device is red is the first thing shown.
export function postureLines(
  t: Translator,
  postures: readonly DevicePostureObservation[],
): PostureLine[] {
  return postures
    .map(posture => ({
      key: posture.checkKey,
      label: postureCheckLabel(t, postureKeyPrefix, posture.checkKey),
      value: postureValueLabel(t, postureKeyPrefix, posture.value),
      status: t(`list.postures.status.${postureLineTone(posture.status)}`),
      tone: postureLineTone(posture.status),
    }))
    .sort((a, b) => postureLineOrder[a.tone] - postureLineOrder[b.tone]);
}

export function formatDeviceOs(
  platformLabel: string | null | undefined,
  osVersion: string | null | undefined,
): string | null {
  const hasPlatform = platformLabel !== undefined
    && platformLabel !== null
    && platformLabel !== "";
  const hasVersion = osVersion !== undefined
    && osVersion !== null
    && osVersion !== "";

  if (hasPlatform && hasVersion) {
    return `${platformLabel} ${osVersion}`;
  }
  if (hasPlatform) {
    return platformLabel;
  }
  if (hasVersion) {
    return osVersion;
  }
  return null;
}
