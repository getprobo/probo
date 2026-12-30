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

// Package emaillocale chooses the language of an email from what is stored
// about its recipient.
package emaillocale

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/packages/emails"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/mail"
)

// ByAddress holds the locale of each recipient that has an identity.
type ByAddress map[string]emails.Locale

// ForProfile prefers the locale the person chose on their identity over the
// language that the organization's identity provider sent.
func ForProfile(
	ctx context.Context,
	conn pg.Querier,
	profile *coredata.MembershipProfile,
) (emails.Locale, error) {
	identity := &coredata.Identity{}
	if err := identity.LoadByID(ctx, conn, profile.IdentityID); err != nil {
		return "", fmt.Errorf("cannot load recipient identity: %w", err)
	}

	return match(identity, profile), nil
}

// ForIdentity also reads the identity's profile in the organization, if any.
func ForIdentity(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	organizationID gid.GID,
	identity *coredata.Identity,
) (emails.Locale, error) {
	profile := &coredata.MembershipProfile{}

	err := profile.LoadByIdentityIDAndOrganizationID(ctx, conn, scope, identity.ID, organizationID)
	if err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
		return "", fmt.Errorf("cannot load recipient profile: %w", err)
	}

	return match(identity, profile), nil
}

// ForAddress returns English for an address without an identity.
func ForAddress(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	organizationID gid.GID,
	address mail.Addr,
) (emails.Locale, error) {
	identity := &coredata.Identity{}
	if err := identity.LoadByEmail(ctx, conn, address); err != nil {
		if errors.Is(err, coredata.ErrResourceNotFound) {
			return emails.LocaleEnglish, nil
		}

		return "", fmt.Errorf("cannot load recipient identity: %w", err)
	}

	return ForIdentity(ctx, conn, scope, organizationID, identity)
}

// ForAddresses resolves many recipients in one query. It reads identities
// only, because mailing list subscribers are rarely organization members.
func ForAddresses(
	ctx context.Context,
	conn pg.Querier,
	addresses mail.Addrs,
) (ByAddress, error) {
	var identities coredata.Identities
	if err := identities.LoadByEmails(ctx, conn, addresses); err != nil {
		return nil, fmt.Errorf("cannot load recipient identities: %w", err)
	}

	locales := make(ByAddress, len(identities))
	for _, identity := range identities {
		locales[addressKey(identity.EmailAddress)] = emails.MatchLocale(identity.Locale)
	}

	return locales, nil
}

func (l ByAddress) Get(address mail.Addr) emails.Locale {
	if locale, ok := l[addressKey(address)]; ok {
		return locale
	}

	return emails.LocaleEnglish
}

// addressKey ignores case, like the identities.email_address column.
func addressKey(address mail.Addr) string {
	return strings.ToLower(address.String())
}

func match(identity *coredata.Identity, profile *coredata.MembershipProfile) emails.Locale {
	return emails.MatchLocale(identity.Locale, profile.PreferredLanguage, profile.Locale)
}
