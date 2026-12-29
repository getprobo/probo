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
  ClickableItemRow,
  DigestGroupHeader,
  DigestGroupSpacer,
  OverflowRow,
} from './components/ItemList';

export const NotificationDigest = () => {
  return (
    <EmailLayout
      subject={'{{.OrganizationName}}: weekly compliance summary'}
      preview={'{{if eq .TotalCount 1}}1 compliance item is{{else}}{{.TotalCount}} compliance items are{{end}} still waiting on you this week at {{.OrganizationName}}.'}
      brandMode="organization"
      contextEyebrow="Employee Portal"
      showSecurityHelp
      footerAction="notification-settings"
      cardFooter={
        <>
          <DigestSections />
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

function DigestSections() {
  return (
    <>
      {'{{range .Organizations}}'}
      {'{{if .Signatures}}'}
      <DigestGroupHeader label="Signatures" />
      {'{{range .Signatures}}'}
      <ClickableItemRow withType actionLabel="Sign" />
      {'{{end}}'}
      <OverflowRow
        fieldName="RemainingSignatures"
        singular="signature"
        plural="signatures"
      />
      {'{{if or .Approvals .Tasks .DueTasks}}'}
      <DigestGroupSpacer />
      {'{{end}}'}
      {'{{end}}'}

      {'{{if .Approvals}}'}
      <DigestGroupHeader label="Approvals" />
      {'{{range .Approvals}}'}
      <ClickableItemRow withType actionLabel="Review" />
      {'{{end}}'}
      <OverflowRow
        fieldName="RemainingApprovals"
        singular="approval"
        plural="approvals"
      />
      {'{{if or .Tasks .DueTasks}}'}
      <DigestGroupSpacer />
      {'{{end}}'}
      {'{{end}}'}

      {'{{if .Tasks}}'}
      <DigestGroupHeader label="Tasks" />
      {'{{range .Tasks}}'}
      <ClickableItemRow actionLabel="Open" />
      {'{{end}}'}
      <OverflowRow
        fieldName="RemainingTasks"
        singular="task"
        plural="tasks"
      />
      {'{{end}}'}

      {'{{if and .Tasks .DueTasks}}'}
      <DigestGroupSpacer />
      {'{{end}}'}
      {'{{if .DueTasks}}'}
      <DigestGroupHeader label="Tasks due this week" />
      {'{{range .DueTasks}}'}
      <ClickableItemRow withDueDate actionLabel="Open" />
      {'{{end}}'}
      <OverflowRow
        fieldName="RemainingDueTasks"
        singular="task due this week"
        plural="tasks due this week"
      />
      {'{{end}}'}
      {'{{end}}'}
    </>
  );
}

export default NotificationDigest;
