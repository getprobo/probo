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

package oauth2

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.gearno.de/x/ref"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/crypto/hash"
	"go.probo.inc/probo/pkg/crypto/jose"
	"go.probo.inc/probo/pkg/crypto/rand"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/iam/oauth2scope"
	"go.probo.inc/probo/pkg/netx"
	"go.probo.inc/probo/pkg/page"
	"go.probo.inc/probo/pkg/uri"
)

// CLIClientID is the well-known OAuth2 client ID for the Probo CLI.
// It is inserted into every Probo database via migration and hardcoded
// in the CLI binary for the device authorization flow.
var CLIClientID = gid.MustParseGID("AAAAAAAAAAAASwAAAAAAAAAAcHJiY2xp")

const (
	tokenByteLength           = 32
	refreshTokenByteLength    = 48
	tokenTypeBearer           = "Bearer"
	oauthGrantAccessTokenName = "OAuth grant"

	// CreateManualAccessToken only. Grant-flow tokens use accessTokenDuration.
	manualAccessTokenMaxLifetime = 180 * 24 * time.Hour
	// A client clock a few minutes fast can still request the maximum.
	manualAccessTokenExpirySkew = 5 * time.Minute

	// userCodeAlphabet excludes ambiguous characters: 0/O, 1/I/L.
	userCodeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

	// Concurrent clients that share a refresh token can present it again
	// just after rotation. A later reuse is still treated as a replay.
	refreshRotationOverlap = 2 * time.Second
)

type (
	Service struct {
		pg                        *pg.Client
		keyRing                   *jose.KeyRing
		baseURL                   uri.URI
		logger                    *log.Logger
		gc                        *GarbageCollector
		cimd                      *cimdFetcher
		cimdAllow                 CIMDAllowFunc
		cimdAllowedClientIDs      []string
		registry                  *oauth2scope.Registry
		accessTokenDuration       time.Duration
		refreshTokenDuration      time.Duration
		authorizationCodeDuration time.Duration
		deviceCodeDuration        time.Duration
	}

	Option func(*Service)

	AuthorizeRequest struct {
		IdentityID          gid.GID
		SessionID           gid.GID
		ResponseType        coredata.OAuth2ResponseType
		ClientIDRaw         string
		RedirectURI         string
		Resources           []string
		Scopes              coredata.OAuth2Scopes
		CodeChallenge       string
		CodeChallengeMethod coredata.OAuth2CodeChallengeMethod
		Nonce               string
		State               string
		AuthTime            time.Time
	}

	ConsentApprovalRequest struct {
		ConsentID  gid.GID
		IdentityID gid.GID
		SessionID  gid.GID
		Approved   bool
		AuthTime   time.Time
	}

	RegisterClientRequest struct {
		IdentityID              gid.GID
		OrganizationID          *gid.GID
		ClientName              string
		Visibility              coredata.OAuth2ClientVisibility
		RedirectURIs            []uri.URI
		GrantTypes              []coredata.OAuth2GrantType
		ResponseTypes           []coredata.OAuth2ResponseType
		TokenEndpointAuthMethod coredata.OAuth2ClientTokenEndpointAuthMethod
		LogoURI                 *uri.URI
		ClientURI               *uri.URI
		Contacts                []string
		Scopes                  coredata.OAuth2Scopes
	}

	TokenResult struct {
		AccessToken  string
		TokenType    string
		ExpiresIn    int64
		RefreshToken string
		IDToken      string
		Scope        string
		ClientID     gid.GID
	}

	IntrospectResult struct {
		ClientID   gid.GID
		IdentityID gid.GID
		Resources  []uri.URI
		Scopes     coredata.OAuth2Scopes
		IssuedAt   time.Time
		ExpiresAt  time.Time
		TokenType  string
	}

	CreateManualAccessTokenRequest struct {
		IdentityID gid.GID
		Name       string
		ExpiresAt  time.Time
		Scopes     coredata.OAuth2Scopes
	}
)

func WithAccessTokenDuration(d time.Duration) Option {
	return func(s *Service) {
		s.accessTokenDuration = d
	}
}

func WithRefreshTokenDuration(d time.Duration) Option {
	return func(s *Service) {
		s.refreshTokenDuration = d
	}
}

func WithAuthorizationCodeDuration(d time.Duration) Option {
	return func(s *Service) {
		s.authorizationCodeDuration = d
	}
}

func WithDeviceCodeDuration(d time.Duration) Option {
	return func(s *Service) {
		s.deviceCodeDuration = d
	}
}

func WithRegistry(registry *oauth2scope.Registry) Option {
	return func(s *Service) {
		s.registry = registry
	}
}

func WithCIMDAllow(fn CIMDAllowFunc) Option {
	return func(s *Service) {
		s.cimdAllow = fn
	}
}

// WithCIMDAllowedClientIDs sets the Client ID Metadata Document URLs that
// third-party clients may use. An empty list disables CIMD for them.
func WithCIMDAllowedClientIDs(clientIDs []string) Option {
	return func(s *Service) {
		s.cimdAllowedClientIDs = slices.Clone(clientIDs)
	}
}

func (s *Service) SetCIMDAllow(fn CIMDAllowFunc) {
	s.cimdAllow = fn
}

// CIMDSupported reports whether the discovery document advertises Client
// ID Metadata Document support to third-party clients.
func (s *Service) CIMDSupported() bool {
	return len(s.cimdAllowedClientIDs) > 0
}

func NewService(
	pgClient *pg.Client,
	keyRing *jose.KeyRing,
	baseURL uri.URI,
	logger *log.Logger,
	opts ...Option,
) *Service {
	s := &Service{
		pg:                        pgClient,
		keyRing:                   keyRing,
		baseURL:                   baseURL,
		logger:                    logger,
		accessTokenDuration:       1 * time.Hour,
		refreshTokenDuration:      30 * 24 * time.Hour,
		authorizationCodeDuration: 10 * time.Minute,
		deviceCodeDuration:        10 * time.Minute,
	}

	for _, opt := range opts {
		opt(s)
	}

	s.gc = NewGarbageCollector(pgClient, logger)
	s.cimd = newCIMDFetcher(logger.Named("cimd"))

	return s
}

func (s *Service) Run(ctx context.Context) error {
	return s.gc.Run(ctx)
}

// JWKS returns the public key set.
func (s *Service) JWKS() *jose.JWKS {
	return s.keyRing.JWKS()
}

// Issuer returns the OAuth2 issuer URI embedded in ID tokens.
func (s *Service) Issuer() uri.URI {
	return s.baseURL
}

func (s *Service) CreateAccessToken(
	ctx context.Context,
	clientID gid.GID,
	identityID gid.GID,
	scopes coredata.OAuth2Scopes,
) (string, *coredata.OAuth2AccessToken, error) {
	tokenValue := rand.MustHexString(tokenByteLength)

	now := time.Now()
	token := &coredata.OAuth2AccessToken{
		ID:          gid.New(clientID.TenantID(), coredata.OAuth2AccessTokenEntityType),
		Name:        oauthGrantAccessTokenName,
		HashedValue: hash.SHA256String(tokenValue),
		ClientID:    new(clientID),
		IdentityID:  identityID,
		Resources:   []uri.URI{s.baseURL},
		Scopes:      scopes,
		CreatedAt:   now,
		ExpiresAt:   now.Add(s.accessTokenDuration),
	}

	if err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := token.Insert(ctx, tx); err != nil {
				return fmt.Errorf("cannot create access token: %w", err)
			}

			return nil
		},
	); err != nil {
		return "", nil, err
	}

	return tokenValue, token, nil
}

func (s *Service) GetClientByID(ctx context.Context, clientID gid.GID) (*coredata.OAuth2Client, error) {
	client := coredata.OAuth2Client{}

	if err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := client.LoadByID(ctx, conn, coredata.NewNoScope(), clientID); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return NewError(ErrInvalidClient, WithDescription("client not found"))
				}

				return fmt.Errorf("cannot load oauth2 client: %w", err)
			}

			return nil
		},
	); err != nil {
		return nil, err
	}

	return &client, nil
}

