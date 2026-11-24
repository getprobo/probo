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

package accessreview

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/accessreview/drivers"
	"go.probo.inc/probo/pkg/connectorprotocol"
	connectorprovider "go.probo.inc/probo/pkg/connectorprotocol/provider"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
	"go.probo.inc/probo/pkg/validator"
)

const (
	NameMaxLength = 1000
)

type (
	CreateAccessReviewSourceRequest struct {
		OrganizationID     gid.GID
		ConnectorID        *gid.GID
		ConnectorAccountID *gid.GID
		Name               string
		CsvData            *string
	}

	UpdateAccessReviewSourceRequest struct {
		AccessReviewSourceID gid.GID
		Name                 **string
		ConnectorID          **gid.GID
		CsvData              **string
	}

	ConfigureAccessReviewSourceRequest struct {
		AccessReviewSourceID gid.GID
		OrganizationSlug     string

		// OnlyIfUnset makes the configure a no-op when the connector already
		// has an org selected. AutoSelectDefaultOrganization sets it so a
		// concurrent user pick made while ListOrgs was in flight is not
		// silently overwritten by the first listed org.
		OnlyIfUnset bool
	}

	EnsuredAccessReviewSource struct {
		Source  *coredata.AccessReviewSource
		Created bool
	}
)

// NeedsInitialInventorySync reports whether connect should call SyncNow:
// newly created sources, or existing ones that never completed a first sync
// (so a failed SyncNow after EnsureSources stays retryable on recreate).
func NeedsInitialInventorySync(item EnsuredAccessReviewSource) bool {
	return item.Created || item.Source.LastSuccessfulSyncAt == nil
}

func (r *CreateAccessReviewSourceRequest) Validate() error {
	v := validator.New()

	v.Check(r.OrganizationID, "organization_id", validator.Required(), validator.GID(coredata.OrganizationEntityType))
	v.Check(r.Name, "name", validator.SafeTextNoNewLine(NameMaxLength))

	return v.Error()
}

func (r *ConfigureAccessReviewSourceRequest) Validate() error {
	v := validator.New()

	v.Check(r.AccessReviewSourceID, "access_review_source_id", validator.Required(), validator.GID(coredata.AccessReviewSourceEntityType))
	v.Check(r.OrganizationSlug, "organization_slug", validator.Required())

	return v.Error()
}

func (r *UpdateAccessReviewSourceRequest) Validate() error {
	v := validator.New()

	v.Check(r.AccessReviewSourceID, "access_review_source_id", validator.Required(), validator.GID(coredata.AccessReviewSourceEntityType))
	v.Check(r.Name, "name", validator.SafeTextNoNewLine(NameMaxLength))

	return v.Error()
}

// EnsureSources creates one access source per request in a single
// transaction. A connector account that already has a source, in this
// list or already stored, returns that source with Created false. CSV
// requests always insert. The partial unique index on
// connector_account_id skips a second insert for the same account row.
func (s *Service) EnsureSources(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
	reqs []CreateAccessReviewSourceRequest,
) ([]EnsuredAccessReviewSource, error) {
	v := validator.New()
	v.Check(organizationID, "organization_id", validator.Required(), validator.GID(coredata.OrganizationEntityType))
	v.Check(len(reqs), "sources", validator.Min(1))

	if err := v.Error(); err != nil {
		return nil, err
	}

	for i := range reqs {
		reqs[i].OrganizationID = organizationID

		if err := reqs[i].Validate(); err != nil {
			return nil, err
		}
	}

	results := make([]EnsuredAccessReviewSource, len(reqs))

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, conn pg.Tx) error {
			for i, req := range reqs {
				account, err := s.resolveCreateAccount(ctx, conn, scope, req)
				if err != nil {
					return err
				}

				if account != nil {
					if err := refuseSCIMConnector(ctx, conn, scope, account.ConnectorID); err != nil {
						return err
					}
				}

				now := time.Now()
				source := &coredata.AccessReviewSource{
					ID:             gid.New(scope.GetTenantID(), coredata.AccessReviewSourceEntityType),
					OrganizationID: organizationID,
					Name:           req.Name,
					CsvData:        req.CsvData,
					CreatedAt:      now,
					UpdatedAt:      now,
				}

				if account != nil {
					source.ConnectorAccountID = &account.ID
				}

				// Park next_sync_at at the provider cadence until the create
				// resolver finishes AutoSelectDefaultOrganization and SyncNow.
				cadence, err := s.resolveSourceSyncCadence(ctx, conn, scope, source)
				if err != nil {
					return fmt.Errorf("cannot resolve deferred inventory sync cadence: %w", err)
				}

				nextSyncAt := now.Add(cadence)
				source.NextSyncAt = &nextSyncAt

				inserted, err := source.Insert(ctx, conn, scope)
				if err != nil {
					return fmt.Errorf("cannot insert access source: %w", err)
				}

				if !inserted {
					existing := &coredata.AccessReviewSource{}
					if err := existing.LoadByConnectorAccountID(ctx, conn, scope, *source.ConnectorAccountID); err != nil {
						return fmt.Errorf("cannot load access source by connector account: %w", err)
					}

					results[i] = EnsuredAccessReviewSource{Source: existing, Created: false}

					continue
				}

				results[i] = EnsuredAccessReviewSource{Source: source, Created: true}
			}

			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot create access source: %w", err)
	}

	return results, nil
}

