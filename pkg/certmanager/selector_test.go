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

package certmanager_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/internal/test"
	"go.probo.inc/probo/pkg/certmanager"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/crypto/cipher"
	"go.probo.inc/probo/pkg/gid"
)

type selectorFixture struct {
	client      *pg.Client
	scope       *coredata.Scope
	certificate *coredata.Certificate
	domain      *coredata.CustomDomain
	key         cipher.EncryptionKey
}

func setSelectorCertificate(t *testing.T, f *selectorFixture, expiresAt time.Time, serial int64) {
	t.Helper()

	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)

	template := &x509.Certificate{
		SerialNumber: big.NewInt(serial),
		DNSNames:     []string{f.domain.Domain},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     expiresAt,
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, publicKey, privateKey)
	require.NoError(t, err)
	keyDER, err := x509.MarshalPKCS8PrivateKey(privateKey)
	require.NoError(t, err)

	f.certificate.SSLCertificatePEM = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	f.certificate.SSLExpiresAt = new(expiresAt)
	f.certificate.Status = coredata.CertificateStatusActive
	require.NoError(
		t,
		f.certificate.EncryptPrivateKey(
			t.Context(),
			f.scope,
			pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}),
			f.key,
		),
	)
	require.NoError(t, f.certificate.ParseCertificate(t.Context(), f.scope, f.key))
}

func newSelectorFixture(t *testing.T, expiresAt time.Time) *selectorFixture {
	t.Helper()

	client := test.PGClient(t)
	tenantID := gid.NewTenantID()
	organizationID := gid.New(tenantID, coredata.OrganizationEntityType)
	domain := coredata.NewCustomDomain(tenantID, organizationID, "cert-"+organizationID.String()+".example.com", false)
	certificate := coredata.NewCertificate(tenantID, domain.Domain)
	domain.CertificateID = new(certificate.ID)
	f := &selectorFixture{
		client:      client,
		scope:       coredata.NewScope(tenantID, gid.Nil),
		certificate: certificate,
		domain:      domain,
	}
	setSelectorCertificate(t, f, expiresAt, 1)

	t.Cleanup(
		func() {
			assert.NoError(
				t,
				client.WithTx(
					context.Background(),
					func(ctx context.Context, tx pg.Tx) error {
						if err := domain.Delete(ctx, tx, coredata.NewNoScope()); err != nil {
							return err
						}

						if _, err := tx.Exec(ctx, "DELETE FROM organizations WHERE id = $1", organizationID); err != nil {
							return err
						}

						_, err := tx.Exec(ctx, "DELETE FROM certificates WHERE id = $1", certificate.ID)

						return err
					},
				),
			)
		},
	)
	require.NoError(
		t,
		client.WithTx(
			t.Context(),
			func(ctx context.Context, tx pg.Tx) error {
				now := time.Now()
				if _, err := tx.Exec(
					ctx,
					`INSERT INTO organizations (id, tenant_id, name, created_at, updated_at, asset_inventory_enabled)
					VALUES ($1, $2, $3, $4, $4, false)`,
					organizationID,
					tenantID,
					"selector test",
					now,
				); err != nil {
					return err
				}

				if err := certificate.Insert(ctx, tx, f.scope); err != nil {
					return err
				}

				return domain.Insert(ctx, tx, f.scope)
			},
		),
	)

	return f
}

func assertCertificateUnavailable(t *testing.T, f *selectorFixture) {
	t.Helper()

	selector := certmanager.NewSelector(f.client, f.key)
	hello := &tls.ClientHelloInfo{ServerName: f.domain.Domain}
	cert, err := selector.GetCertificate(hello)
	assert.ErrorIs(t, err, certmanager.ErrCertificateUnavailable)
	assert.Nil(t, cert)

	handshakeCert, err := selector.GetHandshakeCertificate(hello)
	assert.NoError(t, err)
	assert.Nil(t, handshakeCert)
}

func TestSelectorGetCertificate_Renewal(t *testing.T) {
	t.Parallel()

	for _, status := range []coredata.CertificateStatus{
		coredata.CertificateStatusActive,
		coredata.CertificateStatusRenewing,
		coredata.CertificateStatusProvisioning,
	} {
		t.Run(
			strings.ToLower(string(status)),
			func(t *testing.T) {
				t.Parallel()

				f := newSelectorFixture(t, time.Now().Add(certmanager.RenewalWindow-24*time.Hour))
				hello := &tls.ClientHelloInfo{ServerName: f.domain.Domain}
				selectors := []*certmanager.Selector{
					certmanager.NewSelector(f.client, f.key),
					certmanager.NewSelector(f.client, f.key),
				}
				first, err := selectors[0].GetCertificate(hello)
				require.NoError(t, err)

				f.certificate.Status = status
				require.NoError(
					t,
					f.client.WithTx(
						t.Context(),
						func(ctx context.Context, tx pg.Tx) error {
							return f.certificate.Update(ctx, tx, f.scope)
						},
					),
				)

				for _, selector := range selectors {
					cert, err := selector.GetCertificate(hello)
					require.NoError(t, err)
					assert.Equal(t, first.Certificate, cert.Certificate, "serve the valid cache during renewal")
				}

				setSelectorCertificate(t, f, time.Now().Add(90*24*time.Hour), 2)
				require.NoError(
					t,
					f.client.WithTx(
						t.Context(),
						func(ctx context.Context, tx pg.Tx) error {
							return f.certificate.Update(ctx, tx, f.scope)
						},
					),
				)

				for _, selector := range selectors {
					cert, err := selector.GetCertificate(hello)
					require.NoError(t, err)
					assert.Equal(t, f.certificate.SSLCertificate.Certificate, cert.Certificate, "serve the renewed certificate")
				}
			},
		)
	}
}