func (s *Service) ExchangeAuthorizationCode(
	ctx context.Context,
	clientIDRaw string,
	codeValue string,
	redirectURI string,
	resources []string,
	codeVerifier string,
) (*TokenResult, error) {
	client, err := s.resolveClient(ctx, nil, clientIDRaw)
	if err != nil {
		return nil, err
	}

	requestedResources, err := s.requestedResources(resources)
	if err != nil {
		return nil, err
	}

	var (
		code                 = coredata.OAuth2AuthorizationCode{}
		identity             = coredata.Identity{}
		now                  = time.Now()
		accessTokenExpiresAt = now.Add(s.accessTokenDuration)
		accessTokenValue     = rand.MustHexString(tokenByteLength)
		accessTokenID        = gid.New(client.ID.TenantID(), coredata.OAuth2AccessTokenEntityType)
		refreshTokenValue    string
		idToken              string
	)

	if err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := code.LoadByHashForUpdate(ctx, tx, hash.SHA256String(codeValue), client.ID); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return NewError(ErrInvalidGrant, WithDescription("authorization code not found"))
				}

				return fmt.Errorf("cannot load authorization code: %w", err)
			}

			// RFC 6819 §5.2.1.1: if the code was already redeemed, this is
			// a replay attack. Revoke all tokens derived from this code.
			if code.RedeemedAt != nil {
				s.logger.WarnCtx(
					ctx,
					"authorization code replay detected, revoking derived tokens",
					log.String("client_id", client.ID.String()),
					log.String("identity_id", code.IdentityID.String()),
				)

				if code.AccessTokenID != nil {
					derivedAccessToken := coredata.OAuth2AccessToken{ID: *code.AccessTokenID}
					if err := derivedAccessToken.Delete(ctx, tx); err != nil {
						s.logger.ErrorCtx(
							ctx,
							"cannot delete derived access token",
							log.String("access_token_id", code.AccessTokenID.String()),
							log.Error(err),
						)
					}

					derivedRefreshToken := &coredata.OAuth2RefreshToken{}
					if _, err := derivedRefreshToken.RevokeByAccessTokenID(ctx, tx, *code.AccessTokenID, now); err != nil {
						s.logger.ErrorCtx(
							ctx,
							"cannot revoke derived refresh tokens",
							log.String("access_token_id", code.AccessTokenID.String()),
							log.Error(err),
						)
					}
				}

				return pg.NoRollback(
					NewError(
						ErrInvalidGrant,
						WithDescription("authorization code already redeemed"),
					),
				)
			}

			if len(requestedResources) == 0 {
				requestedResources = slices.Clone(code.Resources)
			}

			if err := validateAuthorizationCodeExchange(
				&code,
				now,
				redirectURI,
				requestedResources,
				codeVerifier,
			); err != nil {
				return err
			}

			if err := identity.LoadByID(ctx, tx, code.IdentityID); err != nil {
				return fmt.Errorf("cannot load identity: %w", err)
			}

			if err := code.Redeem(ctx, tx, now, accessTokenID); err != nil {
				return fmt.Errorf("cannot redeem authorization code: %w", err)
			}

			return nil
		},
	); err != nil {
		return nil, err
	}

	if code.Scopes.Contains(ScopeOpenID) {
		idTokenClaims := NewIDTokenClaims(
			s.baseURL,
			code.IdentityID,
			client.ID,
			code.AuthTime,
			code.Scopes,
			ref.UnrefOrZero(code.Nonce),
			accessTokenValue,
			identity.EmailAddress.String(),
			identity.EmailAddressVerified,
			identity.FullName,
			s.accessTokenDuration,
		)

		var err error

		idToken, err = s.keyRing.Sign(idTokenClaims)
		if err != nil {
			return nil, fmt.Errorf("cannot sign id token: %w", err)
		}
	}

	if err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			accessToken := &coredata.OAuth2AccessToken{
				ID:          accessTokenID,
				Name:        oauthGrantAccessTokenName,
				HashedValue: hash.SHA256String(accessTokenValue),
				ClientID:    new(client.ID),
				IdentityID:  code.IdentityID,
				Resources:   requestedResources,
				Scopes:      code.Scopes,
				CreatedAt:   now,
				ExpiresAt:   accessTokenExpiresAt,
			}

			if err := accessToken.Insert(ctx, tx); err != nil {
				return fmt.Errorf("cannot create access token: %w", err)
			}

			if client.HasGrantType(coredata.OAuth2GrantTypeRefreshToken) && code.Scopes.Contains(ScopeOfflineAccess) {
				refreshTokenValue = rand.MustHexString(refreshTokenByteLength)

				refreshTokenID := gid.New(client.ID.TenantID(), coredata.OAuth2RefreshTokenEntityType)
				refreshToken := &coredata.OAuth2RefreshToken{
					ID:            refreshTokenID,
					HashedValue:   hash.SHA256String(refreshTokenValue),
					ClientID:      client.ID,
					IdentityID:    code.IdentityID,
					Resources:     code.Resources,
					Scopes:        code.Scopes,
					AccessTokenID: accessToken.ID,
					CreatedAt:     now,
					ExpiresAt:     now.Add(s.refreshTokenDuration),
					FamilyID:      new(refreshTokenID),
				}

				if err := refreshToken.Insert(ctx, tx); err != nil {
					return fmt.Errorf("cannot create refresh token: %w", err)
				}
			}

			return nil
		},
	); err != nil {
		return nil, err
	}

	return &TokenResult{
		AccessToken:  accessTokenValue,
		TokenType:    tokenTypeBearer,
		ExpiresIn:    int64(time.Until(accessTokenExpiresAt).Seconds()),
		RefreshToken: refreshTokenValue,
		Scope:        code.Scopes.String(),
		IDToken:      idToken,
		ClientID:     client.ID,
	}, nil
}

func (s *Service) RefreshToken(
	ctx context.Context,
	client *coredata.OAuth2Client,
	refreshTokenValue string,
	resources []string,
) (*TokenResult, error) {
	requestedResources, err := s.requestedResources(resources)
	if err != nil {
		return nil, err
	}

	var (
		accessTokenValue     = rand.MustHexString(tokenByteLength)
		refreshTokenValueNew = rand.MustHexString(refreshTokenByteLength)
		hashedValue          = hash.SHA256String(refreshTokenValue)
		now                  = time.Now()
		accessTokenExpiresAt = now.Add(s.accessTokenDuration)
		idToken              string
		previousRefreshToken = coredata.OAuth2RefreshToken{}
		identity             = coredata.Identity{}
	)

	if err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			// Password reset locks the identity, then revokes refresh tokens.
			// Read the token without a lock so this transaction can take the
			// identity lock first and avoid waiting in the opposite order.
			if err := previousRefreshToken.LoadByHashedValueAndClientID(
				ctx,
				tx,
				hashedValue,
				client.ID,
			); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return NewError(
						ErrInvalidGrant,
						WithDescription("refresh token not found"),
					)
				}

				return fmt.Errorf("cannot load refresh token: %w", err)
			}

			// Capture this before the identity lock. A concurrent rotation can
			// commit while this request waits, and the later locked read then
			// sees the token already revoked.
			seenActive := previousRefreshToken.RevokedAt == nil

			if err := identity.LoadByIDForUpdate(ctx, tx, previousRefreshToken.IdentityID); err != nil {
				return fmt.Errorf("cannot lock identity: %w", err)
			}

			waited, err := loadRefreshTokenForUpdate(ctx, tx, &previousRefreshToken, hashedValue, client.ID)
			if err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return NewError(
						ErrInvalidGrant,
						WithDescription("refresh token not found"),
					)
				}

				return fmt.Errorf("cannot load refresh token: %w", err)
			}

			if previousRefreshToken.RevokedAt != nil {
				if concurrentRefreshReuse(&previousRefreshToken, waited, seenActive, now) {
					tokenResources, err := refreshResources(requestedResources, previousRefreshToken.Resources)
					if err != nil {
						return err
					}

					if now.After(previousRefreshToken.ExpiresAt) {
						return NewError(
							ErrInvalidGrant,
							WithDescription("refresh token expired"),
						)
					}

					active, err := previousRefreshToken.HasActiveFamily(ctx, tx, *previousRefreshToken.FamilyID)
					if err != nil {
						return fmt.Errorf("cannot check refresh token family: %w", err)
					}

					if !active {
						return NewError(
							ErrInvalidGrant,
							WithDescription("refresh token revoked"),
						)
					}

					if err := identity.LoadByIDForUpdate(ctx, tx, previousRefreshToken.IdentityID); err != nil {
						return fmt.Errorf("cannot lock identity: %w", err)
					}

					active, err = previousRefreshToken.HasActiveFamily(ctx, tx, *previousRefreshToken.FamilyID)
					if err != nil {
						return fmt.Errorf("cannot recheck refresh token family: %w", err)
					}

					if !active {
						return NewError(
							ErrInvalidGrant,
							WithDescription("refresh token revoked"),
						)
					}

					if previousRefreshToken.Scopes.Contains(ScopeOpenID) {
						idToken, err = s.signRefreshIDToken(identity, previousRefreshToken, client.ID, accessTokenValue)
						if err != nil {
							return err
						}
					}

					if err := s.insertRotatedRefreshGrant(
						ctx,
						tx,
						client,
						&previousRefreshToken,
						tokenResources,
						accessTokenValue,
						refreshTokenValueNew,
						now,
						accessTokenExpiresAt,
						gid.New(client.ID.TenantID(), coredata.OAuth2RefreshTokenEntityType),
						*previousRefreshToken.FamilyID,
					); err != nil {
						return err
					}

					requestedResources = tokenResources

					return nil
				}

				s.logger.WarnCtx(
					ctx,
					"refresh token replay detected, revoking token family",
					log.String("client_id", client.ID.String()),
					log.String("identity_id", previousRefreshToken.IdentityID.String()),
				)

				if err := s.revokeReplayedRefreshToken(ctx, tx, client.ID, &previousRefreshToken, now); err != nil {
					return err
				}

				return pg.NoRollback(
					NewError(
						ErrInvalidGrant,
						WithDescription("refresh token replay detected"),
					),
				)
			}

			if now.After(previousRefreshToken.ExpiresAt) {
				return NewError(
					ErrInvalidGrant,
					WithDescription("refresh token expired"),
				)
			}

			tokenResources, err := refreshResources(requestedResources, previousRefreshToken.Resources)
			if err != nil {
				return err
			}

			requestedResources = tokenResources

			if previousRefreshToken.Scopes.Contains(ScopeOpenID) {
				idToken, err = s.signRefreshIDToken(identity, previousRefreshToken, client.ID, accessTokenValue)
				if err != nil {
					return err
				}
			}

			// Password reset locks the identity row, then revokes refresh tokens.
			// Take that lock first so its revoke starts after this transaction
			// commits and sees any pair inserted below.
			if err := identity.LoadByIDForUpdate(ctx, tx, previousRefreshToken.IdentityID); err != nil {
				return fmt.Errorf("cannot lock identity: %w", err)
			}

			familyID := previousRefreshToken.ID
			if previousRefreshToken.FamilyID != nil {
				familyID = *previousRefreshToken.FamilyID
			}

			successorID := gid.New(client.ID.TenantID(), coredata.OAuth2RefreshTokenEntityType)

			// MarkRotated updates a row only while revoked_at is null. Zero rows
			// means password reset or another refresh already revoked it.
			rotated, err := previousRefreshToken.MarkRotated(ctx, tx, now, successorID, familyID)
			if err != nil {
				return fmt.Errorf("cannot revoke previous refresh token: %w", err)
			}

			if rotated == 0 {
				return fmt.Errorf("refresh token already revoked")
			}

			// Attempt to delete the previous (legacy) access token.
			// If this fails, ignore the error; access tokens are short-lived and already
			// unlinked from refresh tokens.
			legacyAccessToken := coredata.OAuth2AccessToken{ID: previousRefreshToken.AccessTokenID}
			if err := legacyAccessToken.Delete(ctx, tx); err != nil {
				s.logger.ErrorCtx(
					ctx,
					"cannot delete legacy access token",
					log.String("access_token_id", previousRefreshToken.AccessTokenID.String()),
					log.Error(err),
				)
			}

			if err := s.insertRotatedRefreshGrant(
				ctx,
				tx,
				client,
				&previousRefreshToken,
				tokenResources,
				accessTokenValue,
				refreshTokenValueNew,
				now,
				accessTokenExpiresAt,
				successorID,
				familyID,
			); err != nil {
				return err
			}

			return nil
		},
	); err != nil {
		return nil, err
	}

	return &TokenResult{
		AccessToken:  accessTokenValue,
		TokenType:    tokenTypeBearer,
		ExpiresIn:    int64(time.Until(accessTokenExpiresAt).Seconds()),
		RefreshToken: refreshTokenValueNew,
		Scope:        previousRefreshToken.Scopes.String(),
		IDToken:      idToken,
		ClientID:     client.ID,
	}, nil
}