func (s *Service) resolveCreateAccount(
	ctx context.Context,
	conn pg.Tx,
	scope coredata.Scoper,
	req CreateAccessReviewSourceRequest,
) (*coredata.ConnectorAccount, error) {
	if req.ConnectorAccountID != nil {
		account := &coredata.ConnectorAccount{}
		if err := account.LoadByID(ctx, conn, scope, *req.ConnectorAccountID); err != nil {
			return nil, fmt.Errorf("cannot load connector account: %w", err)
		}

		if account.OrganizationID != req.OrganizationID {
			return nil, fmt.Errorf("cannot load connector account: %w", coredata.ErrResourceNotFound)
		}

		return account, nil
	}

	if req.ConnectorID == nil {
		return nil, nil
	}

	cnnctr := &coredata.Connector{}
	if err := cnnctr.LoadByID(ctx, conn, scope, *req.ConnectorID, s.encryptionKey); err != nil {
		return nil, fmt.Errorf("cannot load connector: %w", err)
	}

	if cnnctr.OrganizationID != req.OrganizationID {
		return nil, fmt.Errorf("cannot load connector: %w", coredata.ErrResourceNotFound)
	}

	return resolveSourceAccount(ctx, s, conn, scope, cnnctr)
}

func refuseSCIMConnector(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	connectorID gid.GID,
) error {
	bridges := &coredata.SCIMBridges{}

	count, err := bridges.CountByConnectorID(ctx, conn, scope, connectorID)
	if err != nil {
		return fmt.Errorf("cannot count scim bridges for connector: %w", err)
	}

	if count > 0 {
		return fmt.Errorf("cannot use connector: it is used by a SCIM configuration: %w", coredata.ErrResourceInUse)
	}

	return nil
}

func accountConnectorID(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	accountID *gid.GID,
) (*gid.GID, error) {
	if accountID == nil {
		return nil, nil
	}

	account := &coredata.ConnectorAccount{}
	if err := account.LoadByID(ctx, conn, scope, *accountID); err != nil {
		return nil, fmt.Errorf("cannot load connector account: %w", err)
	}

	return &account.ConnectorID, nil
}

func (s *Service) ConnectorIDForAccount(
	ctx context.Context,
	scope coredata.Scoper,
	accountID gid.GID,
) (*gid.GID, error) {
	var connectorID *gid.GID

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			id, err := accountConnectorID(ctx, conn, scope, &accountID)
			if err != nil {
				return err
			}

			connectorID = id

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return connectorID, nil
}

func (s *Service) ConnectorIDsByAccountIDs(
	ctx context.Context,
	scope coredata.Scoper,
	accountIDs []gid.GID,
) (map[gid.GID]gid.GID, error) {
	var connectorIDs map[gid.GID]gid.GID

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			var err error

			connectorIDs, err = coredata.ConnectorIDsByAccountIDs(ctx, conn, scope, accountIDs)

			return err
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot load connector accounts: %w", err)
	}

	return connectorIDs, nil
}

func resolveSourceAccount(
	ctx context.Context,
	s *Service,
	conn pg.Tx,
	scope coredata.Scoper,
	cnnctr *coredata.Connector,
) (*coredata.ConnectorAccount, error) {
	externalID, _, err := s.providerRegistry.ResolveInitialAccount(cnnctr)
	if err != nil {
		return nil, err
	}

	if externalID != "" {
		account := &coredata.ConnectorAccount{}

		err := account.LoadByConnectorAndExternalID(ctx, conn, scope, cnnctr.ID, externalID)
		if err == nil {
			return account, nil
		}

		if !errors.Is(err, coredata.ErrResourceNotFound) {
			return nil, fmt.Errorf("cannot load connector account: %w", err)
		}

		return nil, ErrNoConnectorAccount
	}

	standalone := &coredata.ConnectorAccount{}

	err = standalone.LoadStandaloneByConnectorID(ctx, conn, scope, cnnctr.ID)
	if err == nil {
		return standalone, nil
	}

	if errors.Is(err, coredata.ErrResourceNotFound) {
		return nil, ErrNoConnectorAccount
	}

	return nil, err
}

func (s *Service) GetSource(
	ctx context.Context,
	scope coredata.Scoper,
	accessSourceID gid.GID,
) (*coredata.AccessReviewSource, error) {
	source := &coredata.AccessReviewSource{}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return source.LoadByID(ctx, conn, scope, accessSourceID)
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot get access source: %w", err)
	}

	return source, nil
}

