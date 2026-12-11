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
      unsubscribeUrl={'{{.UnsubscribeURL}}'}
    >
      <Text className="pe-ink" style={bodyText}>
        {'{{.OrganizationName}} published a new compliance update.'}
      </Text>

      <Section className="pe-news-card" style={newsCard}>
        <Text className="pe-ink" style={newsTitle}>
          {'{{.NewsTitle}}'}
        </Text>
        <Text className="pe-ink-2" style={newsBody}>
          {'{{.NewsBody}}'}
        </Text>
      </Section>

      <Section style={buttonContainer}>
        <Button className="pe-btn" style={button} href={'{{.CompliancePageURL}}'}>
          View compliance page
        </Button>
      </Section>
    </EmailLayout>
  );
};

const newsCard: React.CSSProperties = {
  margin: '0 0 18px 0',
  padding: '14px 16px',
  border: '1px solid #ecefec',
  borderRadius: '8px',
  backgroundColor: '#fafbf9',
};

const newsTitle: React.CSSProperties = {
  margin: '0 0 6px 0',
  fontSize: '15px',
  fontWeight: '600',
  lineHeight: '21px',
  color: '#141e12',
};

const newsBody: React.CSSProperties = {
  margin: '0',
  fontSize: '14px',
  lineHeight: '21px',
  color: '#4a5149',
};

export default MailingListUpdates;
