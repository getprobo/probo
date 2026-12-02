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

import { Drawer } from "@probo/ui/src/v2/Drawer/Drawer";
import { DrawerPopup } from "@probo/ui/src/v2/Drawer/DrawerPopup";
import { ErrorBoundary } from "@probo/ui/src/v2/ErrorBoundary/ErrorBoundary";
import { Suspense } from "react";
import type { PreloadedQuery } from "react-relay";

import type { ConnectorHealthCheckListQuery } from "#/__generated__/core/ConnectorHealthCheckListQuery.graphql";
import { NotFoundError } from "#/lib/relay/errors";

import { ConnectorHealthCheckList } from "./ConnectorHealthCheckList";
import { ConnectorHealthChecksDrawerError } from "./ConnectorHealthChecksDrawerError";
import { ConnectorHealthChecksDrawerSkeleton } from "./ConnectorHealthChecksDrawerSkeleton";

interface ConnectorHealthChecksDrawerProps {
  handle: ReturnType<typeof Drawer.createHandle<string>>;
  queryRef: PreloadedQuery<ConnectorHealthCheckListQuery> | null | undefined;
}

export function ConnectorHealthChecksDrawer({
  handle,
  queryRef,
}: ConnectorHealthChecksDrawerProps) {
  return (
    <Drawer<string> handle={handle} swipeDirection="right">
      {({ payload: connectorId }) => (
        <DrawerPopup side="right" size={3}>
          {connectorId != null && (
            <ErrorBoundary
              fallback={(error) => {
                if (error instanceof NotFoundError) {
                  throw error;
                }
                return <ConnectorHealthChecksDrawerError />;
              }}
            >
              {queryRef != null && queryRef.variables.connectorId === connectorId
                ? (
                    <Suspense fallback={<ConnectorHealthChecksDrawerSkeleton />}>
                      <ConnectorHealthCheckList queryRef={queryRef} />
                    </Suspense>
                  )
                : <ConnectorHealthChecksDrawerSkeleton />}
            </ErrorBoundary>
          )}
        </DrawerPopup>
      )}
    </Drawer>
  );
}