func loadRefreshTokenForUpdate(
	ctx context.Context,
	tx pg.Tx,
	token *coredata.OAuth2RefreshToken,
	hashedValue []byte,
	clientID gid.GID,
) (bool, error) {
	err := tx.Savepoint(
		ctx,
		func(ctx context.Context, sp pg.Tx) error {
			return token.LoadByHashedValueForUpdateNoWait(ctx, sp, hashedValue, clientID)
		},
	)
	if err == nil {
		return false, nil
	}

	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "55P03" {
		if err := token.LoadByHashedValueForUpdate(ctx, tx, hashedValue, clientID); err != nil {
			return true, err
		}

		return true, nil
	}

	return false, err
}

func concurrentRefreshReuse(
	token *coredata.OAuth2RefreshToken,
	waited bool,
	seenActive bool,
	now time.Time,
) bool {
	if token.ReplacedByID == nil || token.FamilyID == nil || token.RevokedAt == nil {
		return false
	}

	if waited || seenActive {
		return true
	}

	// revoked_at is the rotating request's start time. A request that began
	// before that rotation began overlapped it, even if it waited longer
	// than the overlap window for the identity lock.
	if !token.RevokedAt.Before(now) {
		return true
	}

	return now.Sub(*token.RevokedAt) <= refreshRotationOverlap
}

func refreshResources(requested []uri.URI, granted []uri.URI) ([]uri.URI, error) {
	if len(requested) == 0 {
		requested = slices.Clone(granted)
	}

	if !resourcesSubset(requested, granted) {
		return nil, NewError(
			ErrInvalidTarget,
			WithDescription("resource does not match refresh token"),
		)
	}

	return requested, nil
}

func (s *Service) signRefreshIDToken(
	identity coredata.Identity,
	refreshToken coredata.OAuth2RefreshToken,
	clientID gid.GID,
	accessTokenValue string,
) (string, error) {
	claims := NewIDTokenClaims(
		s.baseURL,
		refreshToken.IdentityID,
		clientID,
		time.Now(),
		refreshToken.Scopes,
		"",
		accessTokenValue,
		identity.EmailAddress.String(),
		identity.EmailAddressVerified,
		identity.FullName,
		s.accessTokenDuration,
	)

	idToken, err := s.keyRing.Sign(claims)
	if err != nil {
		return "", fmt.Errorf("cannot sign id token: %w", err)
	}

	return idToken, nil
}

func (s *Service) insertRotatedRefreshGrant(
	ctx context.Context,
	tx pg.Tx,
	client *coredata.OAuth2Client,
	previous *coredata.OAuth2RefreshToken,
	resources []uri.URI,
	accessTokenValue string,
	refreshTokenValue string,
	now time.Time,
	accessTokenExpiresAt time.Time,
	refreshTokenID gid.GID,
	familyID gid.GID,
) error {
	accessToken := &coredata.OAuth2AccessToken{
		ID:          gid.New(client.ID.TenantID(), coredata.OAuth2AccessTokenEntityType),
		Name:        oauthGrantAccessTokenName,
		HashedValue: hash.SHA256String(accessTokenValue),
		ClientID:    new(client.ID),
		IdentityID:  previous.IdentityID,
		Resources:   resources,
		Scopes:      previous.Scopes,
		CreatedAt:   now,
		ExpiresAt:   accessTokenExpiresAt,
	}
	if err := accessToken.Insert(ctx, tx); err != nil {
		return fmt.Errorf("cannot create access token: %w", err)
	}

	refreshToken := &coredata.OAuth2RefreshToken{
		ID:            refreshTokenID,
		HashedValue:   hash.SHA256String(refreshTokenValue),
		ClientID:      client.ID,
		IdentityID:    previous.IdentityID,
		Resources:     previous.Resources,
		Scopes:        previous.Scopes,
		AccessTokenID: accessToken.ID,
		CreatedAt:     now,
		ExpiresAt:     now.Add(s.refreshTokenDuration),
		FamilyID:      new(familyID),
	}
	if err := refreshToken.Insert(ctx, tx); err != nil {
		return fmt.Errorf("cannot create refresh token: %w", err)
	}

	return nil
}

func (s *Service) revokeReplayedRefreshToken(
	ctx context.Context,
	tx pg.Tx,
	clientID gid.GID,
	token *coredata.OAuth2RefreshToken,
	now time.Time,
) error {
	if token.FamilyID == nil {
		accessToken := &coredata.OAuth2AccessToken{}
		if _, err := accessToken.DeleteByClientAndIdentity(ctx, tx, clientID, token.IdentityID); err != nil {
			s.logger.ErrorCtx(
				ctx,
				"cannot delete access tokens",
				log.String("access_token_id", token.AccessTokenID.String()),
				log.Error(err),
			)
		}

		refreshToken := &coredata.OAuth2RefreshToken{}
		if _, err := refreshToken.RevokeByClientAndIdentity(ctx, tx, clientID, token.IdentityID, now); err != nil {
			s.logger.ErrorCtx(
				ctx,
				"cannot revoke refresh tokens",
				log.String("refresh_token_id", token.ID.String()),
				log.Error(err),
			)
		}

		return nil
	}

	accessToken := &coredata.OAuth2AccessToken{}
	if _, err := accessToken.DeleteByRefreshTokenFamilyID(ctx, tx, *token.FamilyID); err != nil {
		s.logger.ErrorCtx(
			ctx,
			"cannot delete access tokens for refresh token family",
			log.String("refresh_token_id", token.ID.String()),
			log.Error(err),
		)
	}

	refreshToken := &coredata.OAuth2RefreshToken{}
	if _, err := refreshToken.RevokeByFamilyID(ctx, tx, *token.FamilyID, now); err != nil {
		s.logger.ErrorCtx(
			ctx,
			"cannot revoke refresh token family",
			log.String("refresh_token_id", token.ID.String()),
			log.Error(err),
		)
	}

	return nil
}

