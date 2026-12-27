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

import { Card } from "@probo/ui/src/v2/Card/Card";
import { Textarea } from "@probo/ui/src/v2/form/Textarea";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { type Dispatch, type SetStateAction, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { FindingNarrativeSection_finding$key } from "#/__generated__/core/FindingNarrativeSection_finding.graphql";

import { useSaveQueue } from "../_lib/useSaveQueue";
import { useUpdateFinding } from "../_lib/useUpdateFinding";

import { findingsPage } from "./variants";

const findingNarrativeFragment = graphql`
  fragment FindingNarrativeSection_finding on Finding {
    id
    source
    rootCause
    correctiveAction
    effectivenessCheck
    canUpdate: permission(action: "core:finding:update")
  }
`;

type EditableNarrativeField = "source" | "rootCause";

interface FindingNarrativeSectionProps {
  findingKey: FindingNarrativeSection_finding$key;
}

export function FindingNarrativeSection({ findingKey }: FindingNarrativeSectionProps) {
  const finding = useFragment(findingNarrativeFragment, findingKey);
  const { t } = useTranslation("organizations/findings");
  const [updateFinding] = useUpdateFinding();
  const canUpdate = finding.canUpdate;
  const [source, setSource] = useState(finding.source ?? "");
  const [rootCause, setRootCause] = useState(finding.rootCause ?? "");
  const queued = useRef<Record<EditableNarrativeField, string | null>>({
    source: finding.source ?? null,
    rootCause: finding.rootCause ?? null,
  });
  const enqueue = useSaveQueue();
  const { section } = findingsPage();
  const setters: Record<EditableNarrativeField, Dispatch<SetStateAction<string>>> = {
    source: setSource,
    rootCause: setRootCause,
  };

  function saveText(field: EditableNarrativeField, value: string) {
    const next = value.trim() === "" ? null : value;
    const setValue = setters[field];
    if (next === queued.current[field]) {
      if (next === null) {
        setValue(current => (current === value ? "" : current));
      }
      return;
    }
    const previous = queued.current[field];
    queued.current[field] = next;
    void enqueue(() => updateFinding({
      variables: {
        input: {
          id: finding.id,
          [field]: next,
        },
      },
    })).then(() => {
      if (next === null) {
        setValue(current => (current === value ? "" : current));
      }
    }).catch(() => {
      queued.current[field] = previous;
      setValue(current => (current === value ? previous ?? "" : current));
    });
  }

  return (
    <Card variant="soft" size={2}>
      <div className={section()}>
        <div className="flex flex-col gap-1.5">
          <Heading level={2} size={2} weight="medium">
            {t("details.fields.source")}
          </Heading>
          <Textarea
            aria-label={t("details.fields.source")}
            value={source}
            rows={2}
            disabled={!canUpdate}
            onChange={event => setSource(event.currentTarget.value)}
            onBlur={() => saveText("source", source)}
          />
        </div>
        <div className="flex flex-col gap-1.5">
          <Heading level={2} size={2} weight="medium">
            {t("details.fields.rootCause")}
          </Heading>
          <Textarea
            aria-label={t("details.fields.rootCause")}
            value={rootCause}
            rows={3}
            disabled={!canUpdate}
            onChange={event => setRootCause(event.currentTarget.value)}
            onBlur={() => saveText("rootCause", rootCause)}
          />
        </div>
        {finding.correctiveAction && (
          <div className="flex flex-col gap-1.5">
            <Heading level={2} size={2} weight="medium">
              {t("details.fields.correctiveAction")}
            </Heading>
            <Text size={2} color="faint" className="whitespace-pre-line break-words">
              {finding.correctiveAction}
            </Text>
          </div>
        )}
        {finding.effectivenessCheck && (
          <div className="flex flex-col gap-1.5">
            <Heading level={2} size={2} weight="medium">
              {t("details.fields.effectivenessCheck")}
            </Heading>
            <Text size={2} color="faint" className="whitespace-pre-line break-words">
              {finding.effectivenessCheck}
            </Text>
          </div>
        )}
      </div>
    </Card>
  );
}
