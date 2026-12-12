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
  bodyText,
  button,
  buttonContainer,
} from './components/EmailLayout';

export const MailingListUpdates = () => {
  return (
    <EmailLayout
      subject={'{{.OrganizationName}} – {{.NewsTitle}}'}
      preview={'{{.OrganizationName}} published a new compliance update: {{.NewsTitle}}.'}
      brandMode="org"
      contextEyebrow="Compliance Page"
      unsubscribeUrl={'{{.UnsubscribeURL}}'}
      flushSections={
        <Section className="pe-row-border pe-shelf" style={newsBand}>
          <Text className="pe-ink" style={newsTitle}>
            {'{{.NewsTitle}}'}
          </Text>
          <Text className="pe-muted" style={newsBody}>
            {'{{.NewsBody}}'}
          </Text>
        </Section>
      }
    >
      <Text className="pe-ink" style={bodyText}>
        {'{{.OrganizationName}} published a new compliance update.'}
      </Text>

      <Section style={buttonContainer}>
        <Button className="pe-btn" style={button} href={'{{.CompliancePageURL}}'}>
          View compliance page
        </Button>
      </Section>
    </EmailLayout>
  );
};

const newsBand: React.CSSProperties = {
  padding: '20px 32px',
  borderTop: '1px solid #efeee9',
};

const newsTitle: React.CSSProperties = {
  margin: '0 0 6px 0',
  fontSize: '15px',
  fontWeight: '500',
  lineHeight: '21px',
  color: '#21201c',
};

const newsBody: React.CSSProperties = {
  margin: '0',
  fontSize: '14px',
  lineHeight: '21px',
  color: '#63635e',
};

export default MailingListUpdates;
