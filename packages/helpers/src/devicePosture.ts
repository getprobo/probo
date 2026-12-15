// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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

export type PostureTranslator = (
  key: string,
  options?: Record<string, unknown>,
) => string;

/** What a posture check observed, as returned by the DevicePostureValue type. */
export interface PostureValue {
  readonly kind: string;
  readonly text?: string | null;
  readonly number?: number | null;
}

const checkLabelKeys: Record<string, string> = {
  DISK_ENCRYPTION: "checks.diskEncryption",
  SCREEN_LOCK: "checks.screenLock",
  FIREWALL_ENABLED: "checks.firewallEnabled",
  TIME_SYNC: "checks.timeSync",
  OS_VERSION: "checks.osVersion",
  AUTO_UPDATE: "checks.autoUpdate",
  PASSWORD_POLICY: "checks.passwordPolicy",
  REMOTE_LOGIN: "checks.remoteLogin",
  MALWARE_PROTECTION: "checks.malwareProtection",
};

/**
 * Posture labels are translation keys under an app-owned prefix, so each
 * portal keeps its own locale files while sharing which checks and value
 * kinds exist. `keyPrefix` is the key path holding `checks` and `values`
 * (for example `devices.postures`).
 */
export function postureCheckLabel(
  t: PostureTranslator,
  keyPrefix: string,
  checkKey: string,
): string {
  const key = checkLabelKeys[checkKey];
  return key === undefined ? checkKey : t(`${keyPrefix}.${key}`);
}

export function postureValueLabel(
  t: PostureTranslator,
  keyPrefix: string,
  value: PostureValue,
): string {
  const values = `${keyPrefix}.values`;

  switch (value.kind) {
    case "ON":
      return t(`${values}.on`);
    case "OFF":
      return t(`${values}.off`);
    case "IMMEDIATE":
      return t(`${values}.immediate`);
    case "SECONDS":
      return t(`${values}.seconds`, { seconds: value.number ?? 0 });
    case "MIN_PASSWORD_LENGTH":
      return t(`${values}.minPasswordLength`, { length: value.number ?? 0 });
    case "CONFIGURED":
      return t(`${values}.configured`);
    case "NONE":
      return t(`${values}.none`);
    case "TEXT":
      return value.text || t(`${values}.unknown`);
    default:
      return t(`${values}.unknown`);
  }
}
