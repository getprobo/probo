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

package console_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
	"go.probo.inc/probo/pkg/coredata"
)

// connectorHealthCheckSeed is one finished check the health check worker
// would have recorded.
type connectorHealthCheckSeed struct {
	status        coredata.ConnectorHealthCheckStatus
	failureReason *coredata.ConnectorHealthCheckFailureReason
	startedAt     time.Time
}

const connectorHealthQuery = `
	query($id: ID!) {
		node(id: $id) {
			... on Connector {
				id
				health {
					latestCheck {
						id
						status
						failureReason
						startedAt
						completedAt
					}
					lastHealthyAt
					lastFailedAt
					consecutiveFailures
					nextCheckAt
				}
			}
		}
	}
`

const connectorHealthChecksQuery = `
	query($id: ID!, $first: Int, $after: CursorKey) {
		node(id: $id) {
			... on Connector {
				healthChecks(first: $first, after: $after) {
					totalCount
					edges {
						node {
							id
							status
							failureReason
							startedAt
						}
					}
					pageInfo {
						hasNextPage
						hasPreviousPage
						endCursor
					}
				}
			}
		}
	}
`

const connectorHealthCheckNodeQuery = `
	query($id: ID!) {
		node(id: $id) {
			... on ConnectorHealthCheck {
				id
				status
				failureReason
				connector {
					id
				}
			}
		}
	}
`

type (
	connectorHealthCheckResult struct {
		ID            string     `json:"id"`
		Status        string     `json:"status"`
		FailureReason *string    `json:"failureReason"`
		StartedAt     time.Time  `json:"startedAt"`
		CompletedAt   *time.Time `json:"completedAt"`
	}

	connectorHealthResult struct {
		Node *struct {
			ID     string `json:"id"`
			Health struct {
				LatestCheck         *connectorHealthCheckResult `json:"latestCheck"`
				LastHealthyAt       *time.Time                  `json:"lastHealthyAt"`
				LastFailedAt        *time.Time                  `json:"lastFailedAt"`
				ConsecutiveFailures int                         `json:"consecutiveFailures"`
				NextCheckAt         time.Time                   `json:"nextCheckAt"`
			} `json:"health"`
		} `json:"node"`
	}

	connectorHealthChecksResult struct {
		Node *struct {
			HealthChecks struct {
				TotalCount int `json:"totalCount"`
				Edges      []struct {
					Node connectorHealthCheckResult `json:"node"`
				} `json:"edges"`
				PageInfo testutil.PageInfo `json:"pageInfo"`
			} `json:"healthChecks"`
		} `json:"node"`
	}
)

func seedConnectorHealthChecks(t *testing.T, connectorID string, seeds ...connectorHealthCheckSeed) []string {
	t.Helper()

	ids := make([]string, len(seeds))
	for i, seed := range seeds {
		ids[i] = factory.SeedConnectorHealthCheck(
			t,
			connectorID,
			seed.status,
			seed.failureReason,
			seed.startedAt,
		)
	}

	return ids
}

func TestConnectorHealth_NotCheckedYet(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	beforeCreate := time.Now().Add(-time.Minute)
	connectorID := factory.NewConnector(owner).Create()

	var result connectorHealthResult

	err := owner.Execute(connectorHealthQuery, map[string]any{"id": connectorID}, &result)
	require.NoError(t, err)
	require.NotNil(t, result.Node)

	health := result.Node.Health
	assert.Nil(t, health.LatestCheck)
	assert.Nil(t, health.LastHealthyAt)
	assert.Nil(t, health.LastFailedAt)
	assert.Equal(t, 0, health.ConsecutiveFailures)
	assert.True(
		t,
		health.NextCheckAt.After(beforeCreate.Add(6*time.Hour)),
		"the first check is due six hours after the connector is connected",
	)

	var checks connectorHealthChecksResult

	err = owner.Execute(connectorHealthChecksQuery, map[string]any{"id": connectorID}, &checks)
	require.NoError(t, err)
	require.NotNil(t, checks.Node)
	assert.Equal(t, 0, checks.Node.HealthChecks.TotalCount)
	assert.Empty(t, checks.Node.HealthChecks.Edges)
}

