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

package scim

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"go.gearno.de/kit/httpclient"
	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/connectorprotocol"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/iam/scim/bridge"
	scimclient "go.probo.inc/probo/pkg/iam/scim/bridge/client"
	"go.probo.inc/probo/pkg/iam/scim/bridge/provider"
	"go.probo.inc/probo/pkg/iam/scim/bridge/provider/googleworkspace"
	"go.probo.inc/probo/pkg/iam/scim/bridge/provider/microsoft365"
)

func (r *BridgeRunner) executeSync(
	ctx context.Context,
	scimBridge *coredata.SCIMBridge,
	scope coredata.Scoper,
	logger *log.Logger,
) (stats SyncStats, duration time.Duration, dbConnector *coredata.Connector, err error) {
	start := time.Now()

	var (
		idp       provider.Provider
		token     string
		photoSync bool
	)

	err = r.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			var err error

			idp, token, dbConnector, err = r.prepareSync(
				ctx,
				tx,
				scimBridge,
				scope,
				logger,
			)
			if err != nil {
				return fmt.Errorf("cannot prepare sync: %w", err)
			}

			organization := &coredata.Organization{}
			if err := organization.LoadByID(ctx, tx, scope, scimBridge.OrganizationID); err != nil {
				return fmt.Errorf("cannot load organization: %w", err)
			}

			photoSync = organization.SCIMAvatarSyncEnabled

			return nil
		},
	)
	if err != nil {
		duration = time.Since(start)
		return SyncStats{}, duration, nil, err
	}

	scimClient := r.createSCIMClient(logger, token)
	photos := &bridgePhotoStore{
		pg:             r.pg,
		scope:          scope,
		organizationID: scimBridge.OrganizationID,
	}

	photoETags, err := photos.PhotoETags(ctx)
	if err != nil {
		duration = time.Since(start)
		return SyncStats{}, duration, dbConnector, fmt.Errorf("cannot load photo versions: %w", err)
	}

	syncer := bridge.NewBridge(
		idp,
		scimClient,
		bridge.WithExcludedUserNames(scimBridge.ExcludedUserNames),
		bridge.WithPhotoSync(photoSync),
		bridge.WithLogger(logger),
	)

	result, syncErr := syncer.Run(ctx, photoETags)
	saveErr := photos.SavePhotoETags(context.WithoutCancel(ctx), result.PhotoETags)
	duration = time.Since(start)

	if err := errors.Join(syncErr, saveErr); err != nil {
		return SyncStats{}, duration, dbConnector, fmt.Errorf("sync failed: %w", err)
	}

	stats = SyncStats{
		Created:     result.Created,
		Updated:     result.Updated,
		Deleted:     result.Deleted,
		Deactivated: result.Deactivated,
		Skipped:     result.Skipped,
	}

	return stats, duration, dbConnector, nil
}

func (r *BridgeRunner) prepareSync(
	ctx context.Context,
	tx pg.Tx,
	scimBridge *coredata.SCIMBridge,
	scope coredata.Scoper,
	logger *log.Logger,
) (provider.Provider, string, *coredata.Connector, error) {
	if scimBridge.ConnectorID == nil {
		return nil, "", nil, fmt.Errorf("bridge has no connector configured")
	}

	dbConnector := &coredata.Connector{}
	if err := dbConnector.LoadByID(ctx, tx, scope, *scimBridge.ConnectorID, r.encryptionKey); err != nil {
		return nil, "", nil, fmt.Errorf("cannot load connector: %w", err)
	}

	idp, err := r.createProvider(ctx, logger, scimBridge.Type, dbConnector, scimBridge.ExcludedUserNames)
	if err != nil {
		return nil, "", nil, fmt.Errorf("cannot create provider: %w", err)
	}

	var scimConfig coredata.SCIMConfiguration
	if err := scimConfig.LoadByID(ctx, tx, scope, scimBridge.ScimConfigurationID); err != nil {
		return nil, "", nil, fmt.Errorf("cannot load SCIM configuration: %w", err)
	}

	token, err := GenerateToken()
	if err != nil {
		return nil, "", nil, fmt.Errorf("cannot generate SCIM token: %w", err)
	}

	scimConfig.HashedToken = HashToken(token)

	scimConfig.UpdatedAt = time.Now()
	if err := scimConfig.Update(ctx, tx, scope); err != nil {
		return nil, "", nil, fmt.Errorf("cannot update SCIM configuration token: %w", err)
	}

	return idp, token, dbConnector, nil
}

