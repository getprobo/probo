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

import {
  Body,
  Container,
  Head,
  Html,
  Section,
  Text,
} from 'react-email';
import * as React from 'react';
import { Logo } from './Logo';

interface EmailLayoutProps {
  subject: string;
  preview?: string;
  brandMode?: 'org' | 'probo';
  contextEyebrow?: string;
  showSecurityHelp?: boolean;
  showNotificationSettings?: boolean;
  unsubscribeUrl?: string;
  /** Flush full-bleed bands rendered directly inside the single flat card below the hero zone. */
  flushSections?: React.ReactNode;
  children: React.ReactNode;
}

const emailStylesCss = `
  :root {
    color-scheme: light dark;
    supported-color-schemes: light dark;
  }
  @media (max-width: 480px) {
    .pe-hero > tbody > tr > td {
      padding: 24px 20px 22px 20px !important;
    }
    .pe-shelf > tbody > tr > td {
      padding-left: 20px !important;
      padding-right: 20px !important;
    }
    .pe-row-pad {
      padding-left: 20px !important;
      padding-right: 20px !important;
    }
    .pe-eyebrow-cell {
      display: none !important;
    }
    .pe-card-short {
      height: 220px !important;
    }
  }
  @media (prefers-color-scheme: dark) {
    .pe-body,
    .pe-body > table > tbody > tr > td {
      background-color: #191918 !important;
      color: #eeeeec !important;
    }
    .pe-card {
      background-color: #111110 !important;
      border-color: #2c2b29 !important;
    }
    .pe-ink {
      color: #eeeeec !important;
    }
    .pe-muted {
      color: #b5b3ad !important;
    }
    .pe-powered-logo {
      filter: invert(1);
    }
    .pe-btn {
      background-color: #978365 !important;
      color: #111110 !important;
    }
    .pe-row-action {
      background-color: #222221 !important;
      color: #eeeeec !important;
    }
    .pe-row-border {
      border-top-color: #232321 !important;
    }
    .pe-code {
      background-color: #24231f !important;
      color: #cbb99f !important;
    }
    .pe-file-box {
      border-color: #3b3a37 !important;
    }
    .pe-file-badge {
      background-color: #222221 !important;
      color: #b5b3ad !important;
    }
    .pe-logo-badge {
      background-color: #fdfdfc !important;
      padding: 4px 8px !important;
      border-radius: 4px !important;
    }
  }
`;

