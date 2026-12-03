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
	"context"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/llm"
	"go.probo.inc/probo/pkg/llm/llmtest"
)

type (
	// streamsProvider opens the given streams in order, for streams a
	// script cannot express: ones that fail after their events. A nil
	// entry fails to open with openErr.
	streamsProvider struct {
		streams []llm.ChatCompletionStream
		openErr error
		opened  int
	}

	failingStream struct {
		events  []llm.ChatCompletionStreamEvent
		err     error
		current llm.ChatCompletionStreamEvent
		closed  bool
	}
)

func (p *streamsProvider) ChatCompletion(_ context.Context, _ *llm.ChatCompletionRequest) (*llm.ChatCompletionResponse, error) {
	return nil, errors.New("not scripted")
}

func (p *streamsProvider) ChatCompletionStream(_ context.Context, _ *llm.ChatCompletionRequest) (llm.ChatCompletionStream, error) {
	p.opened++
	if p.streams[p.opened-1] == nil {
		return nil, p.openErr
	}

	return p.streams[p.opened-1], nil
}

func (s *failingStream) Next() bool {
	if len(s.events) == 0 {
		return false
	}

	s.current = s.events[0]
	s.events = s.events[1:]

	return true
}

func (s *failingStream) Event() llm.ChatCompletionStreamEvent { return s.current }
func (s *failingStream) Err() error                           { return s.err }

func (s *failingStream) Close() error {
	s.closed = true

	return nil
}

func fastRetries(onRetry func(context.Context, llm.Retry)) llm.RetryPolicy {
	return llm.RetryPolicy{InitialDelay: time.Millisecond, OnRetry: onRetry}
}

