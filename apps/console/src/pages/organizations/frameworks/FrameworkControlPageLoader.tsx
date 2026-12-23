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

import { Suspense, useEffect } from "react";
import { useQueryLoader } from "react-relay";
import { useParams } from "react-router";

import type { FrameworkControlPageQuery } from "#/__generated__/core/FrameworkControlPageQuery.graphql";
import { CoreRelayProvider } from "#/providers/CoreRelayProvider";

import { FrameworkControlPage, frameworkControlPageQuery } from "./FrameworkControlPage";
import { FrameworkControlPageSkeleton } from "./FrameworkControlPageSkeleton";

function FrameworkControlPageQueryLoader() {
  const { controlId } = useParams<{ controlId: string }>();
  const [queryRef, loadQuery] = useQueryLoader<FrameworkControlPageQuery>(
    frameworkControlPageQuery,
  );

  useEffect(() => {
    if (controlId) {
      loadQuery({ controlId });
    }
  }, [loadQuery, controlId]);

  const currentQueryRef = queryRef != null
    && queryRef.variables.controlId === controlId
    ? queryRef
    : null;

  if (currentQueryRef == null) {
    return <FrameworkControlPageSkeleton />;
  }

  return (
    <Suspense fallback={<FrameworkControlPageSkeleton />}>
      <FrameworkControlPage key={controlId} queryRef={currentQueryRef} />
    </Suspense>
  );
}

export default function FrameworkControlPageLoader() {
  return (
    <CoreRelayProvider>
      <FrameworkControlPageQueryLoader />
    </CoreRelayProvider>
  );
}
