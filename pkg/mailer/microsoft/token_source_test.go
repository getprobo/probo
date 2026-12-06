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

package microsoft

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type staticCredential struct {
	token  string
	err    error
	scopes []string
}

func (c *staticCredential) GetToken(
	_ context.Context,
	opts policy.TokenRequestOptions,
) (azcore.AccessToken, error) {
	c.scopes = opts.Scopes

	return azcore.AccessToken{Token: c.token, ExpiresOn: time.Now().Add(time.Hour)}, c.err
}

func TestTokenSource_Token(t *testing.T) {
	t.Parallel()

	t.Run(
		"requests a token for the scope",
		func(t *testing.T) {
			t.Parallel()

			credential := &staticCredential{token: "token"}
			source := &TokenSource{credential: credential, scope: ExchangeOnlineScope}

			token, err := source.Token(context.Background())

			require.NoError(t, err)
			assert.Equal(t, "token", token)
			assert.Equal(t, []string{ExchangeOnlineScope}, credential.scopes)
		},
	)

	t.Run(
		"returns the credential error",
		func(t *testing.T) {
			t.Parallel()

			credentialErr := errors.New("no identity")
			source := &TokenSource{credential: &staticCredential{err: credentialErr}}

			_, err := source.Token(context.Background())

			require.ErrorIs(t, err, credentialErr)
		},
	)
}

func TestNewTokenSource_Validation(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct{ tenantID, clientID, clientSecret string }{
		"client ID without secret": {clientID: "client"},
		"tenant ID without secret": {tenantID: "tenant"},
		"secret without tenant ID": {clientID: "client", clientSecret: "secret"},
		"secret without client ID": {tenantID: "tenant", clientSecret: "secret"},
	} {
		t.Run(
			name,
			func(t *testing.T) {
				t.Parallel()

				_, err := NewTokenSource(tc.tenantID, tc.clientID, tc.clientSecret, ExchangeOnlineScope)

				assert.Error(t, err)
			},
		)
	}
}
