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
	"time"

	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

// DataPlaneAuth is the resolved authorization context for a data-plane request.
type DataPlaneAuth struct {
	OrganizationID gid.GID
	Mode           coredata.DocumentSigningConfigMode
	IsSecret       bool
	SigningConfig  *coredata.DocumentSigningConfig
}

// DocumentContent is the presentable document payload for the data plane.
type DocumentContent struct {
	Version     *coredata.DocumentVersion
	ConsentText string
	PdfURL      string
	Kind        string
}

// SubjectStatusResult is the subject-status view returned by the data plane.
type SubjectStatusResult struct {
	SubjectID           string
	ExternalUserID      string
	Status              AcceptanceStatus
	AcceptedVersionID   *gid.GID
	AcceptedAt          *time.Time
	CurrentVersionID    *gid.GID
	CurrentVersionMajor int
	CurrentVersionMinor int
}

// ParseBearerToken extracts the raw API key from an Authorization header value.
func ParseBearerToken(authorization string) (string, error) {
	if authorization == "" {
		return "", ErrMissingAuthorization
	}

	parts := strings.SplitN(authorization, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
		return "", ErrMissingAuthorization
	}

	return parts[1], nil
}

// IsSecretKey reports whether key looks like a signing secret key.
func IsSecretKey(key string) bool {
	return isSecretKey(key)
}

// KeyMode returns the LIVE/TEST mode encoded in a publishable or secret key.
func KeyMode(key string) (coredata.DocumentSigningConfigMode, bool) {
	return keyMode(key)
}

