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

import { CalendarCheckIcon, UserCircleDashedIcon } from "@phosphor-icons/react";
import { formatDatetime, toDateInput } from "@probo/helpers";
import { dateFormat } from "@probo/i18n";
import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Card } from "@probo/ui/src/v2/Card/Card";
import { Dropdown } from "@probo/ui/src/v2/Dropdown/Dropdown";
import { DropdownPopup } from "@probo/ui/src/v2/Dropdown/DropdownPopup";
import { DropdownTrigger } from "@probo/ui/src/v2/Dropdown/DropdownTrigger";
import { DateField } from "@probo/ui/src/v2/form/DateField";
import { Select } from "@probo/ui/src/v2/Select/Select";
import { SelectItem } from "@probo/ui/src/v2/Select/SelectItem";
import { SelectPopup } from "@probo/ui/src/v2/Select/SelectPopup";
import { SelectTrigger } from "@probo/ui/src/v2/Select/SelectTrigger";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { DocumentReviewCycleSection_document$key } from "#/__generated__/core/DocumentReviewCycleSection_document.graphql";
import type { useUpdateDocumentMutation$variables } from "#/__generated__/core/useUpdateDocumentMutation.graphql";
import { PeopleMenu } from "#/components/people/PeopleMenu";

import {
  documentReviewDueState,
  documentReviewFrequencies,
  reviewFrequencyMonths,
} from "../_lib/documentReviewCycle";
import { useUpdateDocument } from "../_lib/useUpdateDocument";
import { documentReviewCycle } from "../variants";

import { MarkDocumentReviewedDialog } from "./MarkDocumentReviewedDialog";

const documentReviewCycleSectionFragment = graphql`
  fragment DocumentReviewCycleSection_document on Document {
    id
    status
    reviewFrequency
    nextReviewDate
    currentPublishedMajor
    reviewOwner {
      id
      fullName
    }
    canUpdate: permission(action: "core:document:update")
    canMarkReviewed: permission(action: "core:document:mark-reviewed")
    lastReview: reviews(first: 1) {
      edges {
        node {
          id
          reviewedAt
          reviewer {
            id
            fullName
          }
        }
      }
    }
    ...MarkDocumentReviewedDialog_document
  }
`;

const noFrequency = "__NONE__";
const defaultOwner = "__DEFAULT__";

const dateOptions: Intl.DateTimeFormatOptions = {
  year: "numeric",
  month: "short",
  day: "numeric",
  timeZone: "UTC",
};

interface DocumentReviewCycleSectionProps {
  documentKey: DocumentReviewCycleSection_document$key;
}

