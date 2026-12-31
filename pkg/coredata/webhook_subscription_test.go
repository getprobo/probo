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

package coredata_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/internal/test"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/crypto/cipher"
	"go.probo.inc/probo/pkg/gid"
)

func TestWebhookSubscription_SigningSecretTenantScope(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	key := cipher.EncryptionKey{1}
	ring, err := cipher.NewKeyring(map[string]cipher.Backend{"v1": key}, "v1")
	require.NoError(t, err)

	owner := coredata.NewScope(gid.NewTenantID(), gid.Nil)
	other := coredata.NewScope(gid.NewTenantID(), gid.Nil)
	sub := coredata.WebhookSubscription{
		ID:             gid.New(owner.GetTenantID(), coredata.WebhookSubscriptionEntityType),
		OrganizationID: gid.New(owner.GetTenantID(), coredata.OrganizationEntityType),
	}
	secret, err := sub.GenerateSigningSecret(ctx, owner, ring)
	require.NoError(t, err)
	require.NotEmpty(t, secret)

	sub.ID = gid.New(owner.GetTenantID(), coredata.WebhookSubscriptionEntityType)
	got, err := sub.DecryptSigningSecret(ctx, owner, ring)
	require.NoError(t, err)
	assert.Equal(t, secret, got)

	foreign := coredata.WebhookSubscription{
		ID:                     gid.New(other.GetTenantID(), coredata.WebhookSubscriptionEntityType),
		OrganizationID:         gid.New(other.GetTenantID(), coredata.OrganizationEntityType),
		EncryptedSigningSecret: sub.EncryptedSigningSecret,
	}
	got, err = foreign.DecryptSigningSecret(ctx, other, ring)
	require.Error(t, err)
	assert.Empty(t, got)

	sub.EncryptedSigningSecret, err = cipher.Encrypt([]byte(secret), key)
	require.NoError(t, err)
	got, err = sub.DecryptSigningSecret(ctx, owner, ring)
	require.NoError(t, err)
	assert.Equal(t, secret, got)

	nilScope := coredata.NewScope(gid.NilTenant, gid.Nil)
	_, err = sub.DecryptSigningSecret(ctx, nilScope, ring)
	assert.Error(t, err)

	_, err = sub.GenerateSigningSecret(ctx, nilScope, ring)
	assert.Error(t, err)
}

func TestWebhookSubscription_ValidatePersistedOwners(t *testing.T) {
	t.Parallel()

	client := test.PGClient(t)
	event := insertWebhookDeliveryFixture(t, client, time.Now())
	scope := coredata.NewScopeFromObjectID(event.ID)

	require.NoError(
		t,
		client.WithTx(
			t.Context(),
			func(ctx context.Context, tx pg.Tx) error {
				var sub coredata.WebhookSubscription
				if err := sub.LoadByID(ctx, tx, scope, event.WebhookSubscriptionID); err != nil {
					return err
				}

				if err := sub.LoadForEvent(ctx, tx, scope, event); err != nil {
					return err
				}

				if _, err := tx.Exec(ctx, `UPDATE webhook_events SET tenant_id = $1 WHERE id = $2`, gid.NewTenantID(), event.ID); err != nil {
					return err
				}

				assert.Error(t, sub.LoadForEvent(ctx, tx, scope, event))

				if _, err := tx.Exec(ctx, `UPDATE organizations SET tenant_id = $1 WHERE id = $2`, gid.NewTenantID(), sub.OrganizationID); err != nil {
					return err
				}

				assert.Error(t, sub.LoadByID(ctx, tx, scope, event.WebhookSubscriptionID))

				return nil
			},
		),
	)
}