// OriginAllowed reports whether origin is permitted by allowedOrigins.
// An empty allow-list permits every origin.
func OriginAllowed(origin string, allowedOrigins []string) bool {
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

// AuthenticateDataPlane authenticates a Bearer key for a data-plane request.
// When signingConfigIDParam is set, the key must authorize that config.
// Origin is checked for publishable keys when non-empty.
func (s *Service) AuthenticateDataPlane(
	ctx context.Context,
	key string,
	signingConfigIDParam string,
	origin string,
) (*DataPlaneAuth, error) {
	mode, ok := keyMode(key)
	if !ok {
		return nil, ErrInvalidKey
	}

	var auth *DataPlaneAuth

	err := s.pg.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		var err error

		if isPublishableKey(key) {
			auth, err = s.resolvePublishableKey(ctx, conn, key, mode, signingConfigIDParam, origin)
			if err != nil {
				return fmt.Errorf("cannot authenticate publishable key: %w", err)
			}

			return nil
		}

		auth, err = s.resolveSecretKeyForConfig(ctx, conn, key, mode, signingConfigIDParam)
		if err != nil {
			return fmt.Errorf("cannot authenticate secret key: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("cannot authenticate data plane request: %w", err)
	}

	return auth, nil
}

func (s *Service) resolvePublishableKey(
	ctx context.Context,
	conn pg.Querier,
	key string,
	mode coredata.DocumentSigningConfigMode,
	signingConfigIDParam string,
	origin string,
) (*DataPlaneAuth, error) {
	var cfg coredata.DocumentSigningConfig
	if err := cfg.LoadByPublishableKey(ctx, conn, key); err != nil {
		return nil, ErrInvalidKey
	}

	if signingConfigIDParam != "" {
		reqID, err := gid.ParseGID(signingConfigIDParam)
		if err != nil || reqID != cfg.ID {
			return nil, ErrConfigNotFound
		}
	}

	if cfg.State == coredata.DocumentSigningConfigStateArchived ||
		cfg.State != coredata.DocumentSigningConfigStateActive {
		return nil, ErrConfigNotActive
	}

	if cfg.Mode == coredata.DocumentSigningConfigModeLive &&
		mode == coredata.DocumentSigningConfigModeTest {
		return nil, ErrTestKeyOnLiveConfig
	}

	if origin != "" && !OriginAllowed(origin, cfg.AllowedOrigins) {
		return nil, ErrOriginNotAllowed
	}

	return &DataPlaneAuth{
		OrganizationID: cfg.OrganizationID,
		Mode:           mode,
		IsSecret:       false,
		SigningConfig:  &cfg,
	}, nil
}

func (s *Service) resolveSecretKeyForConfig(
	ctx context.Context,
	conn pg.Querier,
	key string,
	mode coredata.DocumentSigningConfigMode,
	signingConfigIDParam string,
) (*DataPlaneAuth, error) {
	if signingConfigIDParam == "" {
		return nil, ErrInvalidKey
	}

	cfgID, err := gid.ParseGID(signingConfigIDParam)
	if err != nil {
		return nil, ErrConfigNotFound
	}

	scope := coredata.NewScopeFromObjectID(cfgID)

	var cfg coredata.DocumentSigningConfig
	if err := cfg.LoadByID(ctx, conn, scope, cfgID); err != nil {
		if errors.Is(err, coredata.ErrResourceNotFound) {
			return nil, ErrConfigNotFound
		}

		return nil, ErrInvalidKey
	}

	if err := s.verifyOrganizationSecret(ctx, conn, key, cfg.OrganizationID); err != nil {
		return nil, err
	}

	if cfg.Mode == coredata.DocumentSigningConfigModeLive &&
		mode == coredata.DocumentSigningConfigModeTest {
		return nil, ErrTestKeyOnLiveConfig
	}

	return &DataPlaneAuth{
		OrganizationID: cfg.OrganizationID,
		Mode:           mode,
		IsSecret:       true,
		SigningConfig:  &cfg,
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

// AuthenticateConfigKey verifies that key authorizes the given signing config.
func (s *Service) AuthenticateConfigKey(
	ctx context.Context,
	key string,
	cfg *coredata.DocumentSigningConfig,
) error {
	mode, ok := keyMode(key)
	if !ok {
		return ErrInvalidKey
	}

	err := s.pg.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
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
	})
	if err != nil {
		return fmt.Errorf("cannot authenticate config key: %w", err)
	}

	if cfg.Mode == coredata.DocumentSigningConfigModeLive &&
		mode == coredata.DocumentSigningConfigModeTest {
		return ErrTestKeyOnLiveConfig
	}

	return nil
}

// GetDocumentContent loads the presentable version and related fields for cfg.
func (s *Service) GetDocumentContent(
	ctx context.Context,
	cfg *coredata.DocumentSigningConfig,
) (*DocumentContent, error) {
	dv, err := s.GetCurrentPresentableVersion(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("cannot get document content: %w", err)
	}

	pdfURL := ""
	if dv.FileID != nil {
		url, err := s.GeneratePDFURL(ctx, *dv.FileID, time.Hour)
		if err != nil {
			s.logger.ErrorCtx(ctx, "cannot generate PDF URL", log.Error(err))
		} else {
			pdfURL = url
		}
	}

	return &DocumentContent{
		Version:     dv,
		ConsentText: buildConsentText(cfg, dv),
		PdfURL:      pdfURL,
		Kind:        cfg.Kind.String(),
	}, nil
}

// GetSubjectStatusByExternalUser loads the subject and computes acceptance status.
func (s *Service) GetSubjectStatusByExternalUser(
	ctx context.Context,
	cfg *coredata.DocumentSigningConfig,
	externalUserID string,
) (*SubjectStatusResult, error) {
	scope := coredata.NewScopeFromObjectID(cfg.OrganizationID)

	var (
		subject coredata.ClickwrapSubject
		status  *SubjectStatus
	)

	err := s.pg.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		if err := subject.LoadByExternalUserID(ctx, conn, scope, cfg.OrganizationID, externalUserID); err != nil {
			if errors.Is(err, coredata.ErrResourceNotFound) {
				return ErrSubjectNotFound
			}

			return fmt.Errorf("cannot load subject: %w", err)
		}

		var err error

		status, err = s.computeSubjectStatus(ctx, conn, scope, cfg, &subject)
		if err != nil {
			return fmt.Errorf("cannot compute subject status: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("cannot get subject status: %w", err)
	}

	return subjectStatusResult(externalUserID, &subject, status), nil
}

// BatchGetSubjectStatuses authenticates key against each config and returns statuses.
func (s *Service) BatchGetSubjectStatuses(
	ctx context.Context,
	key string,
	externalUserID string,
	signingConfigIDs []gid.GID,
) (map[string]*SubjectStatusResult, error) {
	results := make(map[string]*SubjectStatusResult, len(signingConfigIDs))

	err := s.pg.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		for _, cfgID := range signingConfigIDs {
			cfgScope := coredata.NewScopeFromObjectID(cfgID)

			var cfg coredata.DocumentSigningConfig
			if err := cfg.LoadByID(ctx, conn, cfgScope, cfgID); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return ErrConfigNotFound
				}

				return fmt.Errorf("cannot load signing config: %w", err)
			}

			if err := s.authenticateConfigKeyConn(ctx, conn, key, &cfg); err != nil {
				return fmt.Errorf("cannot authenticate config key: %w", err)
			}

			scope := coredata.NewScopeFromObjectID(cfg.OrganizationID)

			var subject coredata.ClickwrapSubject
			if err := subject.LoadByExternalUserID(ctx, conn, scope, cfg.OrganizationID, externalUserID); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					results[cfgID.String()] = &SubjectStatusResult{
						ExternalUserID: externalUserID,
						Status:         AcceptanceStatusRequired,
					}

					continue
				}

				return fmt.Errorf("cannot load subject: %w", err)
			}

			status, err := s.computeSubjectStatus(ctx, conn, scope, &cfg, &subject)
			if err != nil {
				return fmt.Errorf("cannot compute status: %w", err)
			}

			results[cfgID.String()] = subjectStatusResult(externalUserID, &subject, status)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("cannot get batch subject statuses: %w", err)
	}

	return results, nil
}

