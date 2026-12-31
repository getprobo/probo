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

package connector

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/httpclient"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/internal/test"
	"go.probo.inc/probo/pkg/connectorprotocol"
	"go.probo.inc/probo/pkg/connectorprotocol/provider"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/crypto/cipher"
	"go.probo.inc/probo/pkg/gid"
)

func TestNewHTTPNameResolver_RefreshPreservesMigratedSecrets(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"new","token_type":"Bearer","expires_in":3600}`))
	}))
	t.Cleanup(server.Close)

	h := accountNameHandler{
		encryptionKey:     cipher.EncryptionKey{},
		connectorRegistry: connectorprotocol.NewConnectorRegistry(),
		providerRegistry:  provider.NewBuiltinRegistry(),
	}
	require.NoError(t, h.connectorRegistry.Register(
		string(coredata.ConnectorProviderAsana),
		&connectorprotocol.OAuth2Connector{ClientID: "test", ClientSecret: "test", TokenURL: server.URL},
	))

	db := test.PGClient(t)
	tenantID := gid.NewTenantID()
	scope := coredata.NewScope(tenantID, gid.Nil)
	now := time.Now()
	org := coredata.Organization{
		ID:        gid.New(tenantID, coredata.OrganizationEntityType),
		TenantID:  tenantID,
		Name:      "Asana refresh",
		CreatedAt: now,
		UpdatedAt: now,
	}
	row := coredata.Connector{
		ID:             gid.New(tenantID, coredata.ConnectorEntityType),
		OrganizationID: org.ID,
		Provider:       coredata.ConnectorProviderAsana,
		Protocol:       coredata.ConnectorProtocolOAuth2,
		Name:           "Asana",
		Connection:     &connectorprotocol.OAuth2Connection{AccessToken: "old", RefreshToken: "refresh", ExpiresAt: now.Add(-time.Hour)},
		RawSettings:    []byte(`{"webhooks":{"project":{"secret":"legacy"}}}`),
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	const migrated = `{"webhooks":{"project":{"secret":"migrated"}}}`

	rollback := errors.New("roll back fixture")
	err := db.WithTx(t.Context(), func(ctx context.Context, tx pg.Tx) error {
		if err := org.Insert(ctx, tx); err != nil {
			return err
		}

		if err := row.Insert(ctx, tx, scope, h.encryptionKey); err != nil {
			return err
		}

		if _, err := tx.Exec(ctx, `UPDATE connectors SET settings = $1 WHERE id = $2`, migrated, row.ID); err != nil {
			return err
		}

		if _, err := h.newHTTPNameResolver(ctx, tx, scope, &row, httpclient.WithSSRFAllowLoopback()); err != nil {
			return err
		}

		if err := row.LoadByID(ctx, tx, scope, row.ID, h.encryptionKey); err != nil {
			return err
		}

		return rollback
	})
	require.ErrorIs(t, err, rollback)
	assert.Equal(t, "new", connectorprotocol.OAuth2ConnectionOf(row.Connection).AccessToken)
	assert.JSONEq(t, migrated, string(row.RawSettings))
}

func TestNameSyncBackoff(t *testing.T) {
	t.Parallel()

	// The schedule an account walks as it fails: doubling from one minute, so
	// the budget of maxNameSyncAttempts spans tens of minutes rather than the
	// milliseconds an ungated claim would take. Every delay must exceed the
	// worker's 10s poll interval, or a backed-off row is claimed again on the
	// very next cycle.
	cases := []struct {
		attempt int
		want    time.Duration
	}{
		{1, time.Minute},
		{2, 2 * time.Minute},
		{3, 4 * time.Minute},
		{4, 8 * time.Minute},
		{5, 16 * time.Minute},
	}

	for _, tc := range cases {
		assert.Equal(t, tc.want, nameSyncBackoff(tc.attempt), "attempt %d", tc.attempt)
		assert.Greater(t, nameSyncBackoff(tc.attempt), 10*time.Second, "attempt %d must outlast a poll cycle", tc.attempt)
	}
}

func TestNameSyncBackoffIsBounded(t *testing.T) {
	t.Parallel()

	// The budget caps attempts long before these, but the schedule must stay
	// sane rather than overflow into a negative duration if it ever does not.
	assert.Equal(t, nameSyncMaxBackoff, nameSyncBackoff(100))
	assert.Equal(t, nameSyncMaxBackoff, nameSyncBackoff(1_000_000))
	assert.Equal(t, time.Minute, nameSyncBackoff(0))
	assert.Equal(t, time.Minute, nameSyncBackoff(-1))
}
