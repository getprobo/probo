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

package probod

import (
	"errors"
	"fmt"
	"net"

	"go.probo.inc/probo/pkg/mailer"
	"go.probo.inc/probo/pkg/mailer/microsoft"
	"go.probo.inc/probo/pkg/probodconfig"
)

// newSMTPAuth returns nil when SMTP needs no sign-in.
func newSMTPAuth(cfg SMTPConfig) (mailer.AuthFunc, error) {
	switch cfg.Auth {
	case "", probodconfig.SMTPAuthPassword:
		if cfg.User == "" || cfg.Password == "" {
			// Mail is sent without sign-in unless a password sign-in was asked for.
			if cfg.Auth == "" {
				return nil, nil
			}

			return nil, errors.New("user and password are required")
		}

		return mailer.PlainAuth(cfg.User, cfg.Password), nil

	case probodconfig.SMTPAuthMicrosoftOAuth2:
		if cfg.User == "" {
			return nil, errors.New("user is required")
		}

		// XOAUTH2 refuses to send the token over an unencrypted connection, so
		// fail now instead of on every message.
		host, _, err := net.SplitHostPort(cfg.Addr)
		if err != nil {
			return nil, fmt.Errorf("invalid address %q: %w", cfg.Addr, err)
		}

		if !cfg.TLSRequired && !isLocalSMTPHost(host) {
			return nil, errors.New("TLS is required to sign in with an access token")
		}

		token, err := microsoft.NewTokenFunc(
			cfg.Microsoft.TenantID,
			cfg.Microsoft.ClientID,
			cfg.Microsoft.ClientSecret,
			microsoft.ExchangeOnlineScope,
		)
		if err != nil {
			return nil, fmt.Errorf("cannot create Microsoft token source: %w", err)
		}

		return mailer.XOAuth2(cfg.User, token), nil

	default:
		return nil, fmt.Errorf("unsupported authentication %q", cfg.Auth)
	}
}

// isLocalSMTPHost matches the hosts to which the mailer sends a token without
// TLS.
func isLocalSMTPHost(host string) bool {
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}
