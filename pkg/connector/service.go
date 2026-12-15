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

package connector

import (
	"context"

	"github.com/prometheus/client_golang/prometheus"
	"go.gearno.de/kit/httpclient"
	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.gearno.de/kit/worker"
	"go.probo.inc/probo/pkg/connectorprotocol"
	"go.probo.inc/probo/pkg/connectorprotocol/provider"
	"go.probo.inc/probo/pkg/crypto/cipher"
	"go.probo.inc/probo/pkg/identityfederation"
)

type (
	Option func(*options)

	options struct {
		federation  *identityfederation.Issuer
		registerer  prometheus.Registerer
		httpOptions []httpclient.Option
		healthProbe HealthProbeFunc
	}
)

// WithRegisterer supplies the registry the name worker publishes
// worker_tasks_total and worker_task_duration_seconds to.
func WithRegisterer(registerer prometheus.Registerer) Option {
	return func(o *options) {
		if registerer != nil {
			o.registerer = registerer
		}
	}
}

// WithIdentityFederation supplies the issuer that mints the assertion a
// workload identity connector exchanges for cloud credentials.
func WithIdentityFederation(issuer *identityfederation.Issuer) Option {
	return func(o *options) {
		o.federation = issuer
	}
}

// WithHTTPOptions supplies options for the OAuth refresh dial inside Open.
// They are not applied to the connector API client. With none, that dial
// keeps SSRF protection.
func WithHTTPOptions(opts ...httpclient.Option) Option {
	return func(o *options) {
		o.httpOptions = opts
	}
}

// WithHealthProbe is the classifier run right after a connector's
// credentials are set. It is the same function the hourly worker uses.
func WithHealthProbe(probe HealthProbeFunc) Option {
	return func(o *options) {
		o.healthProbe = probe
	}
}

func NewService(
	pgClient *pg.Client,
	encryptionKey cipher.EncryptionKey,
	connectorRegistry *connectorprotocol.Registry,
	providerRegistry *provider.Registry,
	logger *log.Logger,
	opts ...Option,
) *Service {
	var o options
	for _, opt := range opts {
		opt(&o)
	}

	var workerOpts []worker.Option
	if o.registerer != nil {
		workerOpts = append(workerOpts, worker.WithRegisterer(o.registerer))
	}

	return &Service{
		pg:                pgClient,
		encryptionKey:     encryptionKey,
		providerRegistry:  providerRegistry,
		connectorRegistry: connectorRegistry,
		federation:        o.federation,
		logger:            logger,
		httpOptions:       o.httpOptions,
		healthProbe:       o.healthProbe,
		nameWorker: newAccountNameWorker(
			pgClient,
			encryptionKey,
			connectorRegistry,
			providerRegistry,
			o.federation,
			logger.Named("account-name"),
			workerOpts...,
		),
	}
}

func (s *Service) Run(ctx context.Context) error {
	return s.nameWorker.Run(ctx)
}
