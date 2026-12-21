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

import { FileTextIcon, PlusIcon, TrashIcon, UploadSimpleIcon, XIcon } from "@phosphor-icons/react";
import { dateFormat } from "@probo/i18n";
import { TaskStateIcon } from "@probo/tasks";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { ConfirmDialog } from "@probo/ui/src/v2/Dialog/ConfirmDialog";
import { Dialog } from "@probo/ui/src/v2/Dialog/Dialog";
import { DialogBody } from "@probo/ui/src/v2/Dialog/DialogBody";
import { DialogFooter } from "@probo/ui/src/v2/Dialog/DialogFooter";
import { DialogHeader } from "@probo/ui/src/v2/Dialog/DialogHeader";
import { DialogPopup } from "@probo/ui/src/v2/Dialog/DialogPopup";
import { DialogTitle } from "@probo/ui/src/v2/Dialog/DialogTitle";
import { Field } from "@probo/ui/src/v2/form/Field";
import { IconButton } from "@probo/ui/src/v2/IconButton/IconButton";
import { Link } from "@probo/ui/src/v2/Link/Link";
import { ProgressBar } from "@probo/ui/src/v2/ProgressBar/ProgressBar";
import { Select } from "@probo/ui/src/v2/Select/Select";
import { SelectItem } from "@probo/ui/src/v2/Select/SelectItem";
import { SelectList } from "@probo/ui/src/v2/Select/SelectList";
import { SelectPopup } from "@probo/ui/src/v2/Select/SelectPopup";
import { SelectTrigger } from "@probo/ui/src/v2/Select/SelectTrigger";
import { Tooltip } from "@probo/ui/src/v2/Tooltip/Tooltip";
import { TooltipPopup } from "@probo/ui/src/v2/Tooltip/TooltipPopup";
import { TooltipTrigger } from "@probo/ui/src/v2/Tooltip/TooltipTrigger";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { type FormEvent, Suspense, useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useFragment, useLazyLoadQuery } from "react-relay";
import { useNavigate } from "react-router";

import type { FindingTreatmentPlanItem_plan$key } from "#/__generated__/core/FindingTreatmentPlanItem_plan.graphql";
import type {
  FindingTreatmentPlanItem_tasks$key,
  TreatmentPlanTaskType,
} from "#/__generated__/core/FindingTreatmentPlanItem_tasks.graphql";
import type { FindingTreatmentPlanItemDeleteMutation } from "#/__generated__/core/FindingTreatmentPlanItemDeleteMutation.graphql";
import type { FindingTreatmentPlanItemLinkMutation } from "#/__generated__/core/FindingTreatmentPlanItemLinkMutation.graphql";
import type { FindingTreatmentPlanItemTasksQuery } from "#/__generated__/core/FindingTreatmentPlanItemTasksQuery.graphql";
import type { FindingTreatmentPlanItemUnlinkMutation } from "#/__generated__/core/FindingTreatmentPlanItemUnlinkMutation.graphql";
import type { FindingTreatmentPlanItemUpdateTaskTypeMutation } from "#/__generated__/core/FindingTreatmentPlanItemUpdateTaskTypeMutation.graphql";
import { useOrganizationId } from "#/hooks/useOrganizationId";
import { useMutation } from "#/lib/relay/useMutation";
import { taskDetailsPath } from "#/pages/organizations/tasks/_lib/taskPath";

import { findingDocumentPath } from "../_lib/findingPath";
import { PublishTreatmentPlanDialog } from "../dialogs/PublishTreatmentPlanDialog";

import { FindingTaskCombobox, type FindingTaskOption } from "./FindingTaskCombobox";
import { treatmentPlans } from "./variants";

// Tasks are a separate fragment, loaded only for viewers with core:task:list.
// Selecting them for other roles fails the whole plan with FORBIDDEN.
const planFragment = graphql`
  fragment FindingTreatmentPlanItem_plan on TreatmentPlan {
    id
    title
    description
    dueDate
    owner {
      id
      fullName
    }
    document {
      id
      defaultApprovers @required(action: THROW) {
        ...PublishListDialog_approver
      }
    }
    canDelete: permission(action: "core:treatment-plan:delete")
    canPublish: permission(action: "core:treatment-plan:publish")
    canListTasks: permission(action: "core:task:list")
  }
`;

