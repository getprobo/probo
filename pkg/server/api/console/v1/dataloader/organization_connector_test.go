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

package dataloader

import (
	"context"
	"io"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vikstrous/dataloadgen"
	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/internal/test"
	"go.probo.inc/probo/pkg/connector"
	"go.probo.inc/probo/pkg/connectorprotocol"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/crypto/cipher"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/probo"
	"go.probo.inc/probo/pkg/server/api/authn"
)

func TestFetchOrganizationConnectors_BatchesAndOmitsOtherOrganization(t *testing.T) {
	t.Parallel()

	client := test.PGClient(t)
	ctx := context.Background()
	tenantID := gid.NewTenantID()
	scope := coredata.NewScope(tenantID, gid.Nil)
	organizationID := gid.New(tenantID, coredata.OrganizationEntityType)
	otherOrganizationID := gid.New(tenantID, coredata.OrganizationEntityType)
	now := time.Now().UTC()

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		for _, org := range []*coredata.Organization{
			{
				ID:        organizationID,
				TenantID:  tenantID,
				Name:      "Loader Org",
				CreatedAt: now,
				UpdatedAt: now,
			},
			{
				ID:        otherOrganizationID,
				TenantID:  tenantID,
				Name:      "Other Loader Org",
				CreatedAt: now,
				UpdatedAt: now,
			},
		} {
			if err := org.Insert(ctx, tx); err != nil {
				return err
			}
		}

		return nil
	}))

	var key cipher.EncryptionKey

	firstID := insertLoaderConnector(t, ctx, client, scope, organizationID, coredata.ConnectorProviderGitHub, key)
	secondID := insertLoaderConnector(t, ctx, client, scope, organizationID, coredata.ConnectorProviderSlack, key)
	otherID := insertLoaderConnector(t, ctx, client, scope, otherOrganizationID, coredata.ConnectorProviderAWS, key)

	identity := &coredata.Identity{ID: gid.New(gid.NilTenant, coredata.IdentityEntityType)}
	ctx = authn.ContextWithIdentity(ctx, identity)
	fetcher := &batchFetcher{
		probo: &probo.Service{
			Connectors: connector.NewService(
				client,
				key,
				nil,
				nil,
				log.NewLogger(log.WithOutput(io.Discard)),
			),
		},
	}

	keys := []OrganizationConnectorKey{
		{OrganizationID: organizationID, ConnectorID: firstID},
		{OrganizationID: organizationID, ConnectorID: secondID},
		{OrganizationID: organizationID, ConnectorID: otherID},
	}

	var batches atomic.Int32

	var batchSize atomic.Int32

	loader := dataloadgen.NewMappedLoader(
		func(ctx context.Context, got []OrganizationConnectorKey) (map[OrganizationConnectorKey]*coredata.Connector, error) {
			batches.Add(1)
			batchSize.Store(int32(len(got)))

			return fetcher.fetchOrganizationConnectors(ctx, got)
		},
	)

	start := make(chan struct{})

	var wg sync.WaitGroup

	loaded := make([]*coredata.Connector, len(keys))
	errs := make([]error, len(keys))
	wg.Add(len(keys))

	for i, connectorKey := range keys {
		go func(i int, connectorKey OrganizationConnectorKey) {
			defer wg.Done()

			<-start

			loaded[i], errs[i] = loader.Load(ctx, connectorKey)
		}(i, connectorKey)
	}

	close(start)
	wg.Wait()

	assert.Equal(t, int32(1), batches.Load())
	assert.Equal(t, int32(len(keys)), batchSize.Load())
	require.NoError(t, errs[0])
	require.NoError(t, errs[1])
	assert.ErrorIs(t, errs[2], dataloadgen.ErrNotFound)
	assert.Equal(t, firstID, loaded[0].ID)
	assert.Equal(t, organizationID, loaded[0].OrganizationID)
	assert.Equal(t, secondID, loaded[1].ID)
	assert.Nil(t, loaded[2])
}

func insertLoaderConnector(
	t *testing.T,
	ctx context.Context,
	client *pg.Client,
	scope coredata.Scoper,
	organizationID gid.GID,
	provider coredata.ConnectorProvider,
	key cipher.EncryptionKey,
) gid.GID {
	t.Helper()

	now := time.Now().UTC()
	id := gid.New(scope.GetTenantID(), coredata.ConnectorEntityType)

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		cnnctr := &coredata.Connector{
			ID:             id,
			OrganizationID: organizationID,
			Provider:       provider,
			Protocol:       coredata.ConnectorProtocolOAuth2,
			Connection: &connectorprotocol.OAuth2Connection{
				AccessToken: "test-token",
				TokenType:   "Bearer",
			},
			CreatedAt: now,
			UpdatedAt: now,
		}

		return cnnctr.Insert(ctx, tx, scope, key)
	}))

	return id
}
