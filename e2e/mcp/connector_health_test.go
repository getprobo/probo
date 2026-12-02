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

package mcp_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
	"go.probo.inc/probo/pkg/coredata"
)

type mcpConnectorHealthCheck struct {
	ID            string  `json:"id"`
	ConnectorID   string  `json:"connector_id"`
	Status        string  `json:"status"`
	FailureReason *string `json:"failure_reason"`
}

func TestMCP_ConnectorHealth(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	mc := testutil.NewMCPClient(t, owner)
	connectorID := factory.NewConnector(owner).Create()

	now := time.Now().UTC().Truncate(time.Second)
	healthyID := factory.SeedConnectorHealthCheck(
		t,
		connectorID,
		coredata.ConnectorHealthCheckStatusConnected,
		nil,
		now.Add(-12*time.Hour),
	)
	failedID := factory.SeedConnectorHealthCheck(
		t,
		connectorID,
		coredata.ConnectorHealthCheckStatusDisconnected,
		new(coredata.ConnectorHealthCheckFailureReasonCredentialInvalid),
		now.Add(-6*time.Hour),
	)

	t.Run(
		"get health",
		func(t *testing.T) {
			t.Parallel()

			var result struct {
				Health struct {
					LatestCheck         *mcpConnectorHealthCheck `json:"latest_check"`
					LastHealthyAt       *time.Time               `json:"last_healthy_at"`
					LastFailedAt        *time.Time               `json:"last_failed_at"`
					ConsecutiveFailures int                      `json:"consecutive_failures"`
					NextCheckAt         time.Time                `json:"next_check_at"`
				} `json:"health"`
			}

			mc.CallToolInto(
				"getConnectorHealth",
				map[string]any{"connector_id": connectorID},
				&result,
			)

			require.NotNil(t, result.Health.LatestCheck)
			assert.Equal(t, failedID, result.Health.LatestCheck.ID)
			assert.Equal(t, "DISCONNECTED", result.Health.LatestCheck.Status)
			require.NotNil(t, result.Health.LatestCheck.FailureReason)
			assert.Equal(t, "CREDENTIAL_INVALID", *result.Health.LatestCheck.FailureReason)
			assert.Equal(t, 1, result.Health.ConsecutiveFailures)
			assert.NotNil(t, result.Health.LastHealthyAt)
			assert.NotNil(t, result.Health.LastFailedAt)
			assert.True(t, result.Health.NextCheckAt.Equal(now))
		},
	)

	t.Run(
		"list health checks",
		func(t *testing.T) {
			t.Parallel()

			var result struct {
				HealthChecks []mcpConnectorHealthCheck `json:"health_checks"`
				NextCursor   *string                   `json:"next_cursor"`
			}

			mc.CallToolInto(
				"listConnectorHealthChecks",
				map[string]any{"connector_id": connectorID, "size": 1},
				&result,
			)

			require.Len(t, result.HealthChecks, 1)
			assert.Equal(t, failedID, result.HealthChecks[0].ID)
			assert.Equal(t, connectorID, result.HealthChecks[0].ConnectorID)
			require.NotNil(t, result.NextCursor)

			var next struct {
				HealthChecks []mcpConnectorHealthCheck `json:"health_checks"`
				NextCursor   *string                   `json:"next_cursor"`
			}

			mc.CallToolInto(
				"listConnectorHealthChecks",
				map[string]any{"connector_id": connectorID, "size": 1, "cursor": *result.NextCursor},
				&next,
			)

			require.Len(t, next.HealthChecks, 1)
			assert.Equal(t, healthyID, next.HealthChecks[0].ID)
			assert.Nil(t, next.HealthChecks[0].FailureReason)
			assert.Nil(t, next.NextCursor)
		},
	)
}

func TestMCP_ConnectorHealth_TenantIsolation(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	other := testutil.NewClient(t, testutil.RoleOwner)
	otherMC := testutil.NewMCPClient(t, other)
	connectorID := factory.NewConnector(owner).Create()

	msg := otherMC.CallToolExpectToolError(
		"getConnectorHealth",
		map[string]any{"connector_id": connectorID},
	)
	assert.NotEmpty(t, msg)

	msg = otherMC.CallToolExpectToolError(
		"listConnectorHealthChecks",
		map[string]any{"connector_id": connectorID},
	)
	assert.NotEmpty(t, msg)
}