func TestConnectorHealth_SummarisesRecordedChecks(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	connectorID := factory.NewConnector(owner).Create()

	now := time.Now().UTC().Truncate(time.Second)
	healthyAt := now.Add(-72 * time.Hour)
	revokedAt := now.Add(-48 * time.Hour)
	refusedAt := now.Add(-24 * time.Hour)

	ids := seedConnectorHealthChecks(
		t,
		connectorID,
		connectorHealthCheckSeed{
			status:    coredata.ConnectorHealthCheckStatusConnected,
			startedAt: healthyAt,
		},
		connectorHealthCheckSeed{
			status:        coredata.ConnectorHealthCheckStatusDisconnected,
			failureReason: new(coredata.ConnectorHealthCheckFailureReasonCredentialInvalid),
			startedAt:     revokedAt,
		},
		connectorHealthCheckSeed{
			status:        coredata.ConnectorHealthCheckStatusNotAuthorized,
			failureReason: new(coredata.ConnectorHealthCheckFailureReasonPermissionMissing),
			startedAt:     refusedAt,
		},
	)

	var result connectorHealthResult

	err := owner.Execute(connectorHealthQuery, map[string]any{"id": connectorID}, &result)
	require.NoError(t, err)
	require.NotNil(t, result.Node)

	health := result.Node.Health
	require.NotNil(t, health.LatestCheck)
	assert.Equal(t, ids[2], health.LatestCheck.ID)
	assert.Equal(t, "NOT_AUTHORIZED", health.LatestCheck.Status)
	require.NotNil(t, health.LatestCheck.FailureReason)
	assert.Equal(t, "PERMISSION_MISSING", *health.LatestCheck.FailureReason)
	assert.Equal(t, 2, health.ConsecutiveFailures)

	require.NotNil(t, health.LastHealthyAt)
	assert.True(t, health.LastHealthyAt.Equal(healthyAt.Add(2*time.Second)))
	require.NotNil(t, health.LastFailedAt)
	assert.True(t, health.LastFailedAt.Equal(refusedAt.Add(2*time.Second)))
	assert.True(t, health.NextCheckAt.Equal(refusedAt.Add(6*time.Hour)))
}

func TestConnectorHealth_HealthyCheckEndsFailureRun(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	connectorID := factory.NewConnector(owner).Create()

	now := time.Now().UTC().Truncate(time.Second)

	seedConnectorHealthChecks(
		t,
		connectorID,
		connectorHealthCheckSeed{
			status:        coredata.ConnectorHealthCheckStatusDisconnected,
			failureReason: new(coredata.ConnectorHealthCheckFailureReasonProviderUnavailable),
			startedAt:     now.Add(-18 * time.Hour),
		},
		connectorHealthCheckSeed{
			status:        coredata.ConnectorHealthCheckStatusDisconnected,
			failureReason: new(coredata.ConnectorHealthCheckFailureReasonRateLimited),
			startedAt:     now.Add(-12 * time.Hour),
		},
		connectorHealthCheckSeed{
			status:    coredata.ConnectorHealthCheckStatusConnected,
			startedAt: now.Add(-6 * time.Hour),
		},
	)

	var result connectorHealthResult

	err := owner.Execute(connectorHealthQuery, map[string]any{"id": connectorID}, &result)
	require.NoError(t, err)
	require.NotNil(t, result.Node)

	health := result.Node.Health
	require.NotNil(t, health.LatestCheck)
	assert.Equal(t, "CONNECTED", health.LatestCheck.Status)
	assert.Nil(t, health.LatestCheck.FailureReason)
	assert.Equal(t, 0, health.ConsecutiveFailures)
	require.NotNil(t, health.LastFailedAt)
	assert.True(t, health.LastFailedAt.Before(*health.LastHealthyAt))
}

func TestConnectorHealthChecks_ListsMostRecentFirst(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	connectorID := factory.NewConnector(owner).Create()

	now := time.Now().UTC().Truncate(time.Second)

	ids := seedConnectorHealthChecks(
		t,
		connectorID,
		connectorHealthCheckSeed{
			status:    coredata.ConnectorHealthCheckStatusConnected,
			startedAt: now.Add(-3 * time.Hour),
		},
		connectorHealthCheckSeed{
			status:        coredata.ConnectorHealthCheckStatusDisconnected,
			failureReason: new(coredata.ConnectorHealthCheckFailureReasonUnexpectedResponse),
			startedAt:     now.Add(-2 * time.Hour),
		},
		connectorHealthCheckSeed{
			status:    coredata.ConnectorHealthCheckStatusReconnectRequired,
			startedAt: now.Add(-1 * time.Hour),
		},
	)

	var firstPage connectorHealthChecksResult

	err := owner.Execute(
		connectorHealthChecksQuery,
		map[string]any{"id": connectorID, "first": 2},
		&firstPage,
	)
	require.NoError(t, err)
	require.NotNil(t, firstPage.Node)

	checks := firstPage.Node.HealthChecks
	assert.Equal(t, 3, checks.TotalCount)
	testutil.AssertFirstPage(t, len(checks.Edges), checks.PageInfo, 2, true)
	require.Len(t, checks.Edges, 2)
	assert.Equal(t, ids[2], checks.Edges[0].Node.ID)
	assert.Equal(t, "RECONNECT_REQUIRED", checks.Edges[0].Node.Status)
	assert.Equal(t, ids[1], checks.Edges[1].Node.ID)
	require.NotNil(t, checks.Edges[1].Node.FailureReason)
	assert.Equal(t, "UNEXPECTED_RESPONSE", *checks.Edges[1].Node.FailureReason)

	var secondPage connectorHealthChecksResult

	err = owner.Execute(
		connectorHealthChecksQuery,
		map[string]any{"id": connectorID, "first": 2, "after": checks.PageInfo.EndCursor},
		&secondPage,
	)
	require.NoError(t, err)
	require.NotNil(t, secondPage.Node)
	require.Len(t, secondPage.Node.HealthChecks.Edges, 1)
	assert.Equal(t, ids[0], secondPage.Node.HealthChecks.Edges[0].Node.ID)
	assert.False(t, secondPage.Node.HealthChecks.PageInfo.HasNextPage)
}

