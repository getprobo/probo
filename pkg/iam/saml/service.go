// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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

package saml

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/crewjam/saml"
	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/baseurl"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/iam/identityname"
)

type (
	Service struct {
		pg          *pg.Client
		baseURL     string
		certificate *x509.Certificate
		privateKey  *rsa.PrivateKey
		logger      *log.Logger
	}

	UserInfo struct {
		Email          string
		FullName       string
		Role           *coredata.MembershipRole
		SAMLSubject    string
		OrganizationID gid.GID
		SAMLConfigID   gid.GID
	}
)

func NewService(
	pg *pg.Client,
	baseURL string,
	certificate *x509.Certificate,
	privateKey *rsa.PrivateKey,
	logger *log.Logger,
) (*Service, error) {
	return &Service{
		pg:          pg,
		baseURL:     baseURL,
		certificate: certificate,
		privateKey:  privateKey,
		logger:      logger,
	}, nil
}

func (s *Service) Run(ctx context.Context) error {
	wg := sync.WaitGroup{}

	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(context.Canceled)

	gcCtx, stopGC := context.WithCancel(context.WithoutCancel(ctx))
	gc := NewGarbageCollector(s.pg, s.logger)

	wg.Go(func() {
		if err := gc.Run(gcCtx); err != nil {
			cancel(fmt.Errorf("saml garbage collector crashed: %w", err))
		}
	})

	<-ctx.Done()

	stopGC()

	wg.Wait()

	return context.Cause(ctx)
}

func (s *Service) GenerateSpMetadata() ([]byte, error) {
	sp := s.baseServiceProvider()
	return xml.MarshalIndent(sp.Metadata(), "", "  ")
}

