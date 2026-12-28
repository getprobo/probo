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

// Media queries cannot be inlined, and must be !important to beat inline styles.
// react-email's Section puts its padding on the inner td, hence the child selectors.
export const responsiveStyles = `
  :root {
    color-scheme: light dark;
    supported-color-schemes: light dark;
  }
  @media (max-width: 480px) {
    .pe-hero > tbody > tr > td {
      padding: 24px 20px 22px 20px !important;
    }
    .pe-row > tbody > tr > td {
      padding-left: 20px !important;
      padding-right: 20px !important;
    }
    .pe-eyebrow {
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
    .pe-row {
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