func (s *Service) authenticateConfigKeyConn(
	ctx context.Context,
	conn pg.Querier,
	key string,
	cfg *coredata.DocumentSigningConfig,
) error {
	mode, ok := keyMode(key)
	if !ok {
		return ErrInvalidKey
	}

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

	if cfg.Mode == coredata.DocumentSigningConfigModeLive &&
		mode == coredata.DocumentSigningConfigModeTest {
		return ErrTestKeyOnLiveConfig
	}

	return nil
}

// AuthorizeSigningConfigSecret loads cfgID and verifies the org secret key.
func (s *Service) AuthorizeSigningConfigSecret(
	ctx context.Context,
	key string,
	cfgID gid.GID,
) (*coredata.DocumentSigningConfig, coredata.DocumentSigningConfigMode, error) {
	mode, ok := keyMode(key)
	if !ok {
		return nil, "", ErrInvalidKey
	}

	if !isSecretKey(key) {
		return nil, "", ErrSecretKeyRequired
	}

	var cfg coredata.DocumentSigningConfig

	err := s.pg.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		cfgScope := coredata.NewScopeFromObjectID(cfgID)
		if err := cfg.LoadByID(ctx, conn, cfgScope, cfgID); err != nil {
			if errors.Is(err, coredata.ErrResourceNotFound) {
				return ErrConfigNotFound
			}

			return fmt.Errorf("cannot load signing config: %w", err)
		}

		if err := s.verifyOrganizationSecret(ctx, conn, key, cfg.OrganizationID); err != nil {
			return fmt.Errorf("cannot verify organization secret: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, "", fmt.Errorf("cannot authorize signing config secret: %w", err)
	}

	if cfg.Mode == coredata.DocumentSigningConfigModeLive &&
		mode == coredata.DocumentSigningConfigModeTest {
		return nil, "", ErrTestKeyOnLiveConfig
	}

	return &cfg, mode, nil
}

// AuthorizeAcceptanceRevocation loads the acceptance and verifies the secret key
// against its organization and signing config.
func (s *Service) AuthorizeAcceptanceRevocation(
	ctx context.Context,
	key string,
	acceptanceID gid.GID,
) (*coredata.ClickwrapAcceptance, error) {
	mode, ok := keyMode(key)
	if !ok {
		return nil, ErrInvalidKey
	}

	if !isSecretKey(key) {
		return nil, ErrSecretKeyRequired
	}

	var stored coredata.ClickwrapAcceptance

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

		var cfg coredata.DocumentSigningConfig

		cfgScope := coredata.NewScopeFromObjectID(stored.SigningConfigID)
		if err := cfg.LoadByID(ctx, conn, cfgScope, stored.SigningConfigID); err != nil {
			if errors.Is(err, coredata.ErrResourceNotFound) {
				return ErrAcceptanceNotFound
			}

			return fmt.Errorf("cannot load signing config: %w", err)
		}

		if cfg.OrganizationID != stored.OrganizationID {
			return ErrAcceptanceNotFound
		}

		if cfg.Mode == coredata.DocumentSigningConfigModeLive &&
			mode == coredata.DocumentSigningConfigModeTest {
			return ErrTestKeyOnLiveConfig
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("cannot authorize acceptance revocation: %w", err)
	}

	return &stored, nil
}

// IsOriginAllowedForSigningConfig loads the config and checks Origin against its allow-list.
func (s *Service) IsOriginAllowedForSigningConfig(
	ctx context.Context,
	signingConfigID gid.GID,
	origin string,
) bool {
	var cfg coredata.DocumentSigningConfig

	scope := coredata.NewScopeFromObjectID(signingConfigID)
	err := s.pg.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		if err := cfg.LoadByID(ctx, conn, scope, signingConfigID); err != nil {
			return fmt.Errorf("cannot load signing config: %w", err)
		}

		return nil
	})
	if err != nil {
		return false
	}

	return OriginAllowed(origin, cfg.AllowedOrigins)
}

