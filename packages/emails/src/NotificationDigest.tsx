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

import { Button, Section, Text } from 'react-email';
import * as React from 'react';
import EmailLayout, {
  SafeSignInHint,
  bodyText,
  button,
  buttonContainer,
} from './components/EmailLayout';
import { PeekingListCard, overflowRowSnippet } from './components/ItemCard';

function digestRowSnippet(withType: boolean): string {
  const subtitle = withType
    ? `{{if .Type}}<div class="pe-muted" style="font-size:12.5px;line-height:17px;color:#6b716a;margin-top:2px;">{{.Type}}</div>{{end}}`
    : '';
  return `<tr><td class="pe-row-border" style="border-top:1px solid #ecefec;padding:0;"><a href="{{.URL}}" style="display:block;padding:12px 16px;text-decoration:none;color:#141e12;"><table role="presentation" cellpadding="0" cellspacing="0" width="100%" style="width:100%;border-collapse:collapse;"><tr><td style="padding:0;vertical-align:middle;"><div class="pe-ink" style="font-size:14px;font-weight:500;line-height:20px;color:#141e12;">{{.Title}}</div>${subtitle}</td><td width="16" align="right" class="pe-muted" style="padding:0 0 0 12px;vertical-align:middle;font-size:16px;line-height:16px;color:#6b716a;">&#8250;</td></tr></table></a></td></tr>`;
}

function digestSectionHeader(label: string, countField: string, hasTopBorderExpr?: string): string {
  const inner = `<table role="presentation" cellpadding="0" cellspacing="0" width="100%" style="width:100%;border-collapse:collapse;"><tr><td class="pe-muted" style="padding:0;font-size:11px;font-weight:600;letter-spacing:0.03em;text-transform:uppercase;color:#6b716a;">${label}</td><td align="right" class="pe-muted" style="padding:0;font-size:11px;font-weight:500;color:#6b716a;text-align:right;">{{.${countField}}}</td></tr></table>`;
  const rowWithBorder = `<tr><td class="pe-section-row pe-row-border" style="border-top:1px solid #ecefec;background-color:#fafbf9;padding:8px 16px 6px 16px;">${inner}</td></tr>`;
  const rowNoBorder = `<tr><td class="pe-section-row" style="background-color:#fafbf9;padding:8px 16px 6px 16px;">${inner}</td></tr>`;
  if (!hasTopBorderExpr) {
    return rowNoBorder;
  }
  return `{{if ${hasTopBorderExpr}}}${rowWithBorder}{{else}}${rowNoBorder}{{end}}`;
}

export const NotificationDigest = () => {
  const rowsHtml = `{{range .Organizations}}{{if .Signatures}}${digestSectionHeader('Signatures', 'SignaturesCount')}{{range .Signatures}}${digestRowSnippet(true)}{{end}}${overflowRowSnippet('RemainingSignatures', 'signature', 'signatures')}{{end}}{{if .Approvals}}${digestSectionHeader('Approvals', 'ApprovalsCount', '.Signatures')}{{range .Approvals}}${digestRowSnippet(true)}{{end}}${overflowRowSnippet('RemainingApprovals', 'approval', 'approvals')}{{end}}{{if .Tasks}}${digestSectionHeader('Tasks', 'TasksCount', 'or .Signatures .Approvals')}{{range .Tasks}}${digestRowSnippet(false)}{{end}}${overflowRowSnippet('RemainingTasks', 'task', 'tasks')}{{end}}{{end}}`;

  return (
    <EmailLayout
      subject={'{{.OrganizationName}}: weekly compliance summary'}
      preview={'{{if eq .TotalCount 1}}1 compliance item is{{else}}{{.TotalCount}} compliance items are{{end}} still waiting on you this week at {{.OrganizationName}}.'}
      brandMode="org"
      showSecurityHelp
      showNotificationSettings
    >
      <Text className="pe-ink" style={bodyText}>
        {'{{.OrganizationName}} has {{if eq .TotalCount 1}}1 compliance item{{else}}{{.TotalCount}} compliance items{{end}} still waiting on you this week.'}
      </Text>

      <Section style={buttonContainer}>
        <Button className="pe-btn" style={button} href={'{{.BaseURL}}'}>
          Open compliance portal
        </Button>
      </Section>

      <PeekingListCard rowsHtml={rowsHtml} />

      <SafeSignInHint />
    </EmailLayout>
  );
};

export default NotificationDigest;
