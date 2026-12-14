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

import * as React from 'react';

interface FlushListSectionProps {
  /** Go template HTML rows rendered flush edge-to-edge inside the single flat card. */
  rowsHtml: string;
}

/**
 * Flush full-bleed DocumentListSection rows inside the single flat --sand-1 card.
 * Mirrors Employee Portal's DocumentListSection / EmployeeDocumentListItem:
 * zero nested rounded boxes, zero drop shadows, crisp 1px #efeee9 (--sand-a3) dividers,
 * and Probo v2 soft trailing action buttons (--sand-3 #f1f0ef, --radius-2 4px).
 */
export function FlushListSection({ rowsHtml }: FlushListSectionProps) {
  const html = `
<table role="presentation" cellpadding="0" cellspacing="0" width="100%" style="width:100%;border-collapse:collapse;">
  <tbody>
    ${rowsHtml}
  </tbody>
</table>
`.trim();

  return <div dangerouslySetInnerHTML={{ __html: html }} />;
}

/**
 * Builds a clickable flush document/task row for Go html/template with a trailing
 * Probo v2 soft Button (bg-sand-3 #f1f0ef, text-sand-12 #21201c, rounded-2 4px).
 * Every row carries a 1px top border separating it from the hero or previous row.
 */
export function clickableRowSnippet(withType: boolean, actionLabel = 'Open'): string {
  const subtitle = withType
    ? `{{if .Type}}<div class="pe-muted" style="font-size:12px;line-height:16px;color:#63635e;margin-top:2px;">{{.Type}}</div>{{end}}`
    : '';

  return `<tr><td class="pe-row-border pe-row-pad" style="border-top:1px solid #efeee9;padding:13px 32px;"><table role="presentation" cellpadding="0" cellspacing="0" width="100%" style="width:100%;border-collapse:collapse;"><tr><td style="padding:0 12px 0 0;vertical-align:middle;"><a href="{{.URL}}" class="pe-ink" style="display:block;text-decoration:none;color:#21201c;"><div class="pe-ink" style="font-size:14px;font-weight:500;line-height:20px;color:#21201c;word-break:break-word;">{{.Title}}</div>${subtitle}</a></td><td width="1" align="right" style="padding:0;vertical-align:middle;white-space:nowrap;"><a href="{{.URL}}" class="pe-row-action" style="display:inline-block;padding:5px 10px;border-radius:4px;background-color:#f1f0ef;color:#21201c;font-size:12px;font-weight:500;line-height:16px;text-decoration:none;white-space:nowrap;">${actionLabel}</a></td></tr></table></td></tr>`;
}

/** Builds a non-clickable flush row (used for declined compliance files). */
export function plainRowSnippet(): string {
  return `<tr><td class="pe-row-border pe-row-pad" style="border-top:1px solid #efeee9;padding:13px 32px;"><div class="pe-ink" style="font-size:14px;font-weight:500;line-height:20px;color:#21201c;word-break:break-word;">{{.}}</div></td></tr>`;
}

/** Builds the "+ N more <noun>" flush overflow row snippet. */
export function overflowRowSnippet(fieldName: string, singular: string, plural: string): string {
  return `{{if gt .${fieldName} 0}}<tr><td class="pe-row-border pe-row-pad pe-muted" style="border-top:1px solid #efeee9;padding:11px 32px;font-size:13px;font-weight:500;line-height:18px;color:#63635e;">+ {{.${fieldName}}} more {{if eq .${fieldName} 1}}${singular}{{else}}${plural}{{end}}</td></tr>{{end}}`;
}

/**
 * Builds a clean white border-separated digest section heading (no fill, no count pill).
 * Opened by a 1px #efeee9 (--sand-a3) top hairline consistent with item rows below.
 */
export function digestGroupHeaderSnippet(label: string): string {
  return `<tr><td class="pe-row-border pe-row-pad pe-muted" style="border-top:1px solid #efeee9;padding:5px 32px 6px;font-size:12px;font-weight:500;line-height:16px;color:#63635e;">${label}</td></tr>`;
}

/** Builds a clean 20px vertical whitespace gap separating consecutive digest section tables. */
export function digestGroupSpacerSnippet(): string {
  return `<tr><td height="20" style="height:20px;line-height:20px;font-size:1px;padding:0;">&nbsp;</td></tr>`;
}
