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
  Link,
  Section,
  Text,
} from 'react-email';
import * as React from 'react';
import { Logo } from './Logo';
import { ProboLogo } from './ProboLogo';

interface EmailLayoutProps {
  subject: string;
  preview?: string;
  brandMode?: 'org' | 'probo';
  showSecurityHelp?: boolean;
  showNotificationSettings?: boolean;
  unsubscribeUrl?: string;
  children: React.ReactNode;
}

const darkModeCss = `
  :root {
    color-scheme: light dark;
    supported-color-schemes: light dark;
  }
  @media (prefers-color-scheme: dark) {
    .pe-body {
      background-color: #121412 !important;
      color: #f2f4f1 !important;
    }
    .pe-card {
      background-color: #1a1d1a !important;
      border-color: #2c322c !important;
    }
    .pe-ink {
      color: #f2f4f1 !important;
    }
    .pe-ink-2 {
      color: #c7cdc6 !important;
    }
    .pe-muted {
      color: #9aa399 !important;
    }
    .pe-btn {
      background-color: #eef1ec !important;
      color: #101e1c !important;
    }
    .pe-tray {
      background-color: #222622 !important;
      border-color: #2c322c !important;
    }
    .pe-list-inner {
      background-color: #1a1d1a !important;
      border-bottom-color: #343b34 !important;
    }
    .pe-row-border {
      border-top-color: #2c322c !important;
    }
    .pe-section-row {
      background-color: #202420 !important;
      color: #9aa399 !important;
    }
    .pe-footer {
      border-top-color: #2c322c !important;
      background-color: #1a1d1a !important;
    }
    .pe-logo-badge {
      background-color: #ffffff !important;
      padding: 5px 9px !important;
      border-radius: 6px !important;
    }
    .pe-news-card {
      background-color: #202420 !important;
      border-color: #2c322c !important;
    }
  }
`;

export const EmailLayout = ({
  subject,
  preview,
  brandMode = 'org',
  showSecurityHelp = false,
  showNotificationSettings = false,
  unsubscribeUrl,
  children,
}: EmailLayoutProps) => {
  return (
    <Html lang="en">
      <Head>
        <meta httpEquiv="X-UA-Compatible" content="IE=edge" />
        <meta name="color-scheme" content="light dark" />
        <meta name="supported-color-schemes" content="light dark" />
        <title>{subject}</title>
        <style>{darkModeCss}</style>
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
        <Container className="pe-card" style={container}>
          <Section style={content}>
            <Section style={logoSection}>
              <Logo brandMode={brandMode} />
            </Section>

            <Text className="pe-ink" style={greetingText}>
              {'{{if .RecipientFullName}}Hi {{.RecipientFullName}},{{else}}Hi,{{end}}'}
            </Text>

            {children}
          </Section>

          <Section className="pe-footer" style={footerSection}>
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
                    __html: `{{if .SenderCompanyHeadquarterAddress}}<p class="pe-muted" style="margin:0 0 8px 0;color:#6b716a;font-size:12px;line-height:18px;">{{.SenderCompanyHeadquarterAddress}}</p>{{end}}`,
                  }}
                />

                <table
                  role="presentation"
                  cellPadding={0}
                  cellSpacing={0}
                  width="100%"
                  style={{
                    width: '100%',
                    borderCollapse: 'collapse',
                    marginTop: showSecurityHelp ? '10px' : '4px',
                  }}
                >
                  <tbody>
                    <tr>
                      <td
                        style={{
                          padding: 0,
                          color: '#6b716a',
                          fontSize: '12px',
                          lineHeight: '18px',
                          verticalAlign: 'middle',
                        }}
                        className="pe-muted"
                      >
                        <span style={{ verticalAlign: 'middle' }}>Sent via </span>
                        <Link
                          href="https://www.probo.com"
                          style={{
                            display: 'inline-block',
                            verticalAlign: 'middle',
                            textDecoration: 'none',
                          }}
                        >
                          <ProboLogo />
                        </Link>
                      </td>
                      {(showNotificationSettings || unsubscribeUrl) && (
                        <td
                          align="right"
                          style={{
                            padding: 0,
                            color: '#6b716a',
                            fontSize: '12px',
                            lineHeight: '18px',
                            verticalAlign: 'middle',
                            textAlign: 'right',
                            whiteSpace: 'nowrap',
                          }}
                        >
                          {showNotificationSettings ? (
                            <Link
                              href={'{{.NotificationSettingsUrl}}'}
                              className="pe-muted"
                              style={footerLink}
                            >
                              Notification settings
                            </Link>
                          ) : unsubscribeUrl ? (
                            <Link
                              href={unsubscribeUrl}
                              className="pe-muted"
                              style={footerLink}
                            >
                              Unsubscribe
                            </Link>
                          ) : null}
                        </td>
                      )}
                    </tr>
                  </tbody>
                </table>
              </>
            )}
          </Section>
        </Container>
      </Body>
    </Html>
  );
};