func (r *BridgeRunner) createSCIMClient(logger *log.Logger, token string) *scimclient.Client {
	scimEndpoint := r.cfg.BaseURL.WithPath("/api/connect/v1/scim/2.0").MustString()
	httpClient := httpclient.DefaultPooledClient(
		httpclient.WithLogger(logger),
		httpclient.WithTracerProvider(r.tp),
		httpclient.WithRegisterer(r.registerer),
	)

	return scimclient.NewClient(httpClient, scimEndpoint, token)
}

func (r *BridgeRunner) createProvider(
	ctx context.Context,
	logger *log.Logger,
	bridgeType coredata.SCIMBridgeType,
	dbConnector *coredata.Connector,
	excludedUserNames []string,
) (provider.Provider, error) {
	switch bridgeType {
	case coredata.SCIMBridgeTypeGoogleWorkspace:
		return r.createOAuth2BridgeProvider(ctx, logger, dbConnector, func(c *http.Client) provider.Provider {
			return googleworkspace.New(c, excludedUserNames)
		})
	case coredata.SCIMBridgeTypeMicrosoft365:
		return r.createOAuth2BridgeProvider(ctx, logger, dbConnector, func(c *http.Client) provider.Provider {
			return microsoft365.New(c, excludedUserNames)
		})
	default:
		return nil, fmt.Errorf("unsupported bridge type: %s", bridgeType)
	}
}

// FTR: createOAuth2BridgeProvider builds an HTTP client (refreshable when
// supported) for an OAuth2-backed connector and hands it to the
// caller-supplied factory. All bridge providers share this scaffolding;
// only the directory API consumed differs.
func (r *BridgeRunner) createOAuth2BridgeProvider(
	ctx context.Context,
	logger *log.Logger,
	dbConnector *coredata.Connector,
	factory func(*http.Client) provider.Provider,
) (provider.Provider, error) {
	if dbConnector.Connection == nil {
		return nil, fmt.Errorf("connector has no connection configured")
	}

	oauth2Conn, ok := dbConnector.Connection.(*connectorprotocol.OAuth2Connection)
	if !ok {
		return nil, fmt.Errorf("connector is not an OAuth2 connection")
	}

	httpClientOpts := []httpclient.Option{
		httpclient.WithLogger(logger),
		httpclient.WithTracerProvider(r.tp),
		httpclient.WithRegisterer(r.registerer),
	}

	providerName := dbConnector.Provider.String()

	refreshCfg := r.connectorRegistry.GetOAuth2RefreshConfig(providerName)
	if refreshCfg == nil {
		logger.WarnCtx(
			ctx,
			"no OAuth2 refresh config found, using static token",
			log.String("connector_id", dbConnector.ID.String()),
			log.String("connector_provider", providerName),
		)

		httpClient, err := oauth2Conn.ClientWithOptions(ctx, httpClientOpts...)
		if err != nil {
			return nil, fmt.Errorf("cannot create HTTP client: %w", err)
		}

		return factory(withServerErrorRetry(httpClient)), nil
	}

	httpClient, err := oauth2Conn.RefreshableClient(ctx, *refreshCfg, httpClientOpts...)
	if err != nil {
		return nil, fmt.Errorf("cannot create refreshable HTTP client: %w", err)
	}

	return factory(withServerErrorRetry(httpClient)), nil
}
