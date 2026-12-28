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

package calendarfeed

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"time"

	"go.probo.inc/probo/pkg/baseurl"
	"go.probo.inc/probo/pkg/crypto/cipher"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/statelesstoken"
)

const (
	tokenType = "audit_program_calendar_feed"
	tokenTTL  = 5 * 365 * 24 * time.Hour
)

type Data struct {
	AuditProgramID gid.GID `json:"audit_program_id"`
	IdentityID     gid.GID `json:"identity_id"`
}

var ErrWithoutIdentity = errors.New("calendar feed token has no identity")

// Secret derives the calendar feed signing secret from the encryption key.
// Tokens minted before feeds were personal carry no identity and are
// rejected by ValidateToken.
func Secret(encryptionKey cipher.EncryptionKey) string {
	sum := sha256.Sum256(append([]byte("audit-program-calendar-feed:"), encryptionKey[:]...))

	return hex.EncodeToString(sum[:])
}

func NewToken(secret string, auditProgramID gid.GID, identityID gid.GID) (string, error) {
	token, err := statelesstoken.NewToken(
		secret,
		tokenType,
		tokenTTL,
		Data{
			AuditProgramID: auditProgramID,
			IdentityID:     identityID,
		},
	)
	if err != nil {
		return "", fmt.Errorf("cannot create calendar feed token: %w", err)
	}

	return token, nil
}

// ValidateToken only proves who the feed was issued to. Callers must still
// authorize that identity on the audit program before serving it.
func ValidateToken(secret string, token string) (*Data, error) {
	payload, err := statelesstoken.ValidateToken[Data](secret, tokenType, token)
	if err != nil {
		return nil, fmt.Errorf("cannot validate calendar feed token: %w", err)
	}

	if payload.Data.IdentityID == gid.Nil {
		return nil, ErrWithoutIdentity
	}

	return &payload.Data, nil
}

func FormatURLs(baseURL *baseurl.BaseURL, token string) (string, string, error) {
	feedURL, err := baseURL.
		AppendPath("/api/console/v1/audit-programs/calendar.ics").
		WithQuery("token", token).
		String()
	if err != nil {
		return "", "", fmt.Errorf("cannot build feed URL: %w", err)
	}

	parsed, err := url.Parse(feedURL)
	if err != nil {
		return "", "", fmt.Errorf("cannot parse feed URL: %w", err)
	}

	parsed.Scheme = "webcal"

	return feedURL, parsed.String(), nil
}
