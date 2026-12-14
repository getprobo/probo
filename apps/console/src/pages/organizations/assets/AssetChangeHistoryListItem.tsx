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

import { assetChangeHistory, assetChangeLine, assetTagChangeTable as assetTagChangeTableStyle, historyColumnWidth } from "./_components/variants";
import { assetChangeSentence } from "./_lib/assetChangeSentence";
import { assetChangeSummary, assetChangeSummaryWithoutTags, assetTagChangeTable } from "./_lib/assetChangeSummary";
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
  const summary = assetChangeSummary(event.changeType, event.before, event.after);
  const tags = assetTagChangeTable(summary);
  const { time, shortColumn, changeColumn } = assetChangeHistory({ tags: tags != null });
  const actor = event.actor?.fullName
    ?? (event.assetSyncId != null ? t("details.history.sync") : t("list.emptyValue"));
  const translate = (key: string, values?: Record<string, string>) => t(key, values);
  const sentence = assetChangeSentence(
    tags == null ? summary : assetChangeSummaryWithoutTags(summary),
    translate,
  );
  const label = tags == null
    ? assetChangeSentence(summary, translate)
    : tagChangeName(tags, t, sentence);

  return (
    <>
      <TableRow align="center">
        <TableCell className={shortColumn()} width={historyColumnWidth.short}>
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
        <TableCell className={shortColumn()} width={historyColumnWidth.short}>{actor}</TableCell>
        <TableCell
          className={changeColumn()}
          width={historyColumnWidth.change}
          overflow={tags == null ? "truncate" : undefined}
        >
          {sentence !== "" && sentence}
          {tags != null && (
            <AssetTagChangeTable added={tags.added} removed={tags.removed} />
          )}
        </TableCell>
      </TableRow>
      {expanded && (
        <TableRow>
          <TableCell colSpan={3}>
            <AssetChangeDiff before={event.before} after={event.after} label={label} />
          </TableCell>
        </TableRow>
      )}
    </>
  );
}

function AssetTagChangeTable({ added, removed }: {
  added: readonly string[];
  removed: readonly string[];
}) {
  const { t } = useTranslation("organizations/assets");
  const { root, header, cell } = assetTagChangeTableStyle();
  const columns = [
    added.length > 0
      ? {
          key: "added",
          title: t("details.history.headings.added"),
          names: added,
        }
      : null,
    removed.length > 0
      ? {
          key: "removed",
          title: t("details.history.headings.removed"),
          names: removed,
        }
      : null,
  ].filter(column => column != null);
  const rowCount = Math.max(added.length, removed.length);

  return (
    <table className={root()}>
      <thead>
        <tr>
          {columns.map(column => (
            <th key={column.key} scope="col" className={header()}>
              {column.title}
            </th>
          ))}
        </tr>
      </thead>
      <tbody>
        {Array.from({ length: rowCount }, (_, index) => (
          <tr key={index}>
            {columns.map(column => (
              <td key={column.key} className={cell()}>
                {column.names[index] ?? ""}
              </td>
            ))}
          </tr>
        ))}
      </tbody>
    </table>
  );
}

function tagChangeName(
  tags: { added: readonly string[]; removed: readonly string[] },
  translate: (key: string) => string,
  other: string,
): string {
  const parts: string[] = [];
  if (other !== "") {
    parts.push(other);
  }
  if (tags.added.length > 0) {
    parts.push(`${translate("details.history.headings.added")} ${tags.added.join(", ")}`);
  }
  if (tags.removed.length > 0) {
    parts.push(`${translate("details.history.headings.removed")} ${tags.removed.join(", ")}`);
  }
  return parts.join(". ");
}

function AssetChangeDiff({ before, after, label }: {
  before: string | null | undefined;
  after: string | null | undefined;
  label: string;
}) {
  const { diff } = assetChangeHistory();
  const lines = jsonChangeDiff(before, after);

  return (
    <pre
      className={diff()}
      aria-label={label}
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
