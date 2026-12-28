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

package probodconfig

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"regexp"

	"go.probo.inc/probo/pkg/crypto/cipher"
)

var feedSecret = regexp.MustCompile(`^[a-f0-9]{64}$`)

// CalendarSigningSecret preserves the signing key of existing subscriptions
// until the operator pins it independently of application encryption.
func (c *Config) CalendarSigningSecret() (string, error) {
	if c.CalendarFeedSecret != "" {
		if !feedSecret.MatchString(c.CalendarFeedSecret) {
			return "", errors.New("PROBOD_CALENDAR_FEED_SECRET must contain 64 lowercase hexadecimal characters")
		}

		return c.CalendarFeedSecret, nil
	}

	if c.EncryptionKey == "" {
		return "", errors.New("PROBOD_CALENDAR_FEED_SECRET is required without PROBOD_ENCRYPTION_KEY")
	}

	var key cipher.EncryptionKey
	if err := key.UnmarshalText([]byte(c.EncryptionKey)); err != nil {
		return "", errors.New("invalid PROBOD_ENCRYPTION_KEY for calendar signing")
	}

	defer clear(key[:])

	sum := sha256.Sum256(append([]byte("audit-program-calendar-feed:"), key[:]...))

	return hex.EncodeToString(sum[:]), nil
}
