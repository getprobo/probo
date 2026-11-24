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

package coredata

import (
	"context"
	"fmt"
	"time"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/gid"
)

// RevokeIdentityCredentials expires every session and revokes every OAuth2
// credential of the identity.
func RevokeIdentityCredentials(ctx context.Context, tx pg.Tx, identityID gid.GID, now time.Time) error {
	sessions := Sessions{}
	if _, err := sessions.ExpireAllForIdentity(ctx, tx, identityID); err != nil {
		return fmt.Errorf("cannot expire sessions: %w", err)
	}

	refreshToken := OAuth2RefreshToken{}
	if _, err := refreshToken.RevokeByIdentityID(ctx, tx, identityID, now); err != nil {
		return fmt.Errorf("cannot revoke oauth2 refresh tokens: %w", err)
	}

	accessToken := OAuth2AccessToken{}
	if _, err := accessToken.DeleteByIdentityID(ctx, tx, identityID); err != nil {
		return fmt.Errorf("cannot delete oauth2 access tokens: %w", err)
	}

	authorizationCode := OAuth2AuthorizationCode{}
	if _, err := authorizationCode.DeleteByIdentityID(ctx, tx, identityID); err != nil {
		return fmt.Errorf("cannot delete oauth2 authorization codes: %w", err)
	}

	deviceCode := OAuth2DeviceCode{}
	if _, err := deviceCode.DeleteByIdentityID(ctx, tx, identityID); err != nil {
		return fmt.Errorf("cannot delete oauth2 device codes: %w", err)
	}

	return nil
}

// VerifyEmailAddressOwnership marks the email address verified after a sign-in
// that proves ownership of the mailbox (magic link, OIDC, SAML or invitation).
// When the address was not verified yet, the password and every session and
// OAuth2 credential were set by whoever registered the address, who need not
// be its owner, so they are dropped. The caller persists the identity.
func (i *Identity) VerifyEmailAddressOwnership(ctx context.Context, tx pg.Tx, now time.Time) error {
	if i.EmailAddressVerified {
		return nil
	}

	if err := RevokeIdentityCredentials(ctx, tx, i.ID, now); err != nil {
		return err
	}

	i.HashedPassword = nil
	i.EmailAddressVerified = true
	i.UpdatedAt = now

	return nil
}
