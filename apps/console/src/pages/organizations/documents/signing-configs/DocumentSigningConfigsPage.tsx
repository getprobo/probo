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

import { Button, IconPlus } from "@probo/ui";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { type PreloadedQuery, usePreloadedQuery } from "react-relay";
import { graphql } from "relay-runtime";

import type { DocumentSigningConfigsPageQuery } from "#/__generated__/core/DocumentSigningConfigsPageQuery.graphql";

import { CreateSigningConfigDialog } from "./_components/CreateSigningConfigDialog";
import { SigningConfigCard } from "./_components/SigningConfigCard";

export const documentSigningConfigsPageQuery = graphql`
  query DocumentSigningConfigsPageQuery($documentId: ID!) {
    document: node(id: $documentId) {
      __typename
      ... on Document {
        id
        signingConfig {
          id
          ...SigningConfigCard_signingConfig
        }
        canCreateSigningConfig: permission(action: "core:document-signing-config:create")
      }
    }
  }
`;

export function DocumentSigningConfigsPage(props: {
  queryRef: PreloadedQuery<DocumentSigningConfigsPageQuery>;
  onRefetch: () => void;
}) {
  const { queryRef, onRefetch } = props;
  const { t } = useTranslation();
  const [createOpen, setCreateOpen] = useState(false);

  const { document } = usePreloadedQuery<DocumentSigningConfigsPageQuery>(
    documentSigningConfigsPageQuery,
    queryRef,
  );

  if (document.__typename !== "Document") {
    throw new Error("invalid node type");
  }

  return (
    <div className="space-y-4">
      {document.canCreateSigningConfig && !document.signingConfig && (
        <div className="flex justify-end">
          <Button icon={IconPlus} onClick={() => setCreateOpen(true)}>
            {t("signingConfigs.actions.new")}
          </Button>
        </div>
      )}

      {document.signingConfig ? (
        <SigningConfigCard
          signingConfigKey={document.signingConfig}
          onRefetch={onRefetch}
        />
      ) : (
        <div className="text-sm text-txt-secondary py-8 text-center">
          {t("signingConfigs.empty")}
        </div>
      )}

      <CreateSigningConfigDialog
        open={createOpen}
        onOpenChange={setCreateOpen}
        documentId={document.id}
        onSuccess={onRefetch}
      />
    </div>
  );
}
