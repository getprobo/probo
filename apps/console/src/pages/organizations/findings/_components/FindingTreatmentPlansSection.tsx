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

import { PlusIcon } from "@phosphor-icons/react";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { TextField } from "@probo/ui/src/v2/form/TextField";
import { Heading } from "@probo/ui/src/v2/typography/Heading";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, usePaginationFragment } from "react-relay";

import type { FindingTreatmentPlansSection_finding$key } from "#/__generated__/core/FindingTreatmentPlansSection_finding.graphql";
import type { FindingTreatmentPlansSectionCreateMutation } from "#/__generated__/core/FindingTreatmentPlansSectionCreateMutation.graphql";
import type { FindingTreatmentPlansSectionPaginationQuery } from "#/__generated__/core/FindingTreatmentPlansSectionPaginationQuery.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { useMutation } from "#/lib/relay/useMutation";

import { FindingTreatmentPlanItem } from "./FindingTreatmentPlanItem";
import { treatmentPlans } from "./variants";

const findingTreatmentPlansSectionFragment = graphql`
  fragment FindingTreatmentPlansSection_finding on Finding
  @refetchable(queryName: "FindingTreatmentPlansSectionPaginationQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 20 }
    after: { type: "CursorKey" }
  ) {
    id
    canCreatePlan: permission(action: "core:treatment-plan:create")
    treatmentPlans(first: $first, after: $after)
      @connection(key: "FindingTreatmentPlansSection_treatmentPlans") @required(action: THROW) {
      __id
      edges {
        node {
          id
          ...FindingTreatmentPlanItem_plan
        }
      }
    }
  }
`;

const createPlanMutation = graphql`
  mutation FindingTreatmentPlansSectionCreateMutation(
    $input: CreateTreatmentPlanInput!
    $connections: [ID!]!
  ) {
    createTreatmentPlan(input: $input) {
      treatmentPlanEdge @appendEdge(connections: $connections) {
        node {
          id
          ...FindingTreatmentPlanItem_plan
        }
      }
    }
  }
`;

interface FindingTreatmentPlansSectionProps {
  findingKey: FindingTreatmentPlansSection_finding$key;
}

export function FindingTreatmentPlansSection({
  findingKey,
}: FindingTreatmentPlansSectionProps) {
  const { t } = useTranslation("organizations/findings");
  const organizationId = useOrganizationId();
  const {
    data: finding,
    loadNext,
    hasNext,
    isLoadingNext,
  } = usePaginationFragment<
    FindingTreatmentPlansSectionPaginationQuery,
    FindingTreatmentPlansSection_finding$key
  >(findingTreatmentPlansSectionFragment, findingKey);
  const [createPlan, isCreating] = useMutation<FindingTreatmentPlansSectionCreateMutation>(
    createPlanMutation,
    { errorToast: t("details.plans.createError") },
  );
  const [title, setTitle] = useState("");
  const { plans, createForm, section, intro } = treatmentPlans();
  const connectionId = finding.treatmentPlans.__id;
  const items = finding.treatmentPlans.edges.map(edge => edge.node);

  async function submit() {
    const trimmed = title.trim();
    if (trimmed === "") {
      return;
    }
    try {
      await createPlan({
        variables: {
          input: { organizationId, findingId: finding.id, title: trimmed },
          connections: [connectionId],
        },
      });
      setTitle("");
    } catch {
      // The mutation hook already reported the failure.
    }
  }

  return (
    <section className={section()}>
      <div className={intro()}>
        <Heading level={2} size={3} weight="medium" highContrast>
          {t("details.plans.title")}
        </Heading>
        <Text size={2} color="faint">{t("details.plans.hint")}</Text>
      </div>
      {items.length === 0
        ? <Text size={2} color="faint">{t("details.plans.empty")}</Text>
        : (
            <div className={plans()}>
              {items.map(plan => (
                <FindingTreatmentPlanItem
                  key={plan.id}
                  planKey={plan}
                  connectionId={connectionId}
                />
              ))}
            </div>
          )}
      {hasNext && (
        <Button
          variant="soft"
          color="neutral"
          disabled={isLoadingNext}
          onClick={() => loadNext(20)}
        >
          {t("details.plans.loadMore")}
        </Button>
      )}
      {finding.canCreatePlan && (
        <form
          className={createForm()}
          onSubmit={(event) => {
            event.preventDefault();
            void submit();
          }}
        >
          <TextField
            className="min-w-0 flex-1"
            value={title}
            aria-label={t("details.plans.newTitle")}
            placeholder={t("details.plans.newTitle")}
            disabled={isCreating}
            onValueChange={setTitle}
          />
          <Button
            type="submit"
            variant="soft"
            iconStart={<PlusIcon />}
            disabled={title.trim() === ""}
            loading={isCreating}
          >
            {t("details.plans.add")}
          </Button>
        </form>
      )}
    </section>
  );
}
