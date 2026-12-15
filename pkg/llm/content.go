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

package llm

import (
	"context"
	"fmt"
	"strings"

	"go.gearno.de/kit/log"
	"go.opentelemetry.io/otel/codes"
	semconv "go.opentelemetry.io/otel/semconv/v1.40.0"
	"go.opentelemetry.io/otel/trace"
)

type withoutContentKey struct{}

// WithoutContentLogging returns a copy of ctx under which the logs and
// traces of this package and pkg/agent carry no message text, tool
// arguments or results, approval reasons or error text: only names, IDs,
// counts, durations and error types. Everything run under ctx keeps it,
// sub-agents included, and nothing under ctx turns it back on. Pass it to
// Run, Resume and Restore alike, or set it on the context every request
// derives from.
func WithoutContentLogging(ctx context.Context) context.Context {
	return context.WithValue(ctx, withoutContentKey{}, true)
}

// ContentLogging reports whether logs and traces under ctx may carry
// content, which they do unless ctx comes from WithoutContentLogging.
func ContentLogging(ctx context.Context) bool {
	return ctx.Value(withoutContentKey{}) == nil
}

// ErrorAttr returns err as a log attribute: its text, or the types in its
// chain when ctx is without content logging, since error text can quote a
// message or a tool's answer.
func ErrorAttr(ctx context.Context, err error) log.Attr {
	if ContentLogging(ctx) {
		return log.Error(err)
	}

	return log.String("error_type", errorType(err))
}

// SetSpanError marks span failed with err, rendered as ErrorAttr does.
func SetSpanError(ctx context.Context, span trace.Span, err error) {
	setSpanError(span, err, ContentLogging(ctx))
}

// RecordSpanError adds err to span as an exception event, leaving its
// status alone. The event names only err's types when ctx is without
// content logging.
func RecordSpanError(ctx context.Context, span trace.Span, err error) {
	if ContentLogging(ctx) {
		span.RecordError(err)

		return
	}

	span.AddEvent(semconv.ExceptionEventName, trace.WithAttributes(semconv.ExceptionType(errorType(err))))
}

func setSpanError(span trace.Span, err error, content bool) {
	if !content {
		span.SetStatus(codes.Error, errorType(err))

		return
	}

	span.RecordError(err)
	span.SetStatus(codes.Error, err.Error())
}

// errorType names the types in err's chain, such as
// "*llm.ErrRateLimit: *apierror.Error". Type names are code, never data.
func errorType(err error) string {
	types := errorTypes(err, nil)
	if len(types) == 0 {
		return fmt.Sprintf("%T", err)
	}

	return strings.Join(types, ": ")
}

// errorTypes appends the types in err's chain to types, leaving out the
// wrappers of fmt.Errorf and errors.Join, which name nothing.
func errorTypes(err error, types []string) []string {
	// A chain that unwraps back into itself must not take the process down.
	if err == nil || len(types) >= 32 {
		return types
	}

	switch t := fmt.Sprintf("%T", err); t {
	case "*fmt.wrapError", "*fmt.wrapErrors", "*errors.joinError":
	default:
		types = append(types, t)
	}

	switch e := err.(type) {
	case interface{ Unwrap() error }:
		types = errorTypes(e.Unwrap(), types)
	case interface{ Unwrap() []error }:
		for _, next := range e.Unwrap() {
			types = errorTypes(next, types)
		}
	}

	return types
}
