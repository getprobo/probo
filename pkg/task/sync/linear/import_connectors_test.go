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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

func TestConnectorsForProject(t *testing.T) {
	t.Parallel()

	tenantID := gid.NewTenantID()

	newConnector := func(t *testing.T, settings coredata.LinearSyncConnectorSettings) *coredata.Connector {
		t.Helper()

		connector := &coredata.Connector{ID: gid.New(tenantID, coredata.ConnectorEntityType)}
		require.NoError(t, connector.SetSettings(&settings))

		return connector
	}

	wholeTeam := newConnector(t, coredata.LinearSyncConnectorSettings{DefaultTeamID: "team-1"})
	projectOne := newConnector(t, coredata.LinearSyncConnectorSettings{
		DefaultTeamID:    "team-1",
		DefaultProjectID: "project-1",
	})
	projectTwo := newConnector(t, coredata.LinearSyncConnectorSettings{
		DefaultTeamID:    "team-1",
		DefaultProjectID: "project-2",
	})

	connectors := coredata.Connectors{wholeTeam, projectOne, projectTwo}

	t.Run("issue in a project reaches the whole team and that project", func(t *testing.T) {
		t.Parallel()

		kept, err := connectorsForProject(connectors, "project-1")
		require.NoError(t, err)
		assert.Equal(t, coredata.Connectors{wholeTeam, projectOne}, kept)
	})

	t.Run("issue without a project only reaches the whole team", func(t *testing.T) {
		t.Parallel()

		kept, err := connectorsForProject(connectors, "")
		require.NoError(t, err)
		assert.Equal(t, coredata.Connectors{wholeTeam}, kept)
	})

	t.Run("issue in another project reaches the whole team only", func(t *testing.T) {
		t.Parallel()

		kept, err := connectorsForProject(connectors, "project-3")
		require.NoError(t, err)
		assert.Equal(t, coredata.Connectors{wholeTeam}, kept)
	})
}