func TestSelectorGetCertificate_ReusesCertificateOutsideRenewalWindow(t *testing.T) {
	t.Parallel()

	f := newSelectorFixture(t, time.Now().Add(certmanager.RenewalWindow+24*time.Hour))
	selector := certmanager.NewSelector(f.client, f.key)
	hello := &tls.ClientHelloInfo{ServerName: f.domain.Domain}
	first, err := selector.GetCertificate(hello)
	require.NoError(t, err)
	second, err := selector.GetCertificate(hello)
	require.NoError(t, err)
	assert.Same(t, first, second)
}

func TestSelectorGetCertificate_RejectsInconsistentOwners(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name string
		sql  string
	}{
		{"certificate owner", `UPDATE certificates SET tenant_id = $1 WHERE hostname = $2`},
		{"domain owner", `UPDATE custom_domains SET tenant_id = $1 WHERE domain = $2`},
		{"organization owner", `UPDATE organizations SET tenant_id = $1 WHERE id = (SELECT organization_id FROM custom_domains WHERE domain = $2)`},
	} {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				f := newSelectorFixture(t, time.Now().Add(90*24*time.Hour))
				hello := &tls.ClientHelloInfo{ServerName: f.domain.Domain}
				warm := certmanager.NewSelector(f.client, f.key)
				_, err := warm.GetCertificate(hello)
				require.NoError(t, err)

				require.NoError(
					t,
					f.client.WithTx(
						t.Context(),
						func(ctx context.Context, tx pg.Tx) error {
							_, err := tx.Exec(ctx, tt.sql, gid.NewTenantID(), f.domain.Domain)
							return err
						},
					),
				)

				for _, selector := range []*certmanager.Selector{warm, certmanager.NewSelector(f.client, f.key)} {
					cert, err := selector.GetCertificate(hello)
					assert.Error(t, err)
					assert.Nil(t, cert)
				}
			},
		)
	}
}

func TestSelectorGetCertificate_RejectsMismatchedCertificateReference(t *testing.T) {
	t.Parallel()

	f := newSelectorFixture(t, time.Now().Add(90*24*time.Hour))
	other := newSelectorFixture(t, time.Now().Add(90*24*time.Hour))
	hello := &tls.ClientHelloInfo{ServerName: f.domain.Domain}
	selector := certmanager.NewSelector(f.client, f.key)
	_, err := selector.GetCertificate(hello)
	require.NoError(t, err)

	f.domain.CertificateID = &other.certificate.ID
	require.NoError(
		t,
		f.client.WithTx(
			t.Context(),
			func(ctx context.Context, tx pg.Tx) error {
				return f.domain.Update(ctx, tx, f.scope)
			},
		),
	)

	cert, err := selector.GetCertificate(hello)
	assert.Error(t, err)
	assert.Nil(t, cert)
}

func TestSelectorGetCertificate_DomainNoLongerRoutable(t *testing.T) {
	t.Parallel()

	for _, offset := range []time.Duration{
		certmanager.RenewalWindow - 24*time.Hour,
		certmanager.RenewalWindow + 24*time.Hour,
	} {
		for _, deleted := range []bool{false, true} {
			t.Run(
				fmt.Sprintf("%s/deleted=%t", offset, deleted),
				func(t *testing.T) {
					t.Parallel()

					f := newSelectorFixture(t, time.Now().Add(offset))
					selector := certmanager.NewSelector(f.client, f.key)
					hello := &tls.ClientHelloInfo{ServerName: f.domain.Domain}
					_, err := selector.GetCertificate(hello)
					require.NoError(t, err)
					require.NoError(
						t,
						f.client.WithTx(
							t.Context(),
							func(ctx context.Context, tx pg.Tx) error {
								if deleted {
									return f.domain.Delete(ctx, tx, f.scope)
								}

								f.domain.CertificateID = nil

								return f.domain.Update(ctx, tx, f.scope)
							},
						),
					)

					cert, err := selector.GetCertificate(hello)
					assert.ErrorIs(t, err, coredata.ErrResourceNotFound)
					assert.Nil(t, cert)

					handshakeCert, err := selector.GetHandshakeCertificate(hello)
					assert.NoError(t, err)
					assert.Nil(t, handshakeCert)
				},
			)
		}
	}
}

