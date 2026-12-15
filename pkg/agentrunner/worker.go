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

package agentrunner

import (
	"context"
	"time"

	"go.gearno.de/kit/log"
	"go.gearno.de/kit/worker"
)

type (
	// Config holds the runner's timings. A zero field takes its default.
	Config struct {
		HeartbeatInterval time.Duration // 30s, kept below StaleAfter
		StaleAfter        time.Duration // 2m
		RetryBase         time.Duration // 1s
		RetryMax          time.Duration // 5m, at least RetryBase
	}

	Worker[E, I any] struct {
		handler   *handler[E, I]
		kitWorker *worker.Worker[*Execution[E]]
	}
)

// NewWorker returns a worker that runs the executions of s. name labels its
// metrics, logs and traces; opts configure the kit worker.
func NewWorker[E, I any](
	name string,
	s Store[E, I],
	p Preparer[E, I],
	logger *log.Logger,
	cfg Config,
	opts ...worker.Option,
) *Worker[E, I] {
	if cfg.HeartbeatInterval <= 0 {
		cfg.HeartbeatInterval = 30 * time.Second
	}

	if cfg.StaleAfter <= 0 {
		cfg.StaleAfter = 2 * time.Minute
	}

	if cfg.RetryBase <= 0 {
		cfg.RetryBase = time.Second
	}

	if cfg.RetryMax <= 0 {
		cfg.RetryMax = 5 * time.Minute
	}

	if cfg.HeartbeatInterval >= cfg.StaleAfter {
		cfg.HeartbeatInterval = max(cfg.StaleAfter/2, time.Millisecond)
	}

	if cfg.RetryMax < cfg.RetryBase {
		cfg.RetryMax = cfg.RetryBase
	}

	h := &handler[E, I]{
		store:             s,
		preparer:          p,
		logger:            logger,
		heartbeatInterval: cfg.HeartbeatInterval,
		staleAfter:        cfg.StaleAfter,
		retryBase:         cfg.RetryBase,
		retryMax:          cfg.RetryMax,
		shutdownCh:        make(chan struct{}),
	}

	return &Worker[E, I]{
		handler:   h,
		kitWorker: worker.New(name, h, logger, opts...),
	}
}

// Run processes executions until ctx ends. Each run in progress then
// suspends at its next turn boundary and is released for another worker.
func (w *Worker[E, I]) Run(ctx context.Context) error {
	context.AfterFunc(ctx, w.handler.signalShutdown)

	return w.kitWorker.Run(ctx)
}
