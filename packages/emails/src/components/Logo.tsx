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

import * as React from 'react';

interface LogoProps {
  brandMode?: 'org' | 'probo';
}

const orgLogoImgHtml = `<img src="{{.SenderCompanyLogoURL}}" alt="{{.SenderCompanyName}}" height="28" style="display:block;max-height:28px;max-width:180px;width:auto;height:auto;border:0;outline:none;font-size:16px;font-weight:500;letter-spacing:-0.01em;color:#21201c;line-height:22px;" />`;

/**
 * Renders the unboxed top brand mark sitting directly on --sand-2 above the card:
 * - brandMode="probo": official Probo wordmark at 22px height for account/auth/admin emails.
 * - brandMode="org": customer uploaded logo clamped to max-height 28px / max-width 180px,
 *   falling back to clean 16px medium --sand-12 org name text (never Probo's logo).
 *   Every Go html/template branch contains complete, balanced HTML elements.
 */
export function Logo({ brandMode = 'org' }: LogoProps) {
  if (brandMode === 'probo') {
    return (
      <span className="pe-logo-badge" style={{ display: 'inline-block' }}>
        <a
          href="{{.SenderCompanyWebsiteURL}}"
          style={{ textDecoration: 'none', display: 'inline-block' }}
        >
          <img
            src="{{.SenderCompanyLogoURL}}"
            alt="Probo"
            height="22"
            style={{
              display: 'block',
              height: '22px',
              width: 'auto',
              border: 0,
              outline: 'none',
              fontSize: '16px',
              fontWeight: 500,
              letterSpacing: '-0.01em',
              color: '#21201c',
              lineHeight: '22px',
            }}
          />
        </a>
      </span>
    );
  }

  return (
    <div
      dangerouslySetInnerHTML={{
        __html: `{{if .SenderCompanyLogoURL}}<span class="pe-logo-badge" style="display:inline-block;">{{if .SenderCompanyWebsiteURL}}<a href="{{.SenderCompanyWebsiteURL}}" style="text-decoration:none;display:inline-block;">${orgLogoImgHtml}</a>{{else}}${orgLogoImgHtml}{{end}}</span>{{else}}<span class="pe-ink" style="display:inline-block;font-size:16px;font-weight:500;letter-spacing:-0.01em;color:#21201c;line-height:22px;">{{.SenderCompanyName}}</span>{{end}}`,
      }}
    />
  );
}