func (s *Service) InitiateLogin(
	ctx context.Context,
	configID gid.GID,
	continuePath string,
) (*url.URL, error) {
	var (
		now           = time.Now()
		requestExpiry = now.Add(10 * time.Minute)
		redirect      *url.URL
	)

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			config := &coredata.SAMLConfiguration{}

			err := config.LoadByID(ctx, tx, coredata.NewNoScope(), configID)
			if err != nil {
				if err == coredata.ErrResourceNotFound {
					return NewSAMLConfigurationNotFoundError(configID)
				}

				return fmt.Errorf("cannot load SAML configuration: %w", err)
			}

			if !config.SSOEnabled() {
				return NewSAMLDisabledError()
			}

			sp, err := s.serviceProvider(config)
			if err != nil {
				return fmt.Errorf("cannot build service provider: %w", err)
			}

			req, err := sp.MakeAuthenticationRequest(config.IdPSsoURL, saml.HTTPRedirectBinding, saml.HTTPPostBinding)
			if err != nil {
				return fmt.Errorf("cannot create authentication request: %w", err)
			}

			samlRequest := coredata.SAMLRequest{
				ID:             req.ID,
				OrganizationID: config.OrganizationID,
				CreatedAt:      now,
				ExpiresAt:      requestExpiry,
			}

			if err := samlRequest.Insert(ctx, tx); err != nil {
				return fmt.Errorf("cannot insert SAML request: %w", err)
			}

			relayState := config.ID.String() + url.QueryEscape(continuePath)

			redirect, err = req.Redirect(relayState, sp)
			if err != nil {
				return fmt.Errorf("cannot generate redirect URL: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return redirect, nil
}

func (s *Service) HandleAssertion(
	ctx context.Context,
	samlResponse string,
	configID gid.GID,
) (*coredata.Identity, *coredata.Membership, error) {
	var (
		now        = time.Now()
		identity   = &coredata.Identity{}
		profile    = &coredata.MembershipProfile{}
		membership = &coredata.Membership{}
	)

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			config := &coredata.SAMLConfiguration{}

			err := config.LoadByID(ctx, tx, coredata.NewNoScope(), configID)
			if err != nil {
				if err == coredata.ErrResourceNotFound {
					return NewSAMLConfigurationNotFoundError(configID)
				}

				return fmt.Errorf("cannot load SAML configuration: %w", err)
			}

			if !config.SSOEnabled() {
				return NewSAMLDisabledError()
			}

			sp, err := s.serviceProvider(config)
			if err != nil {
				return fmt.Errorf("cannot create service provider: %w", err)
			}

			possibleRequestIDs, err := coredata.LoadValidRequestIDsForOrganization(ctx, tx, config.OrganizationID, now)
			if err != nil {
				return fmt.Errorf("cannot load valid request IDs: %w", err)
			}

			decodedResponse, err := base64.StdEncoding.DecodeString(samlResponse)
			if err != nil {
				return fmt.Errorf("cannot decode SAML response: %w", err)
			}

			assertion, err := sp.ParseXMLResponse(decodedResponse, possibleRequestIDs, sp.AcsURL)
			if err != nil {
				return fmt.Errorf("cannot parse SAML response: %w", err)
			}

			err = s.validateAssertion(assertion, config, now)
			if err != nil {
				return NewInvalidAssertionError(assertion.ID, err)
			}

			expiresAt := replayRecordExpiry(now, assertion.Conditions.NotOnOrAfter)

			samlAssertion := coredata.SAMLAssertion{
				ID:             assertion.ID,
				OrganizationID: config.OrganizationID,
				UsedAt:         now,
				ExpiresAt:      expiresAt,
			}

			err = samlAssertion.Insert(ctx, tx)
			if err != nil {
				if err == coredata.ErrResourceAlreadyExists {
					return NewReplayAttackDetectedError(samlAssertion.ID)
				}

				return fmt.Errorf("cannot insert SAML assertion: %w", err)
			}

			email, fullname, role, err := extractUserAttributes(assertion, config)
			if err != nil {
				return fmt.Errorf("cannot extract user attributes: %w", err)
			}

			if !strings.EqualFold(email.Domain(), config.EmailDomain) {
				return NewEmailDomainMismatchError(email, config.EmailDomain)
			}

			samlSubject := strings.TrimSpace(assertion.Subject.NameID.Value)

			err = identity.LoadByEmail(ctx, tx, email)
			if errors.Is(err, coredata.ErrResourceNotFound) && !config.AutoSignupEnabled {
				return NewSAMLAutoSignupDisabledError(config.ID)
			} else if errors.Is(err, coredata.ErrResourceNotFound) && config.AutoSignupEnabled {
				*identity = coredata.Identity{
					ID:                   gid.New(gid.NilTenant, coredata.IdentityEntityType),
					EmailAddress:         email,
					SAMLSubject:          &samlSubject,
					FullName:             fullname,
					HashedPassword:       nil,
					EmailAddressVerified: true,
					CreatedAt:            now,
					UpdatedAt:            now,
				}

				if err := identity.Insert(ctx, tx); err != nil {
					if errors.Is(err, coredata.ErrSAMLSubjectAlreadyExists) {
						return NewSAMLSubjectAlreadyInUseError(assertion.ID)
					}

					return fmt.Errorf("cannot insert identity: %w", err)
				}
			} else if err != nil {
				return fmt.Errorf("cannot load identity: %w", err)
			} else {
				identity.EmailAddress = email

				if !hasSAMLSubject(identity) {
					identity.SAMLSubject = &samlSubject
				}

				if err := identity.VerifyEmailAddressOwnership(ctx, tx, now); err != nil {
					return fmt.Errorf("cannot verify identity email address: %w", err)
				}

				identity.UpdatedAt = now

				if err = identity.Update(ctx, tx); err != nil {
					if errors.Is(err, coredata.ErrSAMLSubjectAlreadyExists) {
						return NewSAMLSubjectAlreadyInUseError(assertion.ID)
					}

					return fmt.Errorf("cannot update identity: %w", err)
				}
			}

			scope := coredata.NewScopeFromObjectID(config.OrganizationID)

			if err := profile.LoadByIdentityIDAndOrganizationID(
				ctx,
				tx,
				scope,
				identity.ID,
				config.OrganizationID,
			); err != nil {
				if !errors.Is(err, coredata.ErrResourceNotFound) {
					return fmt.Errorf("cannot load profile: %w", err)
				}

				profile = &coredata.MembershipProfile{
					ID:             gid.New(configID.TenantID(), coredata.MembershipProfileEntityType),
					IdentityID:     identity.ID,
					OrganizationID: config.OrganizationID,
					Source:         coredata.ProfileSourceSAML,
					State:          coredata.ProfileStateActive,
					ActivatedAt:    &now,
					FullName:       fullname,
					CreatedAt:      now,
					UpdatedAt:      now,
				}

				err = profile.Insert(ctx, tx)
				if err != nil {
					return fmt.Errorf("cannot insert membership profile: %w", err)
				}
			} else {
				if profile.State == coredata.ProfileStateDeactivated {
					return NewUserInactiveError(profile.ID)
				}

				if profile.State == coredata.ProfileStatePending {
					profile.MarkActive(now)
				}
			}

			if err := membership.LoadByIdentityIDAndOrganizationID(
				ctx,
				tx,
				scope,
				identity.ID,
				config.OrganizationID,
			); err != nil {
				if !errors.Is(err, coredata.ErrResourceNotFound) {
					return fmt.Errorf("cannot load membership: %w", err)
				}

				membership = &coredata.Membership{
					ID:             gid.New(config.ID.TenantID(), coredata.MembershipEntityType),
					IdentityID:     identity.ID,
					OrganizationID: config.OrganizationID,
					Role:           coredata.MembershipRoleEmployee,
					CreatedAt:      now,
					UpdatedAt:      now,
				}

				err = membership.Insert(ctx, tx, scope)
				if err != nil {
					return fmt.Errorf("cannot insert membership: %w", err)
				}
			}

			if profile.Source != coredata.ProfileSourceSCIM {
				profile.FullName = fullname

				profile.UpdatedAt = now
				if profile.Source == coredata.ProfileSourceManual {
					profile.Source = coredata.ProfileSourceSAML
				}

				err = profile.Update(ctx, tx, scope)
				if err != nil {
					return fmt.Errorf("cannot update profile: %w", err)
				}

				if err := identityname.CopyFromUniqueProfile(ctx, tx, profile.IdentityID, profile.FullName); err != nil {
					return fmt.Errorf("cannot sync identity full name: %w", err)
				}

				if role != nil {
					membership.Role = *role
					membership.UpdatedAt = now

					err = membership.Update(ctx, tx, scope)
					if err != nil {
						return fmt.Errorf("cannot update membership: %w", err)
					}
				}
			}

			// Expire pending invitations for user (in case source switched to SAML)
			invitations := &coredata.Invitations{}

			onlyPending := coredata.NewInvitationFilter([]coredata.InvitationStatus{coredata.InvitationStatusPending})
			if err := invitations.ExpireByUserID(
				ctx,
				tx,
				coredata.NewScopeFromObjectID(profile.OrganizationID),
				profile.ID,
				onlyPending,
			); err != nil {
				return fmt.Errorf("cannot expire pending invitations: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, nil, err
	}

	return identity, membership, nil
}

// clockSkewTolerance is the clock difference allowed between Probo and the
// identity provider when checking an assertion's validity window.
const clockSkewTolerance = 5 * time.Minute

// replayRecordExpiry returns how long a used assertion is remembered for
// replay protection: at least 24 hours, and never less than the assertion's
// own NotOnOrAfter plus the clock skew validateAssertion allows, so an
// assertion cannot be accepted again while it is still valid.
func replayRecordExpiry(now time.Time, notOnOrAfter time.Time) time.Time {
	expiresAt := now.Add(24 * time.Hour)

	if until := notOnOrAfter.Add(clockSkewTolerance); until.After(expiresAt) {
		expiresAt = until
	}

	return expiresAt
}

func (s *Service) validateAssertion(assertion *saml.Assertion, config *coredata.SAMLConfiguration, now time.Time) error {
	if assertion.ID == "" {
		return errors.New("assertion ID is required")
	}

	if assertion.Subject == nil || assertion.Subject.NameID == nil {
		return fmt.Errorf("subject or NameID missing")
	}

	if strings.TrimSpace(assertion.Subject.NameID.Value) == "" {
		return NewSAMLSubjectRequiredError()
	}

	if assertion.Issuer.Value != config.IdPEntityID {
		return fmt.Errorf("assertion issuer %q does not match expected issuer %q",
			assertion.Issuer.Value, config.IdPEntityID)
	}

	if assertion.Conditions == nil {
		return errors.New("assertion conditions are required")
	}

	if assertion.Conditions.NotOnOrAfter.IsZero() {
		return errors.New("assertion NotOnOrAfter condition is required")
	}

	if !assertion.Conditions.NotBefore.IsZero() {
		if now.Add(clockSkewTolerance).Before(assertion.Conditions.NotBefore) {
			return fmt.Errorf("assertion not yet valid (NotBefore: %v, now: %v)",
				assertion.Conditions.NotBefore, now)
		}
	}

	if now.Add(-clockSkewTolerance).After(assertion.Conditions.NotOnOrAfter) {
		return fmt.Errorf("assertion expired (NotOnOrAfter: %v, now: %v)",
			assertion.Conditions.NotOnOrAfter, now)
	}

	if len(assertion.Conditions.AudienceRestrictions) == 0 {
		return errors.New("assertion audience restriction is required")
	}

	expectedAudience := baseurl.MustParse(s.baseURL).WithPath("/api/connect/v1/saml/2.0/metadata").MustString()

	audienceValid := false

	for _, restriction := range assertion.Conditions.AudienceRestrictions {
		if restriction.Audience.Value == expectedAudience {
			audienceValid = true
			break
		}
	}

	if !audienceValid {
		return fmt.Errorf("assertion audience %q does not match expected %q",
			assertion.Conditions.AudienceRestrictions, expectedAudience)
	}

	return nil
}

func (s *Service) baseServiceProvider() *saml.ServiceProvider {
	baseURL := baseurl.MustParse(s.baseURL)
	metadataURL := baseURL.WithPath("/api/connect/v1/saml/2.0/metadata").URL()
	acsURL := baseURL.WithPath("/api/connect/v1/saml/2.0/consume").URL()

	return &saml.ServiceProvider{
		EntityID:          metadataURL.String(),
		Key:               s.privateKey,
		Certificate:       s.certificate,
		MetadataURL:       metadataURL,
		AcsURL:            acsURL,
		SloURL:            acsURL,
		AuthnNameIDFormat: saml.EmailAddressNameIDFormat,
		AllowIDPInitiated: true,
	}
}

func hasSAMLSubject(identity *coredata.Identity) bool {
	return identity.SAMLSubject != nil && strings.TrimSpace(*identity.SAMLSubject) != ""
}
