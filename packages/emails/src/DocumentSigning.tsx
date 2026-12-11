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

export const DocumentSigning = () => {
  const rowsHtml = `{{range .Documents}}${clickableRowSnippet(true, 'Sign')}{{end}}${overflowRowSnippet('RemainingCount', 'document', 'documents')}`;

  return (
    <EmailLayout
      subject={'{{.OrganizationName}}: compliance documents to review and sign'}
      preview={'{{if eq .TotalCount 1}}1 {{.OrganizationName}} compliance document is{{else}}{{.TotalCount}} {{.OrganizationName}} compliance documents are{{end}} ready for your review and signature.'}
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
        {'{{.OrganizationName}} shared {{if eq .TotalCount 1}}1 compliance document{{else}}{{.TotalCount}} compliance documents{{end}} for your review and signature.'}
      </Text>

      <Section style={buttonContainer}>
        <Button className="pe-btn" style={button} href={'{{.SigningUrl}}'}>
          {'{{if eq .TotalCount 1}}Review document{{else}}Review {{.TotalCount}} documents{{end}}'}
        </Button>
      </Section>
    </EmailLayout>
  );
};

export default DocumentSigning;
