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

// Package microsoft obtains Microsoft Entra tokens for mail sign-in.
package microsoft

import (
	"context"
	"errors"
	"fmt"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"go.probo.inc/probo/pkg/mailer"
)

// ExchangeOnlineScope requests an app-only token carrying the application
// permissions granted on Office 365 Exchange Online (SMTP.SendAsApp).
const ExchangeOnlineScope = "https://outlook.office365.com/.default"

type (
	TokenSource struct {
		credential azcore.TokenCredential
		scope      string
	}
)

var _ mailer.TokenSource = (*TokenSource)(nil)

// NewTokenSource returns a source of Microsoft Entra tokens for scope. With a
// client secret it authenticates as that application. Without one it uses the
// Azure default credential chain (managed identity, workload identity,
// environment variables).
func NewTokenSource(
	tenantID string,
	clientID string,
	clientSecret string,
	scope string,
) (*TokenSource, error) {
	credential, err := newCredential(tenantID, clientID, clientSecret)
	if err != nil {
		return nil, err
	}

	return &TokenSource{credential: credential, scope: scope}, nil
}

// Token returns an access token. The Azure credential caches it.
func (s *TokenSource) Token(ctx context.Context) (string, error) {
	token, err := s.credential.GetToken(
		ctx,
		policy.TokenRequestOptions{Scopes: []string{s.scope}},
	)
	if err != nil {
		return "", fmt.Errorf("cannot get Microsoft Entra token: %w", err)
	}

	return token.Token, nil
}

func newCredential(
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
