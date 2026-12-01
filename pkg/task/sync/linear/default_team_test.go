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

package linear

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	linear "go.probo.inc/probo/pkg/task/sync/linear/client"
)

func TestApplyLinearDefaultTeam(t *testing.T) {
	t.Parallel()

	tenantID := gid.NewTenantID()
	staleID := gid.New(tenantID, coredata.ConnectorEntityType)
	chosenID := gid.New(tenantID, coredata.ConnectorEntityType)
	team := &linear.Team{ID: "team-1", Name: "Platform", Key: "PLAT"}

	t.Run("stores the team on the chosen connector and clears the others", func(t *testing.T) {
		t.Parallel()

		stale := &coredata.Connector{ID: staleID}
		require.NoError(t, stale.SetSettings(&coredata.LinearSyncConnectorSettings{
			DefaultTeamID:   "old",
			DefaultTeamName: "Old",
			DefaultTeamKey:  "OLD",
		}))

		chosen := &coredata.Connector{ID: chosenID}
		connectors := []*coredata.Connector{stale, chosen}

		require.NoError(t, applyLinearDefaultTeam(connectors, chosenID, team, linearConnectorIdentity{
			OrganizationID: "org-1",
			AppActorID:     "app-1",
		}))

		staleSettings, err := coredata.ConnectorSettings[coredata.LinearSyncConnectorSettings](stale)
		require.NoError(t, err)
		assert.Empty(t, staleSettings.DefaultTeamID)
		assert.Empty(t, stale.RawSettings)

		chosenSettings, err := coredata.ConnectorSettings[coredata.LinearSyncConnectorSettings](chosen)
		require.NoError(t, err)
		assert.Equal(t, team.ID, chosenSettings.DefaultTeamID)
		assert.Equal(t, team.Name, chosenSettings.DefaultTeamName)
		assert.Equal(t, team.Key, chosenSettings.DefaultTeamKey)
		assert.Equal(t, "org-1", chosenSettings.LinearOrganizationID)
		assert.Equal(t, "app-1", chosenSettings.LinearAppActorID)
		assert.False(t, chosenSettings.ImportNewIssues)
	})

	t.Run("keeps issue import when the team changes", func(t *testing.T) {
		t.Parallel()

		chosen := &coredata.Connector{ID: chosenID}
		require.NoError(t, chosen.SetSettings(&coredata.LinearSyncConnectorSettings{
			DefaultTeamID:   "old",
			ImportNewIssues: true,
		}))

		require.NoError(t, applyLinearDefaultTeam([]*coredata.Connector{chosen}, chosenID, team, linearConnectorIdentity{
			OrganizationID: "org-1",
			AppActorID:     "app-1",
		}))

		settings, err := coredata.ConnectorSettings[coredata.LinearSyncConnectorSettings](chosen)
		require.NoError(t, err)
		assert.Equal(t, team.ID, settings.DefaultTeamID)
		assert.True(t, settings.ImportNewIssues)

		require.NoError(t, setImportNewIssues(chosen, false))

		settings, err = coredata.ConnectorSettings[coredata.LinearSyncConnectorSettings](chosen)
		require.NoError(t, err)
		assert.Equal(t, team.ID, settings.DefaultTeamID)
		assert.False(t, settings.ImportNewIssues)
	})

	t.Run("clears every connector when no team is chosen", func(t *testing.T) {
		t.Parallel()

		first := &coredata.Connector{ID: staleID}
		require.NoError(t, first.SetSettings(&coredata.LinearSyncConnectorSettings{
			DefaultTeamID: "old",
		}))

		second := &coredata.Connector{ID: chosenID}
		require.NoError(t, second.SetSettings(&coredata.LinearSyncConnectorSettings{
			DefaultTeamID: "other",
		}))

		require.NoError(t, applyLinearDefaultTeam([]*coredata.Connector{first, second}, gid.GID{}, nil, linearConnectorIdentity{}))

		for _, connector := range []*coredata.Connector{first, second} {
			settings, err := coredata.ConnectorSettings[coredata.LinearSyncConnectorSettings](connector)
			require.NoError(t, err)
			assert.Empty(t, settings.DefaultTeamID)
			assert.Empty(t, connector.RawSettings)
		}
	})

	t.Run("clears the default project when the team changes", func(t *testing.T) {
		t.Parallel()

		chosen := &coredata.Connector{ID: chosenID}
		require.NoError(t, chosen.SetSettings(&coredata.LinearSyncConnectorSettings{
			DefaultTeamID:      "old",
			DefaultProjectID:   "project-1",
			DefaultProjectName: "Compliance",
		}))

		require.NoError(t, applyLinearDefaultTeam([]*coredata.Connector{chosen}, chosenID, team, linearConnectorIdentity{}))

		settings, err := coredata.ConnectorSettings[coredata.LinearSyncConnectorSettings](chosen)
		require.NoError(t, err)
		assert.Equal(t, team.ID, settings.DefaultTeamID)
		assert.Empty(t, settings.DefaultProjectID)
		assert.Empty(t, settings.DefaultProjectName)
	})

	t.Run("keeps the default project when the same team is saved again", func(t *testing.T) {
		t.Parallel()

		chosen := &coredata.Connector{ID: chosenID}
		require.NoError(t, chosen.SetSettings(&coredata.LinearSyncConnectorSettings{
			DefaultTeamID:      team.ID,
			DefaultProjectID:   "project-1",
			DefaultProjectName: "Compliance",
		}))

		require.NoError(t, applyLinearDefaultTeam([]*coredata.Connector{chosen}, chosenID, team, linearConnectorIdentity{}))

		settings, err := coredata.ConnectorSettings[coredata.LinearSyncConnectorSettings](chosen)
		require.NoError(t, err)
		assert.Equal(t, "project-1", settings.DefaultProjectID)
		assert.Equal(t, "Compliance", settings.DefaultProjectName)
	})
}

