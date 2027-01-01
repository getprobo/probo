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

package iam

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/internal/test"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/mail"
)

type samlSignInFixture struct {
	scope          coredata.Scoper
	organizationID gid.GID
	rootSessionID  gid.GID
}

// TestOpenPasswordChildSessionForOrganization_EnforcesSAML covers GHSA-8ppj.
// A password sign-in must not open an organization session for an org that
// enforces SAML, the same way the step-up (assume) path refuses one.
func TestOpenPasswordChildSessionForOrganization_EnforcesSAML(t *testing.T) {
	t.Parallel()

	t.Run(
		"REQUIRED org rejects a password organization session",
		func(t *testing.T) {
			t.Parallel()

			client := test.PGClient(t)
			ctx := context.Background()
			svc := SessionService{Service: &Service{pg: client}}
			f := seedSAMLSignInFixture(t, ctx, client, coredata.SAMLEnforcementPolicyRequired, true)

			_, _, err := svc.OpenPasswordChildSessionForOrganization(ctx, f.rootSessionID, f.organizationID)

			_, ok := errors.AsType[*ErrSAMLAuthenticationRequired](err)
			require.True(t, ok, "expected SAML authentication required, got %v", err)
			assert.Equal(t, 0, countChildSessions(t, ctx, client, f.rootSessionID))
		},
	)

	t.Run(
		"OPTIONAL org allows a password organization session",
		func(t *testing.T) {
			t.Parallel()

			client := test.PGClient(t)
			ctx := context.Background()
			svc := SessionService{Service: &Service{pg: client}}
			f := seedSAMLSignInFixture(t, ctx, client, coredata.SAMLEnforcementPolicyOptional, true)

			_, _, err := svc.OpenPasswordChildSessionForOrganization(ctx, f.rootSessionID, f.organizationID)

			require.NoError(t, err)
			assert.Equal(t, 1, countChildSessions(t, ctx, client, f.rootSessionID))
		},
	)

	t.Run(
		"org without a verified SAML config allows a password organization session",
		func(t *testing.T) {
			t.Parallel()

			client := test.PGClient(t)
			ctx := context.Background()
			svc := SessionService{Service: &Service{pg: client}}
			f := seedSAMLSignInFixture(t, ctx, client, coredata.SAMLEnforcementPolicyRequired, false)

			_, _, err := svc.OpenPasswordChildSessionForOrganization(ctx, f.rootSessionID, f.organizationID)

			require.NoError(t, err)
			assert.Equal(t, 1, countChildSessions(t, ctx, client, f.rootSessionID))
		},
	)

	t.Run(
		"REQUIRED org also rejects the assume path with a password root (regression)",
		func(t *testing.T) {
			t.Parallel()

			client := test.PGClient(t)
			ctx := context.Background()
			svc := SessionService{Service: &Service{pg: client}}
			f := seedSAMLSignInFixture(t, ctx, client, coredata.SAMLEnforcementPolicyRequired, true)

			_, _, err := svc.AssumeOrganizationSession(ctx, f.rootSessionID, f.organizationID, "")

			_, ok := errors.AsType[*ErrSAMLAuthenticationRequired](err)
			require.True(t, ok, "expected SAML authentication required, got %v", err)
		},
	)
}

func seedSAMLSignInFixture(
	t *testing.T,
	ctx context.Context,
	client *pg.Client,
	policy coredata.SAMLEnforcementPolicy,
	domainVerified bool,
) samlSignInFixture {
	t.Helper()

	tenantID := gid.NewTenantID()
	scope := coredata.NewScope(tenantID, gid.Nil)
	identityID := gid.New(gid.NilTenant, coredata.IdentityEntityType)
	organizationID := gid.New(tenantID, coredata.OrganizationEntityType)
	membershipID := gid.New(tenantID, coredata.MembershipEntityType)
	profileID := gid.New(tenantID, coredata.MembershipProfileEntityType)
	samlID := gid.New(tenantID, coredata.SAMLConfigurationEntityType)
	now := time.Now().UTC()

	emailAddress, err := mail.ParseAddr(fmt.Sprintf("%s@saml-signin.test", tenantID))
	require.NoError(t, err)

	rootSession := coredata.NewRootSession(identityID, coredata.AuthMethodPassword, time.Hour)

	require.NoError(t, client.WithTx(ctx, func(ctx context.Context, tx pg.Tx) error {
		identity := coredata.Identity{
			ID:                   identityID,
			EmailAddress:         emailAddress,
			FullName:             "SAML SignIn User",
			EmailAddressVerified: true,
			CreatedAt:            now,
			UpdatedAt:            now,
		}
		if err := identity.Insert(ctx, tx); err != nil {
			return fmt.Errorf("cannot insert identity: %w", err)
		}

		organization := coredata.Organization{
			ID:        organizationID,
			TenantID:  tenantID,
			Name:      "SAML SignIn Org",
			CreatedAt: now,
			UpdatedAt: now,
		}
		if err := organization.Insert(ctx, tx); err != nil {
			return fmt.Errorf("cannot insert organization: %w", err)
		}

		membership := coredata.Membership{
			ID:             membershipID,
			IdentityID:     identityID,
			OrganizationID: organizationID,
			Role:           coredata.MembershipRoleOwner,
			CreatedAt:      now,
			UpdatedAt:      now,
		}
		if err := membership.Insert(ctx, tx, scope); err != nil {
			return fmt.Errorf("cannot insert membership: %w", err)
		}

		profile := coredata.MembershipProfile{
			ID:             profileID,
			IdentityID:     identityID,
			OrganizationID: organizationID,
			Source:         coredata.ProfileSourceManual,
			State:          coredata.ProfileStateActive,
			FullName:       "SAML SignIn User",
			CreatedAt:      now,
			UpdatedAt:      now,
		}
		if err := profile.Insert(ctx, tx, coredata.NewScope(tenantID, gid.Nil)); err != nil {
			return fmt.Errorf("cannot insert profile: %w", err)
		}

		samlConfig := coredata.SAMLConfiguration{
			ID:                 samlID,
			OrganizationID:     organizationID,
			EmailDomain:        emailAddress.Domain(),
			EnforcementPolicy:  policy,
			IdPEntityID:        "https://idp.saml-signin.test/entity",
			IdPSsoURL:          "https://idp.saml-signin.test/sso",
			IdPCertificate:     "test-certificate",
			AttributeEmail:     "email",
			AttributeFirstname: "firstName",
			AttributeLastname:  "lastName",
			AttributeRole:      "role",
			CreatedAt:          now,
			UpdatedAt:          now,
		}
		if domainVerified {
			verifiedAt := now
			samlConfig.DomainVerifiedAt = &verifiedAt
		}

		if err := samlConfig.Insert(ctx, tx, scope); err != nil {
			return fmt.Errorf("cannot insert saml configuration: %w", err)
		}

		if err := rootSession.Insert(ctx, tx); err != nil {
			return fmt.Errorf("cannot insert root session: %w", err)
		}

		return nil
	}))

	return samlSignInFixture{
		scope:          scope,
		organizationID: organizationID,
		rootSessionID:  rootSession.ID,
	}
}

func countChildSessions(t *testing.T, ctx context.Context, client *pg.Client, rootSessionID gid.GID) int {
	t.Helper()

	var count int

	require.NoError(t, client.WithConn(ctx, func(ctx context.Context, conn pg.Querier) error {
		return conn.QueryRow(
			ctx,
			"SELECT COUNT(*) FROM iam_sessions WHERE parent_session_id = $1",
			rootSessionID,
		).Scan(&count)
	}))

	return count
}
