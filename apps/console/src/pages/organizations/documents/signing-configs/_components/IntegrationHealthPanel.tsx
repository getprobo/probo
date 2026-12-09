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

import { formatDate } from "@probo/helpers";
import { useTranslation } from "react-i18next";
import { useFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { IntegrationHealthPanel_signingConfig$key } from "#/__generated__/core/IntegrationHealthPanel_signingConfig.graphql";

const signingConfigFragment = graphql`
  fragment IntegrationHealthPanel_signingConfig on DocumentSigningConfig {
    integrationHealth {
      lastRejectedRequests {
        id
        occurredAt
        method
        requestPath
        errorCode
        requestId
        statusCode
      }
    }
  }
`;

export function IntegrationHealthPanel(props: {
  signingConfigKey: IntegrationHealthPanel_signingConfig$key;
}) {
  const { signingConfigKey } = props;
  const { t } = useTranslation();

  const config = useFragment<IntegrationHealthPanel_signingConfig$key>(
    signingConfigFragment,
    signingConfigKey,
  );

  const requests = config.integrationHealth.lastRejectedRequests;

  return (
    <div>
      <h3 className="text-sm font-medium text-txt-primary mb-3">
        {t("signingConfigs.integrationHealth.title")}
      </h3>
      {requests.length === 0 ? (
        <p className="text-sm text-txt-secondary">
          {t("signingConfigs.integrationHealth.empty")}
        </p>
      ) : (
        <table className="w-full text-left text-sm">
          <thead>
            <tr className="border-b border-border-solid text-xs text-txt-secondary">
              <th className="pb-2 pr-4 font-medium">
                {t("signingConfigs.integrationHealth.columns.timestamp")}
              </th>
              <th className="pb-2 pr-4 font-medium">
                {t("signingConfigs.integrationHealth.columns.request")}
              </th>
              <th className="pb-2 pr-4 font-medium">
                {t("signingConfigs.integrationHealth.columns.errorCode")}
              </th>
              <th className="pb-2 font-medium">
                {t("signingConfigs.integrationHealth.columns.requestId")}
              </th>
            </tr>
          </thead>
          <tbody>
            {requests.map((req) => (
              <tr
                key={req.id}
                className="border-b border-border-solid last:border-0"
              >
                <td className="py-2 pr-4 text-txt-secondary whitespace-nowrap">
                  {formatDate(req.occurredAt)}
                </td>
                <td className="py-2 pr-4 font-mono text-txt-primary">
                  <span className="text-txt-secondary">{req.method}</span>{" "}
                  {req.requestPath}
                </td>
                <td className="py-2 pr-4">
                  <span className="font-mono text-negative-11 bg-negative-3 rounded-1 px-1 py-0.5 text-xs">
                    {req.errorCode}
                  </span>
                </td>
                <td className="py-2 font-mono text-xs text-txt-secondary truncate max-w-32">
                  {req.requestId}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );
}
