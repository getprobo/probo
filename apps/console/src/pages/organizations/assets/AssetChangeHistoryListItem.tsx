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

import { CaretDownIcon, CaretRightIcon } from "@phosphor-icons/react";
import { dateTimeFormat } from "@probo/i18n";
import { TableCell } from "@probo/ui/src/v2/Table/TableCell";
import { TableRow } from "@probo/ui/src/v2/Table/TableRow";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { useFragment } from "react-relay";
import { graphql } from "relay-runtime";

import type { AssetChangeHistoryListItem_event$key } from "#/__generated__/core/AssetChangeHistoryListItem_event.graphql";

import { assetChangeHistory, assetChangeLine } from "./_components/variants";
import { type ChangeDiffKind, jsonChangeDiff } from "./_lib/jsonChangeDiff";

const assetChangeHistoryListItemFragment = graphql`
  fragment AssetChangeHistoryListItem_event on AssetChangeEvent {
    changeType
    before
    after
    observedAt
    assetSyncId
    actor {
      fullName
    }
  }
`;

interface AssetChangeHistoryListItemProps {
  eventKey: AssetChangeHistoryListItem_event$key;
}

export function AssetChangeHistoryListItem(props: AssetChangeHistoryListItemProps) {
  const [expanded, setExpanded] = useState(false);
  const { i18n, t } = useTranslation("organizations/assets");
  const event = useFragment(assetChangeHistoryListItemFragment, props.eventKey);
  const { time } = assetChangeHistory();
  const actor = event.actor?.fullName
    ?? (event.assetSyncId != null ? t("details.history.sync") : t("list.emptyValue"));

  return (
    <>
      <TableRow align="center">
        <TableCell>
          <button
            type="button"
            className={time()}
            aria-expanded={expanded}
            onClick={() => setExpanded(open => !open)}
          >
            {expanded ? <CaretDownIcon /> : <CaretRightIcon />}
            {dateTimeFormat(i18n.language, event.observedAt)}
          </button>
        </TableCell>
        <TableCell overflow="truncate">
          {t(`details.history.types.${event.changeType}`, { defaultValue: event.changeType })}
        </TableCell>
        <TableCell overflow="truncate">{actor}</TableCell>
      </TableRow>
      {expanded && (
        <TableRow>
          <TableCell colSpan={3}>
            <AssetChangeDiff before={event.before} after={event.after} />
          </TableCell>
        </TableRow>
      )}
    </>
  );
}

function AssetChangeDiff({ before, after }: {
  before: string | null | undefined;
  after: string | null | undefined;
}) {
  const { t } = useTranslation("organizations/assets");
  const { diff } = assetChangeHistory();
  const lines = jsonChangeDiff(before, after);

  return (
    <pre
      className={diff()}
      aria-label={`${t("details.history.before")} ${t("details.history.after")}`}
    >
      {lines.map((line, index) => (
        <span key={`${index}-${line.kind}`} className={assetChangeLine({ kind: line.kind })}>
          {lineMark(line.kind)}
          {line.text}
        </span>
      ))}
    </pre>
  );
}

function lineMark(kind: ChangeDiffKind): string {
  if (kind === "removed") {
    return "- ";
  }

  if (kind === "added") {
    return "+ ";
  }

  return "  ";
}
