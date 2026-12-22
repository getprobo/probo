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
import EmailLayout, { bodyText, button, buttonContainer, footerText } from './components/EmailLayout';
import { NotificationSettingsLink } from './components/NotificationSettingsLink';

const headingStyle = "font-size:14px;line-height:20px;color:#141e12;font-weight:600;margin:16px 0 4px;";
const listStyle = "font-size:14px;line-height:20px;color:#141e12;padding-left:20px;margin:4px 0 12px;";
const bodyStyle = "font-size:14px;line-height:20px;color:#141e12;margin:16px 0;";

const taskDueBodyTemplate = `{{if and .DueSoonTasks .OverdueTasks}}<p style="${bodyStyle}">These open tasks assigned to you at <strong>{{.OrganizationName}}</strong> need your attention:</p><p style="${headingStyle}">Due soon</p><ul style="${listStyle}">{{range .DueSoonTasks}}<li><a href="{{.URL}}">{{.Title}}</a>{{with .DueDate}} (due {{.}}){{end}}</li>{{end}}</ul><p style="${headingStyle}">Overdue</p><ul style="${listStyle}">{{range .OverdueTasks}}<li><a href="{{.URL}}">{{.Title}}</a>{{with .DueDate}} (due {{.}}){{end}}</li>{{end}}</ul>{{else if .DueSoonTasks}}<p style="${bodyStyle}">These open tasks assigned to you at <strong>{{.OrganizationName}}</strong> will soon reach their due date:</p><ul style="${listStyle}">{{range .DueSoonTasks}}<li><a href="{{.URL}}">{{.Title}}</a>{{with .DueDate}} (due {{.}}){{end}}</li>{{end}}</ul>{{else if .OverdueTasks}}<p style="${bodyStyle}">These open tasks assigned to you at <strong>{{.OrganizationName}}</strong> have reached their due date:</p><ul style="${listStyle}">{{range .OverdueTasks}}<li><a href="{{.URL}}">{{.Title}}</a>{{with .DueDate}} (due {{.}}){{end}}</li>{{end}}</ul>{{end}}`;

export const TaskDue = () => {
  return (
    <EmailLayout subject={'Action Required – Tasks due at {{.OrganizationName}}'}>
      <div dangerouslySetInnerHTML={{ __html: taskDueBodyTemplate }} />

      <Text style={bodyText}>
        Open your tasks to review them:
      </Text>

      <Section style={buttonContainer}>
        <Button style={button} href={'{{.TasksUrl}}'}>
          View tasks
        </Button>
      </Section>

      <NotificationSettingsLink />
      <Text style={footerText}>
        Best regards,
      </Text>
    </EmailLayout>
  );
};

export default TaskDue;