const tasksFragment = graphql`
  fragment FindingTreatmentPlanItem_tasks on TreatmentPlan {
    id
    canLinkTask: permission(action: "core:treatment-plan:create-task-mapping")
    canUpdateTaskMapping: permission(action: "core:treatment-plan:update-task-mapping")
    canUnlinkTask: permission(action: "core:treatment-plan:delete-task-mapping")
    tasks(first: 50, orderBy: { field: CREATED_AT, direction: ASC }) @required(action: THROW) {
      edges {
        type
        node {
          id
          name
          state
        }
      }
    }
    totalTasks: tasks(first: 0) @required(action: THROW) {
      totalCount @required(action: THROW)
    }
    doneTasks: tasks(first: 0, filter: { state: DONE }) @required(action: THROW) {
      totalCount @required(action: THROW)
    }
    inProgressTasks: tasks(first: 0, filter: { state: IN_PROGRESS }) @required(action: THROW) {
      totalCount @required(action: THROW)
    }
  }
`;

const tasksQuery = graphql`
  query FindingTreatmentPlanItemTasksQuery($planId: ID!) {
    node(id: $planId) {
      __typename
      ... on TreatmentPlan {
        ...FindingTreatmentPlanItem_tasks
      }
    }
  }
`;

const deletePlanMutation = graphql`
  mutation FindingTreatmentPlanItemDeleteMutation(
    $input: DeleteTreatmentPlanInput!
    $connections: [ID!]!
  ) {
    deleteTreatmentPlan(input: $input) {
      deletedTreatmentPlanId @deleteEdge(connections: $connections)
    }
  }
`;

const linkTaskMutation = graphql`
  mutation FindingTreatmentPlanItemLinkMutation(
    $input: CreateTreatmentPlanTaskMappingInput!
  ) {
    createTreatmentPlanTaskMapping(input: $input) {
      treatmentPlanEdge {
        node {
          ...FindingTreatmentPlanItem_tasks
        }
      }
    }
  }
`;

const updateTaskTypeMutation = graphql`
  mutation FindingTreatmentPlanItemUpdateTaskTypeMutation(
    $input: UpdateTreatmentPlanTaskMappingInput!
  ) {
    updateTreatmentPlanTaskMapping(input: $input) {
      treatmentPlan {
        ...FindingTreatmentPlanItem_tasks
      }
    }
  }
`;

const unlinkTaskMutation = graphql`
  mutation FindingTreatmentPlanItemUnlinkMutation(
    $input: DeleteTreatmentPlanTaskMappingInput!
  ) {
    deleteTreatmentPlanTaskMapping(input: $input) {
      treatmentPlan {
        ...FindingTreatmentPlanItem_tasks
      }
    }
  }
`;

interface FindingTreatmentPlanItemProps {
  planKey: FindingTreatmentPlanItem_plan$key;
  connectionId: string;
}

