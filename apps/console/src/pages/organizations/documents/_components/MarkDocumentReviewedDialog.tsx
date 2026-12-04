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

import { Form } from "@base-ui/react/form";
import { formatDatetime, toDateInput } from "@probo/helpers";
import { dateFormat } from "@probo/i18n";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Dialog } from "@probo/ui/src/v2/Dialog/Dialog";
import { DialogBody } from "@probo/ui/src/v2/Dialog/DialogBody";
import { DialogClose } from "@probo/ui/src/v2/Dialog/DialogClose";
import { DialogDescription } from "@probo/ui/src/v2/Dialog/DialogDescription";
import { DialogFooter } from "@probo/ui/src/v2/Dialog/DialogFooter";
import { DialogHeader } from "@probo/ui/src/v2/Dialog/DialogHeader";
import { DialogPopup } from "@probo/ui/src/v2/Dialog/DialogPopup";
import { DialogTitle } from "@probo/ui/src/v2/Dialog/DialogTitle";
import { DateField } from "@probo/ui/src/v2/form/DateField";
import { Field } from "@probo/ui/src/v2/form/Field";
import { Textarea } from "@probo/ui/src/v2/form/Textarea";
import { SegmentedControl } from "@probo/ui/src/v2/SegmentedControl/SegmentedControl";
import { SegmentedControlItem } from "@probo/ui/src/v2/SegmentedControl/SegmentedControlItem";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { MarkDocumentReviewedDialog_document$key } from "#/__generated__/core/MarkDocumentReviewedDialog_document.graphql";

import { addDurationToDateInput, todayUTCDateInput } from "../_lib/documentReviewCycle";
import { useMarkDocumentReviewed } from "../_lib/useMarkDocumentReviewed";
import { markDocumentReviewedDialog } from "../variants";

const markDocumentReviewedDialogFragment = graphql`
  fragment MarkDocumentReviewedDialog_document on Document {
    id
    reviewFrequency
    nextReviewDate
    currentPublishedMajor
    currentPublishedMinor
    recentReviews: reviews(first: 5) {
      edges {
        node {
          id
          reviewedAt
          outcome
          reviewer {
            id
            fullName
          }
          documentVersion {
            id
            major
            minor
          }
        }
      }
    }
  }
`;

type Outcome = "NO_CHANGES" | "CHANGES_NEEDED";

const dateOptions: Intl.DateTimeFormatOptions = {
  year: "numeric",
  month: "short",
  day: "numeric",
  timeZone: "UTC",
};