func (s *Service) UpdateSource(
	ctx context.Context,
	scope coredata.Scoper,
	req UpdateAccessReviewSourceRequest,
) (*coredata.AccessReviewSource, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	source := &coredata.AccessReviewSource{}

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, conn pg.Tx) error {
			if err := source.LoadByIDForUpdate(ctx, conn, scope, req.AccessReviewSourceID); err != nil {
				return fmt.Errorf("cannot load access source: %w", err)
			}

			if req.Name != nil {
				if *req.Name != nil {
					source.Name = **req.Name
				}
			}

			if req.ConnectorID != nil {
				if *req.ConnectorID != nil {
					connector := &coredata.Connector{}
					if err := connector.LoadByID(ctx, conn, scope, **req.ConnectorID, s.encryptionKey); err != nil {
						return fmt.Errorf("cannot load connector: %w", err)
					}

					if connector.OrganizationID != source.OrganizationID {
						return fmt.Errorf("cannot load connector: %w", coredata.ErrResourceNotFound)
					}

					account, err := resolveSourceAccount(ctx, s, conn, scope, connector)
					if err != nil {
						return err
					}

					if account.OrganizationID != source.OrganizationID {
						return fmt.Errorf("cannot load connector account: %w", coredata.ErrResourceNotFound)
					}

					source.ConnectorAccountID = &account.ID

					if err := refuseSCIMConnector(ctx, conn, scope, account.ConnectorID); err != nil {
						return err
					}

					// Unique on connector_account_id. This pre-check only
					// produces a clearer error than the index 23505.
					other := &coredata.AccessReviewSource{}

					err = other.LoadByConnectorAccountID(ctx, conn, scope, account.ID)
					if err == nil && other.ID != source.ID {
						return fmt.Errorf("cannot update access source: connector account already referenced by another source: %w", coredata.ErrResourceInUse)
					}

					if err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
						return fmt.Errorf("cannot load access source by connector account: %w", err)
					}
				} else {
					source.ConnectorAccountID = nil
				}

				// A (re)linked account may resolve to a different instance
				// name; clear its synced flag so the name worker re-resolves
				// it, with a fresh retry budget.
				if source.ConnectorAccountID != nil {
					account := &coredata.ConnectorAccount{ID: *source.ConnectorAccountID}
					if err := account.ResetNameSyncByID(ctx, conn, scope); err != nil {
						return fmt.Errorf("cannot reset connector account name sync: %w", err)
					}
				}
			}

			csvUpdated := false

			if req.CsvData != nil {
				source.CsvData = *req.CsvData
				csvUpdated = true
			}

			source.UpdatedAt = time.Now()

			if err := source.Update(ctx, conn, scope); err != nil {
				return fmt.Errorf("cannot update access source: %w", err)
			}

			if csvUpdated {
				if _, err := s.enqueueInventorySyncRunAfterCSVUpdate(ctx, conn, scope, source); err != nil {
					return fmt.Errorf("cannot enqueue inventory sync after csv update: %w", err)
				}
			}

			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot update access source: %w", err)
	}

	return source, nil
}

func (s *Service) DeleteSource(
	ctx context.Context,
	scope coredata.Scoper,
	accessSourceID gid.GID,
) error {
	source := &coredata.AccessReviewSource{ID: accessSourceID}

	return s.pg.WithTx(
		ctx,
		func(ctx context.Context, conn pg.Tx) error {
			if err := source.Delete(ctx, conn, scope); err != nil {
				return fmt.Errorf("cannot delete access source: %w", err)
			}

			return nil
		},
	)
}

func (s *Service) ListSourcesForOrganizationID(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
	cursor *page.Cursor[coredata.AccessReviewSourceOrderField],
) (*page.Page[*coredata.AccessReviewSource, coredata.AccessReviewSourceOrderField], error) {
	var sources coredata.AccessReviewSources

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return sources.LoadByOrganizationID(ctx, conn, scope, organizationID, cursor)
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot list access sources: %w", err)
	}

	return page.NewPage(sources, cursor), nil
}

func (s *Service) CountSourcesForOrganizationID(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
) (int, error) {
	var count int

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) (err error) {
			sources := coredata.AccessReviewSources{}
			count, err = sources.CountByOrganizationID(ctx, conn, scope, organizationID)

			return err
		},
	)
	if err != nil {
		return 0, fmt.Errorf("cannot count access sources: %w", err)
	}

	return count, nil
}

// loadConfiguredConnector loads a connector by ID with its connection decrypted
// and the deployment's runtime configuration injected. The raw
// ErrResourceNotFound is propagated so callers can decide how to treat a missing
// connector.
func (s *Service) loadConfiguredConnector(
	ctx context.Context,
	scope coredata.Scoper,
	connectorID gid.GID,
) (*coredata.Connector, error) {
	dbConnector, err := s.loadConnector(ctx, scope, connectorID)
	if err != nil {
		return nil, err
	}

	if err := s.connectorRegistry.ConfigureConnection(
		string(dbConnector.Provider),
		dbConnector.Connection,
	); err != nil {
		return nil, fmt.Errorf("cannot configure connector connection: %w", err)
	}

	return dbConnector, nil
}

// BuildHTTPClient loads a connector by ID with decrypted credentials
// and returns an HTTP client with token refresh support. If the token was
// refreshed during client creation, the updated credentials are persisted.
//
// It fails for a connector whose credential does not ride on HTTP (workload
// identity). Callers that must handle both kinds should branch on the protocol
// from loadConnectorMetadata first, as ProbeConnector does.
func (s *Service) BuildHTTPClient(
	ctx context.Context,
	scope coredata.Scoper,
	connectorID gid.GID,
) (*http.Client, *coredata.Connector, error) {
	dbConnector, err := s.loadConfiguredConnector(ctx, scope, connectorID)
	if err != nil {
		return nil, nil, err
	}

	httpClient, err := s.httpClientFor(ctx, scope, dbConnector)
	if err != nil {
		return nil, nil, err
	}

	return httpClient, dbConnector, nil
}

// httpClientFor builds the client for an already-loaded HTTP connection,
// persisting an OAuth2 access token the refresh replaced so later calls and
// other workers use it.
func (s *Service) httpClientFor(
	ctx context.Context,
	scope coredata.Scoper,
	dbConnector *coredata.Connector,
) (*http.Client, error) {
	oauth2Conn := connectorprotocol.OAuth2ConnectionOf(dbConnector.Connection)

	var tokenBefore string
	if oauth2Conn != nil {
		tokenBefore = oauth2Conn.AccessToken
	}

	httpClient, err := connectorprovider.HTTPClient(
		ctx,
		s.connectorRegistry,
		s.providerRegistry,
		dbConnector,
	)
	if err != nil {
		return nil, fmt.Errorf("cannot create HTTP client: %w", err)
	}

	if oauth2Conn != nil && oauth2Conn.AccessToken != tokenBefore {
		dbConnector.UpdatedAt = time.Now()

		if err := s.pg.WithTx(
			ctx,
			func(ctx context.Context, tx pg.Tx) error {
				return dbConnector.UpdateConnection(ctx, tx, scope, s.encryptionKey)
			},
		); err != nil {
			return nil, fmt.Errorf("cannot persist refreshed token: %w", err)
		}
	}

	return httpClient, nil
}