export function FindingTreatmentPlanItem({
  planKey,
  connectionId,
}: FindingTreatmentPlanItemProps) {
  const { t, i18n } = useTranslation("organizations/findings");
  const organizationId = useOrganizationId();
  const navigate = useNavigate();
  const plan = useFragment<FindingTreatmentPlanItem_plan$key>(planFragment, planKey);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [deletePlan, isDeleting] = useMutation<FindingTreatmentPlanItemDeleteMutation>(
    deletePlanMutation,
    { errorToast: t("details.plans.deleteError") },
  );
  const {
    plan: planSlot,
    header,
    meta,
    description,
    heading,
  } = treatmentPlans();

  const metaParts = [
    plan.owner?.fullName,
    plan.dueDate
      ? t("details.plans.due", { date: dateFormat(i18n.language, plan.dueDate, { dateStyle: "medium" }) })
      : null,
  ].filter(part => part != null && part !== "");

  return (
    <div className={planSlot()}>
      <div className={header()}>
        <div className={heading()}>
          <Text size={3} weight="medium">{plan.title}</Text>
          {metaParts.length > 0 && (
            <Text size={1} color="faint" className={meta()}>{metaParts.join(" · ")}</Text>
          )}
        </div>
        <div className="flex items-center gap-1">
          {plan.document && (
            <Tooltip>
              <TooltipTrigger
                render={(
                  <IconButton
                    size={1}
                    variant="ghost"
                    color="neutral"
                    aria-label={t("details.plans.viewDocument")}
                    onClick={() => {
                      void navigate(findingDocumentPath(organizationId, plan.document!.id));
                    }}
                  >
                    <FileTextIcon />
                  </IconButton>
                )}
              />
              <TooltipPopup>{t("details.plans.viewDocument")}</TooltipPopup>
            </Tooltip>
          )}
          {plan.canPublish && (
            <Tooltip>
              <PublishTreatmentPlanDialog
                organizationId={organizationId}
                treatmentPlanId={plan.id}
                defaultApprovers={plan.document?.defaultApprovers ?? []}
                onPublished={(documentId) => {
                  void navigate(findingDocumentPath(organizationId, documentId));
                }}
              >
                <TooltipTrigger
                  render={(
                    <IconButton
                      size={1}
                      variant="ghost"
                      color="neutral"
                      aria-label={t("details.plans.publish")}
                    >
                      <UploadSimpleIcon />
                    </IconButton>
                  )}
                />
              </PublishTreatmentPlanDialog>
              <TooltipPopup>{t("details.plans.publish")}</TooltipPopup>
            </Tooltip>
          )}
          {plan.canDelete && (
            <Tooltip>
              <TooltipTrigger
                render={(
                  <IconButton
                    size={1}
                    variant="ghost"
                    color="neutral"
                    aria-label={t("details.plans.delete")}
                    disabled={isDeleting}
                    onClick={() => setDeleteOpen(true)}
                  >
                    <TrashIcon />
                  </IconButton>
                )}
              />
              <TooltipPopup>{t("details.plans.delete")}</TooltipPopup>
            </Tooltip>
          )}
        </div>
      </div>
      <ConfirmDialog
        open={deleteOpen}
        title={t("details.plans.delete")}
        description={t("details.plans.deleteConfirmation", { title: plan.title })}
        cancelLabel={t("details.plans.cancel")}
        confirmLabel={t("details.plans.delete")}
        confirmIcon={<TrashIcon />}
        loading={isDeleting}
        onOpenChange={setDeleteOpen}
        onConfirm={() => {
          void deletePlan({
            variables: {
              input: { treatmentPlanId: plan.id },
              connections: [connectionId],
            },
          }).catch(() => {
            // The mutation hook already reported the failure.
          });
        }}
      />
      {plan.description && (
        <Text size={1} className={description()}>{plan.description}</Text>
      )}
      {plan.canListTasks && (
        <Suspense fallback={null}>
          <FindingTreatmentPlanTasksLoader planId={plan.id} />
        </Suspense>
      )}
    </div>
  );
}

function FindingTreatmentPlanTasksLoader({ planId }: { planId: string }) {
  const data = useLazyLoadQuery<FindingTreatmentPlanItemTasksQuery>(
    tasksQuery,
    { planId },
    { fetchPolicy: "store-and-network" },
  );
  const planKey = data.node?.__typename === "TreatmentPlan" ? data.node : null;
  if (planKey == null) {
    return null;
  }

  return <FindingTreatmentPlanTasks planKey={planKey} />;
}

