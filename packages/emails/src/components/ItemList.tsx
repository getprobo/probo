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

import { Column, Link, Row, Section, Text } from 'react-email';
import * as React from 'react';

// Go template range fragments live in these composed lists so email
// templates only declare which list they render, never the fragments.
interface DocumentRowsProps {
  actionLabel: string;
}

export function DocumentRows({ actionLabel }: DocumentRowsProps) {
  return (
    <>
      {'{{range .Documents}}'}
      <ClickableItemRow withType actionLabel={actionLabel} />
      {'{{end}}'}
      <OverflowRow
        fieldName="RemainingCount"
        singular="document"
        plural="documents"
      />
    </>
  );
}

export function TaskRows() {
  return (
    <>
      {'{{range .Tasks}}'}
      <ClickableItemRow actionLabel="Open" />
      {'{{end}}'}
      <OverflowRow
        fieldName="RemainingCount"
        singular="task"
        plural="tasks"
      />
    </>
  );
}

export function FileNameRows() {
  return (
    <>
      {'{{range .FileNames}}'}
      <PlainItemRow />
      {'{{end}}'}
      <OverflowRow
        fieldName="RemainingCount"
        singular="file"
        plural="files"
      />
    </>
  );
}

interface ClickableItemRowProps {
  withType?: boolean;
  withDueDate?: boolean;
  actionLabel?: string;
}

export function ClickableItemRow({
  withType = false,
  withDueDate = false,
  actionLabel = 'Open',
}: ClickableItemRowProps) {
  return (
    <Section className="pe-row" style={rowSection}>
      <Row>
        <Column style={rowTitleCol}>
          <Link href="{{.URL}}" className="pe-ink" style={rowLink}>
            <Text className="pe-ink" style={rowTitle}>{'{{.Title}}'}</Text>
            {withType && (
              <>
                {'{{if .Type}}'}
                <Text className="pe-muted" style={rowSubtitle}>{'{{.Type}}'}</Text>
                {'{{end}}'}
              </>
            )}
            {withDueDate && (
              <>
                {'{{if .DueDate}}'}
                <Text className="pe-muted" style={rowSubtitle}>{'Due {{.DueDate}}'}</Text>
                {'{{end}}'}
              </>
            )}
          </Link>
        </Column>
        <Column width="1" align="right" style={rowActionCol}>
          <Link href="{{.URL}}" className="pe-row-action" style={rowActionButton}>
            {actionLabel}
          </Link>
        </Column>
      </Row>
    </Section>
  );
}

export function PlainItemRow() {
  return (
    <Section className="pe-row" style={rowSection}>
      <Text className="pe-ink" style={rowTitle}>{'{{.}}'}</Text>
    </Section>
  );
}

interface OverflowRowProps {
  fieldName: string;
  singular: string;
  plural: string;
}

export function OverflowRow({ fieldName, singular, plural }: OverflowRowProps) {
  return (
    <>
      {`{{if gt .${fieldName} 0}}`}
      <Section className="pe-row" style={overflowSection}>
        <Text className="pe-muted" style={overflowText}>
          {`+ {{.${fieldName}}} more {{if eq .${fieldName} 1}}${singular}{{else}}${plural}{{end}}`}
        </Text>
      </Section>
      {'{{end}}'}
    </>
  );
}

interface DigestGroupHeaderProps {
  label: string;
}

export function DigestGroupHeader({ label }: DigestGroupHeaderProps) {
  return (
    <Section className="pe-row" style={groupHeaderSection}>
      <Text className="pe-muted" style={groupHeaderText}>{label}</Text>
    </Section>
  );
}

export function DigestGroupSpacer() {
  return <Section style={groupSpacer} />;
}

const rowSection: React.CSSProperties = {
  borderTop: '1px solid #efeee9',
  padding: '13px 32px',
};

const rowTitleCol: React.CSSProperties = {
  paddingRight: '12px',
  verticalAlign: 'middle',
};

const rowLink: React.CSSProperties = {
  display: 'block',
  textDecoration: 'none',
  color: '#21201c',
};

const rowTitle: React.CSSProperties = {
  margin: '0',
  fontSize: '14px',
  fontWeight: '500',
  lineHeight: '20px',
  color: '#21201c',
  wordBreak: 'break-word',
};

const rowSubtitle: React.CSSProperties = {
  margin: '2px 0 0 0',
  fontSize: '12px',
  lineHeight: '16px',
  color: '#63635e',
};

const rowActionCol: React.CSSProperties = {
  verticalAlign: 'middle',
  whiteSpace: 'nowrap',
};

const rowActionButton: React.CSSProperties = {
  display: 'inline-block',
  padding: '5px 10px',
  borderRadius: '4px',
  backgroundColor: '#f1f0ef',
  color: '#21201c',
  fontSize: '12px',
  fontWeight: '500',
  lineHeight: '16px',
  textDecoration: 'none',
  whiteSpace: 'nowrap',
};

const overflowSection: React.CSSProperties = {
  borderTop: '1px solid #efeee9',
  padding: '11px 32px',
};

const overflowText: React.CSSProperties = {
  margin: '0',
  fontSize: '13px',
  fontWeight: '500',
  lineHeight: '18px',
  color: '#63635e',
};

const groupHeaderSection: React.CSSProperties = {
  borderTop: '1px solid #efeee9',
  padding: '5px 32px 6px 32px',
};

const groupHeaderText: React.CSSProperties = {
  margin: '0',
  fontSize: '12px',
  fontWeight: '500',
  lineHeight: '16px',
  color: '#63635e',
};

const groupSpacer: React.CSSProperties = {
  height: '20px',
};
