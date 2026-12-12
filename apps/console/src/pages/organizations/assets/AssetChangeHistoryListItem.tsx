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

import { assetChangeHistory, assetChangeLine, historyColumnWidth } from "./_components/variants";
import {
  type AssetChangeClause,
  type AssetChangeSentence,
  assetChangeSummary,
} from "./_lib/assetChangeSummary";
import { joinPhrases } from "./_lib/joinPhrases";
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
  const { time, shortColumn, changeColumn } = assetChangeHistory();
  const actor = event.actor?.fullName
    ?? (event.assetSyncId != null ? t("details.history.sync") : t("list.emptyValue"));
  const sentence = changeSentence(
    assetChangeSummary(event.changeType, event.before, event.after),
    (key, values) => t(key, values),
  );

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
        <TableCell className={changeColumn()} width={historyColumnWidth.change} overflow="truncate">
          {sentence}
        </TableCell>
      </TableRow>
      {expanded && (
        <TableRow>
          <TableCell colSpan={3}>
            <AssetChangeDiff before={event.before} after={event.after} label={sentence} />
          </TableCell>
        </TableRow>
      )}
    </>
  );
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

function changeSentence(
  summary: AssetChangeSentence,
  translate: (key: string, values?: Record<string, string>) => string,
): string {
  if (summary.kind === "created") {
    return translate("details.history.sentences.created");
  }

  if (summary.kind === "recorded") {
    return translate("details.history.sentences.recorded");
  }

  const clauses = summary.clauses.map(clause => clauseSentence(clause, translate));
  const changes = joinPhrases(translate, clauses);
  if (summary.kind === "deactivated") {
    return changes === ""
      ? translate("details.history.sentences.deactivated")
      : translate("details.history.sentences.deactivatedMore", { changes });
  }

  return changes;
}

function clauseSentence(
  clause: AssetChangeClause,
  translate: (key: string, values?: Record<string, string>) => string,
): string {
  const field = translate(`details.history.fields.${clause.field}`, { defaultValue: "" });
  if (field === "") {
    return translate(`details.history.sentences.${clause.change}Unknown`);
  }

  return translate(`details.history.sentences.${clause.change}`, { field });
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