func TestConnectorHealthCheck_Node(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	connectorID := factory.NewConnector(owner).Create()

	ids := seedConnectorHealthChecks(
		t,
		connectorID,
		connectorHealthCheckSeed{
			status:        coredata.ConnectorHealthCheckStatusDisconnected,
			failureReason: new(coredata.ConnectorHealthCheckFailureReasonCheckFailed),
			startedAt:     time.Now().UTC().Add(-time.Hour),
		},
	)

	var result struct {
		Node *struct {
			ID            string  `json:"id"`
			Status        string  `json:"status"`
			FailureReason *string `json:"failureReason"`
			Connector     struct {
				ID string `json:"id"`
			} `json:"connector"`
		} `json:"node"`
	}

	err := owner.Execute(connectorHealthCheckNodeQuery, map[string]any{"id": ids[0]}, &result)
	require.NoError(t, err)
	require.NotNil(t, result.Node)
	assert.Equal(t, ids[0], result.Node.ID)
	assert.Equal(t, "DISCONNECTED", result.Node.Status)
	require.NotNil(t, result.Node.FailureReason)
	assert.Equal(t, "CHECK_FAILED", *result.Node.FailureReason)
	assert.Equal(t, connectorID, result.Node.Connector.ID)
}

func TestConnectorHealth_Permissions(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	connectorID := factory.NewConnector(owner).Create()

	seedConnectorHealthChecks(
		t,
		connectorID,
		connectorHealthCheckSeed{
			status:    coredata.ConnectorHealthCheckStatusConnected,
			startedAt: time.Now().UTC().Add(-time.Hour),
		},
	)

	t.Run(
		"viewer can read health",
		func(t *testing.T) {
			t.Parallel()

			viewer := testutil.NewClientInOrg(t, testutil.RoleViewer, owner)

			var result connectorHealthResult

			err := viewer.Execute(connectorHealthQuery, map[string]any{"id": connectorID}, &result)
			require.NoError(t, err)
			require.NotNil(t, result.Node)
			require.NotNil(t, result.Node.Health.LatestCheck)
			assert.Equal(t, "CONNECTED", result.Node.Health.LatestCheck.Status)
		},
	)

	t.Run(
		"employee cannot read health checks",
		func(t *testing.T) {
			t.Parallel()

			employee := testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)

			_, err := employee.Do(connectorHealthChecksQuery, map[string]any{"id": connectorID})
			testutil.RequireForbiddenError(t, err, "employee cannot read connector health checks")
		},
	)
}

func TestConnectorHealth_OtherOrganizationCannotRead(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	other := testutil.NewClient(t, testutil.RoleOwner)
	connectorID := factory.NewConnector(owner).Create()

	ids := seedConnectorHealthChecks(
		t,
		connectorID,
		connectorHealthCheckSeed{
			status:    coredata.ConnectorHealthCheckStatusConnected,
			startedAt: time.Now().UTC().Add(-time.Hour),
		},
	)

	var connectorResult connectorHealthResult

	err := other.Execute(connectorHealthQuery, map[string]any{"id": connectorID}, &connectorResult)
	testutil.AssertNodeNotAccessible(t, err, connectorResult.Node == nil, "Connector")

	var checkResult struct {
		Node *struct {
			ID string `json:"id"`
		} `json:"node"`
	}

	err = other.Execute(connectorHealthCheckNodeQuery, map[string]any{"id": ids[0]}, &checkResult)
	testutil.AssertNodeNotAccessible(t, err, checkResult.Node == nil, "ConnectorHealthCheck")
}
