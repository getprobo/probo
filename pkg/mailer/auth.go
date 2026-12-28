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

package mailer

import (
	"context"
	"fmt"
	"net/smtp"
)

type (
	// AuthFunc returns the authentication to use against host. It is called
	// for every message, so it can fetch a fresh credential each time.
	AuthFunc func(ctx context.Context, host string) (smtp.Auth, error)

	// TokenFunc returns the access token for XOAUTH2. It is called for every
	// message, so implementations should cache tokens.
	TokenFunc func(ctx context.Context) (string, error)
)

// PlainAuth signs in with PLAIN as user.
func PlainAuth(user string, password string) AuthFunc {
	return func(_ context.Context, host string) (smtp.Auth, error) {
		return smtp.PlainAuth("", user, password, host), nil
	}
}

// XOAuth2 signs in with XOAUTH2 as user, with the token from token. The token
// is fetched before the connection is opened, so that no SMTP connection idles
// meanwhile.
func XOAuth2(user string, token TokenFunc) AuthFunc {
	return func(ctx context.Context, host string) (smtp.Auth, error) {
		accessToken, err := token(ctx)
		if err != nil {
			return nil, fmt.Errorf("cannot get access token: %w", err)
		}

		return &xoauth2Auth{user: user, token: accessToken, host: host}, nil
	}
}
