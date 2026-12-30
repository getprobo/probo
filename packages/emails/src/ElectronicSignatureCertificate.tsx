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

import { Column, Row, Text } from 'react-email';
import * as React from 'react';
import EmailLayout, { bodyText, endAlign, footerText } from './components/EmailLayout';
import { byDirection, t, tParts } from './components/i18n';

export const ElectronicSignatureCertificate = () => {
  const bodyFromSender = tParts('certificate.bodyFromSender', 'document', {
    sender: '.SenderCompanyName',
  });
  const body = tParts('certificate.body', 'document');

  return (
    <EmailLayout
      subject={'{{.Subject}}'}
      preview={t('certificate.preview', { document: '.DocumentName' })}
      brandMode="organization"
      contextEyebrow={t('certificate.eyebrow')}
    >
      <Text className="pe-ink" style={bodyText}>
        {'{{if and .SenderCompanyName .ShowPoweredBy}}'}
        {bodyFromSender.before}
        <strong style={docNameStrong}>{'{{.DocumentName}}'}</strong>
        {bodyFromSender.after}
        {'{{else}}'}
        {body.before}
        <strong style={docNameStrong}>{'{{.DocumentName}}'}</strong>
        {body.after}
        {'{{end}}'}
      </Text>

      <CertificateFileRow />

      <Text className="pe-muted" style={footerText}>
        {t('certificate.keep')}
      </Text>
    </EmailLayout>
  );
};

function CertificateFileRow() {
  return (
    <Row className="pe-file-box" style={fileBox}>
      <Column className="pe-ink" style={fileNameCell}>
        {'{{.DocumentName}}'}
      </Column>
      <Column width="1" align={endAlign} style={fileBadgeCell}>
        <span className="pe-file-badge" style={fileBadge}>PDF</span>
      </Column>
    </Row>
  );
}

const docNameStrong: React.CSSProperties = {
  fontWeight: '500',
};

const fileBox: React.CSSProperties = {
  width: '100%',
  borderCollapse: 'separate',
  borderSpacing: 0,
  marginTop: '18px',
  border: '1px solid #dad9d6',
  borderRadius: '6px',
};

const fileNameCell: React.CSSProperties = {
  padding: '10px 14px',
  fontSize: '13.5px',
  fontWeight: '500',
  lineHeight: '20px',
  color: '#21201c',
  verticalAlign: 'middle',
  wordBreak: 'break-word',
};

const fileBadgeCell: React.CSSProperties = {
  padding: byDirection('10px 14px 10px 8px', '10px 8px 10px 14px'),
  verticalAlign: 'middle',
  whiteSpace: 'nowrap',
};

const fileBadge: React.CSSProperties = {
  display: 'inline-block',
  padding: '2px 6px',
  borderRadius: '3px',
  backgroundColor: '#f1f0ef',
  color: '#63635e',
  fontSize: '11px',
  fontWeight: '500',
  lineHeight: '15px',
};

export default ElectronicSignatureCertificate;