export const EmailLayout = ({
  subject,
  preview,
  brandMode = 'org',
  contextEyebrow,
  showSecurityHelp = false,
  showNotificationSettings = false,
  unsubscribeUrl,
  flushSections,
  children,
}: EmailLayoutProps) => {
  return (
    <Html lang="en">
      <Head>
        <meta httpEquiv="X-UA-Compatible" content="IE=edge" />
        <meta name="color-scheme" content="light dark" />
        <meta name="supported-color-schemes" content="light dark" />
        <title>{subject}</title>
        <style>{emailStylesCss}</style>
      </Head>
      <Body className="pe-body" style={main}>
        {preview && (
          <div
            style={{
              display: 'none',
              overflow: 'hidden',
              lineHeight: '1px',
              opacity: 0,
              maxHeight: 0,
              maxWidth: 0,
            }}
          >
            {preview}
            {'\u00a0\u200c\u200b\u200d\ufeff'.repeat(16)}
          </div>
        )}

        <Container style={outerFrame}>
          {/* Unboxed Brand Header above Card — mirrors Employee Portal TopBar */}
          <table
            role="presentation"
            cellPadding={0}
            cellSpacing={0}
            width="100%"
            style={topBarTable}
          >
            <tbody>
              <tr>
                <td style={{ padding: '0 4px 16px 4px', verticalAlign: 'middle' }}>
                  <Logo brandMode={brandMode} />
                </td>
                {brandMode === 'org' && contextEyebrow && (
                  <td
                    align="right"
                    className="pe-eyebrow-cell pe-muted"
                    style={topBarEyebrowCell}
                  >
                    {contextEyebrow}
                  </td>
                )}
              </tr>
            </tbody>
          </table>

          {/* Single Flat Probo v2 Card (rounded-5 = 12px, border-sand-a3, zero shadow) */}
          <table
            role="presentation"
            cellPadding={0}
            cellSpacing={0}
            width="100%"
            className={flushSections ? 'pe-card' : 'pe-card pe-card-short'}
            style={flushSections ? cardContainer : shortCardContainer}
          >
            <tbody>
              <tr>
                <td valign="top" style={{ padding: 0, verticalAlign: 'top' }}>
                  <Section className="pe-hero" style={heroSection}>
                    <Text className="pe-muted" style={greetingText}>
                      {'{{if .RecipientFullName}}Hi {{.RecipientFullName}},{{else}}Hi,{{end}}'}
                    </Text>

                    {children}
                  </Section>

                  {flushSections}
                </td>
              </tr>
            </tbody>
          </table>

          {/* Unboxed Quiet Footer directly on --sand-2 Canvas */}
          <Section style={footerSection}>
            {brandMode === 'probo' ? (
              <Text className="pe-muted" style={footerLineLast}>
                {'{{.SenderCompanyHeadquarterAddress}}'}
              </Text>
            ) : (
              <>
                {showSecurityHelp && (
                  <Text className="pe-muted" style={footerLine}>
                    Questions or unexpected email? Check with your internal security or IT team.
                  </Text>
                )}

                <div
                  dangerouslySetInnerHTML={{
                    __html: `{{if .SenderCompanyHeadquarterAddress}}<p class="pe-muted" style="margin:0 0 6px 0;color:#63635e;font-size:12px;line-height:18px;">{{.SenderCompanyHeadquarterAddress}}</p>{{end}}`,
                  }}
                />

                <div
                  dangerouslySetInnerHTML={{
                    __html: `${showNotificationSettings || unsubscribeUrl ? '' : '{{if ne .SenderCompanyName "Probo"}}'}<table role="presentation" cellpadding="0" cellspacing="0" width="100%" style="width:100%;border-collapse:collapse;margin-top:${showSecurityHelp ? '10px' : '4px'};"><tbody><tr><td class="pe-muted" style="padding:0;color:#63635e;font-size:12px;line-height:18px;vertical-align:middle;">{{if ne .SenderCompanyName "Probo"}}<span style="vertical-align:middle;">Sent via </span><a href="https://www.probo.com" class="pe-muted" style="display:inline-block;vertical-align:middle;color:#63635e;text-decoration:none;"><img src="{{.PoweredByLogoURL}}" alt="Probo" height="13" class="pe-muted pe-powered-logo" style="vertical-align:middle;height:13px;width:auto;display:inline-block;border:0;font-size:12px;font-weight:500;color:#63635e;" /></a>{{end}}</td>${showNotificationSettings ? `<td align="right" style="padding:0;color:#63635e;font-size:12px;line-height:18px;vertical-align:middle;text-align:right;white-space:nowrap;"><a href="{{.NotificationSettingsUrl}}" class="pe-muted" style="color:#63635e;text-decoration:underline;text-underline-offset:2px;">Notification settings</a></td>` : unsubscribeUrl ? `<td align="right" style="padding:0;color:#63635e;font-size:12px;line-height:18px;vertical-align:middle;text-align:right;white-space:nowrap;"><a href="${unsubscribeUrl}" class="pe-muted" style="color:#63635e;text-decoration:underline;text-underline-offset:2px;">Unsubscribe</a></td>` : ''}</tr></tbody></table>${showNotificationSettings || unsubscribeUrl ? '' : '{{end}}'}`,
                  }}
                />
              </>
            )}
          </Section>
        </Container>
      </Body>
    </Html>
  );
};

export default EmailLayout;

