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

import type { ComponentProps } from "react";

export type OutlookLogoProps = ComponentProps<"svg">;

// Outlook mark. Fills are Microsoft's Outlook brand palette and do not
// follow currentColor — size it with width/height or a size class.
export function OutlookLogo(props: OutlookLogoProps) {
  return (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      viewBox="0 0 24 24"
      preserveAspectRatio="xMidYMid"
      {...props}
    >
      <path
        d="M14 3h6.5A1.5 1.5 0 0 1 22 4.5v15a1.5 1.5 0 0 1-1.5 1.5H14V3Z"
        fill="#0078D4"
      />
      <path
        d="M14 8.5 22 13v6.5a1.5 1.5 0 0 1-1.5 1.5H14V8.5Z"
        fill="#0364B8"
      />
      <rect x="2" y="5" width="13" height="14" rx="2" fill="#0F6CBD" />
      <circle
        cx="8.5"
        cy="12"
        r="3.25"
        fill="none"
        stroke="#FFFFFF"
        strokeWidth="1.9"
      />
    </svg>
  );
}
