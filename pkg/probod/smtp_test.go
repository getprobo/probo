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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/probodconfig"
)

func TestNewSMTPAuth(t *testing.T) {
	t.Parallel()

	microsoft := probodconfig.SMTPMicrosoftConfig{
		TenantID:     "tenant",
		ClientID:     "client",
		ClientSecret: "secret",
	}

	for name, tc := range map[string]struct {
		cfg     SMTPConfig
		wantErr string
		wantNil bool
	}{
		"sends without sign-in when nothing is configured": {
			cfg:     SMTPConfig{Addr: "localhost:1025"},
			wantNil: true,
		},
		"signs in with a password when none is asked for": {
			cfg: SMTPConfig{Addr: "smtp.example.com:587", User: "user", Password: "password"},
		},
		"signs in with a password when asked for": {
			cfg: SMTPConfig{
				Addr:     "smtp.example.com:587",
				Auth:     probodconfig.SMTPAuthPassword,
				User:     "user",
				Password: "password",
			},
		},
		"refuses a password sign-in without a password": {
			cfg: SMTPConfig{
				Addr: "smtp.example.com:587",
				Auth: probodconfig.SMTPAuthPassword,
				User: "user",
			},
			wantErr: "user and password are required",
		},
		"refuses a password sign-in without a user": {
			cfg: SMTPConfig{
				Addr:     "smtp.example.com:587",
				Auth:     probodconfig.SMTPAuthPassword,
				Password: "password",
			},
			wantErr: "user and password are required",
		},
		"signs in to Microsoft with TLS": {
			cfg: SMTPConfig{
				Addr:        "smtp.office365.com:587",
				Auth:        probodconfig.SMTPAuthMicrosoftOAuth2,
				User:        "sender@example.com",
				TLSRequired: true,
				Microsoft:   microsoft,
			},
		},
		"signs in to Microsoft without TLS on localhost": {
			cfg: SMTPConfig{
				Addr:      "localhost:1025",
				Auth:      probodconfig.SMTPAuthMicrosoftOAuth2,
				User:      "sender@example.com",
				Microsoft: microsoft,
			},
		},
		"refuses a Microsoft sign-in without TLS on a remote host": {
			cfg: SMTPConfig{
				Addr:      "smtp.office365.com:587",
				Auth:      probodconfig.SMTPAuthMicrosoftOAuth2,
				User:      "sender@example.com",
				Microsoft: microsoft,
			},
			wantErr: "TLS is required",
		},
		"refuses a Microsoft sign-in without a user": {
			cfg: SMTPConfig{
				Addr:        "smtp.office365.com:587",
				Auth:        probodconfig.SMTPAuthMicrosoftOAuth2,
				TLSRequired: true,
				Microsoft:   microsoft,
			},
			wantErr: "user is required",
		},
		"refuses a Microsoft sign-in without an address": {
			cfg: SMTPConfig{
				Auth:        probodconfig.SMTPAuthMicrosoftOAuth2,
				User:        "sender@example.com",
				TLSRequired: true,
				Microsoft:   microsoft,
			},
			wantErr: "invalid address",
		},
		"refuses an unknown sign-in": {
			cfg:     SMTPConfig{Addr: "smtp.example.com:587", Auth: "kerberos"},
			wantErr: "unsupported authentication",
		},
	} {
		t.Run(
			name,
			func(t *testing.T) {
				t.Parallel()

				auth, err := newSMTPAuth(tc.cfg)

				if tc.wantErr != "" {
					require.ErrorContains(t, err, tc.wantErr)

					return
				}

				require.NoError(t, err)
				assert.Equal(t, tc.wantNil, auth == nil)
			},
		)
	}
}
