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

func TestCertificate_PrivateKeyTenantScope(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	key := cipher.EncryptionKey{1}
	ring, err := cipher.NewKeyring(map[string]cipher.Backend{"v1": key}, "v1")
	require.NoError(t, err)

	owner := coredata.NewScope(gid.NewTenantID(), gid.Nil)
	other := coredata.NewScope(gid.NewTenantID(), gid.Nil)
	cert := coredata.NewCertificate(owner.GetTenantID(), "a.example.test")
	privateKey := []byte("private key")
	require.NoError(t, cert.EncryptPrivateKey(ctx, owner, privateKey, ring))

	sameTenant := coredata.NewCertificate(owner.GetTenantID(), "b.example.test")
	sameTenant.EncryptedSSLPrivateKey = cert.EncryptedSSLPrivateKey
	got, err := sameTenant.DecryptPrivateKey(ctx, owner, ring)
	require.NoError(t, err)
	assert.Equal(t, privateKey, got)

	foreign := coredata.NewCertificate(other.GetTenantID(), "c.example.test")
	foreign.EncryptedSSLPrivateKey = cert.EncryptedSSLPrivateKey
	got, err = foreign.DecryptPrivateKey(ctx, other, ring)
	require.Error(t, err)
	assert.Nil(t, got)

	cert.EncryptedSSLPrivateKey, err = cipher.Encrypt(privateKey, key)
	require.NoError(t, err)
	got, err = cert.DecryptPrivateKey(ctx, owner, ring)
	require.NoError(t, err)
	assert.Equal(t, privateKey, got)

	nilScope := coredata.NewScope(gid.NilTenant, gid.Nil)
	_, err = cert.DecryptPrivateKey(ctx, nilScope, ring)
	assert.Error(t, err)
	assert.Error(t, cert.EncryptPrivateKey(ctx, nilScope, privateKey, ring))
}

func TestCertificate_GlobalLookupsValidatePersistedOwner(t *testing.T) {
	t.Parallel()

	client := test.PGClient(t)
	owner := coredata.NewScope(gid.NewTenantID(), gid.Nil)
	cert := coredata.NewCertificate(owner.GetTenantID(), "worker.example.test")
	cert.Status = coredata.CertificateStatusProvisioning
	cert.HTTPChallengeToken = new("challenge")
	cert.UpdatedAt = time.Now().Add(-time.Hour)

	require.NoError(
		t,
		client.WithTx(
			t.Context(),
			func(ctx context.Context, tx pg.Tx) error {
				// Isolate the unscoped worker queue from concurrent test fixtures.
				if _, err := tx.Exec(ctx, `CREATE TEMP TABLE certificates (LIKE public.certificates INCLUDING ALL) ON COMMIT DROP`); err != nil {
					return err
				}

				if err := cert.Insert(ctx, tx, owner); err != nil {
					return err
				}

				var loaded coredata.Certificate
				if err := loaded.LoadNextForPollOrderForUpdateSkipLocked(ctx, tx, time.Minute); err != nil {
					return err
				}

				assert.Equal(t, cert.ID, loaded.ID)
				assert.Equal(t, owner.GetTenantID(), loaded.TenantID)

				other := coredata.NewScope(gid.NewTenantID(), gid.Nil)
				second := coredata.NewCertificate(other.GetTenantID(), "second.example.test")

				second.Status = coredata.CertificateStatusProvisioning
				if err := second.Insert(ctx, tx, other); err != nil {
					return err
				}

				scope := coredata.NewNoScope()
				ids := []gid.GID{cert.ID, second.ID}

				var certificates coredata.Certificates
				if err := certificates.LoadByIDs(ctx, tx, scope, ids); err != nil {
					return err
				}

				assert.Len(t, certificates, 2)
				certificates = nil

				if _, err := tx.Exec(ctx, `UPDATE certificates SET tenant_id = $1 WHERE id = $2`, gid.NewTenantID(), cert.ID); err != nil {
					return err
				}

				const invalid = "invalid certificate tenant"

				loaded = coredata.Certificate{}
				assert.ErrorContains(t, loaded.LoadByID(ctx, tx, scope, cert.ID), invalid)
				assert.ErrorContains(t, loaded.LoadByIDForUpdate(ctx, tx, scope, cert.ID), invalid)
				assert.ErrorContains(t, loaded.LoadByIDForUpdateSkipLocked(ctx, tx, scope, cert.ID), invalid)
				assert.ErrorContains(t, loaded.LoadByHostname(ctx, tx, scope, cert.Hostname), invalid)
				assert.ErrorContains(t, loaded.LoadByHTTPChallengeToken(ctx, tx, scope, *cert.HTTPChallengeToken), invalid)
				assert.ErrorContains(t, loaded.LoadNextForPollOrderForUpdateSkipLocked(ctx, tx, time.Minute), invalid)
				assert.ErrorContains(t, certificates.LoadByIDs(ctx, tx, scope, ids), invalid)
				assert.ErrorContains(t, certificates.ListWithPendingHTTPChallenges(ctx, tx, scope), invalid)
				assert.ErrorContains(t, certificates.ListStaleProvisioning(ctx, tx, scope, "rate-limited"), invalid)

				if _, err := tx.Exec(ctx, `UPDATE certificates SET status = $1 WHERE id = $2`, coredata.CertificateStatusPending, cert.ID); err != nil {
					return err
				}

				assert.ErrorContains(t, loaded.LoadNextForBeginChallengeForUpdateSkipLocked(ctx, tx), invalid)

				// Matching zero tenants must not establish ownership either.
				emptyID := gid.New(gid.NilTenant, coredata.CertificateEntityType)

				_, err := tx.Exec(
					ctx,
					`UPDATE certificates SET status = $1, ssl_expires_at = NOW(), id = $2, tenant_id = $3 WHERE id = $4`,
					coredata.CertificateStatusActive,
					emptyID,
					gid.NilTenant,
					cert.ID,
				)
				if err != nil {
					return err
				}

				assert.ErrorContains(t, loaded.LoadNextForRenewalForUpdateSkipLocked(ctx, tx, time.Hour), invalid)
				assert.ErrorContains(t, certificates.ListForRenewal(ctx, tx, scope, time.Hour), invalid)
				assert.Zero(t, loaded)
				assert.Nil(t, certificates)

				return nil
			},
		),
	)
}
