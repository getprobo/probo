// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
//
// Permission to use, copy, modify, and/or distribute this software for any
// purpose with or without fee is hereby granted, provided that the above
// copyright notice and this permission notice appear in all copies.
//
// THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES WITH
// REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF MERCHANTABILITY
// AND FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR ANY SPECIAL, DIRECT,
// INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES WHATSOEVER RESULTING FROM
// LOSS OF USE, DATA OR PROFITS, WHETHER IN AN ACTION OF CONTRACT, NEGLIGENCE OR
// OTHER TORTIOUS ACTION, ARISING OUT OF OR IN CONNECTION WITH THE USE OR
// PERFORMANCE OF THIS SOFTWARE.

package certmanager

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.gearno.de/kit/worker"
	"go.probo.inc/probo/pkg/coredata"
)

// RenewalWindow is how long before expiry an active certificate is renewed.
// ACME does not define this window.
const RenewalWindow = 30 * 24 * time.Hour

type renewHandler struct {
	pg     *pg.Client
	logger *log.Logger
}

var _ worker.Handler[coredata.Certificate] = (*renewHandler)(nil)

func NewRenewWorker(
	pgClient *pg.Client,
	logger *log.Logger,
	opts ...worker.Option,
) *worker.Worker[coredata.Certificate] {
	h := &renewHandler{
		pg:     pgClient,
		logger: logger,
	}

	return worker.New(
		"certificate-renew-worker",
		h,
		logger,
		opts...,
	)
}

func (h *renewHandler) Claim(ctx context.Context) (coredata.Certificate, error) {
	var certificate coredata.Certificate

	if err := h.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := certificate.LoadNextForRenewalForUpdateSkipLocked(
				ctx,
				tx,
				RenewalWindow,
			); err != nil {
				return err
			}

			certificate.Status = coredata.CertificateStatusRenewing
			if err := certificate.Update(ctx, tx, coredata.NewScopeFromObjectID(certificate.ID)); err != nil {
				return fmt.Errorf("cannot update certificate status: %w", err)
			}

			h.logger.InfoCtx(
				ctx,
				"queued certificate for renewal",
				log.String("hostname", certificate.Hostname),
			)

			return nil
		},
	); err != nil {
		if errors.Is(err, coredata.ErrResourceNotFound) {
			return coredata.Certificate{}, worker.ErrNoTask
		}

		return coredata.Certificate{}, err
	}

	return certificate, nil
}

func (h *renewHandler) Process(ctx context.Context, certificate coredata.Certificate) error {
	return h.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			scope := coredata.NewScopeFromObjectID(certificate.ID)

			fullCertificate := &coredata.Certificate{}
			if err := fullCertificate.LoadByIDForUpdateSkipLocked(ctx, tx, scope, certificate.ID); err != nil {
				// Another provision/renewal cycle may already hold the row
				// (SKIP LOCKED) or the certificate may have been deleted.
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return nil
				}

				return fmt.Errorf("cannot load certificate for renewal: %w", err)
			}

			if fullCertificate.Status != coredata.CertificateStatusRenewing {
				return nil
			}

			fullCertificate.HTTPChallengeToken = nil
			fullCertificate.HTTPChallengeKeyAuth = nil
			fullCertificate.HTTPChallengeURL = nil
			fullCertificate.HTTPOrderURL = nil
			fullCertificate.ProvisioningError = nil

			if err := fullCertificate.Update(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot prepare certificate for renewal: %w", err)
			}

			h.logger.InfoCtx(
				ctx,
				"prepared certificate for renewal",
				log.String("hostname", fullCertificate.Hostname),
			)

			return nil
		},
	)
}