function FindingTreatmentPlanTasks({ planKey }: { planKey: FindingTreatmentPlanItem_tasks$key }) {
  const { t } = useTranslation("organizations/findings");
  const organizationId = useOrganizationId();
  const plan = useFragment<FindingTreatmentPlanItem_tasks$key>(tasksFragment, planKey);
  const [linkDialogOpen, setLinkDialogOpen] = useState(false);
  const [selectedTask, setSelectedTask] = useState<FindingTaskOption | null>(null);
  const [newTaskType, setNewTaskType] = useState<TreatmentPlanTaskType>("CORRECTIVE_ACTION");
  const [linkTask, isLinking] = useMutation<FindingTreatmentPlanItemLinkMutation>(
    linkTaskMutation,
    { errorToast: t("details.plans.linkError") },
  );
  const [updateTaskType, isUpdatingType] = useMutation<FindingTreatmentPlanItemUpdateTaskTypeMutation>(
    updateTaskTypeMutation,
    { errorToast: t("details.plans.updateTaskTypeError") },
  );
  const [unlinkTask, isUnlinking] = useMutation<FindingTreatmentPlanItemUnlinkMutation>(
    unlinkTaskMutation,
    { errorToast: t("details.plans.unlinkError") },
  );
  const {
    group,
    tasks: tasksList,
    tasksFooter,
    taskRow,
    taskName,
    taskTypeTrigger,
    linkTaskForm,
    progressRow,
    progressMeter,
    progressCount,
  } = treatmentPlans();
  const taskEdges = plan.tasks.edges;
  const linkedIds = new Set(taskEdges.map(edge => edge.node.id));
  const busy = isLinking || isUpdatingType || isUnlinking;
  const progress = {
    total: plan.totalTasks.totalCount,
    done: plan.doneTasks.totalCount,
    inProgress: plan.inProgressTasks.totalCount,
  };
  const progressSummary = progress.total === 0
    ? t("details.plans.progressEmpty")
    : t("details.plans.progressSummary", { done: progress.done, total: progress.total });

  const taskTypeLabel = (value: TreatmentPlanTaskType) =>
    value === "EFFECTIVENESS_CHECK"
      ? t("details.plans.taskTypes.effectivenessCheck")
      : t("details.plans.taskTypes.correctiveAction");

  function handleLinkDialogOpenChange(next: boolean) {
    if (!next) {
      setSelectedTask(null);
      setNewTaskType("CORRECTIVE_ACTION");
    }
    setLinkDialogOpen(next);
  }

  function handleLinkSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (selectedTask == null) {
      return;
    }
    void linkTask({
      variables: {
        input: {
          treatmentPlanId: plan.id,
          taskId: selectedTask.id,
          type: newTaskType,
        },
      },
    })
      .then(() => {
        handleLinkDialogOpenChange(false);
      })
      .catch(() => {
        // The mutation hook already reported the failure.
      });
  }

  return (
    <>
      <div className={group()}>
        <Text size={1} weight="medium">{t("details.plans.progress")}</Text>
        <div className={progressRow()}>
          <ProgressBar
            className={progressMeter()}
            aria-label={progressSummary}
            total={progress.total}
            segments={[
              { value: progress.done, color: "green" },
              { value: progress.inProgress, color: "amber" },
            ]}
          />
          <Text size={1} color="faint" className={progressCount()}>{progressSummary}</Text>
        </div>
      </div>
      <div className={group()}>
        <Text size={1} weight="medium">{t("details.plans.tasks")}</Text>
        {taskEdges.length === 0
          ? <Text size={1} color="faint">{t("details.plans.noTasks")}</Text>
          : (
              <div className={tasksList()}>
                {taskEdges.map(({ node: task, type }) => (
                  <div key={task.id} className={taskRow()}>
                    <TaskStateIcon state={task.state} />
                    <Link
                      size={1}
                      color="neutral"
                      title={task.name}
                      className={taskName()}
                      to={taskDetailsPath(organizationId, task.id)}
                    >
                      {task.name}
                    </Link>
                    <Select
                      value={type}
                      disabled={!plan.canUpdateTaskMapping || busy}
                      onValueChange={(next) => {
                        if (next === "CORRECTIVE_ACTION" || next === "EFFECTIVENESS_CHECK") {
                          void updateTaskType({
                            variables: {
                              input: {
                                treatmentPlanId: plan.id,
                                taskId: task.id,
                                type: next,
                              },
                            },
                          }).catch(() => {
                            // The mutation hook already reported the failure.
                          });
                        }
                      }}
                    >
                      <SelectTrigger
                        aria-label={t("details.plans.taskType")}
                        size={1}
                        variant="ghost"
                        className={taskTypeTrigger()}
                      >
                        {taskTypeLabel(type)}
                      </SelectTrigger>
                      <SelectPopup>
                        <SelectList>
                          <SelectItem value="CORRECTIVE_ACTION">
                            {t("details.plans.taskTypes.correctiveAction")}
                          </SelectItem>
                          <SelectItem value="EFFECTIVENESS_CHECK">
                            {t("details.plans.taskTypes.effectivenessCheck")}
                          </SelectItem>
                        </SelectList>
                      </SelectPopup>
                    </Select>
                    {plan.canUnlinkTask && (
                      <IconButton
                        size={1}
                        variant="ghost"
                        color="neutral"
                        aria-label={t("details.plans.unlinkTask")}
                        disabled={busy}
                        onClick={() => {
                          void unlinkTask({
                            variables: {
                              input: { treatmentPlanId: plan.id, taskId: task.id },
                            },
                          }).catch(() => {
                            // The mutation hook already reported the failure.
                          });
                        }}
                      >
                        <XIcon />
                      </IconButton>
                    )}
                  </div>
                ))}
              </div>
            )}
        {plan.canLinkTask && (
          <div className={tasksFooter()}>
            <Button
              size={1}
              variant="soft"
              color="neutral"
              disabled={busy}
              onClick={() => setLinkDialogOpen(true)}
            >
              <PlusIcon />
              {t("details.plans.linkTask")}
            </Button>
          </div>
        )}
      </div>
      {plan.canLinkTask && (
        <Dialog open={linkDialogOpen} onOpenChange={handleLinkDialogOpenChange}>
          <DialogPopup>
            <DialogHeader>
              <DialogTitle>{t("details.plans.linkTask")}</DialogTitle>
            </DialogHeader>
            <form className={linkTaskForm()} onSubmit={handleLinkSubmit}>
              <DialogBody>
                <div className={linkTaskForm()}>
                  <Field label={t("details.plans.task")} required>
                    <FindingTaskCombobox
                      excludeIds={linkedIds}
                      selected={selectedTask}
                      disabled={isLinking}
                      onSelect={setSelectedTask}
                    />
                  </Field>
                  <Field label={t("details.plans.taskType")} required>
                    <Select
                      value={newTaskType}
                      disabled={isLinking}
                      onValueChange={(next) => {
                        if (next === "CORRECTIVE_ACTION" || next === "EFFECTIVENESS_CHECK") {
                          setNewTaskType(next);
                        }
                      }}
                    >
                      <SelectTrigger aria-label={t("details.plans.taskType")}>
                        {taskTypeLabel(newTaskType)}
                      </SelectTrigger>
                      <SelectPopup>
                        <SelectList>
                          <SelectItem value="CORRECTIVE_ACTION">
                            {t("details.plans.taskTypes.correctiveAction")}
                          </SelectItem>
                          <SelectItem value="EFFECTIVENESS_CHECK">
                            {t("details.plans.taskTypes.effectivenessCheck")}
                          </SelectItem>
                        </SelectList>
                      </SelectPopup>
                    </Select>
                  </Field>
                </div>
              </DialogBody>
              <DialogFooter>
                <Button
                  type="button"
                  variant="soft"
                  color="neutral"
                  disabled={isLinking}
                  onClick={() => handleLinkDialogOpenChange(false)}
                >
                  {t("details.plans.cancel")}
                </Button>
                <Button
                  type="submit"
                  disabled={selectedTask == null}
                  loading={isLinking}
                >
                  {t("details.plans.linkTaskSubmit")}
                </Button>
              </DialogFooter>
            </form>
          </DialogPopup>
        </Dialog>
      )}
    </>
  );
}
