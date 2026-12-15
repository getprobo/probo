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

package llm_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/log"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.probo.inc/probo/pkg/llm"
)

func TestErrorAttr(t *testing.T) {
	t.Parallel()

	err := fmt.Errorf(
		"cannot call LLM: %w",
		errors.Join(&llm.ErrRateLimit{Err: errors.New("Acme's secret")}, context.DeadlineExceeded),
	)

	assert.Equal(t, log.Error(err), llm.ErrorAttr(context.Background(), err))
	assert.Equal(
		t,
		log.String("error_type", "*llm.ErrRateLimit: *errors.errorString: context.deadlineExceededError"),
		llm.ErrorAttr(llm.WithoutContentLogging(context.Background()), err),
	)
}

// loopError unwraps into itself, which a careless walk follows forever.
type loopError struct{}

func (e *loopError) Error() string { return "loop" }

func (e *loopError) Unwrap() error { return e }

func TestErrorAttr_BoundsTheChain(t *testing.T) {
	t.Parallel()

	attr := llm.ErrorAttr(llm.WithoutContentLogging(context.Background()), &loopError{})

	assert.Equal(t, "error_type", attr.Key)
	assert.Equal(t, 32, strings.Count(attr.Value.String(), "*llm_test.loopError"))
}

func TestRecordSpanError(t *testing.T) {
	t.Parallel()

	err := fmt.Errorf("cannot save: %w", errors.New("Acme's secret"))

	for _, content := range []bool{true, false} {
		t.Run(fmt.Sprintf("content %t", content), func(t *testing.T) {
			t.Parallel()

			recorder := tracetest.NewSpanRecorder()
			ctx, span := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder)).Tracer("test").Start(context.Background(), "test")

			if !content {
				ctx = llm.WithoutContentLogging(ctx)
			}

			llm.RecordSpanError(ctx, span, err)
			span.End()

			ended := recorder.Ended()[0]
			assert.Equal(t, codes.Unset, ended.Status().Code, "the status is the caller's")
			require.Len(t, ended.Events(), 1)
			assert.Equal(t, "exception", ended.Events()[0].Name)

			if content {
				assert.Contains(t, fmt.Sprint(ended.Events()[0].Attributes), "Acme's secret")

				return
			}

			assert.Equal(t, []attribute.KeyValue{attribute.String("exception.type", "*errors.errorString")}, ended.Events()[0].Attributes)
		})
	}
}

func TestClient_WithoutContentLogging(t *testing.T) {
	t.Parallel()

	const secret = "Acme's secret"

	request := &llm.ChatCompletionRequest{
		Model:         "test-model",
		Messages:      []llm.Message{{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: secret}}}},
		StopSequences: []string{secret},
	}
	event := llm.ChatCompletionStreamEvent{Delta: llm.MessageDelta{Content: "partial"}}

	tests := []struct {
		name     string
		provider func() *mockProvider
		call     func(context.Context, *llm.Client)
	}{
		{
			name:     "blocking call",
			provider: func() *mockProvider { return &mockProvider{chatErr: &llm.ErrRateLimit{Err: errors.New(secret)}} },
			call: func(ctx context.Context, c *llm.Client) {
				_, _ = c.ChatCompletion(ctx, request)
			},
		},
		{
			name:     "stream that does not open",
			provider: func() *mockProvider { return &mockProvider{streamErr: &llm.ErrRateLimit{Err: errors.New(secret)}} },
			call: func(ctx context.Context, c *llm.Client) {
				_, _ = c.ChatCompletionStream(ctx, request)
			},
		},
		{
			name: "stream that fails",
			provider: func() *mockProvider {
				return &mockProvider{streamResp: &mockStream{
					events: []llm.ChatCompletionStreamEvent{event},
					err:    &llm.ErrRateLimit{Err: errors.New(secret)},
				}}
			},
			call: func(ctx context.Context, c *llm.Client) {
				stream, err := c.ChatCompletionStream(ctx, request)
				require.NoError(t, err)

				for stream.Next() {
				}
			},
		},
		{
			name: "stream that fails to close",
			provider: func() *mockProvider {
				return &mockProvider{streamResp: &mockStream{
					events:   []llm.ChatCompletionStreamEvent{event},
					closeErr: &llm.ErrRateLimit{Err: errors.New(secret)},
				}}
			},
			call: func(ctx context.Context, c *llm.Client) {
				stream, err := c.ChatCompletionStream(ctx, request)
				require.NoError(t, err)

				_ = stream.Close()
			},
		},
	}

	for _, tt := range tests {
		for _, content := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s, content %t", tt.name, content), func(t *testing.T) {
				t.Parallel()

				var logs bytes.Buffer

				recorder := tracetest.NewSpanRecorder()
				client := llm.NewClient(
					tt.provider(),
					"test",
					llm.WithLogger(log.NewLogger(log.WithOutput(&logs))),
					llm.WithTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))),
				)

				ctx := context.Background()
				if !content {
					ctx = llm.WithoutContentLogging(ctx)
				}

				tt.call(ctx, client)

				spans := recorder.Ended()
				require.Len(t, spans, 1)
				assert.Equal(t, codes.Error, spans[0].Status().Code)

				if content {
					assert.Contains(t, fmt.Sprint(spans[0].Attributes()), secret, "the stop sequence")
					assert.Contains(t, spans[0].Status().Description, secret)
					assert.Contains(t, logs.String()+fmt.Sprint(spans[0].Events()), secret)

					return
				}

				assert.Equal(t, "*llm.ErrRateLimit: *errors.errorString", spans[0].Status().Description)
				assert.Empty(t, spans[0].Events())
				assert.NotContains(t, fmt.Sprint(spans[0].Attributes()), secret)
				assert.NotContains(t, logs.String(), secret)
			})
		}
	}
}
