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

package linear

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/gid"
	linear "go.probo.inc/probo/pkg/task/sync/linear/client"
)

func TestProjectChoice(t *testing.T) {
	t.Parallel()

	value := "project-1"

	t.Run("omitted selects the default project", func(t *testing.T) {
		t.Parallel()

		assert.Nil(t, ProjectChoice(false, &value))
		assert.Nil(t, ProjectChoice(false, nil))
	})

	t.Run("null selects no project", func(t *testing.T) {
		t.Parallel()

		choice := ProjectChoice(true, nil)
		require.NotNil(t, choice)
		assert.Empty(t, *choice)
	})

	t.Run("a value selects that project", func(t *testing.T) {
		t.Parallel()

		choice := ProjectChoice(true, &value)
		require.NotNil(t, choice)
		assert.Equal(t, "project-1", *choice)
	})
}

func TestProjectForPublish(t *testing.T) {
	t.Parallel()

	projectsByTeam := map[string][]string{
		"team-1": {"project-1"},
		"team-2": {"project-2"},
	}

	var requests atomic.Int32

	server := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests.Add(1)

			var req struct {
				Variables map[string]any `json:"variables"`
			}

			_ = json.NewDecoder(r.Body).Decode(&req)

			teamID, _ := req.Variables["teamId"].(string)

			nodes := []map[string]any{}

			for _, projectID := range projectsByTeam[teamID] {
				if req.Variables["projectId"] == projectID {
					nodes = append(nodes, map[string]any{"id": projectID, "name": "Roadmap"})
				}
			}

			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"team": map[string]any{
						"projects": map[string]any{"nodes": nodes},
					},
				},
			})
		}),
	)
	t.Cleanup(server.Close)

	client := linear.NewClient(server.Client(), server.URL)
	service := &Service{}
	ctx := context.Background()
	organizationID := gid.New(gid.NewTenantID(), 0)

	t.Run("blank selects no project without calling Linear", func(t *testing.T) {
		before := requests.Load()
		blank := "  "

		id, err := service.projectForPublish(ctx, nil, organizationID, client, "team-1", &blank)

		require.NoError(t, err)
		assert.Empty(t, id)
		assert.Equal(t, before, requests.Load())
	})

	t.Run("an existing project of the team is used", func(t *testing.T) {
		requested := "project-1"

		id, err := service.projectForPublish(ctx, nil, organizationID, client, "team-1", &requested)

		require.NoError(t, err)
		assert.Equal(t, "project-1", id)
	})

	t.Run("a project of another team is rejected", func(t *testing.T) {
		requested := "project-2"

		_, err := service.projectForPublish(ctx, nil, organizationID, client, "team-1", &requested)

		require.ErrorIs(t, err, ErrLinearProjectNotFound)
	})

	t.Run("an unknown project is rejected", func(t *testing.T) {
		requested := "project-unknown"

		_, err := service.projectForPublish(ctx, nil, organizationID, client, "team-1", &requested)

		require.ErrorIs(t, err, ErrLinearProjectNotFound)
	})

	t.Run("default project", func(t *testing.T) {
		defaultSettings := func(teamID, projectID string) LinearSettings {
			settings := LinearSettings{DefaultTeam: &LinearTeam{ID: teamID}}
			if projectID != "" {
				settings.DefaultProject = &LinearProject{ID: projectID}
			}

			return settings
		}

		t.Run("is used for the default team", func(t *testing.T) {
			id, err := service.defaultProjectFromSettings(
				ctx,
				client,
				organizationID,
				defaultSettings("team-1", "project-1"),
				"team-1",
			)

			require.NoError(t, err)
			assert.Equal(t, "project-1", id)
		})

		t.Run("is ignored for another team without calling Linear", func(t *testing.T) {
			before := requests.Load()

			id, err := service.defaultProjectFromSettings(
				ctx,
				client,
				organizationID,
				defaultSettings("team-1", "project-1"),
				"team-2",
			)

			require.NoError(t, err)
			assert.Empty(t, id)
			assert.Equal(t, before, requests.Load())
		})

		t.Run("is empty when no default project is set", func(t *testing.T) {
			before := requests.Load()

			id, err := service.defaultProjectFromSettings(
				ctx,
				client,
				organizationID,
				defaultSettings("team-1", ""),
				"team-1",
			)

			require.NoError(t, err)
			assert.Empty(t, id)
			assert.Equal(t, before, requests.Load())
		})

		t.Run("is empty when no default team is set", func(t *testing.T) {
			id, err := service.defaultProjectFromSettings(
				ctx,
				client,
				organizationID,
				LinearSettings{},
				"team-1",
			)

			require.NoError(t, err)
			assert.Empty(t, id)
		})

		t.Run("falls back to no project when it no longer exists", func(t *testing.T) {
			id, err := service.defaultProjectFromSettings(
				ctx,
				client,
				organizationID,
				defaultSettings("team-1", "project-deleted"),
				"team-1",
			)

			require.NoError(t, err)
			assert.Empty(t, id)
		})
	})
}
