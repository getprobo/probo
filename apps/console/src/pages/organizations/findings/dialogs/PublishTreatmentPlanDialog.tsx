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

import type { ReactElement } from "react";
import { useTranslation } from "react-i18next";
import { useMutation } from "react-relay";
import { graphql } from "relay-runtime";

import type { PublishTreatmentPlanDialogMutation } from "#/__generated__/core/PublishTreatmentPlanDialogMutation.graphql";
import {
  PublishListDialog,
  type PublishListDialogApprovers,
  type PublishListDialogInput,
} from "#/components/dialogs/PublishListDialog";

const publishMutation = graphql`
  mutation PublishTreatmentPlanDialogMutation(
    $input: PublishTreatmentPlanInput!
  ) {
    publishTreatmentPlan(input: $input) {
      documentEdge {
        node {
          id
        }
      }
    }
  }
`;

type Props = {
  children: ReactElement;
  organizationId: string;
  treatmentPlanId: string;
  defaultApprovers: PublishListDialogApprovers;
  onPublished?: (documentId: string) => void;
};

export function PublishTreatmentPlanDialog({
  children,
  organizationId,
  treatmentPlanId,
  defaultApprovers,
  onPublished,
}: Props) {
  const { t } = useTranslation("organizations/findings");
  const [publish, isPublishing] = useMutation<PublishTreatmentPlanDialogMutation>(publishMutation);

  const onPublish = (input: PublishListDialogInput) =>
    new Promise<string | null | undefined>((resolve, reject) => {
      publish({
        variables: {
          input: {
            treatmentPlanId,
            approverIds: input.approverIds,
            minor: input.minor,
          },
        },
        onCompleted: (response) => {
          resolve(response.publishTreatmentPlan?.documentEdge?.node?.id);
        },
        onError: reject,
      });
    });

  return (
    <PublishListDialog
      organizationId={organizationId}
      defaultApprovers={defaultApprovers}
      isPublishing={isPublishing}
      onPublish={onPublish}
      onPublished={onPublished}
      title={t("details.plans.publishDialog.title")}
      publishedMessage={t("details.plans.publishDialog.published")}
      publishError={t("details.plans.publishDialog.error")}
    >
      {children}
    </PublishListDialog>
  );
}