func TestRetryProvider_ChatCompletion(t *testing.T) {
	t.Parallel()

	overloaded := &llm.ErrOverloaded{Err: errors.New("overloaded")}

	t.Run(
		"retries an overload, then returns the answer",
		func(t *testing.T) {
			t.Parallel()

			var retries []llm.Retry

			script := &llmtest.Provider{
				Errors:    []error{overloaded},
				Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("done")},
			}
			provider := llm.RetryProvider(
				script,
				fastRetries(func(_ context.Context, r llm.Retry) { retries = append(retries, r) }),
			)

			resp, err := provider.ChatCompletion(context.Background(), &llm.ChatCompletionRequest{})

			require.NoError(t, err)
			assert.Equal(t, "done", resp.Message.Text())
			assert.Equal(t, 2, script.Calls())
			require.Len(t, retries, 1)
			assert.Equal(t, 1, retries[0].Attempt)
			assert.Equal(t, 4, retries[0].MaxRetries)
			assert.Same(t, overloaded, retries[0].Err)
		},
	)

	t.Run(
		"returns the last error once retries are used up",
		func(t *testing.T) {
			t.Parallel()

			script := &llmtest.Provider{Errors: []error{overloaded, overloaded, overloaded}}
			policy := fastRetries(nil)
			policy.MaxRetries = 2

			_, err := llm.RetryProvider(script, policy).ChatCompletion(context.Background(), &llm.ChatCompletionRequest{})

			assert.ErrorIs(t, err, overloaded)
			assert.ErrorContains(t, err, "after 3 attempts")
			assert.Equal(t, 3, script.Calls())
		},
	)

	t.Run(
		"does not retry an exceeded context window",
		func(t *testing.T) {
			t.Parallel()

			tooLong := &llm.ErrContextLength{Err: errors.New("too long")}
			script := &llmtest.Provider{Errors: []error{tooLong}}

			_, err := llm.RetryProvider(script, fastRetries(nil)).ChatCompletion(context.Background(), &llm.ChatCompletionRequest{})

			assert.Same(t, tooLong, err)
			assert.Equal(t, 1, script.Calls())
		},
	)

	t.Run(
		"waits as long as the provider asks",
		func(t *testing.T) {
			t.Parallel()

			var delay time.Duration

			script := &llmtest.Provider{
				Errors:    []error{&llm.ErrRateLimit{RetryAfter: 7 * time.Millisecond, Err: errors.New("slow down")}},
				Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("done")},
			}
			provider := llm.RetryProvider(
				script,
				fastRetries(func(_ context.Context, r llm.Retry) { delay = r.Delay }),
			)

			_, err := provider.ChatCompletion(context.Background(), &llm.ChatCompletionRequest{})

			require.NoError(t, err)
			assert.Equal(t, 7*time.Millisecond, delay)
		},
	)

	t.Run(
		"stops waiting when the context ends",
		func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithCancel(context.Background())
			script := &llmtest.Provider{Errors: []error{overloaded}}
			provider := llm.RetryProvider(
				script,
				llm.RetryPolicy{
					InitialDelay: time.Hour,
					OnRetry:      func(context.Context, llm.Retry) { cancel() },
				},
			)

			_, err := provider.ChatCompletion(ctx, &llm.ChatCompletionRequest{})

			assert.ErrorIs(t, err, context.Canceled)
			assert.ErrorIs(t, err, overloaded)
			assert.Equal(t, 1, script.Calls())
		},
	)

	t.Run(
		"fails at once when the provider asks for a longer wait than MaxDelay",
		func(t *testing.T) {
			t.Parallel()

			slowDown := &llm.ErrRateLimit{RetryAfter: time.Hour, Err: errors.New("slow down")}
			script := &llmtest.Provider{Errors: []error{slowDown}}
			provider := llm.RetryProvider(
				script,
				fastRetries(func(context.Context, llm.Retry) { t.Error("no retry expected") }),
			)

			_, err := provider.ChatCompletion(context.Background(), &llm.ChatCompletionRequest{})

			assert.Same(t, slowDown, err)
			assert.Equal(t, 1, script.Calls())
		},
	)

	t.Run(
		"retries a failed connection, not a bad certificate",
		func(t *testing.T) {
			t.Parallel()

			tests := []struct {
				name  string
				err   error
				calls int
			}{
				{
					name:  "refused connection",
					err:   &url.Error{Op: "Post", URL: "https://api.test", Err: &net.OpError{Op: "dial", Err: errors.New("connection refused")}},
					calls: 2,
				},
				{
					name:  "timeout",
					err:   &url.Error{Op: "Post", URL: "https://api.test", Err: context.DeadlineExceeded},
					calls: 2,
				},
				{
					name:  "dropped response",
					err:   io.ErrUnexpectedEOF,
					calls: 2,
				},
				{
					name:  "bad certificate",
					err:   &url.Error{Op: "Post", URL: "https://api.test", Err: x509.UnknownAuthorityError{}},
					calls: 1,
				},
			}

			for _, tt := range tests {
				script := &llmtest.Provider{
					Errors:    []error{tt.err},
					Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("done")},
				}

				_, _ = llm.RetryProvider(script, fastRetries(nil)).ChatCompletion(context.Background(), &llm.ChatCompletionRequest{})

				assert.Equal(t, tt.calls, script.Calls(), tt.name)
			}
		},
	)
}

