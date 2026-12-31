// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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

package certmanager

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"sync"
	"time"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/crypto/cipher"
	"go.probo.inc/probo/pkg/gid"
)

type (
	Selector struct {
		pg            *pg.Client
		cache         sync.Map
		encryptionKey cipher.Backend
	}

	cachedCertificate struct {
		id   gid.GID
		cert *tls.Certificate
	}

	// NoSNIError is returned when a TLS client doesn't provide SNI (Server Name Indication)
	NoSNIError struct{}
)

// ErrCertificateUnavailable is returned when a hostname has no certificate
// that can be presented, such as while provisioning is pending or the
// certificate has expired.
var ErrCertificateUnavailable = errors.New("hostname does not have active SSL certificate")

func (e *NoSNIError) Error() string {
	return "no SNI provided"
}

func NewSelector(
	pg *pg.Client,
	encryptionKey cipher.Backend,
) *Selector {
	return &Selector{
		pg:            pg,
		encryptionKey: encryptionKey,
	}
}

func (s *Selector) GetCertificate(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
	domain := hello.ServerName

	// Empty domain, return error
	if domain == "" {
		return nil, &NoSNIError{}
	}

	ctx := hello.Context()
	if ctx == nil {
		ctx = context.Background()
	}

	var (
		certificate coredata.Certificate
		scope       *coredata.Scope
	)

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			id, err := coredata.RoutableCertificateID(ctx, conn, domain)
			if err != nil {
				return err
			}

			// A hostname may have been reassigned since the last handshake.
			if cached, ok := s.cache.Load(domain); ok {
				entry := cached.(cachedCertificate)
				if entry.id == id && beforeRenewalWindow(entry.cert) {
					certificate.SSLCertificate = entry.cert
					return nil
				}

				s.cache.Delete(domain)
			}

			scope = coredata.NewScopeFromObjectID(id)
			if err := certificate.LoadByHostname(ctx, conn, scope, domain); err != nil {
				return err
			}

			if certificate.ID != id {
				return coredata.ErrResourceNotFound
			}

			return nil
		},
	)
	if err != nil {
		s.cache.Delete(domain)
		return nil, fmt.Errorf("cannot load certificate from database for %q: %w", domain, err)
	}

	if certificate.SSLCertificate != nil {
		return certificate.SSLCertificate, nil
	}

	if !certificateServable(&certificate) {
		return nil, ErrCertificateUnavailable
	}

	// Release the database connection before KMS I/O. Parsed TLS keys live
	// only in this selector's memory, never in the legacy PostgreSQL cache.
	if err := certificate.ParseCertificate(ctx, scope, s.encryptionKey); err != nil {
		return nil, fmt.Errorf("cannot parse certificate: %w", err)
	}

	s.cache.Store(domain, cachedCertificate{id: certificate.ID, cert: certificate.SSLCertificate})

	return certificate.SSLCertificate, nil
}

// GetHandshakeCertificate is the tls.Config GetCertificate callback.
// A nil certificate and a nil error abort the handshake without a logged fault.
func (s *Selector) GetHandshakeCertificate(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
	cert, err := s.GetCertificate(hello)
	if err == nil {
		return cert, nil
	}

	if _, ok := errors.AsType[*NoSNIError](err); ok {
		return nil, nil
	}

	if errors.Is(err, coredata.ErrResourceNotFound) || errors.Is(err, ErrCertificateUnavailable) {
		return nil, nil
	}

	return nil, err
}

// beforeRenewalWindow reports whether cert expires after RenewalWindow.
func beforeRenewalWindow(cert *tls.Certificate) bool {
	return cert.Leaf != nil && time.Until(cert.Leaf.NotAfter) > RenewalWindow
}

func certificateServable(certificate *coredata.Certificate) bool {
	if certificate.SSLExpiresAt == nil || !time.Now().Before(*certificate.SSLExpiresAt) {
		return false
	}

	return len(certificate.SSLCertificatePEM) > 0 && len(certificate.EncryptedSSLPrivateKey) > 0
}