func (s *Service) ConfigureAccessReviewSource(
	ctx context.Context,
	scope coredata.Scoper,
	req ConfigureAccessReviewSourceRequest,
) (*coredata.AccessReviewSource, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	source := &coredata.AccessReviewSource{}

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, conn pg.Tx) error {
			if err := source.LoadByID(ctx, conn, scope, req.AccessReviewSourceID); err != nil {
				return fmt.Errorf("cannot load access source: %w", err)
			}

			if source.ConnectorAccountID == nil {
				return fmt.Errorf("cannot configure access source: no connector attached")
			}

			connectorID, err := accountConnectorID(ctx, conn, scope, source.ConnectorAccountID)
			if err != nil {
				return err
			}

			dbConnector := &coredata.Connector{ID: *connectorID}
			if err := dbConnector.LockByID(ctx, conn, scope); err != nil {
				return fmt.Errorf("cannot lock connector: %w", err)
			}

			if err := dbConnector.LoadByID(ctx, conn, scope, *connectorID, s.encryptionKey); err != nil {
				return fmt.Errorf("cannot load connector: %w", err)
			}

			// TOCTOU guard for the auto-default path: if the org was set (e.g.
			// by a concurrent user pick) after the caller observed it as unset,
			// leave the existing selection untouched.
			if req.OnlyIfUnset {
				if cfg, ok := providerOrgConfigs[dbConnector.Provider]; ok && cfg.SelectedSlug(dbConnector) != "" {
					return nil
				}
			}

			if !ProviderSupportsOrganizationPicker(dbConnector.Provider, dbConnector.Protocol) {
				return ErrOrganizationPickerUnsupported
			}

			reg, ok := s.providerRegistry.Get(dbConnector.Provider)
			if !ok || reg.SetOrganizationSettings == nil {
				return fmt.Errorf("cannot configure access source: provider %s does not support organization configuration", dbConnector.Provider)
			}

			if err := reg.SetOrganizationSettings(dbConnector, req.OrganizationSlug); err != nil {
				return fmt.Errorf("cannot set %s settings: %w", dbConnector.Provider, err)
			}

			dbConnector.UpdatedAt = time.Now()

			if err := dbConnector.Update(ctx, conn, scope, s.encryptionKey); err != nil {
				return fmt.Errorf("cannot update connector: %w", err)
			}

			externalID, name, err := s.providerRegistry.ResolveInitialAccount(dbConnector)
			if err != nil {
				return err
			}

			if _, err := coredata.SyncStandaloneAccount(ctx, conn, scope, dbConnector, externalID, name); err != nil {
				return err
			}

			// The selected org changed, so the resolvable instance name may
			// have too; clear the synced flag so the name worker
			// re-resolves the display name, with a fresh retry budget.
			accounts := &coredata.ConnectorAccounts{}
			if err := accounts.ResetNameSyncByConnectorID(ctx, conn, scope, dbConnector.ID); err != nil {
				return fmt.Errorf("cannot reset connector account name sync: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return source, nil
}

// loadConnectorMetadata loads a connector's metadata (provider, settings)
// without decrypting the connection. The raw ErrResourceNotFound is
// propagated so callers can decide how to treat a missing connector.
func (s *Service) loadConnectorMetadata(
	ctx context.Context,
	scope coredata.Scoper,
	connectorID gid.GID,
) (*coredata.Connector, error) {
	dbConnector := &coredata.Connector{}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return dbConnector.LoadMetadataByID(ctx, conn, scope, connectorID)
		},
	)
	if err != nil {
		return nil, err
	}

	return dbConnector, nil
}

// ProbeConnector verifies the connector's credential is still accepted by the
// provider, taking the HTTP or the cloud path according to the connection's own
// credential model. A nil return means connected (or that the provider
// registers no probe); coredata.ErrResourceNotFound means the connector is
// gone. Keeping the branch here rather than in the resolver is what stops a
// healthy workload identity connector from reporting itself disconnected.
func (s *Service) ProbeConnector(
	ctx context.Context,
	scope coredata.Scoper,
	connectorID gid.GID,
) error {
	dbConnector, err := s.loadConfiguredConnector(ctx, scope, connectorID)
	if err != nil {
		return err
	}

	// Only a ProbeError means the credential or the provider is at fault;
	// everything else returned here is Probo's own.
	switch dbConnector.Connection.(type) {
	case *connectorprotocol.WorkloadIdentityConnection:
		session, err := s.OpenSession(ctx, dbConnector, "")
		if err != nil {
			return err
		}

		if err := s.providerRegistry.ProbeCloudConnection(ctx, session, dbConnector); err != nil {
			if !IsProviderVerdict(err) {
				return err
			}

			return NewProbeError(dbConnector.Provider, err)
		}

		return nil

	case connectorprotocol.HTTPConnection:
		// The eager token refresh runs here, so a revoked grant fails the
		// probe before any request is made.
		httpClient, err := s.httpClientFor(ctx, scope, dbConnector)
		if err != nil {
			if !IsProviderVerdict(err) {
				return err
			}

			return NewProbeError(dbConnector.Provider, err)
		}

		return s.probeHTTPConnector(ctx, httpClient, dbConnector)

	default:
		return fmt.Errorf(
			"cannot probe %s connector: credential is of no known kind",
			dbConnector.Provider,
		)
	}
}

