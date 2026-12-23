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

import { ErrorBoundary } from "@probo/ui/src/v2/ErrorBoundary/ErrorBoundary";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { type ErrorInfo, type ReactNode, useCallback } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { FindingDescriptionSection_finding$key } from "#/__generated__/core/FindingDescriptionSection_finding.graphql";
import { RichDescriptionEditor } from "#/pages/organizations/_components/RichDescriptionEditor";
import { useMentionMembers } from "#/pages/organizations/_lib/useMentionMembers";

import { useUpdateFinding } from "../_lib/useUpdateFinding";

const findingDescriptionSectionFragment = graphql`
  fragment FindingDescriptionSection_finding on Finding {
    id
    description
    canUpdate: permission(action: "core:finding:update")
  }
`;

interface FindingDescriptionSectionProps {
  findingKey: FindingDescriptionSection_finding$key;
  fallback?: ReactNode;
  onError?: (error: unknown, info: ErrorInfo) => void;
}

function FindingDescriptionSectionContent({
  findingKey,
}: {
  findingKey: FindingDescriptionSection_finding$key;
}) {
  const { t } = useTranslation("organizations/findings");
  const finding = useFragment(findingDescriptionSectionFragment, findingKey);
  const [updateFinding] = useUpdateFinding();
  const mentionSource = useMentionMembers();
  const save = useCallback(
    async (description: string | null) => {
      await updateFinding({
        variables: {
          input: {
            id: finding.id,
            description,
          },
        },
      }, { successMessage: "" });
    },
    [finding.id, updateFinding],
  );

  return (
    <RichDescriptionEditor
      saved={finding.description ?? ""}
      canUpdate={finding.canUpdate}
      ariaLabel={t("details.fields.description")}
      emptyLabel={t("details.fields.noDescription")}
      placeholder={t("details.placeholders.description")}
      mentionSource={mentionSource}
      save={save}
    />
  );
}

export function FindingDescriptionSection({
  findingKey,
  fallback,
  onError,
}: FindingDescriptionSectionProps) {
  const { t } = useTranslation("organizations/findings");

  return (
    <ErrorBoundary
      fallback={fallback ?? (
        <Text size={2} color="faint">
          {t("details.errors.description")}
        </Text>
      )}
      onError={onError}
    >
      <FindingDescriptionSectionContent findingKey={findingKey} />
    </ErrorBoundary>
  );
}