/**
 * Flush bottom safe sign-in shelf inside the single flat card, using Probo v2's
 * inline Code styling (--gold-3 #f2f0e7 bg, --gold-11 #71624b monospace text).
 */
export function SafeSignInHint() {
  return (
    <Section className="pe-row-border pe-shelf" style={signInShelf}>
      <Text className="pe-muted" style={signInHintText}>
        Prefer not to click links in emails? Go directly to{' '}
        <span className="pe-code" style={inlineCode}>
          {'{{.DisplayBaseURL}}'}
        </span>{' '}
        and sign in with your {'{{.OrganizationName}}'} email.
      </Text>
    </Section>
  );
}

const main: React.CSSProperties = {
  margin: '0',
  padding: '28px 16px 32px 16px',
  fontFamily:
    "'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif",
  backgroundColor: '#f9f9f8',
  color: '#21201c',
  WebkitTextSizeAdjust: '100%',
};

const outerFrame: React.CSSProperties = {
  maxWidth: '600px',
  width: '100%',
  margin: '0 auto',
};

const topBarTable: React.CSSProperties = {
  width: '100%',
  borderCollapse: 'collapse',
};

const topBarEyebrowCell: React.CSSProperties = {
  padding: '0 4px 16px 12px',
  verticalAlign: 'middle',
  textAlign: 'right',
  fontSize: '12px',
  lineHeight: '16px',
  color: '#63635e',
  whiteSpace: 'nowrap',
};

const cardContainer: React.CSSProperties = {
  width: '100%',
  backgroundColor: '#fdfdfc',
  border: '1px solid #e9e8e3',
  borderRadius: '12px',
  borderCollapse: 'separate',
  borderSpacing: 0,
  overflow: 'hidden',
};

const shortCardContainer: React.CSSProperties = {
  ...cardContainer,
  height: '272px',
};

const heroSection: React.CSSProperties = {
  padding: '32px 32px 26px 32px',
};

const greetingText: React.CSSProperties = {
  margin: '0 0 10px 0',
  color: '#63635e',
  fontSize: '14px',
  fontWeight: '400',
  lineHeight: '20px',
};

export const bodyText: React.CSSProperties = {
  margin: '0',
  color: '#21201c',
  fontSize: '16px',
  fontWeight: '400',
  lineHeight: '24px',
};

export const buttonContainer: React.CSSProperties = {
  padding: '20px 0 0 0',
};

export const button: React.CSSProperties = {
  display: 'inline-block',
  padding: '9px 16px',
  backgroundColor: '#71624b',
  color: '#ffffff',
  textDecoration: 'none',
  borderRadius: '6px',
  fontWeight: '500',
  fontSize: '14px',
  lineHeight: '20px',
};

export const footerText: React.CSSProperties = {
  margin: '16px 0 0 0',
  color: '#63635e',
  fontSize: '12.5px',
  lineHeight: '19px',
};

const signInShelf: React.CSSProperties = {
  padding: '16px 32px',
  borderTop: '1px solid #efeee9',
};

const signInHintText: React.CSSProperties = {
  margin: '0',
  color: '#63635e',
  fontSize: '12px',
  lineHeight: '19px',
};

const inlineCode: React.CSSProperties = {
  display: 'inline',
  padding: '1.5px 5px',
  borderRadius: '3px',
  backgroundColor: '#f2f0e7',
  color: '#71624b',
  fontFamily: "'Menlo', 'Consolas', 'Liberation Mono', 'Monaco', monospace",
  fontSize: '11.5px',
  lineHeight: '16px',
  overflowWrap: 'anywhere',
};

const footerSection: React.CSSProperties = {
  padding: '18px 4px 0 4px',
};

const footerLine: React.CSSProperties = {
  margin: '0 0 6px 0',
  color: '#63635e',
  fontSize: '12px',
  lineHeight: '18px',
};

const footerLineLast: React.CSSProperties = {
  margin: '0',
  color: '#63635e',
  fontSize: '12px',
  lineHeight: '18px',
};
