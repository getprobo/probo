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

import { NodeViewWrapper, type ReactNodeViewProps } from "@tiptap/react";
import { useTranslation } from "react-i18next";

import { isDocumentFieldName, organizationLogoDefaultHeight } from "./documentFields";

export function DocumentFieldNodeView({ node }: ReactNodeViewProps) {
  const { t } = useTranslation();
  const name: unknown = node.attrs.name;
  // A field from a newer client shows as a neutral placeholder.
  const label = isDocumentFieldName(name)
    ? t(`ui.richEditor.fields.${name}`)
    : t("ui.richEditor.fields.unknown");

  return (
    <NodeViewWrapper as="span" className="document-field" contentEditable={false}>
      {label}
    </NodeViewWrapper>
  );
}

export function OrganizationLogoNodeView({ node }: ReactNodeViewProps) {
  const { t } = useTranslation();
  const height = typeof node.attrs.height === "number" ? node.attrs.height : organizationLogoDefaultHeight;

  return (
    <NodeViewWrapper
      as="span"
      className="organization-logo"
      contentEditable={false}
      style={{ height }}
    >
      {t("ui.richEditor.fields.organizationLogo")}
    </NodeViewWrapper>
  );
}
