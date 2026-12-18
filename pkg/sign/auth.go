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

package sign

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

// APIAuth is the resolved authorization context for a Sign API request.
type APIAuth struct {
	OrganizationID gid.GID
	IsSecret       bool
	Agreement      *coredata.Agreement
}

// IsSecretKey reports whether key looks like a signing secret key.
func IsSecretKey(key string) bool {
	return isSecretKey(key)
}

// OriginAllowed reports whether origin is permitted by allowedOrigins.
// An empty allow-list permits every origin.
func originAllowed(origin string, allowedOrigins []string) bool {
	if len(allowedOrigins) == 0 {
		return true
	}

	for _, allowed := range allowedOrigins {
		if strings.EqualFold(allowed, origin) {
			return true
		}
	}

	return false
}

// AuthenticateAPIKey authenticates a Bearer key for a Sign API request.
// When agreementIDParam is set, the key must authorize that config.
// Origin is checked for publishable keys when non-empty.
func (s *Service) AuthenticateAPIKey(
	ctx context.Context,
	key string,
	agreementIDParam string,
	origin string,
) (*APIAuth, error) {
	if !isPublishableKey(key) && !isSecretKey(key) {
		return nil, ErrInvalidKey
	}

	var auth *APIAuth

	err := s.pg.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		var err error

		if isPublishableKey(key) {
			auth, err = s.resolvePublishableKey(ctx, conn, key, agreementIDParam, origin)
			if err != nil {
				return fmt.Errorf("cannot authenticate publishable key: %w", err)
			}

			return nil
		}

		auth, err = s.resolveSecretKeyForAgreement(ctx, conn, key, agreementIDParam)
		if err != nil {
			return fmt.Errorf("cannot authenticate secret key: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("cannot authenticate API key: %w", err)
	}

	return auth, nil
}

func (s *Service) resolvePublishableKey(
	ctx context.Context,
	conn pg.Querier,
	key string,
	agreementIDParam string,
	origin string,
) (*APIAuth, error) {
	var cfg coredata.Agreement
	if err := cfg.LoadByPublishableKey(ctx, conn, key); err != nil {
		return nil, ErrInvalidKey
	}

	if agreementIDParam != "" {
		reqID, err := gid.ParseGID(agreementIDParam)
		if err != nil || reqID != cfg.ID {
			return nil, ErrConfigNotFound
		}
	}

	if cfg.State == coredata.AgreementStateArchived ||
		cfg.State != coredata.AgreementStateActive {
		return nil, ErrConfigNotActive
	}

	if origin != "" && !originAllowed(origin, cfg.AllowedOrigins) {
		return nil, ErrOriginNotAllowed
	}

	return &APIAuth{
		OrganizationID: cfg.OrganizationID,
		IsSecret:       false,
		Agreement:      &cfg,
	}, nil
}

func (s *Service) resolveSecretKeyForAgreement(
	ctx context.Context,
	conn pg.Querier,
	key string,
	agreementIDParam string,
) (*APIAuth, error) {
	if agreementIDParam == "" {
		return nil, ErrInvalidKey
	}

	cfgID, err := gid.ParseGID(agreementIDParam)
	if err != nil {
		return nil, ErrConfigNotFound
	}

	scope := coredata.NewScopeFromObjectID(cfgID)

	var cfg coredata.Agreement
	if err := cfg.LoadByID(ctx, conn, scope, cfgID); err != nil {
		if errors.Is(err, coredata.ErrResourceNotFound) {
			return nil, ErrConfigNotFound
		}

		return nil, ErrInvalidKey
	}

	if err := s.verifyOrganizationSecret(ctx, conn, key, cfg.OrganizationID); err != nil {
		return nil, err
	}

	return &APIAuth{
		OrganizationID: cfg.OrganizationID,
		IsSecret:       true,
		Agreement:      &cfg,
	}, nil
}

func (s *Service) verifyOrganizationSecret(
	ctx context.Context,
	conn pg.Querier,
	key string,
	organizationID gid.GID,
) error {
	if !isSecretKey(key) {
		return ErrSecretKeyRequired
	}

	orgScope := coredata.NewScopeFromObjectID(organizationID)

	var secret coredata.OrganizationSigningSecret
	if err := secret.LoadByOrganizationID(ctx, conn, orgScope, organizationID); err != nil {
		return ErrInvalidKey
	}

	if !SecretHashMatches(key, secret.HashedSecretKey) {
		return ErrInvalidKey
	}

	return nil
}

// AuthenticateAgreementKey verifies that key authorizes the given agreement.
func (s *Service) AuthenticateAgreementKey(
	ctx context.Context,
	key string,
	cfg *coredata.Agreement,
) error {
	err := s.pg.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		return s.authenticateAgreementKeyConn(ctx, conn, key, cfg)
	})
	if err != nil {
		return fmt.Errorf("cannot authenticate config key: %w", err)
	}

	return nil
}