func (s *Service) CreateDeviceCode(
	ctx context.Context,
	clientID gid.GID,
	scopes coredata.OAuth2Scopes,
) (string, *coredata.OAuth2DeviceCode, error) {
	var (
		deviceCodeValue = rand.MustHexString(tokenByteLength)
		deviceCode      *coredata.OAuth2DeviceCode
		now             = time.Now()
	)

	if err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			client := coredata.OAuth2Client{}
			if err := client.LoadByID(ctx, tx, coredata.NewNoScope(), clientID); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return NewError(
						ErrInvalidRequest,
						WithDescription("unknown client_id"),
					)
				}

				return fmt.Errorf("cannot load oauth2 client: %w", err)
			}

			if !client.HasGrantType(coredata.OAuth2GrantTypeDeviceCode) {
				return NewError(
					ErrUnauthorizedClient,
					WithDescription("client not authorized for device flow"),
				)
			}

			requestedScopes := scopes.OrDefault(client.Scopes)
			if !client.AreScopesAllowed(requestedScopes) {
				return NewError(
					ErrInvalidScope,
					WithDescription("requested scope exceeds client registration"),
				)
			}

			if requestedScopes.Contains(ScopeOfflineAccess) && !client.HasGrantType(coredata.OAuth2GrantTypeRefreshToken) {
				return NewError(
					ErrInvalidScope,
					WithDescription("offline_access requires the refresh_token grant type"),
				)
			}

			// Try up to 3 times to generate a unique user code, retrying if we detect a collision on insertion.
			// This minimizes the (rare) chance of user code collisions due to the limited keyspace.
			for range 3 {
				userCode := rand.MustStringFromAlphabet(userCodeAlphabet, 8)

				candidate := &coredata.OAuth2DeviceCode{
					ID:             gid.New(client.ID.TenantID(), coredata.OAuth2DeviceCodeEntityType),
					DeviceCodeHash: hash.SHA256String(deviceCodeValue),
					UserCode:       coredata.OAuth2UserCode(userCode),
					ClientID:       client.ID,
					Scopes:         requestedScopes,
					Status:         coredata.OAuth2DeviceCodeStatusPending,
					PollInterval:   5,
					CreatedAt:      now,
					ExpiresAt:      now.Add(s.deviceCodeDuration),
				}

				if err := candidate.Insert(ctx, tx); err != nil {
					if errors.Is(err, coredata.ErrResourceAlreadyExists) {
						continue
					}

					return fmt.Errorf("cannot insert device code: %w", err)
				}

				deviceCode = candidate

				return nil
			}

			return fmt.Errorf("cannot generate unique user code after 3 attempts")
		},
	); err != nil {
		return "", nil, err
	}

	return deviceCodeValue, deviceCode, nil
}

func (s *Service) PollDeviceCode(
	ctx context.Context,
	clientID gid.GID,
	deviceCodeValue string,
) (*TokenResult, error) {
	var (
		identity    = coredata.Identity{}
		hashedValue = hash.SHA256String(deviceCodeValue)
		deviceCode  = coredata.OAuth2DeviceCode{}
		now         = time.Now()
		client      = &coredata.OAuth2Client{}
	)

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := deviceCode.LoadByDeviceCodeHashForUpdate(ctx, tx, hashedValue, clientID); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return NewError(
						ErrInvalidGrant,
						WithDescription("invalid device code"),
					)
				}

				return fmt.Errorf("cannot load device code: %w", err)
			}

			if deviceCode.IdentityID != nil {
				if err := identity.LoadByID(ctx, tx, *deviceCode.IdentityID); err != nil {
					return fmt.Errorf("cannot load identity: %w", err)
				}
			}

			if err := client.LoadByID(ctx, tx, coredata.NewNoScope(), clientID); err != nil {
				return fmt.Errorf("cannot load client: %w", err)
			}

			// Rate limiting.
			var slowDown bool

			if deviceCode.LastPolledAt != nil {
				elapsed := now.Sub(ref.UnrefOrZero(deviceCode.LastPolledAt))
				if elapsed < time.Duration(deviceCode.PollInterval)*time.Second {
					deviceCode.PollInterval += 5
					slowDown = true
				}
			}

			deviceCode.LastPolledAt = &now

			if err := deviceCode.Update(ctx, tx); err != nil {
				return fmt.Errorf("cannot update device code: %w", err)
			}

			if slowDown {
				return NewError(
					ErrSlowDown,
					WithDescription("slow down"),
				)
			}

			// Ensure code is deleted whehever what is happening next the code must not be used again.
			if deviceCode.Status == coredata.OAuth2DeviceCodeStatusAuthorized {
				if err := deviceCode.Delete(ctx, tx); err != nil {
					return fmt.Errorf("cannot delete device code: %w", err)
				}
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	if now.After(deviceCode.ExpiresAt) {
		return nil, NewError(
			ErrExpiredToken,
			WithDescription("expired token"),
		)
	}

	switch deviceCode.Status {
	case coredata.OAuth2DeviceCodeStatusPending:
		return nil, NewError(
			ErrAuthorizationPending,
			WithDescription("authorization pending"),
		)
	case coredata.OAuth2DeviceCodeStatusDenied:
		return nil, NewError(
			ErrAccessDenied,
			WithDescription("access denied"),
		)
	case coredata.OAuth2DeviceCodeStatusAuthorized:
		// Continue to issue tokens.
	case coredata.OAuth2DeviceCodeStatusExpired:
		return nil, NewError(
			ErrExpiredToken,
			WithDescription("expired token"),
		)
	default:
		return nil, fmt.Errorf("invalid device code status: %q", deviceCode.Status)
	}

	var (
		accessTokenValue     = rand.MustHexString(tokenByteLength)
		refreshTokenValue    string
		accessTokenExpiresAt = now.Add(s.accessTokenDuration)
		idToken              string
	)

	if deviceCode.Scopes.Contains(ScopeOpenID) {
		claims := NewIDTokenClaims(
			s.baseURL,
			*deviceCode.IdentityID,
			clientID,
			now,
			deviceCode.Scopes,
			"",
			accessTokenValue,
			identity.EmailAddress.String(),
			identity.EmailAddressVerified,
			identity.FullName,
			s.accessTokenDuration,
		)

		idToken, err = s.keyRing.Sign(claims)
		if err != nil {
			return nil, fmt.Errorf("cannot sign id token: %w", err)
		}
	}

	if err = s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			accessToken := &coredata.OAuth2AccessToken{
				ID:          gid.New(clientID.TenantID(), coredata.OAuth2AccessTokenEntityType),
				Name:        oauthGrantAccessTokenName,
				HashedValue: hash.SHA256String(accessTokenValue),
				ClientID:    new(clientID),
				IdentityID:  *deviceCode.IdentityID,
				Resources:   []uri.URI{s.baseURL},
				Scopes:      deviceCode.Scopes,
				CreatedAt:   now,
				ExpiresAt:   accessTokenExpiresAt,
			}
			if err := accessToken.Insert(ctx, tx); err != nil {
				return fmt.Errorf("cannot create access token: %w", err)
			}

			if client.HasGrantType(coredata.OAuth2GrantTypeRefreshToken) && deviceCode.Scopes.Contains(ScopeOfflineAccess) {
				refreshTokenValue = rand.MustHexString(refreshTokenByteLength)

				refreshTokenID := gid.New(clientID.TenantID(), coredata.OAuth2RefreshTokenEntityType)
				refreshToken := &coredata.OAuth2RefreshToken{
					ID:            refreshTokenID,
					HashedValue:   hash.SHA256String(refreshTokenValue),
					ClientID:      clientID,
					IdentityID:    *deviceCode.IdentityID,
					Resources:     []uri.URI{s.baseURL},
					Scopes:        deviceCode.Scopes,
					AccessTokenID: accessToken.ID,
					CreatedAt:     now,
					ExpiresAt:     now.Add(s.refreshTokenDuration),
					FamilyID:      new(refreshTokenID),
				}

				if err := refreshToken.Insert(ctx, tx); err != nil {
					return fmt.Errorf("cannot create refresh token: %w", err)
				}
			}

			return nil
		},
	); err != nil {
		return nil, err
	}

	return &TokenResult{
		AccessToken:  accessTokenValue,
		TokenType:    tokenTypeBearer,
		ExpiresIn:    int64(accessTokenExpiresAt.Sub(now).Seconds()),
		RefreshToken: refreshTokenValue,
		Scope:        deviceCode.Scopes.String(),
		IDToken:      idToken,
		ClientID:     client.ID,
	}, nil
}