func TestSetLinearDefaultProject(t *testing.T) {
	t.Parallel()

	connector := &coredata.Connector{ID: gid.New(gid.NewTenantID(), coredata.ConnectorEntityType)}
	require.NoError(t, connector.SetSettings(&coredata.LinearSyncConnectorSettings{
		DefaultTeamID:   "team-1",
		ImportNewIssues: true,
	}))

	require.NoError(t, setLinearDefaultProject(connector, &linear.Project{ID: "project-1", Name: "Compliance"}))

	settings, err := coredata.ConnectorSettings[coredata.LinearSyncConnectorSettings](connector)
	require.NoError(t, err)
	assert.Equal(t, "project-1", settings.DefaultProjectID)
	assert.Equal(t, "Compliance", settings.DefaultProjectName)
	assert.Equal(t, "team-1", settings.DefaultTeamID)
	assert.True(t, settings.ImportNewIssues)

	require.NoError(t, setLinearDefaultProject(connector, nil))

	settings, err = coredata.ConnectorSettings[coredata.LinearSyncConnectorSettings](connector)
	require.NoError(t, err)
	assert.Empty(t, settings.DefaultProjectID)
	assert.Empty(t, settings.DefaultProjectName)
	assert.Equal(t, "team-1", settings.DefaultTeamID)
	assert.True(t, settings.ImportNewIssues)
}

func TestDefaultTeamConnector(t *testing.T) {
	t.Parallel()

	tenantID := gid.NewTenantID()

	withoutTeam := &coredata.Connector{ID: gid.New(tenantID, coredata.ConnectorEntityType)}
	withTeam := &coredata.Connector{ID: gid.New(tenantID, coredata.ConnectorEntityType)}
	require.NoError(t, withTeam.SetSettings(&coredata.LinearSyncConnectorSettings{DefaultTeamID: "team-1"}))

	chosen, settings, err := defaultTeamConnector([]*coredata.Connector{withoutTeam, withTeam})
	require.NoError(t, err)
	assert.Same(t, withTeam, chosen)
	assert.Equal(t, "team-1", settings.DefaultTeamID)

	chosen, _, err = defaultTeamConnector([]*coredata.Connector{withoutTeam})
	require.NoError(t, err)
	assert.Nil(t, chosen)
}

func TestResolveLinearDefaultProject(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Variables map[string]any `json:"variables"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)

			return
		}

		nodes := []map[string]any{}
		if req.Variables["teamId"] == "team-1" && req.Variables["projectId"] == "project-1" {
			nodes = append(nodes, map[string]any{"id": "project-1", "name": "Compliance"})
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"team": map[string]any{"projects": map[string]any{"nodes": nodes}},
			},
		})
	}))
	t.Cleanup(server.Close)

	client := linear.NewClient(server.Client(), server.URL)
	ctx := context.Background()

	project, err := resolveLinearDefaultProject(ctx, client, "team-1", nil)
	require.NoError(t, err)
	assert.Nil(t, project)

	project, err = resolveLinearDefaultProject(ctx, client, "team-1", new("  "))
	require.NoError(t, err)
	assert.Nil(t, project)

	project, err = resolveLinearDefaultProject(ctx, client, "team-1", new(" project-1 "))
	require.NoError(t, err)
	require.NotNil(t, project)
	assert.Equal(t, "Compliance", project.Name)

	_, err = resolveLinearDefaultProject(ctx, client, "team-1", new("project-2"))
	require.ErrorIs(t, err, ErrLinearProjectNotFound)
}

func TestUpdateLinearDefaultProjectWithoutDefaultTeam(t *testing.T) {
	t.Parallel()

	tenantID := gid.NewTenantID()
	connector := &coredata.Connector{ID: gid.New(tenantID, coredata.ConnectorEntityType)}
	require.NoError(t, connector.SetSettings(&coredata.LinearSyncConnectorSettings{}))

	connectors := []*coredata.Connector{connector}
	service := &Service{}
	ctx := context.Background()

	t.Run("clearing the project is a no-op", func(t *testing.T) {
		t.Parallel()

		require.NoError(t, service.updateLinearDefaultProject(ctx, nil, connectors, new(" "), nil))
	})

	t.Run("clearing the project while disabling import succeeds", func(t *testing.T) {
		t.Parallel()

		require.NoError(t, service.updateLinearDefaultProject(ctx, nil, connectors, nil, new(false)))
	})

	t.Run("clearing the project while activating import needs a team", func(t *testing.T) {
		t.Parallel()

		err := service.updateLinearDefaultProject(ctx, nil, connectors, nil, new(true))
		require.ErrorIs(t, err, ErrLinearDefaultTeamRequired)
	})

	t.Run("setting a project needs a team", func(t *testing.T) {
		t.Parallel()

		err := service.updateLinearDefaultProject(ctx, nil, connectors, new("project-1"), nil)
		require.ErrorIs(t, err, ErrLinearDefaultTeamRequired)
	})
}
