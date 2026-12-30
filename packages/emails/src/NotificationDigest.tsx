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
import { t, tn } from './components/i18n';

export const NotificationDigest = () => {
  return (
    <EmailLayout
      subject={t('notificationDigest.subject', { organization: '.OrganizationName' })}
      preview={tn('notificationDigest.preview', '.TotalCount', { organization: '.OrganizationName' })}
      brandMode="organization"
      contextEyebrow={t('common.employeePortal')}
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
        {tn('notificationDigest.body', '.TotalCount', { organization: '.OrganizationName' })}
      </Text>

      <Section style={buttonContainer}>
        <Button className="pe-btn" style={button} href={'{{.BaseURL}}'}>
          {t('common.openEmployeePortal')}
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
      <DigestGroupHeader label={t('notificationDigest.signatures')} />
      {'{{range .Signatures}}'}
      <ClickableItemRow withType actionLabel={t('items.sign')} />
      {'{{end}}'}
      <OverflowRow fieldName="RemainingSignatures" messageKey="items.moreSignatures" />
      {'{{if or .Approvals .Tasks .DueTasks}}'}
      <DigestGroupSpacer />
      {'{{end}}'}
      {'{{end}}'}

      {'{{if .Approvals}}'}
      <DigestGroupHeader label={t('notificationDigest.approvals')} />
      {'{{range .Approvals}}'}
      <ClickableItemRow withType actionLabel={t('items.review')} />
      {'{{end}}'}
      <OverflowRow fieldName="RemainingApprovals" messageKey="items.moreApprovals" />
      {'{{if or .Tasks .DueTasks}}'}
      <DigestGroupSpacer />
      {'{{end}}'}
      {'{{end}}'}

      {'{{if .Tasks}}'}
      <DigestGroupHeader label={t('notificationDigest.tasks')} />
      {'{{range .Tasks}}'}
      <ClickableItemRow />
      {'{{end}}'}
      <OverflowRow fieldName="RemainingTasks" messageKey="items.moreTasks" />
      {'{{end}}'}

      {'{{if and .Tasks .DueTasks}}'}
      <DigestGroupSpacer />
      {'{{end}}'}
      {'{{if .DueTasks}}'}
      <DigestGroupHeader label={t('notificationDigest.dueTasks')} />
      {'{{range .DueTasks}}'}
      <ClickableItemRow withDueDate />
      {'{{end}}'}
      <OverflowRow fieldName="RemainingDueTasks" messageKey="items.moreDueTasks" />
      {'{{end}}'}
      {'{{end}}'}
    </>
  );
}

export default NotificationDigest;
