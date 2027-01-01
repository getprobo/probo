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

export const TaskDue = () => {
  return (
    <EmailLayout
      subject={t('taskDue.subject', { organization: '.OrganizationName' })}
      preview={tn('taskDue.preview', '.TotalCount', { organization: '.OrganizationName' })}
      brandMode="organization"
      contextEyebrow={t('common.employeePortal')}
      showSecurityHelp
      footerAction="notification-settings"
      cardFooter={
        <>
          {'{{if .DueSoonTasks}}'}
          {'{{if .OverdueTasks}}'}
          <DigestGroupHeader label={t('taskDue.dueSoon')} />
          {'{{end}}'}
          {'{{range .DueSoonTasks}}'}
          <ClickableItemRow withDueDate />
          {'{{end}}'}
          <OverflowRow fieldName="RemainingDueSoonTasks" messageKey="items.moreTasks" />
          {'{{end}}'}

          {'{{if and .DueSoonTasks .OverdueTasks}}'}
          <DigestGroupSpacer />
          {'{{end}}'}
          {'{{if .OverdueTasks}}'}
          {'{{if .DueSoonTasks}}'}
          <DigestGroupHeader label={t('taskDue.overdue')} />
          {'{{end}}'}
          {'{{range .OverdueTasks}}'}
          <ClickableItemRow withDueDate />
          {'{{end}}'}
          <OverflowRow fieldName="RemainingOverdueTasks" messageKey="items.moreTasks" />
          {'{{end}}'}
          <SafeSignInHint />
        </>
      }
    >
      <Text className="pe-ink" style={bodyText}>
        {`{{if and .DueSoonTasks .OverdueTasks}}${tn('taskDue.bodyMixed', '.TotalCount', { organization: '.OrganizationName' })}{{else if .DueSoonTasks}}${tn('taskDue.bodyDueSoon', '.TotalCount', { organization: '.OrganizationName' })}{{else}}${tn('taskDue.bodyOverdue', '.TotalCount', { organization: '.OrganizationName' })}{{end}}`}
      </Text>

      <Section style={buttonContainer}>
        <Button className="pe-btn" style={button} href={'{{.TasksUrl}}'}>
          {tn('taskDue.action', '.TotalCount')}
        </Button>
      </Section>
    </EmailLayout>
  );
};

export default TaskDue;