// ClassifyConnectorHealth is the verdict a background probe stores. A
// provider refusal is a status. A missing connector and any other failure
// are returned so the run can fail without an event.
func (s *Service) ClassifyConnectorHealth(
	ctx context.Context,
	scope coredata.Scoper,
	connectorID gid.GID,
) (coredata.ConnectorHealthStatus, *string, error) {
	err := s.ProbeConnector(ctx, scope, connectorID)
	if err != nil {
		return connectorHealthVerdict(err, false)
	}

	needsReconnect, err := s.SourceNeedsReconnect(ctx, scope, connectorID)
	if err != nil {
		return "", nil, err
	}

	return connectorHealthVerdict(nil, needsReconnect)
}

func connectorHealthVerdict(
	probeErr error,
	needsReconnect bool,
) (coredata.ConnectorHealthStatus, *string, error) {
	if probeErr != nil {
		// A typed nil is not a verdict. AsType reports it as a match.
		if typed, ok := errors.AsType[*ProbeError](probeErr); ok && typed != nil {
			status := coredata.ConnectorHealthStatusDisconnected
			if IsProbeOperationRefused(probeErr) {
				status = coredata.ConnectorHealthStatusNotAuthorized
			}

			code := ProbeFailureCode(probeErr)

			return status, &code, nil
		}

		return "", nil, probeErr
	}

	if needsReconnect {
		return coredata.ConnectorHealthStatusReconnectRequired, nil, nil
	}

	return coredata.ConnectorHealthStatusConnected, nil, nil
}

// newConnectorCheckTimeout bounds how long a create waits on the provider.
const newConnectorCheckTimeout = 15 * time.Second

// CheckNewAPIKeyConnector probes an API-key connector that is not saved yet,
// when its provider checks its settings. It returns the setting the provider
// refused, or nil; any other outcome is logged and left to the saved
// connector's connection status.
func (s *Service) CheckNewAPIKeyConnector(
	ctx context.Context,
	prvdr coredata.ConnectorProvider,
	conn *connectorprotocol.APIKeyConnection,
	rawSettings json.RawMessage,
) *drivers.SettingRejectedError {
	reg, ok := s.providerRegistry.Get(prvdr)
	if !ok || !reg.ChecksSettingsBeforeSave() {
		return nil
	}

	checkCtx, cancel := context.WithTimeout(ctx, newConnectorCheckTimeout)
	defer cancel()

	err := s.probeNewAPIKeyConnector(checkCtx, prvdr, conn, rawSettings)
	if err == nil {
		return nil
	}

	if rejected, ok := errors.AsType[*drivers.SettingRejectedError](err); ok && rejected != nil {
		return rejected
	}

	providerField := log.String("provider", prvdr.String())

	_, isProbeErr := errors.AsType[*ProbeError](err)
	if isProbeErr || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		s.logger.WarnCtx(
			ctx,
			"cannot check connector before save, saving anyway",
			providerField,
			log.String("probe_failure", ProbeFailureCode(err)),
		)

		return nil
	}

	s.logger.ErrorCtx(
		ctx,
		"cannot check connector before save, saving anyway",
		providerField,
		log.String("probe_failure", ProbeFailureCode(err)),
	)

	return nil
}

func (s *Service) probeNewAPIKeyConnector(
	ctx context.Context,
	prvdr coredata.ConnectorProvider,
	conn *connectorprotocol.APIKeyConnection,
	rawSettings json.RawMessage,
) error {
	dbConnector := &coredata.Connector{
		Provider:    prvdr,
		Protocol:    coredata.ConnectorProtocolAPIKey,
		RawSettings: []byte(rawSettings),
		Connection:  conn,
	}

	httpClient, err := connectorprovider.HTTPClient(ctx, s.connectorRegistry, s.providerRegistry, dbConnector)
	if err != nil {
		return fmt.Errorf("cannot create HTTP client: %w", err)
	}

	return s.probeHTTPConnector(ctx, httpClient, dbConnector)
}

func (s *Service) probeHTTPConnector(
	ctx context.Context,
	httpClient *http.Client,
	dbConnector *coredata.Connector,
) error {
	if err := s.providerRegistry.ProbeConnection(ctx, httpClient, dbConnector); err != nil {
		if !IsProviderVerdict(err) {
			return withoutRequestURL(err)
		}

		return NewProbeError(dbConnector.Provider, err)
	}

	return nil
}

// withoutRequestURL drops the request URL a *url.Error prints, since it
// carries connector settings, and keeps its cause.
func withoutRequestURL(err error) error {
	urlErr, ok := errors.AsType[*url.Error](err)
	if !ok || urlErr == nil {
		return err
	}

	return fmt.Errorf("cannot send probe request: %w", urlErr.Err)
}

func (s *Service) requireListedOrganizationSlug(
	ctx context.Context,
	scope coredata.Scoper,
	connectorID gid.GID,
	slug string,
) error {
	orgs, err := s.ProviderOrganizations(ctx, scope, connectorID)
	if err != nil {
		return fmt.Errorf("cannot list provider organizations: %w", err)
	}

	if slices.ContainsFunc(
		orgs,
		func(org drivers.Organization) bool {
			return org.Slug == slug
		},
	) {
		return nil
	}

	return validator.ValidationErrors{
		{
			Field:   "organization_slug",
			Code:    validator.ErrorCodeInvalidEnum,
			Message: "must be an organization the provider lists for this connector",
			Value:   slug,
		},
	}
}