export function DocumentReviewCycleSection({ documentKey }: DocumentReviewCycleSectionProps) {
  const document = useFragment(documentReviewCycleSectionFragment, documentKey);
  const { t, i18n } = useTranslation("organizations/documents");
  const [updateDocument, isUpdating] = useUpdateDocument();
  const [dialogOpen, setDialogOpen] = useState(false);
  const { root, title, titleLead, titleIcon, field, value, owner } = documentReviewCycle();
  const archived = document.status === "ARCHIVED";
  const canEdit = document.canUpdate && !archived;
  const canMarkReviewed = document.canMarkReviewed && !archived && document.currentPublishedMajor != null;
  const dueState = documentReviewDueState(document.nextReviewDate);
  const lastReview = document.lastReview.edges[0]?.node ?? null;

  function save(input: Omit<useUpdateDocumentMutation$variables["input"], "id">) {
    void updateDocument({
      variables: {
        input: {
          id: document.id,
          ...input,
        },
      },
    }).catch(() => {
      // Error toast is already shown by useMutation.
    });
  }

  function frequencyLabel(frequency: string) {
    const months = reviewFrequencyMonths(frequency);

    return months == null
      ? frequency
      : t("details.reviewCycle.everyMonths", { count: months });
  }

  return (
    <Card variant="soft" size={2}>
      <div className={root()}>
        <div className={title()}>
          <div className={titleLead()}>
            <CalendarCheckIcon className={titleIcon()} aria-hidden />
            <Heading level={2} size={2} weight="medium">
              {t("details.reviewCycle.title")}
            </Heading>
          </div>
          {dueState === "overdue" && (
            <Badge size={1} variant="soft" color="red">{t("details.reviewCycle.overdue")}</Badge>
          )}
          {dueState === "dueSoon" && (
            <Badge size={1} variant="soft" color="amber">{t("details.reviewCycle.dueSoon")}</Badge>
          )}
        </div>
        <div className={field()}>
          <Text size={1} weight="medium">{t("details.reviewCycle.frequency")}</Text>
          {canEdit
            ? (
                <Select
                  value={document.reviewFrequency ?? noFrequency}
                  disabled={isUpdating}
                  onValueChange={(next: string | null) => {
                    if (next == null || next === (document.reviewFrequency ?? noFrequency)) {
                      return;
                    }
                    save({ reviewFrequency: next === noFrequency ? null : next });
                  }}
                >
                  <SelectTrigger size={1} variant="ghost" aria-label={t("details.reviewCycle.frequency")}>
                    {(selected: string | null) => selected == null || selected === noFrequency
                      ? t("details.reviewCycle.noCycle")
                      : frequencyLabel(selected)}
                  </SelectTrigger>
                  <SelectPopup>
                    <SelectItem value={noFrequency}>{t("details.reviewCycle.noCycle")}</SelectItem>
                    {document.reviewFrequency != null
                      && !(documentReviewFrequencies as readonly string[]).includes(document.reviewFrequency) && (
                      <SelectItem value={document.reviewFrequency}>
                        {frequencyLabel(document.reviewFrequency)}
                      </SelectItem>
                    )}
                    {documentReviewFrequencies.map(frequency => (
                      <SelectItem key={frequency} value={frequency}>
                        {frequencyLabel(frequency)}
                      </SelectItem>
                    ))}
                  </SelectPopup>
                </Select>
              )
            : (
                <Text size={1} highContrast className={value()}>
                  {document.reviewFrequency == null
                    ? t("details.reviewCycle.noCycle")
                    : frequencyLabel(document.reviewFrequency)}
                </Text>
              )}
        </div>
        <div className={field()}>
          <Text size={1} weight="medium">{t("details.reviewCycle.owner")}</Text>
          {canEdit
            ? (
                <Dropdown>
                  <DropdownTrigger
                    disabled={isUpdating}
                    render={(
                      <Button size={1} variant="ghost" color="neutral" className={owner()} disabled={isUpdating} />
                    )}
                  >
                    {document.reviewOwner?.fullName ?? t("details.reviewCycle.defaultApprovers")}
                  </DropdownTrigger>
                  <DropdownPopup align="start">
                    <PeopleMenu
                      value={document.reviewOwner?.id ?? defaultOwner}
                      emptyLabel={t("details.reviewCycle.defaultApprovers")}
                      emptyValue={defaultOwner}
                      emptyIcon={<UserCircleDashedIcon />}
                      disabled={isUpdating}
                      onValueChange={(next) => {
                        const reviewOwnerId = next == null || next === defaultOwner ? null : next;
                        if (reviewOwnerId === (document.reviewOwner?.id ?? null)) {
                          return;
                        }
                        save({ reviewOwnerId });
                      }}
                    />
                  </DropdownPopup>
                </Dropdown>
              )
            : (
                <Text size={1} highContrast className={value()}>
                  {document.reviewOwner?.fullName ?? t("details.reviewCycle.defaultApprovers")}
                </Text>
              )}
        </div>
        <div className={field()}>
          <Text size={1} weight="medium">{t("details.reviewCycle.nextReview")}</Text>
          {canEdit
            ? (
                <DateField
                  size={1}
                  value={toDateInput(document.nextReviewDate)}
                  locale={i18n.language}
                  disabled={isUpdating}
                  nullable
                  aria-label={t("details.reviewCycle.nextReview")}
                  onValueChange={(next) => {
                    if (next === toDateInput(document.nextReviewDate)) {
                      return;
                    }
                    save({ nextReviewDate: next === "" ? null : formatDatetime(next) });
                  }}
                />
              )
            : (
                <Text size={1} highContrast className={value()}>
                  {document.nextReviewDate == null
                    ? t("details.reviewCycle.none")
                    : dateFormat(i18n.language, document.nextReviewDate, dateOptions)}
                </Text>
              )}
        </div>
        <div className={field()}>
          <Text size={1} weight="medium">{t("details.reviewCycle.lastReviewed")}</Text>
          <Text size={1} highContrast className={value()}>
            {lastReview == null && t("details.reviewCycle.never")}
            {lastReview != null && lastReview.reviewer == null
              && t("details.reviewCycle.lastReviewedOnPublication", {
                date: dateFormat(i18n.language, lastReview.reviewedAt, dateOptions),
              })}
            {lastReview?.reviewer != null
              && t("details.reviewCycle.lastReviewedBy", {
                date: dateFormat(i18n.language, lastReview.reviewedAt, dateOptions),
                name: lastReview.reviewer.fullName,
              })}
          </Text>
        </div>
        {canMarkReviewed && (
          <>
            <Button
              size={1}
              variant="soft"
              color="neutral"
              onClick={() => setDialogOpen(true)}
            >
              {t("details.reviewCycle.markReviewed")}
            </Button>
            <MarkDocumentReviewedDialog
              documentKey={document}
              open={dialogOpen}
              onOpenChange={setDialogOpen}
            />
          </>
        )}
      </div>
    </Card>
  );
}
