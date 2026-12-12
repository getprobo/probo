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

import { Text } from 'react-email';
import * as React from 'react';
import EmailLayout, { footerText } from './components/EmailLayout';

export const ElectronicSignatureCertificate = () => {
  const fileRowHtml = `
<table role="presentation" cellpadding="0" cellspacing="0" width="100%" class="pe-file-box" style="width:100%;border-collapse:separate;border-spacing:0;margin-top:18px;border:1px solid #dad9d6;border-radius:8px;">
  <tbody>
    <tr>
      <td class="pe-ink" style="padding:10px 14px;font-size:13.5px;font-weight:500;line-height:20px;color:#21201c;vertical-align:middle;">
        {{.DocumentName}}
      </td>
      <td width="1" align="right" style="padding:10px 14px 10px 8px;vertical-align:middle;white-space:nowrap;">
        <span class="pe-file-badge" style="display:inline-block;padding:2px 6px;border-radius:3px;background-color:#f1f0ef;color:#63635e;font-size:11px;font-weight:500;line-height:15px;">PDF</span>
      </td>
    </tr>
  </tbody>
</table>
`.trim();

  return (
    <EmailLayout
      subject={'{{.Subject}}'}
      preview={'Certificate of Completion for {{.DocumentName}} is attached as a PDF.'}
      brandMode="org"
      contextEyebrow="Signature Certificate"
    >
      <div
        dangerouslySetInnerHTML={{
          __html: `<p class="pe-ink" style="margin:0;color:#21201c;font-size:16px;font-weight:400;line-height:24px;">{{if and .SenderCompanyName (ne .SenderCompanyName "Probo")}}{{.SenderCompanyName}} attached your Certificate of Completion for <strong style="font-weight:500;">{{.DocumentName}}</strong> as a PDF document.{{else}}Your Certificate of Completion for <strong style="font-weight:500;">{{.DocumentName}}</strong> is attached as a PDF document.{{end}}</p>`,
        }}
      />

      <div dangerouslySetInnerHTML={{ __html: fileRowHtml }} />

      <Text className="pe-muted" style={footerText}>
        The certificate contains the complete signing record, including the integrity seal,
        timestamp, and full audit trail.
      </Text>
    </EmailLayout>
  );
};

export default ElectronicSignatureCertificate;