// ProviderOrganizations lists the orgs/workspaces the connector backing the
// source can be scoped to, for the picker UI. Returns an empty list when the
// connector is gone or the provider has no picker.
func (s *Service) ProviderOrganizations(
	ctx context.Context,
	scope coredata.Scoper,
	connectorID gid.GID,
) ([]drivers.Organization, error) {
	// Resolve the picker from cheap metadata first. Only a provider that has one
	// should pay for the connector decrypt, token refresh, and HTTP-client build
	// below — and a workload identity connector, which has no picker and no HTTP
	// credential, must not reach them at all.
	dbMeta, err := s.loadConnectorMetadata(ctx, scope, connectorID)
	if err != nil {
		if errors.Is(err, coredata.ErrResourceNotFound) {
			return nil, nil
		}

		return nil, fmt.Errorf("cannot load connector metadata: %w", err)
	}

	cfg, ok := providerOrgConfigs[dbMeta.Provider]
	if !ok || !ProviderSupportsOrganizationPicker(dbMeta.Provider, dbMeta.Protocol) {
		return nil, nil
	}

	httpClient, dbConnector, err := s.BuildHTTPClient(ctx, scope, connectorID)
	if err != nil {
		if errors.Is(err, coredata.ErrResourceNotFound) {
			return nil, nil
		}

		return nil, fmt.Errorf("cannot get connector HTTP client: %w", err)
	}

	orgs, err := cfg.ListOrgs(ctx, httpClient, s.providerListBaseURL(dbConnector.Provider))
	if err != nil {
		return nil, err
	}

	return orgs, nil
}

// providerListBaseURL returns the base URL a picker's ListOrgs call should
// target: the provider registration's static API root (Endpoints.APIBase),
// falling back to Endpoints.Identity when the provider has no static data
// root of its own. DocuSign is that case — it declares no APIBase, but its
// Identity host is exactly the host ListDocuSignOrganizations needs, so the
// fallback lets an Identity override reach the picker the same way it
// reaches the driver and name resolver. Returns "" when the provider is not
// registered or declares neither; listers treat "" as "no override" and
// fall back to their production base.
func (s *Service) providerListBaseURL(connectorProvider coredata.ConnectorProvider) string {
	reg, ok := s.providerRegistry.Get(connectorProvider)
	if !ok {
		return ""
	}

	if reg.Endpoints.APIBase != "" {
		return reg.Endpoints.APIBase
	}

	return reg.Endpoints.Identity
}

// SelectedOrganizationSlug returns the org identifier currently configured on
// the connector backing the source, or "" when none is set or the provider
// has no picker. ErrResourceNotFound is propagated for a missing connector.
func (s *Service) SelectedOrganizationSlug(
	ctx context.Context,
	scope coredata.Scoper,
	connectorID gid.GID,
) (string, error) {
	dbConnector, err := s.loadConnectorMetadata(ctx, scope, connectorID)
	if err != nil {
		return "", err
	}

	cfg, ok := providerOrgConfigs[dbConnector.Provider]
	if !ok {
		return "", nil
	}

	return cfg.SelectedSlug(dbConnector), nil
}

// SourceNeedsConfiguration reports whether the connector backing the source
// has a picker UI and no org selected yet. ErrResourceNotFound is propagated
// for a missing connector.
func (s *Service) SourceNeedsConfiguration(
	ctx context.Context,
	scope coredata.Scoper,
	connectorID gid.GID,
) (bool, error) {
	dbConnector, err := s.loadConnectorMetadata(ctx, scope, connectorID)
	if err != nil {
		return false, err
	}

	return connectorNeedsConfiguration(dbConnector), nil
}

func connectorNeedsConfiguration(c *coredata.Connector) bool {
	cfg, ok := providerOrgConfigs[c.Provider]
	if !ok || !ProviderSupportsOrganizationPicker(c.Provider, c.Protocol) {
		return false
	}

	return cfg.SelectedSlug(c) == ""
}

// SourceMissingOAuthScopes returns the OAuth scopes required by the current
// provider registration that are absent from the connector's stored grant.
// Only OAuth2 connectors are checked: API-key (and other non-OAuth)
// credentials have no grant scopes and return an empty slice, even when the
// provider also advertises OAuth2Scopes for its dual-auth path.
// ErrResourceNotFound is propagated for a missing connector.
func (s *Service) SourceMissingOAuthScopes(
	ctx context.Context,
	scope coredata.Scoper,
	connectorID gid.GID,
) ([]string, error) {
	dbConnector, err := s.loadConnector(ctx, scope, connectorID)
	if err != nil {
		return nil, err
	}

	required := s.providerRegistry.ProviderOAuth2Scopes(dbConnector.Provider)

	return missingOAuthScopesForConnector(*dbConnector, required), nil
}

// SourceNeedsReconnect reports whether the connector must be reconnected:
// it misses OAuth scopes the current provider registration requires, unless
// the registration's NeedsReconnect decides otherwise. ErrResourceNotFound is
// propagated for a missing connector.
func (s *Service) SourceNeedsReconnect(
	ctx context.Context,
	scope coredata.Scoper,
	connectorID gid.GID,
) (bool, error) {
	dbConnector, err := s.loadConnector(ctx, scope, connectorID)
	if err != nil {
		return false, err
	}

	required := s.providerRegistry.ProviderOAuth2Scopes(dbConnector.Provider)
	missing := missingOAuthScopesForConnector(*dbConnector, required)

	if reg, ok := s.providerRegistry.Get(dbConnector.Provider); ok && reg.NeedsReconnect != nil {
		return reg.NeedsReconnect(dbConnector, missing), nil
	}

	return len(missing) > 0, nil
}

