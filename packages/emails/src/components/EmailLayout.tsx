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
  Column,
  Container,
  Head,
  Html,
  Img,
  Link,
  Preview,
  Row,
  Section,
  Text,
} from 'react-email';
import * as React from 'react';
import { Logo } from './Logo';
import { byDirection, t, tParts } from './i18n';
import { responsiveStyles } from './responsiveStyles';

interface EmailLayoutProps {
  subject: string;
  preview: string;
  brandMode?: 'organization' | 'probo';
  contextEyebrow?: string;
  showSecurityHelp?: boolean;
  footerAction?: 'notification-settings' | 'unsubscribe';
  cardFooter?: React.ReactNode;
  children: React.ReactNode;
}

const footerActions = {
  'notification-settings': {
    href: '{{.NotificationSettingsUrl}}',
    label: t('common.notificationSettings'),
  },
  unsubscribe: {
    href: '{{.UnsubscribeURL}}',
    label: t('common.unsubscribe'),
  },
} as const;

export const EmailLayout = ({
  subject,
  preview,
  brandMode = 'organization',
  contextEyebrow,
  showSecurityHelp = false,
  footerAction,
  cardFooter,
  children,
}: EmailLayoutProps) => {
  const footerLink = footerAction ? footerActions[footerAction] : undefined;

  return (
    <Html lang="{{$.Locale}}" dir="{{$.Direction}}">
      <Head>
        <meta httpEquiv="X-UA-Compatible" content="IE=edge" />
        <meta name="color-scheme" content="light dark" />
        <meta name="supported-color-schemes" content="light dark" />
        <title>{subject}</title>
        <style>{responsiveStyles}</style>
      </Head>
      {preview && <Preview>{preview}</Preview>}
      <Body className="pe-body" style={main}>
        <Container dir="{{$.Direction}}" style={outerFrame}>
          <Row>
            <Column style={topBarLogo}>
              <Logo brandMode={brandMode} />
            </Column>
            {brandMode === 'organization' && contextEyebrow && (
              <Column align={endAlign} className="pe-eyebrow pe-muted" style={topBarEyebrow}>
                {contextEyebrow}
              </Column>
            )}
          </Row>

          <Row
            className={cardFooter ? 'pe-card' : 'pe-card pe-card-short'}
            style={cardFooter ? card : shortCard}
          >
            <Column valign="top" style={cardContent}>
              <Section className="pe-hero" style={heroSection}>
                <Text className="pe-muted" style={greetingText}>
                  {`{{if .RecipientFullName}}${t('common.greeting', { name: '.RecipientFullName' })}{{else}}${t('common.greetingAnonymous')}{{end}}`}
                </Text>

                {children}
              </Section>

              {cardFooter}
            </Column>
          </Row>

          <Section style={footerSection}>
            {brandMode === 'probo' ? (
              <Text className="pe-muted" style={footerLineLast}>
                {'{{.SenderCompanyHeadquarterAddress}}'}
              </Text>
            ) : (
              <>
                {showSecurityHelp && (
                  <Text className="pe-muted" style={footerLine}>
                    {t('common.securityHelp')}
                  </Text>
                )}

                {'{{if .SenderCompanyHeadquarterAddress}}'}
                <Text className="pe-muted" style={footerLine}>
                  {'{{.SenderCompanyHeadquarterAddress}}'}
                </Text>
                {'{{end}}'}

                {!footerLink && '{{if .ShowPoweredBy}}'}
                <Row style={showSecurityHelp ? footerMetaSpaced : footerMeta}>
                  <Column className="pe-muted" style={footerMetaCell}>
                    {'{{if .ShowPoweredBy}}'}
                    <PoweredBy />
                    {'{{end}}'}
                  </Column>
                  {footerLink && (
                    <Column align={endAlign} style={footerLinkCell}>
                      <Link href={footerLink.href} className="pe-muted" style={footerLinkText}>
                        {footerLink.label}
                      </Link>
                    </Column>
                  )}
                </Row>
                {!footerLink && '{{end}}'}
              </>
            )}
          </Section>
        </Container>
      </Body>
    </Html>
  );
};

export default EmailLayout;

function PoweredBy() {
  const sentVia = tParts('common.sentVia', 'brand');

  return (
    <>
      <span style={{ verticalAlign: 'middle' }}>{sentVia.before}</span>
      <Link href="https://www.probo.com" className="pe-muted" style={poweredByLink}>
        <Img
          src="{{.PoweredByLogoURL}}"
          alt="Probo"
          height="13"
          className="pe-muted pe-powered-logo"
          style={poweredByLogo}
        />
      </Link>
      <span style={{ verticalAlign: 'middle' }}>{sentVia.after}</span>
    </>
  );
}

export function SafeSignInHint() {
  const hint = tParts('common.signInHint', 'url');

  return (
    <Section className="pe-row" style={signInShelf}>
      <Text className="pe-muted" style={signInHintText}>
        {hint.before}
        <span className="pe-code" dir="ltr" style={inlineCode}>
          {'{{.DisplayBaseURL}}'}
        </span>
        {hint.after}
      </Text>
    </Section>
  );
}

// Resolved by the Go presenter, which knows the reading direction.
export const endAlign = '{{$.EndAlign}}' as 'right';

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

const topBarLogo: React.CSSProperties = {
  padding: '0 4px 16px 4px',
  verticalAlign: 'middle',
};

const topBarEyebrow: React.CSSProperties = {
  padding: byDirection('0 4px 16px 12px', '0 12px 16px 4px'),
  verticalAlign: 'middle',
  textAlign: endAlign,
  fontSize: '12px',
  lineHeight: '16px',
  color: '#63635e',
  whiteSpace: 'nowrap',
};

const card: React.CSSProperties = {
  width: '100%',
  backgroundColor: '#fdfdfc',
  border: '1px solid #e9e8e3',
  borderRadius: '8px',
  borderCollapse: 'separate',
  borderSpacing: 0,
  overflow: 'hidden',
};

const shortCard: React.CSSProperties = {
  ...card,
  height: '272px',
};

const cardContent: React.CSSProperties = {
  padding: '0',
  verticalAlign: 'top',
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
  borderRadius: '4px',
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

const footerMeta: React.CSSProperties = {
  marginTop: '4px',
};

const footerMetaSpaced: React.CSSProperties = {
  marginTop: '10px',
};

const footerMetaCell: React.CSSProperties = {
  padding: '0',
  color: '#63635e',
  fontSize: '12px',
  lineHeight: '18px',
  verticalAlign: 'middle',
};

const footerLinkCell: React.CSSProperties = {
  ...footerMetaCell,
  textAlign: endAlign,
  whiteSpace: 'nowrap',
};

const footerLinkText: React.CSSProperties = {
  color: '#63635e',
  textDecoration: 'underline',
  textUnderlineOffset: '2px',
};

const poweredByLink: React.CSSProperties = {
  display: 'inline-block',
  verticalAlign: 'middle',
  color: '#63635e',
  textDecoration: 'none',
};

const poweredByLogo: React.CSSProperties = {
  display: 'inline-block',
  verticalAlign: 'middle',
  height: '13px',
  width: 'auto',
  border: 0,
  fontSize: '12px',
  fontWeight: '500',
  color: '#63635e',
};