func (s *Service) AuthorizeDevice(
	ctx context.Context,
	identityID gid.GID,
	sessionID gid.GID,
	userCode string,
) error {
	var (
		deviceCode coredata.OAuth2DeviceCode
		client     coredata.OAuth2Client
	)

	return s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := deviceCode.LoadByUserCodeForUpdate(ctx, tx, userCode); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return NewError(
						ErrInvalidGrant,
						WithDescription("invalid user code"),
					)
				}

				return fmt.Errorf("cannot load device code: %w", err)
			}

			if time.Now().After(deviceCode.ExpiresAt) {
				return NewError(
					ErrExpiredToken,
					WithDescription("expired token"),
				)
			}

			if deviceCode.Status != coredata.OAuth2DeviceCodeStatusPending {
				return NewError(
					ErrInvalidGrant,
					WithDescription(fmt.Sprintf("device code already %s", deviceCode.Status)),
				)
			}

			if err := client.LoadByID(ctx, tx, coredata.NewNoScope(), deviceCode.ClientID); err != nil {
				return fmt.Errorf("cannot load oauth2 client: %w", err)
			}

			if err := s.requirePrivateClientMembership(ctx, tx, &client, identityID); err != nil {
				return err
			}

			// RFC 6819 §5.2.3.2 / §5.2.4.1: public clients must always
			// require explicit user consent since they cannot be strongly
			// authenticated.
			if client.TokenEndpointAuthMethod != coredata.OAuth2ClientTokenEndpointAuthMethodNone {
				var existingConsent coredata.OAuth2Consent
				if err := existingConsent.LoadMatchingConsent(
					ctx,
					tx,
					identityID,
					client.ID,
					deviceCode.Scopes,
					[]uri.URI{s.baseURL},
				); err == nil {
					deviceCode.Status = coredata.OAuth2DeviceCodeStatusAuthorized
					deviceCode.IdentityID = &identityID

					if err := deviceCode.Update(ctx, tx); err != nil {
						return fmt.Errorf("cannot update device code: %w", err)
					}

					return nil
				}
			}

			now := time.Now()
			pendingConsent := &coredata.OAuth2Consent{
				ID:           gid.New(client.ID.TenantID(), coredata.OAuth2ConsentEntityType),
				IdentityID:   identityID,
				SessionID:    sessionID,
				ClientID:     client.ID,
				Scopes:       deviceCode.Scopes,
				Resources:    []uri.URI{s.baseURL},
				DeviceCodeID: &deviceCode.ID,
				Approved:     false,
				CreatedAt:    now,
				UpdatedAt:    now,
			}

			if err := pendingConsent.Insert(ctx, tx); err != nil {
				return fmt.Errorf("cannot insert pending consent: %w", err)
			}

			return pg.NoRollback(
				&ConsentRequiredError{
					ConsentID: pendingConsent.ID,
					Client:    &client,
					Scopes:    deviceCode.Scopes,
				},
			)
		},
	)
}

func (s *Service) RegisterClient(
	ctx context.Context,
	req *RegisterClientRequest,
) (gid.GID, string, error) {
	// Public skips the organization check, so dynamic registration cannot set it.
	if req.Visibility != coredata.OAuth2ClientVisibilityPrivate {
		return gid.Nil,
			"",
			NewError(
				ErrInvalidRequest,
				WithDescription("dynamically registered clients must be private"),
			)
	}

	for _, u := range req.RedirectURIs {
		parsed, _ := url.Parse(u.String())

		if parsed.Scheme == "http" {
			if !netx.IsLoopback(parsed.Hostname()) {
				return gid.Nil,
					"",
					NewError(
						ErrInvalidRequest,
						WithDescription("http redirect_uris are only allowed for localhost"),
					)
			}
		} else if parsed.Scheme != "https" {
			return gid.Nil,
				"",
				NewError(
					ErrInvalidRequest,
					WithDescription(fmt.Sprintf("unsupported redirect_uri scheme: %s", parsed.Scheme)),
				)
		}
	}

	if req.ClientURI != nil && !req.ClientURI.IsHTTP() {
		return gid.Nil,
			"",
			NewError(
				ErrInvalidRequest,
				WithDescription("client_uri must be an absolute http or https URL"),
			)
	}

	if req.LogoURI != nil && !req.LogoURI.IsHTTP() {
		return gid.Nil,
			"",
			NewError(
				ErrInvalidRequest,
				WithDescription("logo_uri must be an absolute http or https URL"),
			)
	}

	var (
		plaintextSecret string
		secretHash      []byte
	)

	if req.TokenEndpointAuthMethod != coredata.OAuth2ClientTokenEndpointAuthMethodNone {
		plaintextSecret = rand.MustHexString(tokenByteLength)
		secretHash = hash.SHA256String(plaintextSecret)
	}

	if req.OrganizationID == nil {
		return gid.Nil, "", NewError(
			ErrInvalidRequest,
			WithDescription("organization_id is required"),
		)
	}

	var (
		now    = time.Now()
		scope  = coredata.NewScopeFromObjectID(*req.OrganizationID)
		client = &coredata.OAuth2Client{
			ID:                      gid.New(scope.GetTenantID(), coredata.OAuth2ClientEntityType),
			OrganizationID:          req.OrganizationID,
			ClientSecretHash:        secretHash,
			ClientName:              req.ClientName,
			Visibility:              req.Visibility,
			RedirectURIs:            req.RedirectURIs,
			Scopes:                  req.Scopes,
			GrantTypes:              req.GrantTypes,
			ResponseTypes:           req.ResponseTypes,
			TokenEndpointAuthMethod: req.TokenEndpointAuthMethod,
			LogoURI:                 req.LogoURI,
			ClientURI:               req.ClientURI,
			Contacts:                req.Contacts,
			CreatedAt:               now,
			UpdatedAt:               now,
		}
	)

	var membership coredata.Membership

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := membership.LoadActiveByIdentityIDAndOrganizationID(
				ctx,
				tx,
				req.IdentityID,
				*req.OrganizationID,
			); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return NewError(
						ErrAccessDenied,
						WithDescription("not a member of the organization"),
					)
				}

				return fmt.Errorf("cannot load membership: %w", err)
			}

			if err := client.Insert(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot insert oauth2 client: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return gid.Nil, "", err
	}

	return client.ID, plaintextSecret, nil
}

func (s *Service) LoadAccessToken(ctx context.Context, tokenValue string) (*coredata.OAuth2AccessToken, error) {
	var (
		hashedValue = hash.SHA256String(tokenValue)
		token       coredata.OAuth2AccessToken
		now         = time.Now()
	)

	if err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, tx pg.Querier) error {
			if err := token.LoadByHashedValue(ctx, tx, hashedValue); err != nil {
				return fmt.Errorf("cannot load access token: %w", err)
			}

			return nil
		},
	); err != nil {
		return nil, err
	}

	if now.After(token.ExpiresAt) {
		return nil, ErrAccessTokenExpired
	}

	return &token, nil
}

