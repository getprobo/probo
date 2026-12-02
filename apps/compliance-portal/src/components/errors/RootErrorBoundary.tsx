// Copyright (c) 2026 Probo Inc <hello@probo.com>.
//
// Permission to use, copy, modify, and/or distribute this software for any
// purpose with or without fee is hereby granted, provided that the above
// copyright notice and this permission notice appear in all copies.
//
// THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES WITH
// REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF MERCHANTABILITY
// AND FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR ANY SPECIAL, DIRECT,
// INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES WHATSOEVER RESULTING FROM
// LOSS OF USE, DATA OR PROFITS, WHETHER IN AN ACTION OF CONTRACT, NEGLIGENCE OR
// OTHER TORTIOUS ACTION, ARISING OUT OF OR IN CONNECTION WITH THE USE OR
// PERFORMANCE OF THIS SOFTWARE.

import { Navigate, useRouteError } from "react-router";

import { gateRedirectPath } from "#/lib/auth/continueUrl";

import { GlobalError } from "./GlobalError";

// FTR: Root route boundary: a failure in the layout (or anything above the page
// boundaries) takes down the whole tree, so it renders a standalone full-page
// error without the app chrome.
export function RootErrorBoundary() {
  const error = useRouteError();

  // FTR: Full-name / NDA gates are recoverable: send the user to the gate page and
  // return them here afterwards, instead of showing an error.
  const gateRedirect = gateRedirectPath(error, window.location.href);
  if (gateRedirect) {
    return <Navigate replace to={gateRedirect} />;
  }

  return (
    <GlobalError
      error={error}
      fullPage
      onRetry={() => window.location.reload()}
    />
  );
}