// ValidateConnectorInstall runs the provider's install check against a
// connection fresh from the OAuth callback, before it is saved. A
// *drivers.InstallRejectedError carries a message for the user.
func (s *Service) ValidateConnectorInstall(
	ctx context.Context,
	provider coredata.ConnectorProvider,
	conn connectorprotocol.Connection,
) error {
	reg, ok := s.providerRegistry.Get(provider)
	if !ok || reg.ValidateInstall == nil {
		return nil
	}

	if _, ok := conn.(connectorprotocol.HTTPConnection); !ok {
		return nil
	}

	httpClient, err := connectorprovider.HTTPClient(
		ctx,
		s.connectorRegistry,
		s.providerRegistry,
		&coredata.Connector{Provider: provider, Connection: conn},
	)
	if err != nil {
		return fmt.Errorf("cannot create HTTP client for %s connector: %w", provider, err)
	}

	if err := reg.ValidateInstall(ctx, httpClient, reg.Endpoints); err != nil {
		return fmt.Errorf("cannot validate %s connector install: %w", provider, err)
	}

	return nil
}

func (s *Service) loadConnector(
	ctx context.Context,
	scope coredata.Scoper,
	connectorID gid.GID,
) (*coredata.Connector, error) {
	var dbConnector coredata.Connector

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return dbConnector.LoadByID(ctx, conn, scope, connectorID, s.encryptionKey)
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot load connector: %w", err)
	}

	return &dbConnector, nil
}

// missingOAuthScopesForConnector returns scopes in required that are absent
// from the connector's stored OAuth grant. Connections that do not support
// scope-grant checks (API key, install-scoped apps, …) and empty required
// lists yield an empty result. A nil Connection falls back to the protocol
// capability probe.
func missingOAuthScopesForConnector(
	dbConnector coredata.Connector,
	required []string,
) []string {
	if !connectorprotocol.SupportsScopeGrantCheckFor(
		dbConnector.Connection,
		connectorprotocol.ProtocolType(dbConnector.Protocol),
	) {
		return []string{}
	}

	if len(required) == 0 {
		return []string{}
	}

	var granted []string
	if dbConnector.Connection != nil {
		granted = dbConnector.Connection.Scopes()
	}

	// Microsoft (and similar OIDC providers) omit offline_access from the
	// token scope echo even when a refresh token was issued. Treat a
	// refresh token as proof of that grant for missing-scope checks only —
	// never synthesize it into Connection.Scopes(), which reconnect uses
	// to build the next authorize request (Google rejects offline_access).
	if connectionHasRefreshToken(dbConnector.Connection) {
		granted = connectorprotocol.UnionScopes(granted, []string{"offline_access"})
	}

	return connectorprotocol.MissingScopes(required, granted)
}

func connectionHasRefreshToken(c connectorprotocol.Connection) bool {
	switch conn := c.(type) {
	case *connectorprotocol.OAuth2Connection:
		return conn.RefreshToken != ""
	case *connectorprotocol.SlackConnection:
		return conn.RefreshToken != ""
	default:
		return false
	}
}

// SelectSoleOrganization writes the only listed org onto a picker connector
// that has none yet, and syncs that slug onto its account row. Several orgs,
// or a failure to list, leave the implicit account so the user picks. It never
// fails the create that called it.
func (s *Service) SelectSoleOrganization(
	ctx context.Context,
	scope coredata.Scoper,
	connectorID gid.GID,
) {
	dbMeta, err := s.loadConnectorMetadata(ctx, scope, connectorID)
	if err != nil {
		if !errors.Is(err, coredata.ErrResourceNotFound) {
			s.logger.WarnCtx(ctx, "cannot load connector metadata for sole organization", log.Error(err))
		}

		return
	}

	cfg, ok := providerOrgConfigs[dbMeta.Provider]
	if !ok || !ProviderSupportsOrganizationPicker(dbMeta.Provider, dbMeta.Protocol) {
		return
	}

	if cfg.SelectedSlug(dbMeta) != "" {
		return
	}

	httpClient, dbConnector, err := s.BuildHTTPClient(ctx, scope, connectorID)
	if err != nil {
		if !errors.Is(err, coredata.ErrResourceNotFound) {
			s.logger.WarnCtx(ctx, "cannot load connector for sole organization", log.Error(err))
		}

		return
	}

	listCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	orgs, err := cfg.ListOrgs(listCtx, httpClient, s.providerListBaseURL(dbMeta.Provider))
	if err != nil {
		s.logger.WarnCtx(
			ctx,
			"cannot list provider organizations for sole selection",
			log.String("provider", dbConnector.Provider.String()),
			log.Error(err),
		)

		return
	}

	if len(orgs) != 1 {
		return
	}

	if err := s.applyOrganizationSlug(ctx, scope, connectorID, orgs[0].Slug, true); err != nil {
		s.logger.WarnCtx(
			ctx,
			"cannot apply sole provider organization",
			log.String("provider", dbConnector.Provider.String()),
			log.Error(err),
		)
	}
}

// SetConnectorOrganization writes slug onto a picker connector and syncs its
// single account row, including when a slug is already set. slug must be one
// the provider currently lists for the connector.
func (s *Service) SetConnectorOrganization(
	ctx context.Context,
	scope coredata.Scoper,
	connectorID gid.GID,
	slug string,
) error {
	dbMeta, err := s.loadConnectorMetadata(ctx, scope, connectorID)
	if err != nil {
		return fmt.Errorf("cannot load connector: %w", err)
	}

	if !ProviderSupportsOrganizationPicker(dbMeta.Provider, dbMeta.Protocol) {
		return ErrOrganizationPickerUnsupported
	}

	if err := s.requireListedOrganizationSlug(ctx, scope, connectorID, slug); err != nil {
		return err
	}

	if err := s.applyOrganizationSlug(ctx, scope, connectorID, slug, false); err != nil {
		return err
	}

	if err := s.pg.WithTx(ctx, func(ctx context.Context, conn pg.Tx) error {
		accounts := &coredata.ConnectorAccounts{}

		return accounts.ResetNameSyncByConnectorID(ctx, conn, scope, connectorID)
	}); err != nil {
		return fmt.Errorf("cannot reset connector account name sync: %w", err)
	}

	return nil
}