// RecordDataPlaneRejection persists a rejected data-plane request for health metrics.
func (s *Service) RecordDataPlaneRejection(
	ctx context.Context,
	resourceIDStr string,
	route string,
	method string,
	statusCode int,
	errCode string,
	requestID string,
) {
	if resourceIDStr == "" {
		return
	}

	id, err := gid.ParseGID(resourceIDStr)
	if err != nil {
		return
	}

	_ = s.pg.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		scope := coredata.NewScopeFromObjectID(id)

		var (
			orgID gid.GID
			cfgID *gid.GID
		)

		switch id.EntityType() {
		case coredata.DocumentSigningConfigEntityType:
			var cfg coredata.DocumentSigningConfig
			if err := cfg.LoadByID(ctx, tx, scope, id); err != nil {
				return nil
			}

			orgID = cfg.OrganizationID
			cfgID = &cfg.ID
		case coredata.ClickwrapAcceptanceEntityType:
			var acceptance coredata.ClickwrapAcceptance
			if err := acceptance.LoadByID(ctx, tx, scope, id); err != nil {
				return nil
			}

			orgID = acceptance.OrganizationID
			cfgID = &acceptance.SigningConfigID
		default:
			return nil
		}

		entry := &coredata.DataPlaneRequestLog{
			ID:              gid.New(scope.GetTenantID(), coredata.DataPlaneRequestLogEntityType),
			OrganizationID:  orgID,
			SigningConfigID: cfgID,
			RequestPath:     route,
			Method:          method,
			StatusCode:      statusCode,
			ErrorCode:       errCode,
			RequestID:       requestID,
			OccurredAt:      time.Now(),
		}

		if err := entry.Insert(ctx, tx, scope); err != nil {
			return fmt.Errorf("cannot insert data plane request log: %w", err)
		}

		return nil
	})
}

func subjectStatusResult(
	externalUserID string,
	subject *coredata.ClickwrapSubject,
	status *SubjectStatus,
) *SubjectStatusResult {
	result := &SubjectStatusResult{
		SubjectID:           subject.ID.String(),
		ExternalUserID:      externalUserID,
		Status:              status.Status,
		AcceptedVersionID:   status.AcceptedVersionID,
		AcceptedAt:          status.AcceptedAt,
		CurrentVersionID:    status.CurrentVersionID,
		CurrentVersionMajor: status.CurrentVersionMajor,
		CurrentVersionMinor: status.CurrentVersionMinor,
	}

	return result
}