// CheckAccessToken reports whether the access token is still usable: it
// returns coredata.ErrResourceNotFound once the token is revoked, and
// ErrAccessTokenExpired once it is expired.
func (s *Service) CheckAccessToken(ctx context.Context, tokenID gid.GID) error {
	var token coredata.OAuth2AccessToken

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := token.LoadByID(ctx, conn, tokenID); err != nil {
				return fmt.Errorf("cannot load access token: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return err
	}

	if time.Now().After(token.ExpiresAt) {
		return ErrAccessTokenExpired
	}

	return nil
}

func (s *Service) IntrospectToken(
	ctx context.Context,
	clientID gid.GID,
	tokenValue string,
	tokenTypeHint *coredata.OAuth2TokenTypeHint,
) (*IntrospectResult, error) {
	var (
		hashedValue  = hash.SHA256String(tokenValue)
		now          = time.Now()
		accessToken  = coredata.OAuth2AccessToken{}
		refreshToken = coredata.OAuth2RefreshToken{}
		hasAccess    bool
		hasRefresh   bool
	)

	loadAccess := func(ctx context.Context, conn pg.Querier) error {
		if err := accessToken.LoadByHashedValueAndClientID(ctx, conn, hashedValue, clientID); err != nil {
			if errors.Is(err, coredata.ErrResourceNotFound) {
				return nil
			}

			return fmt.Errorf("cannot load access token: %w", err)
		}

		hasAccess = true

		return nil
	}

	loadRefresh := func(ctx context.Context, conn pg.Querier) error {
		if err := refreshToken.LoadByHashedValueAndClientID(ctx, conn, hashedValue, clientID); err != nil {
			if errors.Is(err, coredata.ErrResourceNotFound) {
				return nil
			}

			return fmt.Errorf("cannot load refresh token: %w", err)
		}

		hasRefresh = true

		return nil
	}

	preferRefresh := tokenTypeHint != nil && *tokenTypeHint == coredata.OAuth2TokenTypeHintRefreshToken

	if err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if preferRefresh {
				if err := loadRefresh(ctx, conn); err != nil {
					return err
				}

				if hasRefresh {
					return nil
				}

				return loadAccess(ctx, conn)
			}

			if err := loadAccess(ctx, conn); err != nil {
				return err
			}

			if hasAccess {
				return nil
			}

			return loadRefresh(ctx, conn)
		},
	); err != nil {
		return nil, err
	}

	switch {
	case hasAccess:
		if now.After(accessToken.ExpiresAt) {
			return nil, nil
		}

		var resultClientID gid.GID
		if accessToken.ClientID != nil {
			resultClientID = *accessToken.ClientID
		}

		return &IntrospectResult{
			ClientID:   resultClientID,
			IdentityID: accessToken.IdentityID,
			Resources:  accessToken.Resources,
			Scopes:     accessToken.Scopes,
			IssuedAt:   accessToken.CreatedAt,
			ExpiresAt:  accessToken.ExpiresAt,
			TokenType:  tokenTypeBearer,
		}, nil
	case hasRefresh:
		if refreshToken.RevokedAt != nil || now.After(refreshToken.ExpiresAt) {
			return nil, nil
		}

		return &IntrospectResult{
			ClientID:   refreshToken.ClientID,
			IdentityID: refreshToken.IdentityID,
			Resources:  refreshToken.Resources,
			Scopes:     refreshToken.Scopes,
			IssuedAt:   refreshToken.CreatedAt,
			ExpiresAt:  refreshToken.ExpiresAt,
		}, nil
	default:
		return nil, nil
	}
}

func (s *Service) UserInfo(
	ctx context.Context,
	identityID gid.GID,
	scopes coredata.OAuth2Scopes,
) (map[string]any, error) {
	identity := &coredata.Identity{}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := identity.LoadByID(ctx, conn, identityID); err != nil {
				return fmt.Errorf("cannot load identity: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	claims := map[string]any{
		"sub": identity.ID.String(),
	}

	for _, scope := range scopes {
		switch scope {
		case ScopeEmail:
			claims["email"] = identity.EmailAddress.String()
			claims["email_verified"] = identity.EmailAddressVerified
		case ScopeProfile:
			claims["name"] = identity.FullName
		}
	}

	return claims, nil
}

func (s *Service) RevokeToken(
	ctx context.Context,
	clientID gid.GID,
	tokenValue string,
	tokenTypeHint *coredata.OAuth2TokenTypeHint,
) error {
	if tokenValue == "" {
		return nil
	}

	hashedValue := hash.SHA256String(tokenValue)

	return s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if tokenTypeHint != nil && *tokenTypeHint == coredata.OAuth2TokenTypeHintRefreshToken {
				refreshToken := coredata.OAuth2RefreshToken{}

				err := refreshToken.LoadByHashedValueAndClientID(ctx, tx, hashedValue, clientID)
				if err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
					return fmt.Errorf("cannot load refresh token: %w", err)
				}

				if err == nil {
					now := time.Now()
					if _, err := refreshToken.Revoke(ctx, tx, now); err != nil {
						return fmt.Errorf("cannot revoke refresh token: %w", err)
					}

					if refreshToken.AccessTokenID != gid.Nil {
						at := coredata.OAuth2AccessToken{ID: refreshToken.AccessTokenID}
						if err := at.Delete(ctx, tx); err != nil {
							return fmt.Errorf("cannot delete linked access token: %w", err)
						}
					}

					return nil
				}

				accessToken := coredata.OAuth2AccessToken{}

				err = accessToken.LoadByHashedValueAndClientID(ctx, tx, hashedValue, clientID)
				if err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
					return fmt.Errorf("cannot load access token: %w", err)
				}

				if err == nil {
					if err := accessToken.Delete(ctx, tx); err != nil {
						return fmt.Errorf("cannot delete access token: %w", err)
					}
				}

				return nil
			}

			accessToken := coredata.OAuth2AccessToken{}

			err := accessToken.LoadByHashedValueAndClientID(ctx, tx, hashedValue, clientID)
			if err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
				return fmt.Errorf("cannot load access token: %w", err)
			}

			if err == nil {
				if err := accessToken.Delete(ctx, tx); err != nil {
					return fmt.Errorf("cannot delete access token: %w", err)
				}

				return nil
			}

			refreshToken := coredata.OAuth2RefreshToken{}

			err = refreshToken.LoadByHashedValueAndClientID(ctx, tx, hashedValue, clientID)
			if err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
				return fmt.Errorf("cannot load refresh token: %w", err)
			}

			if err == nil {
				now := time.Now()
				if _, err := refreshToken.Revoke(ctx, tx, now); err != nil {
					return fmt.Errorf("cannot revoke refresh token: %w", err)
				}

				if refreshToken.AccessTokenID != gid.Nil {
					at := coredata.OAuth2AccessToken{ID: refreshToken.AccessTokenID}
					if err := at.Delete(ctx, tx); err != nil {
						return fmt.Errorf("cannot delete linked access token: %w", err)
					}
				}
			}

			return nil
		},
	)
}

// requirePrivateClientMembership limits a private client to active members of
// its organization. Public clients, such as the CLI and CIMD clients, have no
// organization and stay reachable by any signed-in user.
func (s *Service) requirePrivateClientMembership(
	ctx context.Context,
	conn pg.Querier,
	client *coredata.OAuth2Client,
	identityID gid.GID,
) error {
	if client.Visibility != coredata.OAuth2ClientVisibilityPrivate {
		return nil
	}

	if client.OrganizationID == nil {
		return fmt.Errorf("cannot authorize: private client has no organization")
	}

	var membership coredata.Membership
	if err := membership.LoadActiveByIdentityIDAndOrganizationID(
		ctx,
		conn,
		identityID,
		*client.OrganizationID,
	); err != nil {
		if errors.Is(err, coredata.ErrResourceNotFound) {
			return ErrUnauthorizedMember
		}

		return fmt.Errorf("cannot check membership: %w", err)
	}

	return nil
}