func TestSelectorGetCertificate_NeverUsesPlaintextDatabaseCache(t *testing.T) {
	t.Parallel()

	f := newSelectorFixture(t, time.Now().Add(90*24*time.Hour))
	selector := certmanager.NewSelector(f.client, f.key)
	hello := &tls.ClientHelloInfo{ServerName: f.domain.Domain}
	_, err := selector.GetCertificate(hello)
	require.NoError(t, err)

	var cached bool

	require.NoError(
		t,
		f.client.WithConn(
			t.Context(),
			func(ctx context.Context, conn pg.Querier) error {
				return conn.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM cached_certificates WHERE domain = $1)", f.domain.Domain).Scan(&cached)
			},
		),
	)
	assert.False(t, cached, "a successful handshake must not persist the decrypted private key")

	// An old replica could still write its cache during a rolling upgrade.
	key, err := f.certificate.DecryptPrivateKey(t.Context(), f.scope, f.key)
	require.NoError(t, err)
	require.NoError(
		t,
		f.client.WithTx(
			t.Context(),
			func(ctx context.Context, tx pg.Tx) error {
				_, err := tx.Exec(
					ctx,
					`INSERT INTO cached_certificates (domain, certificate_id, certificate_pem, private_key_pem, expires_at, cached_at)
					VALUES ($1, $2, $3, $4, $5, NOW()) ON CONFLICT DO NOTHING`,
					f.domain.Domain,
					f.certificate.ID,
					string(f.certificate.SSLCertificatePEM),
					string(key),
					*f.certificate.SSLExpiresAt,
				)

				return err
			},
		),
	)

	cert, err := certmanager.NewSelector(f.client, cipher.EncryptionKey{1}).GetCertificate(hello)
	assert.ErrorContains(t, err, "cannot decrypt")
	assert.Nil(t, cert)
}

func TestSelectorGetCertificate_NoSNI(t *testing.T) {
	t.Parallel()

	selector := certmanager.NewSelector(nil, cipher.EncryptionKey{})
	cert, err := selector.GetCertificate(&tls.ClientHelloInfo{})
	assert.IsType(t, &certmanager.NoSNIError{}, err)
	assert.Nil(t, cert)

	handshakeCert, err := selector.GetHandshakeCertificate(&tls.ClientHelloInfo{})
	assert.NoError(t, err)
	assert.Nil(t, handshakeCert)
}

func TestSelectorGetCertificate_RebuildsUnexpiredCertificateWhenNotActive(t *testing.T) {
	t.Parallel()

	for _, status := range []coredata.CertificateStatus{
		coredata.CertificateStatusPending,
		coredata.CertificateStatusProvisioning,
		coredata.CertificateStatusRenewing,
		coredata.CertificateStatusFailed,
	} {
		t.Run(
			strings.ToLower(string(status)),
			func(t *testing.T) {
				t.Parallel()

				f := newSelectorFixture(t, time.Now().Add(90*24*time.Hour))
				f.certificate.Status = status
				require.NoError(
					t,
					f.client.WithTx(
						t.Context(),
						func(ctx context.Context, tx pg.Tx) error {
							return f.certificate.Update(ctx, tx, f.scope)
						},
					),
				)

				selector := certmanager.NewSelector(f.client, f.key)
				hello := &tls.ClientHelloInfo{ServerName: f.domain.Domain}
				cert, err := selector.GetCertificate(hello)
				require.NoError(t, err)
				assert.Equal(t, f.certificate.SSLCertificate.Certificate, cert.Certificate)
			},
		)
	}
}

func TestSelectorGetCertificate_UnavailableWithoutServableMaterial(t *testing.T) {
	t.Parallel()

	t.Run(
		"pending without material",
		func(t *testing.T) {
			t.Parallel()

			f := newSelectorFixture(t, time.Now().Add(90*24*time.Hour))
			f.certificate.Status = coredata.CertificateStatusPending
			f.certificate.SSLCertificatePEM = nil
			f.certificate.EncryptedSSLPrivateKey = nil
			f.certificate.SSLExpiresAt = nil
			require.NoError(
				t,
				f.client.WithTx(
					t.Context(),
					func(ctx context.Context, tx pg.Tx) error {
						return f.certificate.Update(ctx, tx, f.scope)
					},
				),
			)

			assertCertificateUnavailable(t, f)
		},
	)

	t.Run(
		"expired",
		func(t *testing.T) {
			t.Parallel()

			f := newSelectorFixture(t, time.Now().Add(-time.Minute))
			assertCertificateUnavailable(t, f)
		},
	)
}
