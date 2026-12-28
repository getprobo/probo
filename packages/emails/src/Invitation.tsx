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
  bodyText,
  button,
  buttonContainer,
  footerText,
} from './components/EmailLayout';

export const Invitation = () => {
  return (
    <EmailLayout
      subject={'Invitation to join {{.OrganizationName}} on Probo'}
      preview={'Activate your {{.OrganizationName}} employee portal access on Probo.'}
      brandMode="organization"
      contextEyebrow="Employee Portal"
      showSecurityHelp
    >
      <Text className="pe-ink" style={bodyText}>
        {'{{.OrganizationName}} invited you to its employee portal on Probo to review company policies and assigned tasks.'}
      </Text>

      <Section style={buttonContainer}>
        <Button className="pe-btn" style={button} href={'{{.InvitationUrl}}'}>
          Open employee portal
        </Button>
      </Section>

      <Text className="pe-muted" style={footerText}>
        To activate your account, use the invitation link above. If you were not expecting this
        invitation, you can safely ignore this email.
      </Text>
    </EmailLayout>
  );
};

export default Invitation;