func (s *Service) Authorize(
	ctx context.Context,
	req *AuthorizeRequest,
) (string, bool, error) {
	var (
		code              string
		redirectValidated bool
	)

	if err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			client, err := s.resolveClient(ctx, tx, req.ClientIDRaw)
			if err != nil {
				return err
			}

			if !client.IsRedirectURIAllowed(req.RedirectURI) {
				return ErrInvalidRedirectURI
			}

			redirectValidated = true

			resources, err := s.protectedResources(req.Resources)
			if err != nil {
				return err
			}

			if err := s.requirePrivateClientMembership(ctx, tx, client, req.IdentityID); err != nil {
				return err
			}

			if req.ResponseType != coredata.OAuth2ResponseTypeCode {
				return NewError(
					ErrUnsupportedResponseType,
					WithDescription("unsupported response_type"),
				)
			}

			requestedScopes := req.Scopes.OrDefault(client.Scopes)
			if !client.AreScopesAllowed(requestedScopes) {
				return NewError(
					ErrInvalidScope,
					WithDescription("requested scope exceeds client registration"),
				)
			}

			if requestedScopes.Contains(ScopeOfflineAccess) && !client.HasGrantType(coredata.OAuth2GrantTypeRefreshToken) {
				return NewError(
					ErrInvalidScope,
					WithDescription("offline_access requires the refresh_token grant type"),
				)
			}

			codeChallengeMethod := req.CodeChallengeMethod
			if client.TokenEndpointAuthMethod == coredata.OAuth2ClientTokenEndpointAuthMethodNone && req.CodeChallenge == "" {
				return NewError(
					ErrInvalidRequest,
					WithDescription("code_challenge required for public clients"),
				)
			}

			if codeChallengeMethod != "" && codeChallengeMethod != coredata.OAuth2CodeChallengeMethodS256 {
				return NewError(
					ErrInvalidRequest,
					WithDescription("only S256 code_challenge_method is supported"),
				)
			}

			if req.CodeChallenge != "" && codeChallengeMethod == "" {
				codeChallengeMethod = coredata.OAuth2CodeChallengeMethodS256
			}

			skipConsent := false

			if client.TokenEndpointAuthMethod == coredata.OAuth2ClientTokenEndpointAuthMethodNone {
				// RFC 6819 §5.2.3.2 / §5.2.4.1: public clients must always
				// require explicit user consent since they cannot be strongly
				// authenticated. The only exception is verified compliance
				// portal CIMD clients requesting identity scopes only
				// (openid/profile/email) — matching VisitorOAuthScope.
				allowance, allowanceErr := s.cimdAllowance(ctx, client.ExternalClientID)
				if allowanceErr != nil {
					s.logger.WarnCtx(ctx, "cannot check cimd client allowance", log.Error(allowanceErr))
				} else {
					skipConsent = allowance.SkipsConsent() && IsIdentityOnlyScopes(requestedScopes)
				}
			} else {
				var existingConsent coredata.OAuth2Consent

				skipConsent = existingConsent.LoadMatchingConsent(
					ctx,
					tx,
					req.IdentityID,
					client.ID,
					requestedScopes,
					resources,
				) == nil
			}

			if skipConsent {
				var err error

				code, err = s.issueAuthorizationCode(
					ctx,
					tx,
					client,
					req.IdentityID,
					uri.URI(req.RedirectURI),
					resources,
					requestedScopes,
					req.CodeChallenge,
					codeChallengeMethod,
					req.Nonce,
					req.AuthTime,
				)
				if err != nil {
					return fmt.Errorf("cannot issue authorization code: %w", err)
				}

				return nil
			}

			now := time.Now()
			pendingConsent := &coredata.OAuth2Consent{
				ID:                  gid.New(client.ID.TenantID(), coredata.OAuth2ConsentEntityType),
				IdentityID:          req.IdentityID,
				SessionID:           req.SessionID,
				ClientID:            client.ID,
				Scopes:              requestedScopes,
				RedirectURI:         new(uri.URI(req.RedirectURI)),
				Resources:           resources,
				CodeChallenge:       req.CodeChallenge,
				CodeChallengeMethod: codeChallengeMethod,
				Nonce:               req.Nonce,
				State:               req.State,
				Approved:            false,
				CreatedAt:           now,
				UpdatedAt:           now,
			}

			if err := pendingConsent.Insert(ctx, tx); err != nil {
				return fmt.Errorf("cannot create pending consent: %w", err)
			}

			return pg.NoRollback(
				&ConsentRequiredError{
					ConsentID: pendingConsent.ID,
					Client:    client,
					Scopes:    requestedScopes,
				},
			)
		},
	); err != nil {
		if _, ok := errors.AsType[*ConsentRequiredError](err); ok {
			return "", redirectValidated, err
		}

		return "", redirectValidated, err
	}

	return code, redirectValidated, nil
}

func (s *Service) GetConsentByID(
	ctx context.Context,
	consentID gid.GID,
) (*coredata.OAuth2Consent, error) {
	var consent coredata.OAuth2Consent

	if err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := consent.LoadByID(ctx, conn, consentID); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return NewError(ErrInvalidRequest, WithDescription("consent not found"))
				}

				return fmt.Errorf("cannot load consent: %w", err)
			}

			return nil
		},
	); err != nil {
		return nil, err
	}

	if consent.Approved {
		return nil, NewError(
			ErrInvalidRequest,
			WithDescription("consent already processed"),
		)
	}

	return &consent, nil
}

type ConsentApprovalResult struct {
	// Authorization code flow fields.
	Code        string
	RedirectURI string
	State       string

	// Device flow: true when the consent was for a device code grant.
	IsDeviceFlow bool

	// Denied is true when the user denied the consent request.
	Denied bool
}

func (s *Service) ApproveConsent(
	ctx context.Context,
	req *ConsentApprovalRequest,
) (*ConsentApprovalResult, error) {
	var (
		consent coredata.OAuth2Consent
		result  ConsentApprovalResult
	)

	if err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := consent.LoadByIDForSessionForUpdate(ctx, tx, req.ConsentID, req.IdentityID, req.SessionID); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return ErrConsentNotFound
				}

				return fmt.Errorf("cannot load consent: %w", err)
			}

			if consent.Approved {
				return NewError(
					ErrInvalidRequest,
					WithDescription("consent already processed"),
				)
			}

			var client coredata.OAuth2Client
			if err := client.LoadByID(ctx, tx, coredata.NewNoScope(), consent.ClientID); err != nil {
				return fmt.Errorf("cannot load client: %w", err)
			}

			if err := s.requirePrivateClientMembership(ctx, tx, &client, req.IdentityID); err != nil {
				return err
			}

			isDeviceFlow := consent.DeviceCodeID != nil
			redirectURI := string(ref.UnrefOrZero(consent.RedirectURI))

			if !isDeviceFlow && !client.IsRedirectURIAllowed(redirectURI) {
				return ErrInvalidRedirectURI
			}

			var deviceCode coredata.OAuth2DeviceCode
			if isDeviceFlow {
				if err := deviceCode.LoadByIDForUpdate(ctx, tx, *consent.DeviceCodeID); err != nil {
					return fmt.Errorf("cannot load device code: %w", err)
				}
			}

			if !req.Approved {
				if isDeviceFlow {
					deviceCode.Status = coredata.OAuth2DeviceCodeStatusDenied
					deviceCode.IdentityID = &consent.IdentityID

					if err := deviceCode.Update(ctx, tx); err != nil {
						return fmt.Errorf("cannot deny device code: %w", err)
					}
				}

				if err := consent.Delete(ctx, tx); err != nil {
					return fmt.Errorf("cannot delete consent: %w", err)
				}

				result.Denied = true
				result.IsDeviceFlow = isDeviceFlow
				result.RedirectURI = redirectURI
				result.State = consent.State

				return nil
			}

			consent.Approved = true
			consent.UpdatedAt = time.Now()

			if err := consent.Update(ctx, tx); err != nil {
				return fmt.Errorf("cannot approve consent: %w", err)
			}

			if isDeviceFlow {
				if deviceCode.Status != coredata.OAuth2DeviceCodeStatusPending {
					return ErrDeviceCodeNotPending
				}

				deviceCode.Status = coredata.OAuth2DeviceCodeStatusAuthorized
				deviceCode.IdentityID = &consent.IdentityID

				if err := deviceCode.Update(ctx, tx); err != nil {
					return fmt.Errorf("cannot update device code: %w", err)
				}

				result.IsDeviceFlow = true

				return nil
			}

			code, err := s.issueAuthorizationCode(
				ctx,
				tx,
				&client,
				consent.IdentityID,
				ref.UnrefOrZero(consent.RedirectURI),
				consent.Resources,
				consent.Scopes,
				consent.CodeChallenge,
				consent.CodeChallengeMethod,
				consent.Nonce,
				req.AuthTime,
			)
			if err != nil {
				return fmt.Errorf("cannot issue authorization code: %w", err)
			}

			result.Code = code
			result.RedirectURI = redirectURI
			result.State = consent.State

			return nil
		},
	); err != nil {
		return nil, err
	}

	return &result, nil
}

func (s *Service) AuthenticateClient(
	ctx context.Context,
	clientIDRaw string,
	clientSecret string,
) (*coredata.OAuth2Client, error) {
	client, err := s.resolveClient(ctx, nil, clientIDRaw)
	if err != nil {
		return nil, err
	}

	if client.TokenEndpointAuthMethod == coredata.OAuth2ClientTokenEndpointAuthMethodNone {
		return client, nil
	}

	if clientSecret == "" {
		return nil, NewError(ErrInvalidClient, WithDescription("missing client_secret"))
	}

	if subtle.ConstantTimeCompare(client.ClientSecretHash, hash.SHA256String(clientSecret)) != 1 {
		return nil, NewError(ErrInvalidClient, WithDescription("invalid client_secret"))
	}

	return client, nil
}

func (s *Service) protectedResources(values []string) ([]uri.URI, error) {
	if len(values) == 0 {
		values = []string{s.baseURL.String()}
	}

	return s.supportedResources(values)
}

func (s *Service) requestedResources(values []string) ([]uri.URI, error) {
	if len(values) == 0 {
		return nil, nil
	}

	return s.supportedResources(values)
}

// MCPResource returns the MCP protected-resource identifier for base.
// ChatGPT and other MCP clients send this as the OAuth resource parameter.
func MCPResource(base uri.URI) (uri.URI, error) {
	joined, err := url.JoinPath(base.String(), "api", "mcp", "v1")
	if err != nil {
		return "", fmt.Errorf("cannot build MCP resource: %w", err)
	}

	return uri.URI(joined), nil
}

