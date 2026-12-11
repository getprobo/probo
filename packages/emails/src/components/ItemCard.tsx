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

interface PeekingListCardProps {
  /** Go template HTML rows placed inside the inner white rounded table body. */
  rowsHtml: string;
  /** Attribution verb for the bottom peeking strip ("Shared" default, "Sent" for declined requests). */
  peekingVerb?: 'Shared' | 'Sent';
}

/**
 * 100% email-safe nested-table peeking card (zero negative margins, Outlook-safe):
 * - Inner white table with intact 9px bottom rounded corners and #e2e6e2 seam
 * - Outer #f6f7f5 shell showing "Shared by {{.OrganizationName}} via Probo" below
 */
export function PeekingListCard({
  rowsHtml,
  peekingVerb = 'Shared',
}: PeekingListCardProps) {
  const html = `
<table role="presentation" cellpadding="0" cellspacing="0" width="100%" class="pe-tray" style="width:100%;border-collapse:separate;border-spacing:0;background-color:#f6f7f5;border:1px solid #ecefec;border-radius:10px;overflow:hidden;margin:18px 0 22px 0;">
  <tbody>
    <tr>
      <td style="padding:0;">
        <table role="presentation" cellpadding="0" cellspacing="0" width="100%" class="pe-list-inner" style="width:100%;border-collapse:collapse;background-color:#ffffff;border-bottom:1px solid #e2e6e2;border-radius:8px 8px 9px 9px;overflow:hidden;">
          <tbody>
            ${rowsHtml}
          </tbody>
        </table>
      </td>
    </tr>
    <tr>
      <td class="pe-muted" style="padding:9px 16px;font-size:12px;font-weight:500;line-height:17px;color:#6b716a;">
        ${peekingVerb} by {{.OrganizationName}} via Probo
      </td>
    </tr>
  </tbody>
</table>
`.trim();

  return <div dangerouslySetInnerHTML={{ __html: html }} />;
}

function clickableRowInner(withType: boolean): string {
  const subtitle = withType
    ? `{{if .Type}}<div class="pe-muted" style="font-size:12.5px;line-height:17px;color:#6b716a;margin-top:2px;">{{.Type}}</div>{{end}}`
    : '';
  return `<a href="{{.URL}}" style="display:block;padding:12px 16px;text-decoration:none;color:#141e12;"><table role="presentation" cellpadding="0" cellspacing="0" width="100%" style="width:100%;border-collapse:collapse;"><tr><td style="padding:0;vertical-align:middle;"><div class="pe-ink" style="font-size:14px;font-weight:500;line-height:20px;color:#141e12;">{{.Title}}</div>${subtitle}</td><td width="16" align="right" class="pe-muted" style="padding:0 0 0 12px;vertical-align:middle;font-size:16px;line-height:16px;color:#6b716a;">&#8250;</td></tr></table></a>`;
}

/**
 * Builds a clickable document/task row snippet for Go html/template.
 * Uses complete balanced <tr> branches so Go html/template never sees conditionals inside style="...".
 */
export function clickableRowSnippet(withType: boolean): string {
  const inner = clickableRowInner(withType);
  return `{{if $i}}<tr><td class="pe-row-border" style="border-top:1px solid #ecefec;padding:0;">${inner}</td></tr>{{else}}<tr><td style="padding:0;">${inner}</td></tr>{{end}}`;
}

/** Builds a non-clickable text row snippet (used for declined file names). */
export function plainRowSnippet(): string {
  const inner = `<div class="pe-ink" style="font-size:14px;font-weight:500;line-height:20px;color:#141e12;">{{.}}</div>`;
  return `{{if $i}}<tr><td class="pe-row-border" style="border-top:1px solid #ecefec;padding:12px 16px;">${inner}</td></tr>{{else}}<tr><td style="padding:12px 16px;">${inner}</td></tr>{{end}}`;
}

/** Builds the "+ N more <noun>" overflow row snippet. */
export function overflowRowSnippet(fieldName: string, singular: string, plural: string): string {
  return `{{if gt .${fieldName} 0}}<tr><td class="pe-row-border pe-ink-2" style="border-top:1px solid #ecefec;padding:10px 16px;font-size:13px;font-weight:500;line-height:18px;color:#4a5149;">+ {{.${fieldName}}} more {{if eq .${fieldName} 1}}${singular}{{else}}${plural}{{end}}</td></tr>{{end}}`;
}
