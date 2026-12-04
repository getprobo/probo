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

package agent_test

import (
	"context"
	"strings"
	"sync"
	"testing"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

var (
	spansOnce sync.Once
	spans     *tracetest.SpanRecorder
	spansTP   *sdktrace.TracerProvider
)

// traced returns a ctx inside a trace of the test's own, and a function
// that ends it and returns the run spans recorded in it. Runs trace to the
// global provider, which every test shares, so spans are told apart by
// trace.
func traced(t *testing.T) (context.Context, func() []sdktrace.ReadOnlySpan) {
	t.Helper()

	spansOnce.Do(func() {
		spans = tracetest.NewSpanRecorder()
		spansTP = sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spans))
		otel.SetTracerProvider(spansTP)
	})

	ctx, root := spansTP.Tracer("test").Start(context.Background(), t.Name())

	return ctx, func() []sdktrace.ReadOnlySpan {
		root.End()

		var runs []sdktrace.ReadOnlySpan

		for _, s := range spans.Ended() {
			if s.SpanContext().TraceID() == root.SpanContext().TraceID() && strings.HasPrefix(s.Name(), "agent.run ") {
				runs = append(runs, s)
			}
		}

		return runs
	}
}
