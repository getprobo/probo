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

export const agreementStates = ["DRAFT", "ACTIVE", "ARCHIVED"] as const;
export const agreementModes = ["TEST", "LIVE"] as const;
export const agreementKinds = [
  "TERMS_OF_SERVICE",
  "ACCEPTABLE_USE_POLICY",
  "OTHER",
] as const;
export const agreementReacceptancePolicies = [
  "ON_MAJOR",
  "ON_ANY",
  "NEVER",
] as const;

export type AgreementState = (typeof agreementStates)[number];
export type AgreementMode = (typeof agreementModes)[number];
export type AgreementKind = (typeof agreementKinds)[number];
export type AgreementReacceptancePolicy = (typeof agreementReacceptancePolicies)[number];

export function isAgreementMode(value: string | null): value is AgreementMode {
  return value != null && (agreementModes as readonly string[]).includes(value);
}

export function isAgreementKind(value: string | null): value is AgreementKind {
  return value != null && (agreementKinds as readonly string[]).includes(value);
}

export function isAgreementReacceptancePolicy(
  value: string | null,
): value is AgreementReacceptancePolicy {
  return value != null
    && (agreementReacceptancePolicies as readonly string[]).includes(value);
}

export function agreementOptionKey(value: string) {
  return value.toLowerCase();
}

export function agreementStateColor(state: string) {
  switch (state) {
    case "ACTIVE":
      return "green" as const;
    case "DRAFT":
      return "gold" as const;
    case "ARCHIVED":
      return "neutral" as const;
    default:
      return "neutral" as const;
  }
}

export function agreementModeColor(mode: string) {
  switch (mode) {
    case "LIVE":
      return "indigo" as const;
    case "TEST":
      return "neutral" as const;
    default:
      return "neutral" as const;
  }
}
