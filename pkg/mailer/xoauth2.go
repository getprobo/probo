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
	"errors"
	"fmt"
	"net/smtp"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
)

// exchangeOnlineScope requests an app-only token carrying the application
// permissions granted on Office 365 Exchange Online (SMTP.SendAsApp).
const exchangeOnlineScope = "https://outlook.office365.com/.default"

type (
	xoauth2Auth struct {
		user  string
		token string
		host  string
	}
)

var _ smtp.Auth = (*xoauth2Auth)(nil)

// NewMicrosoftTokenCredential returns the Microsoft Entra credential used to
// sign in to Exchange Online. With a client secret it authenticates as that
// application. Without one it uses the Azure default credential chain
// (managed identity, workload identity, environment variables).
func NewMicrosoftTokenCredential(
	tenantID string,
	clientID string,
	clientSecret string,
) (azcore.TokenCredential, error) {
	if clientSecret == "" {
		if tenantID != "" || clientID != "" {
			return nil, errors.New("tenant ID and client ID require a client secret")
		}

		credential, err := azidentity.NewDefaultAzureCredential(nil)
		if err != nil {
			return nil, fmt.Errorf("cannot create default Azure credential: %w", err)
		}

		return credential, nil
	}

	if tenantID == "" || clientID == "" {
		return nil, errors.New("client secret requires a tenant ID and a client ID")
	}

	credential, err := azidentity.NewClientSecretCredential(tenantID, clientID, clientSecret, nil)
	if err != nil {
		return nil, fmt.Errorf("cannot create client secret credential: %w", err)
	}

	return credential, nil
}

// Start refuses to send the token over an unencrypted connection, except to
// localhost, matching [smtp.PlainAuth].
func (a *xoauth2Auth) Start(server *smtp.ServerInfo) (string, []byte, error) {
	if !server.TLS && !isLocalhost(server.Name) {
		return "", nil, errors.New("unencrypted connection")
	}

	if server.Name != a.host {
		return "", nil, errors.New("wrong host name")
	}

	return "XOAUTH2", []byte("user=" + a.user + "\x01auth=Bearer " + a.token + "\x01\x01"), nil
}

// Next is only challenged when the server rejects the token: the challenge then
// carries the error details.
func (a *xoauth2Auth) Next(fromServer []byte, more bool) ([]byte, error) {
	if more {
		return nil, fmt.Errorf("server rejected token: %s", fromServer)
	}

	return nil, nil
}

func isLocalhost(name string) bool {
	return name == "localhost" || name == "127.0.0.1" || name == "::1"
}

// smtpAuth returns the authentication to use against host, or nil when none is
// configured.
func (h *sendingHandler) smtpAuth(ctx context.Context, host string) (smtp.Auth, error) {
	if h.smtp.TokenCredential != nil {
		token, err := h.smtp.TokenCredential.GetToken(
			ctx,
			policy.TokenRequestOptions{Scopes: []string{exchangeOnlineScope}},
		)
		if err != nil {
			return nil, fmt.Errorf("cannot get access token: %w", err)
		}

		return &xoauth2Auth{user: h.smtp.User, token: token.Token, host: host}, nil
	}

	if h.smtp.User != "" && h.smtp.Password != "" {
		return smtp.PlainAuth("", h.smtp.User, h.smtp.Password, host), nil
	}

	return nil, nil
}