interface MarkDocumentReviewedDialogProps {
  documentKey: MarkDocumentReviewedDialog_document$key;
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

export function MarkDocumentReviewedDialog({
  documentKey,
  open,
  onOpenChange,
}: MarkDocumentReviewedDialogProps) {
  const document = useFragment(markDocumentReviewedDialogFragment, documentKey);
  const { t, i18n } = useTranslation("organizations/documents");
  const [markDocumentReviewed, isMarking] = useMarkDocumentReviewed();
  const { form, body, outcome: outcomeSlot, history, historyRow } = markDocumentReviewedDialog();
  const currentNext = toDateInput(document.nextReviewDate);
  // Null when the frequency has a time part: the server moves the date then.
  const nextFromFrequency = document.reviewFrequency == null
    ? null
    : addDurationToDateInput(todayUTCDateInput(), document.reviewFrequency);

  function defaultNextReview(outcome: Outcome) {
    if (outcome === "NO_CHANGES" && nextFromFrequency != null) {
      return nextFromFrequency;
    }

    return currentNext;
  }

  const [outcome, setOutcome] = useState<Outcome>("NO_CHANGES");
  const [comment, setComment] = useState("");
  const [nextReview, setNextReview] = useState(() => defaultNextReview("NO_CHANGES"));
  const [nextReviewEdited, setNextReviewEdited] = useState(false);

  function handleOpenChange(nextOpen: boolean) {
    onOpenChange(nextOpen);
    if (!nextOpen) {
      setOutcome("NO_CHANGES");
      setComment("");
      setNextReview(defaultNextReview("NO_CHANGES"));
      setNextReviewEdited(false);
    }
  }

  async function submit() {
    const note = comment.trim();
    try {
      await markDocumentReviewed({
        variables: {
          input: {
            documentId: document.id,
            outcome,
            comment: note === "" ? null : note,
            // Without a date, the server applies the outcome's rule.
            nextReviewDate: nextReview === "" || (!nextReviewEdited && nextFromFrequency == null)
              ? null
              : formatDatetime(nextReview),
          },
        },
      });
      handleOpenChange(false);
    } catch {
      // The mutation already shows an error toast.
    }
  }

  const version = document.currentPublishedMajor == null
    ? null
    : `${document.currentPublishedMajor}.${document.currentPublishedMinor ?? 0}`;
  const reviews = document.recentReviews.edges.map(({ node }) => node);

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogPopup>
        <DialogHeader>
          <DialogTitle>{t("details.reviewCycle.dialog.title")}</DialogTitle>
          <DialogDescription>{t("details.reviewCycle.dialog.description")}</DialogDescription>
        </DialogHeader>
        <Form
          className={form()}
          onFormSubmit={() => {
            void submit();
          }}
        >
          <DialogBody className={body()}>
            <Field label={t("details.reviewCycle.dialog.version")}>
              <Text size={2}>
                {version == null ? "" : t("details.reviewCycle.versionLabel", { version })}
              </Text>
            </Field>
            <div className={outcomeSlot()}>
              <Text size={1} weight="medium">{t("details.reviewCycle.dialog.outcome")}</Text>
              <SegmentedControl
                value={outcome}
                onValueChange={(next) => {
                  const value = next as Outcome;
                  setOutcome(value);
                  setNextReview(defaultNextReview(value));
                  setNextReviewEdited(false);
                }}
              >
                <SegmentedControlItem value="NO_CHANGES">
                  {t("details.reviewCycle.outcomes.NO_CHANGES")}
                </SegmentedControlItem>
                <SegmentedControlItem value="CHANGES_NEEDED">
                  {t("details.reviewCycle.outcomes.CHANGES_NEEDED")}
                </SegmentedControlItem>
              </SegmentedControl>
              <Text size={1} color="faint">
                {t(`details.reviewCycle.dialog.outcomeHelp.${outcome}`)}
              </Text>
            </div>
            <Field label={t("details.reviewCycle.dialog.comment")}>
              <Textarea
                rows={3}
                value={comment}
                disabled={isMarking}
                maxLength={5000}
                onChange={(event) => {
                  setComment(event.target.value);
                }}
              />
            </Field>
            <Field label={t("details.reviewCycle.nextReview")}>
              <DateField
                size={2}
                value={nextReview}
                locale={i18n.language}
                disabled={isMarking}
                nullable
                onValueChange={(value) => {
                  setNextReview(value);
                  setNextReviewEdited(true);
                }}
              />
            </Field>
            {reviews.length > 0 && (
              <div className={history()}>
                <Text size={1} weight="medium">{t("details.reviewCycle.dialog.history")}</Text>
                {reviews.map(review => (
                  <div key={review.id} className={historyRow()}>
                    <Text size={1}>{dateFormat(i18n.language, review.reviewedAt, dateOptions)}</Text>
                    <Text size={1} className="truncate">
                      {review.reviewer?.fullName ?? t("details.reviewCycle.publication")}
                    </Text>
                    <Text size={1} color="faint">
                      {review.documentVersion == null
                        ? ""
                        : `v${review.documentVersion.major}.${review.documentVersion.minor}`}
                    </Text>
                    <Text size={1} className="truncate">
                      {t(`details.reviewCycle.outcomes.${review.outcome}`)}
                    </Text>
                  </div>
                ))}
              </div>
            )}
          </DialogBody>
          <DialogFooter>
            <DialogClose
              render={(
                <Button variant="soft" color="neutral" disabled={isMarking}>
                  {t("details.reviewCycle.dialog.cancel")}
                </Button>
              )}
            />
            <Button type="submit" variant="solid" loading={isMarking}>
              {t("details.reviewCycle.markReviewed")}
            </Button>
          </DialogFooter>
        </Form>
      </DialogPopup>
    </Dialog>
  );
}
