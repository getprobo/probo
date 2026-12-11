// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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
  overflowRowSnippet,
} from './components/ItemCard';

export const DocumentApproval = () => {
  const rowsHtml = `{{range .Documents}}${clickableRowSnippet(true, 'Review')}{{end}}${overflowRowSnippet('RemainingCount', 'document', 'documents')}`;

  return (
    <EmailLayout
      subject={'{{.OrganizationName}}: compliance documents awaiting your approval'}
      preview={'Review and approve {{.OrganizationName}} compliance documents before publication.'}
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
        {'{{.OrganizationName}} requested your approval on {{if eq .TotalCount 1}}1 updated document{{else}}{{.TotalCount}} updated documents{{end}} before publication.'}
      </Text>

      <Section style={buttonContainer}>
        <Button className="pe-btn" style={button} href={'{{.ApprovalUrl}}'}>
          {'{{if eq .TotalCount 1}}Review document{{else}}Review approval queue{{end}}'}
        </Button>
      </Section>
    </EmailLayout>
  );
};

export default DocumentApproval;