func (s *Service) supportedResources(values []string) ([]uri.URI, error) {
	mcpResource, err := MCPResource(s.baseURL)
	if err != nil {
		return nil, fmt.Errorf("cannot resolve MCP resource: %w", err)
	}

	supported := []uri.URI{s.baseURL, mcpResource}

	resources := make([]uri.URI, 0, len(values))
	for _, raw := range values {
		if raw == "" {
			return nil, NewError(
				ErrInvalidTarget,
				WithDescription("resource must not be empty"),
			)
		}

		// RFC 3986 section 6.2.3: for http and https an empty path and "/"
		// identify the same resource. A client that round-trips the advertised
		// identifier through a URL library gets the "/" spelling back, so
		// comparing raw bytes rejects a resource this server itself
		// advertised. Match on the normalized form, but keep the configured
		// spelling, so everything stored and compared downstream continues to
		// use one vocabulary.
		matched, ok := matchResource(supported, uri.URI(raw))
		if !ok {
			return nil, NewError(
				ErrInvalidTarget,
				WithDescription("unsupported resource"),
			)
		}

		if !slices.Contains(resources, matched) {
			resources = append(resources, matched)
		}
	}

	return resources, nil
}

// matchResource reports which supported resource the requested one denotes,
// comparing both under scheme-based normalization. The returned value is the
// supported entry as configured, not the requested spelling.
func matchResource(supported []uri.URI, requested uri.URI) (uri.URI, bool) {
	normalized := normalizeResource(requested)

	for _, entry := range supported {
		if normalizeResource(entry) == normalized {
			return entry, true
		}
	}

	return "", false
}

// normalizeResource applies RFC 3986 section 6.2.3 scheme-based normalization
// to a resource identifier: for an http(s) URI a bare "/" path is equivalent to
// no path at all. Non-http(s) resources and a trailing slash on any longer
// path are left alone, so this widens nothing beyond the http(s) root case.
// Input that does not parse is returned unchanged, leaving the caller to
// reject it.
func normalizeResource(resource uri.URI) uri.URI {
	if !resource.IsHTTP() {
		return resource
	}

	parsed, err := url.Parse(resource.String())
	if err != nil {
		return resource
	}

	if parsed.Path != "/" {
		return resource
	}

	parsed.Path = ""

	return uri.URI(parsed.String())
}

func resourcesSubset(requested []uri.URI, allowed []uri.URI) bool {
	if len(requested) == 0 || len(allowed) == 0 {
		return false
	}

	for _, resource := range requested {
		if !slices.Contains(allowed, resource) {
			return false
		}
	}

	return true
}

func validateAuthorizationCodeExchange(
	code *coredata.OAuth2AuthorizationCode,
	now time.Time,
	redirectURI string,
	resources []uri.URI,
	codeVerifier string,
) error {
	if now.After(code.ExpiresAt) {
		return NewError(
			ErrInvalidGrant,
			WithDescription("authorization code expired"),
		)
	}

	if code.RedirectURI.String() != redirectURI {
		return NewError(
			ErrInvalidRedirectURI,
			WithDescription("redirect_uri mismatch"),
		)
	}

	if !resourcesSubset(resources, code.Resources) {
		return NewError(
			ErrInvalidTarget,
			WithDescription("resource does not match authorization request"),
		)
	}

	if code.CodeChallenge == nil {
		return nil
	}

	if codeVerifier == "" {
		return NewError(
			ErrInvalidRequest,
			WithDescription("code_verifier required"),
		)
	}

	if !ValidateCodeChallenge(codeVerifier, *code.CodeChallenge, *code.CodeChallengeMethod) {
		return NewError(
			ErrInvalidRequest,
			WithDescription("invalid code_verifier"),
		)
	}

	return nil
}

func (s *Service) issueAuthorizationCode(
	ctx context.Context,
	tx pg.Tx,
	client *coredata.OAuth2Client,
	identityID gid.GID,
	redirectURI uri.URI,
	resources []uri.URI,
	scopes coredata.OAuth2Scopes,
	codeChallenge string,
	codeChallengeMethod coredata.OAuth2CodeChallengeMethod,
	nonce string,
	authTime time.Time,
) (string, error) {
	codeValue := rand.MustHexString(tokenByteLength)
	now := time.Now()

	code := &coredata.OAuth2AuthorizationCode{
		ID:          gid.New(client.ID.TenantID(), coredata.OAuth2AuthorizationCodeEntityType),
		HashedValue: hash.SHA256String(codeValue),
		ClientID:    client.ID,
		IdentityID:  identityID,
		RedirectURI: redirectURI,
		Resources:   resources,
		Scopes:      scopes,
		AuthTime:    authTime,
		CreatedAt:   now,
		ExpiresAt:   now.Add(s.authorizationCodeDuration),
	}

	if codeChallenge != "" {
		code.CodeChallenge = &codeChallenge
		code.CodeChallengeMethod = &codeChallengeMethod
	}

	if nonce != "" {
		code.Nonce = &nonce
	}

	if err := code.Insert(ctx, tx); err != nil {
		return "", fmt.Errorf("cannot insert authorization code: %w", err)
	}

	return codeValue, nil
}

func (s *Service) GetAccessTokenByID(ctx context.Context, accessTokenID gid.GID) (*coredata.OAuth2AccessToken, error) {
	token := &coredata.OAuth2AccessToken{}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := token.LoadByID(ctx, conn, accessTokenID); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return coredata.ErrResourceNotFound
				}

				return fmt.Errorf("cannot load oauth2 access token: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return token, nil
}

func (s *Service) ListAccessTokensByIdentityID(
	ctx context.Context,
	identityID gid.GID,
	cursor *page.Cursor[coredata.OAuth2AccessTokenOrderField],
) (*page.Page[*coredata.OAuth2AccessToken, coredata.OAuth2AccessTokenOrderField], error) {
	var tokens coredata.OAuth2AccessTokens

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := tokens.LoadByIdentityID(ctx, conn, identityID, cursor); err != nil {
				return fmt.Errorf("cannot load oauth2 access tokens: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return page.NewPage(tokens, cursor), nil
}

func (s *Service) CountAccessTokensByIdentityID(
	ctx context.Context,
	identityID gid.GID,
) (int, error) {
	var count int

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			var tokens coredata.OAuth2AccessTokens

			var err error

			count, err = tokens.CountByIdentityID(ctx, conn, identityID)
			if err != nil {
				return fmt.Errorf("cannot count oauth2 access tokens: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (s *Service) RevokeAccessToken(ctx context.Context, accessTokenID gid.GID) error {
	return s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			token := &coredata.OAuth2AccessToken{}

			if err := token.LoadByID(ctx, tx, accessTokenID); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return nil
				}

				return fmt.Errorf("cannot load oauth2 access token: %w", err)
			}

			if err := token.Delete(ctx, tx); err != nil {
				return fmt.Errorf("cannot revoke oauth2 access token: %w", err)
			}

			return nil
		},
	)
}

func (s *Service) CreateManualAccessToken(
	ctx context.Context,
	req *CreateManualAccessTokenRequest,
) (string, *coredata.OAuth2AccessToken, error) {
	if req.Name == "" {
		return "", nil, NewError(ErrInvalidRequest, WithDescription("name is required"))
	}

	now := time.Now()
	if !req.ExpiresAt.After(now) {
		return "", nil, NewError(ErrInvalidRequest, WithDescription("expires_at must be in the future"))
	}

	maxExpiresAt := now.Add(manualAccessTokenMaxLifetime + manualAccessTokenExpirySkew)
	if req.ExpiresAt.After(maxExpiresAt) {
		days := int(manualAccessTokenMaxLifetime / (24 * time.Hour))

		return "", nil, NewError(
			ErrInvalidRequest,
			WithDescription(
				fmt.Sprintf("expires_at must not be more than %d days in the future", days),
			),
		)
	}

	if len(req.Scopes) == 0 {
		return "", nil, NewError(ErrInvalidRequest, WithDescription("scopes are required"))
	}

	if err := s.registry.ValidateScopes(req.Scopes); err != nil {
		return "", nil, NewError(ErrInvalidScope, WithDescription(err.Error()))
	}

	tokenValue := rand.MustHexString(tokenByteLength)

	accessToken := &coredata.OAuth2AccessToken{
		ID:          gid.New(req.IdentityID.TenantID(), coredata.OAuth2AccessTokenEntityType),
		Name:        req.Name,
		HashedValue: hash.SHA256String(tokenValue),
		ClientID:    nil,
		IdentityID:  req.IdentityID,
		Scopes:      req.Scopes,
		CreatedAt:   now,
		ExpiresAt:   req.ExpiresAt,
	}

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := accessToken.Insert(ctx, tx); err != nil {
				return fmt.Errorf("cannot insert oauth2 access token: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return "", nil, err
	}

	return tokenValue, accessToken, nil
}
