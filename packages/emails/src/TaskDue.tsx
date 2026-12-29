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

export const TaskDue = () => {
  return (
    <EmailLayout
      subject={'{{.OrganizationName}}: compliance tasks due'}
      preview={'{{if eq .TotalCount 1}}1 open task needs{{else}}{{.TotalCount}} open tasks need{{end}} your attention at {{.OrganizationName}}.'}
      brandMode="organization"
      contextEyebrow="Employee Portal"
      showSecurityHelp
      footerAction="notification-settings"
      cardFooter={
        <>
          {'{{if .DueSoonTasks}}'}
          {'{{if .OverdueTasks}}'}
          <DigestGroupHeader label="Due soon" />
          {'{{end}}'}
          {'{{range .DueSoonTasks}}'}
          <ClickableItemRow withDueDate actionLabel="Open" />
          {'{{end}}'}
          <OverflowRow
            fieldName="RemainingDueSoonTasks"
            singular="task"
            plural="tasks"
          />
          {'{{end}}'}

          {'{{if and .DueSoonTasks .OverdueTasks}}'}
          <DigestGroupSpacer />
          {'{{end}}'}
          {'{{if .OverdueTasks}}'}
          {'{{if .DueSoonTasks}}'}
          <DigestGroupHeader label="Overdue" />
          {'{{end}}'}
          {'{{range .OverdueTasks}}'}
          <ClickableItemRow withDueDate actionLabel="Open" />
          {'{{end}}'}
          <OverflowRow
            fieldName="RemainingOverdueTasks"
            singular="task"
            plural="tasks"
          />
          {'{{end}}'}
          <SafeSignInHint />
        </>
      }
    >
      <Text className="pe-ink" style={bodyText}>
        {'{{if eq .TotalCount 1}}1 open compliance task{{else}}{{.TotalCount}} open compliance tasks{{end}} assigned to you at {{.OrganizationName}} {{if and .DueSoonTasks .OverdueTasks}}need your attention.{{else if .DueSoonTasks}}will soon reach {{if eq .TotalCount 1}}its{{else}}their{{end}} due date.{{else}}{{if eq .TotalCount 1}}has reached its{{else}}have reached their{{end}} due date.{{end}}'}
      </Text>

      <Section style={buttonContainer}>
        <Button className="pe-btn" style={button} href={'{{.TasksUrl}}'}>
          {'{{if eq .TotalCount 1}}Open task{{else}}Open tasks{{end}}'}
        </Button>
      </Section>
    </EmailLayout>
  );
};

export default TaskDue;