func TestRetryProvider_ChatCompletionStream(t *testing.T) {
	t.Parallel()

	overloaded := &llm.ErrOverloaded{Err: errors.New("overloaded")}
	event := llm.ChatCompletionStreamEvent{Delta: llm.MessageDelta{Content: "hi"}}

	t.Run(
		"retries a stream that fails to open",
		func(t *testing.T) {
			t.Parallel()

			script := &llmtest.Provider{
				Errors:  []error{overloaded},
				Streams: [][]llm.ChatCompletionStreamEvent{{event}},
			}

			stream, err := llm.RetryProvider(script, fastRetries(nil)).ChatCompletionStream(context.Background(), &llm.ChatCompletionRequest{})
			require.NoError(t, err)

			require.True(t, stream.Next())
			assert.Equal(t, event, stream.Event())
			assert.False(t, stream.Next())
			assert.NoError(t, stream.Err())
			assert.NoError(t, stream.Close())
			assert.Equal(t, 2, script.Calls())
		},
	)

	t.Run(
		"restarts a stream that fails before its first event",
		func(t *testing.T) {
			t.Parallel()

			failed := &failingStream{err: overloaded}
			script := &streamsProvider{
				streams: []llm.ChatCompletionStream{failed, &failingStream{events: []llm.ChatCompletionStreamEvent{event}}},
			}

			stream, err := llm.RetryProvider(script, fastRetries(nil)).ChatCompletionStream(context.Background(), &llm.ChatCompletionRequest{})
			require.NoError(t, err)

			require.True(t, stream.Next())
			assert.Equal(t, event, stream.Event())
			assert.False(t, stream.Next())
			assert.NoError(t, stream.Err())
			assert.True(t, failed.closed)
			assert.Equal(t, 2, script.opened)
		},
	)

	t.Run(
		"restarts a stream that fails after events without output",
		func(t *testing.T) {
			t.Parallel()

			start := llm.ChatCompletionStreamEvent{Model: "test-model"}
			failed := &failingStream{events: []llm.ChatCompletionStreamEvent{start}, err: overloaded}
			script := &streamsProvider{
				streams: []llm.ChatCompletionStream{
					failed,
					&failingStream{events: []llm.ChatCompletionStreamEvent{start, event}},
				},
			}
			provider := llm.RetryProvider(
				script,
				fastRetries(func(context.Context, llm.Retry) { assert.True(t, failed.closed, "closed before the wait") }),
			)

			stream, err := provider.ChatCompletionStream(context.Background(), &llm.ChatCompletionRequest{})
			require.NoError(t, err)

			var got []llm.ChatCompletionStreamEvent
			for stream.Next() {
				got = append(got, stream.Event())
			}

			assert.NoError(t, stream.Err())
			assert.Equal(t, []llm.ChatCompletionStreamEvent{start, start, event}, got)
			assert.Equal(t, 2, script.opened)
		},
	)

	t.Run(
		"shares one budget between failures to open and failures before output",
		func(t *testing.T) {
			t.Parallel()

			var attempts []int

			script := &streamsProvider{
				streams: []llm.ChatCompletionStream{
					&failingStream{err: overloaded},
					nil,
					&failingStream{events: []llm.ChatCompletionStreamEvent{event}},
				},
				openErr: overloaded,
			}
			policy := fastRetries(func(_ context.Context, r llm.Retry) { attempts = append(attempts, r.Attempt) })
			policy.MaxStreamRetries = 2

			stream, err := llm.RetryProvider(script, policy).ChatCompletionStream(context.Background(), &llm.ChatCompletionRequest{})
			require.NoError(t, err)

			require.True(t, stream.Next())
			assert.Equal(t, event, stream.Event())
			assert.False(t, stream.Next())
			assert.NoError(t, stream.Err())
			assert.Equal(t, []int{1, 2}, attempts)
			assert.Equal(t, 3, script.opened)
		},
	)

	t.Run(
		"fails when it cannot reopen the stream",
		func(t *testing.T) {
			t.Parallel()

			script := &streamsProvider{
				streams: []llm.ChatCompletionStream{&failingStream{err: overloaded}, nil},
				openErr: overloaded,
			}
			policy := fastRetries(nil)
			policy.MaxStreamRetries = 1

			stream, err := llm.RetryProvider(script, policy).ChatCompletionStream(context.Background(), &llm.ChatCompletionRequest{})
			require.NoError(t, err)

			assert.False(t, stream.Next())
			assert.ErrorIs(t, stream.Err(), overloaded)
			assert.ErrorContains(t, stream.Err(), "after 2 attempts")
			assert.NoError(t, stream.Close())
		},
	)

	t.Run(
		"stops waiting when the context ends",
		func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithCancel(context.Background())
			script := &streamsProvider{streams: []llm.ChatCompletionStream{&failingStream{err: overloaded}}}
			provider := llm.RetryProvider(
				script,
				llm.RetryPolicy{
					InitialDelay: time.Hour,
					OnRetry:      func(context.Context, llm.Retry) { cancel() },
				},
			)

			stream, err := provider.ChatCompletionStream(ctx, &llm.ChatCompletionRequest{})
			require.NoError(t, err)

			assert.False(t, stream.Next())
			assert.ErrorIs(t, stream.Err(), context.Canceled)
			assert.Equal(t, 1, script.opened)
		},
	)

	for name, output := range map[string]llm.ChatCompletionStreamEvent{
		"text":             event,
		"a provider block": {Delta: llm.MessageDelta{Opaque: &llm.OpaquePart{Provider: "anthropic", Raw: json.RawMessage(`{"type":"server_tool_use"}`)}}},
	} {
		t.Run(
			"does not restart a stream after "+name,
			func(t *testing.T) {
				t.Parallel()

				script := &streamsProvider{
					streams: []llm.ChatCompletionStream{&failingStream{events: []llm.ChatCompletionStreamEvent{output}, err: overloaded}},
				}

				stream, err := llm.RetryProvider(script, fastRetries(nil)).ChatCompletionStream(context.Background(), &llm.ChatCompletionRequest{})
				require.NoError(t, err)

				require.True(t, stream.Next())
				assert.False(t, stream.Next())
				assert.Same(t, overloaded, stream.Err())
				assert.Equal(t, 1, script.opened)
			},
		)
	}

	t.Run(
		"returns the last error once retries are used up",
		func(t *testing.T) {
			t.Parallel()

			script := &streamsProvider{
				streams: []llm.ChatCompletionStream{&failingStream{err: overloaded}, &failingStream{err: overloaded}},
			}
			policy := fastRetries(nil)
			policy.MaxStreamRetries = 1

			stream, err := llm.RetryProvider(script, policy).ChatCompletionStream(context.Background(), &llm.ChatCompletionRequest{})
			require.NoError(t, err)

			assert.False(t, stream.Next())
			assert.ErrorIs(t, stream.Err(), overloaded)
			assert.NoError(t, stream.Close())
			assert.Equal(t, 2, script.opened)
		},
	)
}

