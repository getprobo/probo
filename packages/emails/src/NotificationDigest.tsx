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
import {
  FlushListSection,
  clickableRowSnippet,
  digestGroupHeaderSnippet,
  digestGroupSpacerSnippet,
  overflowRowSnippet,
} from './components/ItemCard';

export const NotificationDigest = () => {
  const spacer = digestGroupSpacerSnippet();
  const rowsHtml = `{{range .Organizations}}{{if .Signatures}}${digestGroupHeaderSnippet('Signatures')}{{range .Signatures}}${clickableRowSnippet(true, 'Sign')}{{end}}${overflowRowSnippet('RemainingSignatures', 'signature', 'signatures')}{{if or .Approvals .Tasks}}${spacer}{{end}}{{end}}{{if .Approvals}}${digestGroupHeaderSnippet('Approvals')}{{range .Approvals}}${clickableRowSnippet(true, 'Review')}{{end}}${overflowRowSnippet('RemainingApprovals', 'approval', 'approvals')}{{if .Tasks}}${spacer}{{end}}{{end}}{{if .Tasks}}${digestGroupHeaderSnippet('Tasks')}{{range .Tasks}}${clickableRowSnippet(false, 'Open')}{{end}}${overflowRowSnippet('RemainingTasks', 'task', 'tasks')}{{end}}{{end}}`;

  return (
    <EmailLayout
      subject={'{{.OrganizationName}}: weekly compliance summary'}
      preview={'{{if eq .TotalCount 1}}1 compliance item is{{else}}{{.TotalCount}} compliance items are{{end}} still waiting on you this week at {{.OrganizationName}}.'}
      brandMode="org"
      contextEyebrow="Employee Portal"
      showSecurityHelp
      showNotificationSettings
      flushSections={
        <>
          <FlushListSection rowsHtml={rowsHtml} />
          <SafeSignInHint />
        </>
      }
    >
      <Text className="pe-ink" style={bodyText}>
        {'{{.OrganizationName}} has {{if eq .TotalCount 1}}1 compliance item{{else}}{{.TotalCount}} compliance items{{end}} still waiting on you this week.'}
      </Text>

      <Section style={buttonContainer}>
        <Button className="pe-btn" style={button} href={'{{.BaseURL}}'}>
          Open employee portal
        </Button>
      </Section>
    </EmailLayout>
  );
};

export default NotificationDigest;
