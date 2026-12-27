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

import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { FindingTitleField_finding$key } from "#/__generated__/core/FindingTitleField_finding.graphql";

import { clampFindingTitle } from "../_lib/findingTitle";
import { useSaveQueue } from "../_lib/useSaveQueue";
import { useUpdateFinding } from "../_lib/useUpdateFinding";

import { findingTitleField } from "./variants";

const findingTitleSaveDelayMs = 1000;

const findingTitleFieldFragment = graphql`
  fragment FindingTitleField_finding on Finding {
    id
    title
    canUpdate: permission(action: "core:finding:update")
  }
`;

interface FindingTitleFieldProps {
  findingKey: FindingTitleField_finding$key;
}

export function FindingTitleField({ findingKey }: FindingTitleFieldProps) {
  const finding = useFragment(findingTitleFieldFragment, findingKey);
  const { t } = useTranslation("organizations/findings");
  const [updateFinding] = useUpdateFinding();
  const [draft, setDraft] = useState(finding.title);
  const savedRef = useRef(finding.title);
  const queuedRef = useRef(finding.title);
  const pendingRef = useRef(0);
  const timeoutRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const pendingFlushRef = useRef<(() => void) | null>(null);
  const enqueue = useSaveQueue();
  const { heading, input } = findingTitleField();

  useEffect(() => {
    if (finding.title !== savedRef.current && draft === savedRef.current) {
      setDraft(finding.title);
    }
    savedRef.current = finding.title;
    if (pendingRef.current === 0) {
      queuedRef.current = finding.title;
    }
  }, [draft, finding.title]);

  useEffect(() => {
    return () => {
      if (timeoutRef.current != null) {
        clearTimeout(timeoutRef.current);
        timeoutRef.current = null;
      }
      const flushPending = pendingFlushRef.current;
      pendingFlushRef.current = null;
      flushPending?.();
    };
  }, []);

  function persist(value: string) {
    const next = value.trim();
    if (!next || next === queuedRef.current) {
      setDraft(current => (current === value ? queuedRef.current : current));
      return;
    }

    const previous = queuedRef.current;
    queuedRef.current = next;
    pendingRef.current += 1;

    void enqueue(() => updateFinding({
      variables: {
        input: {
          id: finding.id,
          title: next,
        },
      },
    }, { successMessage: "" })).then(() => {
      savedRef.current = next;
      setDraft(current => (current.trim() === next ? next : current));
    }).catch(() => {
      if (queuedRef.current === next) {
        queuedRef.current = previous;
      }
      setDraft(current => (current.trim() === next ? previous : current));
    }).finally(() => {
      pendingRef.current -= 1;
    });
  }

  function schedule(value: string) {
    if (timeoutRef.current != null) {
      clearTimeout(timeoutRef.current);
    }
    pendingFlushRef.current = () => {
      persist(value);
    };
    timeoutRef.current = setTimeout(() => {
      timeoutRef.current = null;
      pendingFlushRef.current = null;
      persist(value);
    }, findingTitleSaveDelayMs);
  }

  function flush() {
    if (timeoutRef.current != null) {
      clearTimeout(timeoutRef.current);
      timeoutRef.current = null;
    }
    pendingFlushRef.current = null;
    persist(draft);
  }

  if (!finding.canUpdate) {
    return (
      <Heading level={1} size={6} weight="medium" highContrast className={`${heading()} truncate`}>
        {finding.title}
      </Heading>
    );
  }

  return (
    <div className={heading()}>
      <input
        className={input()}
        value={draft}
        required
        aria-label={t("details.fields.title")}
        onChange={(event) => {
          const next = clampFindingTitle(event.currentTarget.value);
          setDraft(next);
          schedule(next);
        }}
        onBlur={flush}
        onKeyDown={(event) => {
          if (event.key === "Enter") {
            event.preventDefault();
            event.currentTarget.blur();
          }
        }}
      />
    </div>
  );
}