func (s *Service) authenticateAgreementKeyConn(
	ctx context.Context,
	conn pg.Querier,
	key string,
	cfg *coredata.Agreement,
) error {
	if isPublishableKey(key) {
		if cfg.PublishableKey != key {
			return ErrInvalidKey
		}
	} else if isSecretKey(key) {
		if err := s.verifyOrganizationSecret(ctx, conn, key, cfg.OrganizationID); err != nil {
			return err
		}
	} else {
		return ErrInvalidKey
	}

	return nil
}

// AuthorizeAgreementSecret loads cfgID and verifies the org secret key.
func (s *Service) AuthorizeAgreementSecret(
	ctx context.Context,
	key string,
	cfgID gid.GID,
) (*coredata.Agreement, error) {
	if !isSecretKey(key) {
		return nil, ErrSecretKeyRequired
	}

	var cfg coredata.Agreement

	err := s.pg.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		cfgScope := coredata.NewScopeFromObjectID(cfgID)
		if err := cfg.LoadByID(ctx, conn, cfgScope, cfgID); err != nil {
			if errors.Is(err, coredata.ErrResourceNotFound) {
				return ErrConfigNotFound
			}

			return fmt.Errorf("cannot load agreement: %w", err)
		}

		if err := s.verifyOrganizationSecret(ctx, conn, key, cfg.OrganizationID); err != nil {
			return fmt.Errorf("cannot verify organization secret: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("cannot authorize agreement secret: %w", err)
	}

	return &cfg, nil
}

// AuthorizeAcceptanceRevocation loads the acceptance and verifies the secret key
// against its organization and agreement.
func (s *Service) AuthorizeAcceptanceRevocation(
	ctx context.Context,
	key string,
	acceptanceID gid.GID,
) (*coredata.AgreementAcceptance, error) {
	if !isSecretKey(key) {
		return nil, ErrSecretKeyRequired
	}

	var stored coredata.AgreementAcceptance

	err := s.pg.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		scope := coredata.NewScopeFromObjectID(acceptanceID)
		if err := stored.LoadByID(ctx, conn, scope, acceptanceID); err != nil {
			if errors.Is(err, coredata.ErrResourceNotFound) {
				return ErrAcceptanceNotFound
			}

			return fmt.Errorf("cannot load acceptance: %w", err)
		}

		if err := s.verifyOrganizationSecret(ctx, conn, key, stored.OrganizationID); err != nil {
			return fmt.Errorf("cannot verify organization secret: %w", err)
		}

		var cfg coredata.Agreement

		cfgScope := coredata.NewScopeFromObjectID(stored.AgreementID)
		if err := cfg.LoadByID(ctx, conn, cfgScope, stored.AgreementID); err != nil {
			if errors.Is(err, coredata.ErrResourceNotFound) {
				return ErrAcceptanceNotFound
			}

			return fmt.Errorf("cannot load agreement: %w", err)
		}

		if cfg.OrganizationID != stored.OrganizationID {
			return ErrAcceptanceNotFound
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("cannot authorize acceptance revocation: %w", err)
	}

	return &stored, nil
}

// IsOriginAllowed loads the config and checks Origin against its allow-list.
func (s *Service) IsOriginAllowed(
	ctx context.Context,
	agreementID gid.GID,
	origin string,
) bool {
	var cfg coredata.Agreement

	scope := coredata.NewScopeFromObjectID(agreementID)
	err := s.pg.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		if err := cfg.LoadByID(ctx, conn, scope, agreementID); err != nil {
			return fmt.Errorf("cannot load agreement: %w", err)
		}

		return nil
	})
	if err != nil {
		return false
	}

	return originAllowed(origin, cfg.AllowedOrigins)
}