export default EmailLayout;

export function SafeSignInHint() {
  return (
    <Text className="pe-muted" style={signInHintText}>
      Prefer not to click links in emails? Go directly to{' '}
      <strong className="pe-ink-2" style={{ color: '#4a5149', fontWeight: 500 }}>
        {'{{.DisplayBaseURL}}'}
      </strong>{' '}
      and sign in with your {'{{.OrganizationName}}'} email.
    </Text>
  );
}

const main: React.CSSProperties = {
  margin: '0',
  padding: '28px 16px 32px 16px',
  fontFamily:
    "-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif",
  backgroundColor: '#fffffb',
  WebkitTextSizeAdjust: '100%',
};

const container: React.CSSProperties = {
  maxWidth: '600px',
  width: '100%',
  backgroundColor: '#ffffff',
  border: '1px solid #ecefec',
  borderRadius: '8px',
  boxShadow: '0 2px 4px rgba(0, 0, 0, 0.04)',
  margin: '0 auto',
};

const content: React.CSSProperties = {
  padding: '36px 40px 28px 40px',
};

const logoSection: React.CSSProperties = {
  marginBottom: '28px',
};

const greetingText: React.CSSProperties = {
  margin: '0 0 16px 0',
  color: '#141e12',
  fontSize: '15px',
  lineHeight: '23px',
};

export const bodyText: React.CSSProperties = {
  margin: '0 0 16px 0',
  color: '#141e12',
  fontSize: '15px',
  lineHeight: '23px',
};

export const buttonContainer: React.CSSProperties = {
  padding: '2px 0 4px 0',
};

export const button: React.CSSProperties = {
  display: 'inline-block',
  padding: '12px 22px',
  backgroundColor: '#101e1c',
  color: '#ffffff',
  textDecoration: 'none',
  borderRadius: '8px',
  fontWeight: '600',
  fontSize: '14.5px',
  lineHeight: '20px',
};

export const footerText: React.CSSProperties = {
  margin: '14px 0 0 0',
  color: '#6b716a',
  fontSize: '13px',
  lineHeight: '20px',
};

const signInHintText: React.CSSProperties = {
  margin: '16px 0 0 0',
  color: '#6b716a',
  fontSize: '12.5px',
  lineHeight: '19px',
};

const footerSection: React.CSSProperties = {
  padding: '24px 40px 28px 40px',
  borderTop: '1px solid #ecefec',
  backgroundColor: '#ffffff',
  borderRadius: '0 0 8px 8px',
};

const footerLine: React.CSSProperties = {
  margin: '0 0 8px 0',
  color: '#6b716a',
  fontSize: '12px',
  lineHeight: '18px',
};

const footerLineLast: React.CSSProperties = {
  margin: '0',
  color: '#6b716a',
  fontSize: '12px',
  lineHeight: '18px',
};

const footerLink: React.CSSProperties = {
  color: '#6b716a',
  textDecoration: 'underline',
};
