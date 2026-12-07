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

import { type TaskPriority, type TaskState } from "@probo/tasks";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useFragment } from "react-relay";

import type { TaskLinearDraftField_organization$key } from "#/__generated__/core/TaskLinearDraftField_organization.graphql";

import {
  type LinearProjectSelection,
  resolveLinearProject,
} from "../_lib/linearProject";
import { linearTeamLabel } from "../_lib/linearTeamLabel";
import { taskLinearPublishField } from "../variants";

import { LinearIssueCombobox, newLinearIssueId } from "./LinearIssueCombobox";
import { LinearProjectCombobox } from "./LinearProjectCombobox";
import { LinearTeamCombobox } from "./LinearTeamCombobox";

export interface LinearIssueDraft {
  title: string;
  content: string | null;
  state: TaskState | null;
  priority: TaskPriority | null;
}

export interface LinearDraft {
  teamId: string | null;
  issueId: string | null;
  // undefined keeps the server default project, null asks for no project.
  projectId?: string | null;
}

const taskLinearDraftFieldFragment = graphql`
  fragment TaskLinearDraftField_organization on Organization {
    linearSettings @required(action: THROW) {
      defaultTeam {
        id
        name
        key
      }
      defaultProject {
        id
        name
      }
    }
  }
`;

interface LinearDraftOverride {
  teamId: string | null;
  teamLabel: string | null;
  project: LinearProjectSelection | undefined;
  issueId: string;
  issueLabel: string | null;
}

interface TaskLinearDraftFieldProps {
  organizationKey: TaskLinearDraftField_organization$key;
  disabled?: boolean;
  cleared?: boolean;
  onChange: (selection: LinearDraft) => void;
  onIssue?: (issue: LinearIssueDraft) => void;
}

export function TaskLinearDraftField({
  organizationKey,
  disabled,
  cleared = false,
  onChange,
  onIssue,
}: TaskLinearDraftFieldProps) {
  const organization = useFragment(taskLinearDraftFieldFragment, organizationKey);
  const defaultTeam = organization.linearSettings.defaultTeam;
  const defaultProject = organization.linearSettings.defaultProject;
  const { t } = useTranslation("organizations/tasks");
  const [override, setOverride] = useState<LinearDraftOverride | null>(null);
  const { root } = taskLinearPublishField();
  const newIssueLabel = t("detailsPage.linear.newIssue");
  const draft = cleared
    ? {
        teamId: null,
        teamLabel: null,
        project: undefined,
        issueId: newLinearIssueId,
        issueLabel: null,
      }
    : override;
  const teamId = draft === null ? (defaultTeam?.id ?? null) : draft.teamId;
  const teamLabel = draft === null
    ? (defaultTeam == null
        ? null
        : linearTeamLabel({ name: defaultTeam.name, key: defaultTeam.key }))
    : draft.teamLabel;
  const issueId = draft?.issueId ?? newLinearIssueId;
  const issueLabel = draft?.issueLabel ?? null;
  const projectSelection = draft?.project;
  const project = resolveLinearProject(
    projectSelection,
    teamId != null && teamId === defaultTeam?.id ? (defaultProject ?? null) : null,
  );

  function emit(
    nextTeamId: string | null,
    nextIssueId: string,
    nextProject: LinearProjectSelection | undefined,
  ) {
    onChange({
      teamId: nextTeamId,
      issueId: nextIssueId === newLinearIssueId ? null : nextIssueId,
      ...(nextProject === undefined
        ? {}
        : { projectId: nextProject === "none" ? null : nextProject.id }),
    });
  }

  return (
    <div className={root()}>
      <LinearTeamCombobox
        selectedId={teamId}
        selectedLabel={teamLabel ?? t("detailsPage.linear.chooseTeam")}
        ariaLabel={t("detailsPage.linear.team")}
        placeholder={t("detailsPage.linear.searchTeam")}
        disabled={disabled}
        noneLabel={t("detailsPage.linear.noTeam")}
        onClear={() => {
          setOverride({
            teamId: null,
            teamLabel: null,
            project: undefined,
            issueId: newLinearIssueId,
            issueLabel: null,
          });
          emit(null, newLinearIssueId, undefined);
        }}
        onSelect={(team) => {
          setOverride({
            teamId: team.id,
            teamLabel: linearTeamLabel({ name: team.name, key: team.key }),
            project: undefined,
            issueId: newLinearIssueId,
            issueLabel: null,
          });
          emit(team.id, newLinearIssueId, undefined);
        }}
      />
      <LinearProjectCombobox
        teamId={teamId}
        selectedId={project?.id ?? null}
        selectedLabel={project?.name ?? t("detailsPage.linear.noProject")}
        ariaLabel={t("detailsPage.linear.project")}
        placeholder={t("detailsPage.linear.searchProject")}
        noneLabel={t("detailsPage.linear.noProject")}
        disabled={disabled}
        onSelect={(selected) => {
          setOverride({
            teamId,
            teamLabel,
            project: selected,
            issueId: newLinearIssueId,
            issueLabel: null,
          });
          emit(teamId, newLinearIssueId, selected);
        }}
        onClear={() => {
          setOverride({
            teamId,
            teamLabel,
            project: "none",
            issueId: newLinearIssueId,
            issueLabel: null,
          });
          emit(teamId, newLinearIssueId, "none");
        }}
      />
      <LinearIssueCombobox
        teamId={teamId}
        projectId={project?.id ?? null}
        selectedId={issueId}
        selectedLabel={
          teamId == null
            ? t("detailsPage.linear.chooseIssue")
            : issueId === newLinearIssueId
              ? newIssueLabel
              : (issueLabel ?? newIssueLabel)
        }
        disabled={disabled}
        onSelect={(issue) => {
          setOverride({
            teamId,
            teamLabel,
            project: projectSelection,
            issueId: issue.id,
            issueLabel: `${issue.identifier} ${issue.title}`,
          });
          emit(teamId, issue.id, projectSelection);
          onIssue?.({
            title: issue.title,
            content: issue.content,
            state: issue.state,
            priority: issue.priority,
          });
        }}
        onNewIssue={() => {
          setOverride({
            teamId,
            teamLabel,
            project: projectSelection,
            issueId: newLinearIssueId,
            issueLabel: null,
          });
          emit(teamId, newLinearIssueId, projectSelection);
        }}
      />
    </div>
  );
}
