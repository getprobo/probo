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

package mcp_v1

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/server/api/mcp/v1/types"
	linearsvc "go.probo.inc/probo/pkg/task/sync/linear"
)

func linearPublishToolError(r *Resolver, ctx context.Context, err error) error {
	message, known := linearsvc.LinearPublishClientMessage(err)
	if !known {
		r.logger.ErrorCtx(ctx, "cannot publish task to Linear", log.Error(err))

		return fmt.Errorf("internal error")
	}

	return errors.New(message)
}

func linearSettingsToolError(r *Resolver, ctx context.Context, err error) error {
	switch {
	case errors.Is(err, coredata.ErrResourceNotFound):
		return fmt.Errorf("organization not found")
	case errors.Is(err, linearsvc.ErrLinearNotConnected):
		return fmt.Errorf("linear connector is not connected")
	case errors.Is(err, linearsvc.ErrLinearReconnectRequired):
		return fmt.Errorf("linear connector must be reconnected with write scopes")
	case errors.Is(err, linearsvc.ErrLinearTeamNotFound):
		return fmt.Errorf("linear team was not found")
	case errors.Is(err, linearsvc.ErrLinearProjectNotFound):
		return fmt.Errorf("linear project was not found")
	case errors.Is(err, linearsvc.ErrLinearDefaultTeamRequired):
		return fmt.Errorf("a default Linear team is required")
	case errors.Is(err, linearsvc.ErrLinearSettingsRequired):
		return fmt.Errorf("a Linear team, a project or an issue import status is required")
	default:
		r.logger.ErrorCtx(ctx, "cannot update Linear settings", log.Error(err))

		return fmt.Errorf("internal error")
	}
}

func linearSyncSettingsUpdate(raw json.RawMessage, issueImport *types.LinearIssueImport) (linearsvc.LinearSyncSettingsUpdate, error) {
	teamSet, teamID, err := rawOptionalString(raw, "default_team_id")
	if err != nil {
		return linearsvc.LinearSyncSettingsUpdate{}, err
	}

	projectSet, projectID, err := rawOptionalString(raw, "default_project_id")
	if err != nil {
		return linearsvc.LinearSyncSettingsUpdate{}, err
	}

	update := linearsvc.LinearSyncSettingsUpdate{}
	if teamSet {
		update.DefaultTeamID = &teamID
	}

	if projectSet {
		update.DefaultProjectID = &projectID
	}

	if issueImport != nil {
		if !issueImport.IsValid() {
			return linearsvc.LinearSyncSettingsUpdate{}, fmt.Errorf("issue_import must be ACTIVE or INACTIVE")
		}

		active := *issueImport == types.LinearIssueImportACTIVE
		update.ImportNewIssues = &active
	}

	return update, nil
}

func rawOptionalString(raw json.RawMessage, key string) (bool, *string, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return false, nil, nil
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return false, nil, fmt.Errorf("cannot read tool arguments")
	}

	field, ok := fields[key]
	if !ok {
		return false, nil, nil
	}

	if string(field) == "null" {
		return true, nil, nil
	}

	var value string
	if err := json.Unmarshal(field, &value); err != nil {
		return false, nil, fmt.Errorf("%s must be a string or null", key)
	}

	return true, &value, nil
}

func mcpLinearSettings(settings linearsvc.LinearSettings) *types.LinearSettings {
	status := types.LinearIssueImportINACTIVE
	if settings.ImportNewIssues {
		status = types.LinearIssueImportACTIVE
	}

	var team *types.LinearTeam
	if settings.DefaultTeam != nil {
		team = &types.LinearTeam{
			ID:   settings.DefaultTeam.ID,
			Name: settings.DefaultTeam.Name,
			Key:  settings.DefaultTeam.Key,
		}
	}

	var project *types.LinearProject
	if settings.DefaultProject != nil {
		project = &types.LinearProject{
			ID:   settings.DefaultProject.ID,
			Name: settings.DefaultProject.Name,
		}
	}

	return &types.LinearSettings{
		DefaultTeam:    team,
		DefaultProject: project,
		IssueImport:    &status,
	}
}