// applyOrganizationSlug stores slug on the connector and rewrites its single
// account row. A slug that arrived while the list was in flight is left as-is.
func (s *Service) applyOrganizationSlug(
	ctx context.Context,
	scope coredata.Scoper,
	connectorID gid.GID,
	slug string,
	onlyIfUnset bool,
) error {
	return s.pg.WithTx(
		ctx,
		func(ctx context.Context, conn pg.Tx) error {
			dbConnector := &coredata.Connector{ID: connectorID}
			if err := dbConnector.LockByID(ctx, conn, scope); err != nil {
				return fmt.Errorf("cannot lock connector: %w", err)
			}

			if err := dbConnector.LoadByID(ctx, conn, scope, connectorID, s.encryptionKey); err != nil {
				return fmt.Errorf("cannot load connector: %w", err)
			}

			cfg, ok := providerOrgConfigs[dbConnector.Provider]
			if onlyIfUnset && ok && cfg.SelectedSlug(dbConnector) != "" {
				return nil
			}

			if ok && cfg.SelectedSlug(dbConnector) == slug {
				return nil
			}

			reg, ok := s.providerRegistry.Get(dbConnector.Provider)
			if !ok || reg.SetOrganizationSettings == nil {
				return fmt.Errorf("cannot set organization: provider %s does not support it", dbConnector.Provider)
			}

			if err := reg.SetOrganizationSettings(dbConnector, slug); err != nil {
				return fmt.Errorf("cannot set %s settings: %w", dbConnector.Provider, err)
			}

			dbConnector.UpdatedAt = time.Now()

			if err := dbConnector.Update(ctx, conn, scope, s.encryptionKey); err != nil {
				return fmt.Errorf("cannot update connector: %w", err)
			}

			externalID, name, err := s.providerRegistry.ResolveInitialAccount(dbConnector)
			if err != nil {
				return err
			}

			if _, err := coredata.SyncStandaloneAccount(ctx, conn, scope, dbConnector, externalID, name); err != nil {
				return err
			}

			return nil
		},
	)
}

// AutoSelectDefaultOrganization picks the first workspace/org a freshly linked
// picker-provider source can see when none is selected yet, so the source is
// usable immediately instead of failing its first campaign fetch. The picker
// stays available to switch when several are listed.
//
// Best-effort: any failure leaves the source in its "needs configuration"
// state (the picker is the fallback); it never errors and must not fail the
// create/update that triggered it.
func (s *Service) AutoSelectDefaultOrganization(
	ctx context.Context,
	scope coredata.Scoper,
	source *coredata.AccessReviewSource,
) {
	if source == nil || source.ConnectorAccountID == nil {
		return
	}

	connectorID, err := s.ConnectorIDForAccount(ctx, scope, *source.ConnectorAccountID)
	if err != nil {
		s.logger.WarnCtx(ctx, "cannot load connector account for default organization", log.Error(err))

		return
	}

	// Resolve the provider from cheap metadata first: only picker providers
	// that still need defaulting should pay for the connector decrypt, token
	// refresh, and HTTP-client build below (all ~50 other providers skip it).
	dbMeta, err := s.loadConnectorMetadata(ctx, scope, *connectorID)
	if err != nil {
		// A missing connector is not worth logging: the picker simply never
		// surfaces a default.
		if !errors.Is(err, coredata.ErrResourceNotFound) {
			s.logger.WarnCtx(ctx, "cannot load connector metadata for default organization", log.Error(err))
		}

		return
	}

	cfg, ok := providerOrgConfigs[dbMeta.Provider]
	if !ok || !ProviderSupportsOrganizationPicker(dbMeta.Provider, dbMeta.Protocol) {
		return
	}

	// Never override an org the user (or an earlier default) already picked.
	if cfg.SelectedSlug(dbMeta) != "" {
		return
	}

	httpClient, dbConnector, err := s.BuildHTTPClient(ctx, scope, *connectorID)
	if err != nil {
		if !errors.Is(err, coredata.ErrResourceNotFound) {
			s.logger.WarnCtx(ctx, "cannot load connector for default organization", log.Error(err))
		}

		return
	}

	// Bound the outbound provider call so a hung provider cannot stall the
	// create/update mutation that triggered the defaulting.
	listCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	orgs, err := cfg.ListOrgs(listCtx, httpClient, s.providerListBaseURL(dbMeta.Provider))
	if err != nil {
		s.logger.WarnCtx(
			ctx,
			"cannot list provider organizations for default selection",
			log.String("provider", dbConnector.Provider.String()),
			log.Error(err),
		)

		return
	}

	if len(orgs) == 0 {
		return
	}

	// OnlyIfUnset guards against a user picking an org while ListOrgs was in
	// flight: the configure re-checks inside its tx and does not overwrite.
	if _, err := s.ConfigureAccessReviewSource(
		ctx,
		scope,
		ConfigureAccessReviewSourceRequest{
			AccessReviewSourceID: source.ID,
			OrganizationSlug:     orgs[0].Slug,
			OnlyIfUnset:          true,
		},
	); err != nil {
		s.logger.WarnCtx(
			ctx,
			"cannot apply default provider organization",
			log.String("provider", dbConnector.Provider.String()),
			log.Error(err),
		)
	}
}
