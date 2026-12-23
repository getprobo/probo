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

package asana

import (
	"context"
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

type unavailableBackend struct {
	t       *testing.T
	purpose string
}

func (b unavailableBackend) Encrypt(ctx context.Context, purpose string, data []byte) ([]byte, error) {
	assert.Same(b.t, b.t.Context(), ctx)
	assert.Equal(b.t, b.purpose, purpose)
	assert.Equal(b.t, []byte("secret"), data)

	return nil, context.DeadlineExceeded
}

func (b unavailableBackend) Decrypt(ctx context.Context, purpose string, data []byte) ([]byte, error) {
	assert.Same(b.t, b.t.Context(), ctx)
	assert.Equal(b.t, b.purpose, purpose)
	assert.Equal(b.t, []byte("sealed"), data)

	return nil, context.DeadlineExceeded
}

func TestAsanaHookSecret_BackendFailure(t *testing.T) {
	t.Parallel()

	svc := &Service{encryptionKey: unavailableBackend{t: t, purpose: "secret_ciphertext"}}
	err := svc.StoreAsanaHookSecret(t.Context(), gid.Nil, "nonce", "secret")
	assert.ErrorIs(t, err, context.DeadlineExceeded)

	secret, err := svc.openAsanaSecret(t.Context(), base64.StdEncoding.EncodeToString([]byte("sealed")))
	assert.ErrorIs(t, err, context.DeadlineExceeded)
	assert.NotErrorIs(t, err, coredata.ErrResourceNotFound)
	assert.Empty(t, secret)
}

func TestAsanaAccountsFromConnectors_PreservesDecryptionFailure(t *testing.T) {
	t.Parallel()

	svc := &Service{encryptionKey: unavailableBackend{t: t, purpose: "encrypted_connection"}}
	accounts, err := svc.asanaAccountsFromConnectors(
		t.Context(),
		coredata.NewNoScope(),
		[]*coredata.Connector{
			{EncryptedConnection: []byte("sealed")},
			{},
		},
	)
	assert.ErrorIs(t, err, context.DeadlineExceeded)
	assert.NotErrorIs(t, err, ErrAsanaNotConnected)
	assert.Empty(t, accounts)
}

func TestEnqueueAsanaWebhook_InvalidJSON(t *testing.T) {
	t.Parallel()

	svc := &Service{}

	inserted, err := svc.EnqueueAsanaWebhook(t.Context(), gid.Nil, []byte(`{"events":`))
	require.ErrorIs(t, err, ErrInvalidAsanaWebhookBody)
	assert.False(t, inserted)
	assert.ErrorContains(t, err, "cannot parse Asana webhook events")
}

func TestEnqueueAsanaWebhook_EmptyEventList(t *testing.T) {
	t.Parallel()

	svc := &Service{}

	inserted, err := svc.EnqueueAsanaWebhook(t.Context(), gid.Nil, []byte(`{"events":[]}`))
	require.NoError(t, err)
	assert.False(t, inserted)
}
