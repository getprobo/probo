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

import { useEffect, useState } from "react";
import { useRelayEnvironment } from "react-relay";
import { useSearchParams } from "react-router";
import type { IEnvironment } from "relay-runtime";
import { fetchQuery, graphql } from "relay-runtime";

import type { useLegacyVersionRedirectQuery } from "#/__generated__/core/useLegacyVersionRedirectQuery.graphql";

import { documentRevisionParam, legacyDocumentVersionParam } from "./documentSearch";

const legacyVersionRedirectQuery = graphql`
  query useLegacyVersionRedirectQuery($documentId: ID!, $after: CursorKey) {
    node(id: $documentId) {
      __typename
      ... on Document {
        history(first: 100, after: $after, orderBy: { field: ENDED_AT, direction: DESC }, filter: { versioned: true }) @required(action: THROW) {
          edges {
            node {
              id
              versions @required(action: THROW) {
                id
              }
            }
          }
          pageInfo {
            hasNextPage
            endCursor
          }
        }
      }
    }
  }
`;

// Walks the tagged revisions newest first until one carries the version. A
// result of null means the history was read through and no revision tags it.
function findTaggedRevision(
  environment: IEnvironment,
  documentId: string,
  versionId: string,
  after: string | null,
): Promise<string | null> {
  return fetchQuery<useLegacyVersionRedirectQuery>(
    environment,
    legacyVersionRedirectQuery,
    { documentId, after },
    { fetchPolicy: "network-only" },
  ).toPromise().then((data) => {
    if (data?.node?.__typename !== "Document") {
      return null;
    }

    const { history } = data.node;
    const match = history.edges.find(({ node }) => node.versions.some(version => version.id === versionId));
    if (match) {
      return match.node.id;
    }

    const next = history.pageInfo.endCursor;
    if (!history.pageInfo.hasNextPage || !next || next === after) {
      return null;
    }

    return findTaggedRevision(environment, documentId, versionId, next);
  });
}

// A version is a tag on a revision of the history, so a link to
// `?version=<id>` becomes `?revision=<id of the tagged revision>`. A version
// that no longer tags a revision opens the live document. A failed lookup keeps
// the legacy parameter so a reload can try again. The returned flag is true
// while the lookup runs, so the page can wait for the revision it will open.
export function useLegacyVersionRedirect(documentId: string | undefined): boolean {
  const environment = useRelayEnvironment();
  const [searchParams, setSearchParams] = useSearchParams();
  const legacyVersionId = searchParams.get(legacyDocumentVersionParam);
  // The legacy version whose lookup has finished, failed included.
  const [settledVersionId, setSettledVersionId] = useState<string | null>(null);

  useEffect(() => {
    if (documentId == null || legacyVersionId == null) {
      return;
    }

    let cancelled = false;

    findTaggedRevision(environment, documentId, legacyVersionId, null).then((revisionId) => {
      if (cancelled) {
        return;
      }

      setSearchParams((prev) => {
        const params = new URLSearchParams(prev);
        params.delete(legacyDocumentVersionParam);
        if (revisionId != null && !params.has(documentRevisionParam)) {
          params.set(documentRevisionParam, revisionId);
        }

        return params;
      }, { replace: true });
      setSettledVersionId(legacyVersionId);
    }).catch(() => {
      if (!cancelled) {
        setSettledVersionId(legacyVersionId);
      }
    });

    return () => {
      cancelled = true;
    };
  }, [documentId, environment, legacyVersionId, setSearchParams]);

  return legacyVersionId != null && settledVersionId !== legacyVersionId;
}