func TestParseRetryAfter(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		header http.Header
		want   time.Duration
	}{
		{name: "milliseconds", header: http.Header{"Retry-After-Ms": {"1500"}, "Retry-After": {"9"}}, want: 1500 * time.Millisecond},
		{name: "seconds", header: http.Header{"Retry-After": {"2"}}, want: 2 * time.Second},
		{name: "fractional seconds", header: http.Header{"Retry-After": {"0.5"}}, want: 500 * time.Millisecond},
		{name: "date in the past", header: http.Header{"Retry-After": {"Mon, 02 Jan 2006 15:04:05 GMT"}}, want: 0},
		{name: "unparsable", header: http.Header{"Retry-After": {"soon"}}, want: 0},
		{name: "too large to represent", header: http.Header{"Retry-After": {"1e30"}}, want: math.MaxInt64},
		{name: "infinite", header: http.Header{"Retry-After-Ms": {"Inf"}}, want: math.MaxInt64},
		{name: "absent", header: http.Header{}, want: 0},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				assert.Equal(t, tt.want, llm.ParseRetryAfter(&http.Response{Header: tt.header}))
			},
		)
	}

	t.Run(
		"date in the future",
		func(t *testing.T) {
			t.Parallel()

			at := time.Now().Add(time.Hour).UTC().Format(http.TimeFormat)
			got := llm.ParseRetryAfter(&http.Response{Header: http.Header{"Retry-After": {at}}})

			assert.InDelta(t, time.Hour, got, float64(2*time.Second))
		},
	)

	t.Run(
		"no response",
		func(t *testing.T) {
			t.Parallel()

			assert.Zero(t, llm.ParseRetryAfter(nil))
		},
	)
}
