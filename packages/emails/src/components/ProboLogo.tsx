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

import { Img } from 'react-email';
import * as React from 'react';

/**
 * Quiet footer wordmark rendered from the pre-rendered muted grayscale PNG ({{.PoweredByLogoURL}}).
 * Avoids CSS filter/position hacks stripped by Gmail and Outlook, and degrades cleanly to alt="Probo".
 */
export function ProboLogo() {
  return (
    <Img
      style={{
        verticalAlign: 'middle',
        height: '13px',
        width: 'auto',
        display: 'inline-block',
        border: 0,
        fontSize: '12px',
        fontWeight: 600,
        color: '#4a5149',
      }}
      src="{{.PoweredByLogoURL}}"
      alt="Probo"
      height="13"
    />
  );
}
