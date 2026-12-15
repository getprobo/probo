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
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"net"
	"net/http"
	"strconv"
	"time"
)

type (
	// RetryPolicy configures RetryProvider. A zero field takes its default.
	RetryPolicy struct {
		// MaxRetries bounds the retries of one ChatCompletion call. Zero
		// takes the default of 4; a negative value turns retries off.
		MaxRetries int
		// MaxStreamRetries bounds the retries of one stream, counting
		// failures to open it and failures before its first output. Zero
		// takes the default of 5; a negative value turns retries off.
		MaxStreamRetries int
		// InitialDelay is the wait before the first retry. It doubles on
		// each retry, with 10 percent jitter. A Retry-After from the
		// provider replaces it. Default 1s.
		InitialDelay time.Duration
		// MaxDelay caps every wait. When the provider asks to wait longer,
		// the call fails at once instead. Default 1m.
		MaxDelay time.Duration
		// OnRetry, when set, is called before each wait, so a caller can
		// show that the call is reconnecting.
		OnRetry func(ctx context.Context, retry Retry)
	}

	// Retry describes a retry about to happen.
	Retry struct {
		// Attempt is 1 for the first retry.
		Attempt    int
		MaxRetries int
		Delay      time.Duration
		// Err is the failure being retried.
		Err error
	}

	retryProvider struct {
		provider Provider
		policy   RetryPolicy
	}

	retryStream struct {
		ctx      context.Context
		provider *retryProvider
		req      *ChatCompletionRequest
		stream   ChatCompletionStream
		current  ChatCompletionStreamEvent
		started  bool
		retries  int
		err      error
	}
)

var (
	_ Provider             = (*retryProvider)(nil)
	_ ChatCompletionStream = (*retryStream)(nil)
)

// RetryProvider returns a Provider that retries p's rate limits,
// overloads, server errors and connection failures. A stream is retried
// only while it has yielded no output, so a caller never receives text
// or a tool call twice; events carrying only the model or usage may
// repeat. Other errors, such as an exceeded context window, return at
// once. Cancelling the context ends a wait.
//
// Turn off p's own SDK retries, or both layers retry.
func RetryProvider(p Provider, policy RetryPolicy) Provider {
	if policy.MaxRetries == 0 {
		policy.MaxRetries = 4
	}

	if policy.MaxStreamRetries == 0 {
		policy.MaxStreamRetries = 5
	}

	if policy.InitialDelay == 0 {
		policy.InitialDelay = time.Second
	}

	if policy.MaxDelay == 0 {
		policy.MaxDelay = time.Minute
	}

	return &retryProvider{provider: p, policy: policy}
}

func (r *retryProvider) ChatCompletion(ctx context.Context, req *ChatCompletionRequest) (*ChatCompletionResponse, error) {
	for attempt := 1; ; attempt++ {
		resp, err := r.provider.ChatCompletion(ctx, req)
		if err == nil {
			return resp, nil
		}

		if err := r.wait(ctx, attempt, r.policy.MaxRetries, err); err != nil {
			return nil, err
		}
	}
}

func (r *retryProvider) ChatCompletionStream(ctx context.Context, req *ChatCompletionRequest) (ChatCompletionStream, error) {
	s := &retryStream{ctx: ctx, provider: r, req: req}
	if err := s.open(); err != nil {
		return nil, err
	}

	return s, nil
}

// wait sleeps before retry attempt. It returns an error, wrapping err,
// when err must not be retried, the retries are used up, the provider
// asks for a wait longer than MaxDelay, or the context ends first.
func (r *retryProvider) wait(ctx context.Context, attempt, maxRetries int, err error) error {
	delay, ok := retryDelay(err)
	if !ok || ctx.Err() != nil || delay > r.policy.MaxDelay {
		return err
	}

	if attempt > maxRetries {
		return fmt.Errorf("cannot get an answer after %d attempts: %w", attempt, err)
	}

	if delay == 0 {
		delay = r.backoff(attempt)
	}

	if r.policy.OnRetry != nil {
		r.policy.OnRetry(ctx, Retry{Attempt: attempt, MaxRetries: maxRetries, Delay: delay, Err: err})
	}

	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return fmt.Errorf("cannot wait to retry: %w: %w", context.Cause(ctx), err)
	case <-timer.C:
		return nil
	}
}

// backoff doubles InitialDelay for each retry, up to MaxDelay, and adds
// 10 percent jitter.
func (r *retryProvider) backoff(attempt int) time.Duration {
	delay := r.policy.InitialDelay
	for range attempt - 1 {
		delay = min(2*delay, r.policy.MaxDelay)
	}

	delay += time.Duration((rand.Float64()*0.2 - 0.1) * float64(delay))

	return min(delay, r.policy.MaxDelay)
}

func (s *retryStream) open() error {
	for {
		stream, err := s.provider.provider.ChatCompletionStream(s.ctx, s.req)
		if err == nil {
			s.stream = stream

			return nil
		}

		s.retries++
		if err := s.provider.wait(s.ctx, s.retries, s.provider.policy.MaxStreamRetries, err); err != nil {
			return err
		}
	}
}

func (s *retryStream) Next() bool {
	for s.err == nil {
		if s.stream.Next() {
			s.current = s.stream.Event()
			s.started = s.started || isOutput(s.current)

			return true
		}

		err := s.stream.Err()
		if err == nil || s.started {
			return false
		}

		// No output reached the caller, so the stream can start over.
		// Close it first so its connection is not held during the wait.
		_ = s.stream.Close()
		s.stream = nil
		s.retries++

		s.err = s.provider.wait(s.ctx, s.retries, s.provider.policy.MaxStreamRetries, err)
		if s.err == nil {
			s.err = s.open()
		}
	}

	return false
}

func (s *retryStream) Event() ChatCompletionStreamEvent {
	return s.current
}

func (s *retryStream) Err() error {
	if s.err != nil {
		return s.err
	}

	return s.stream.Err()
}

func (s *retryStream) Close() error {
	if s.stream == nil {
		return nil
	}

	return s.stream.Close()
}

// isOutput reports whether event carries something a caller acts on and
// must not receive twice. The model or usage alone does not count.
func isOutput(event ChatCompletionStreamEvent) bool {
	d := event.Delta

	return d.Content != "" ||
		d.Thinking != "" ||
		d.ThinkingSignature != "" ||
		d.Opaque != nil ||
		len(d.ToolCalls) > 0 ||
		event.FinishReason != nil
}

// retryDelay reports whether err is worth retrying, and how long the
// provider asked to wait first; 0 leaves the wait to the backoff.
func retryDelay(err error) (time.Duration, bool) {
	if e, ok := errors.AsType[*ErrRateLimit](err); ok {
		return e.RetryAfter, true
	}

	if e, ok := errors.AsType[*ErrOverloaded](err); ok {
		return e.RetryAfter, true
	}

	if e, ok := errors.AsType[*ErrServer](err); ok {
		return e.RetryAfter, true
	}

	// The request got no answer: the connection failed, timed out or
	// dropped. Other transport errors, such as a bad certificate or URL,
	// would fail the same way again.
	_, isOpErr := errors.AsType[*net.OpError](err)
	netErr, isNetErr := errors.AsType[net.Error](err)

	return 0, isOpErr ||
		(isNetErr && netErr.Timeout()) ||
		errors.Is(err, io.EOF) ||
		errors.Is(err, io.ErrUnexpectedEOF)
}

// ParseRetryAfter returns how long resp asks the client to wait, from the
// retry-after-ms header, or from Retry-After in seconds or as an HTTP
// date. It returns 0 when resp is nil or asks for no wait.
func ParseRetryAfter(resp *http.Response) time.Duration {
	if resp == nil {
		return 0
	}

	if ms, err := strconv.ParseFloat(resp.Header.Get("retry-after-ms"), 64); err == nil && ms > 0 {
		return toDuration(ms, time.Millisecond)
	}

	value := resp.Header.Get("Retry-After")
	if secs, err := strconv.ParseFloat(value, 64); err == nil && secs > 0 {
		return toDuration(secs, time.Second)
	}

	if at, err := http.ParseTime(value); err == nil {
		return max(0, time.Until(at))
	}

	return 0
}

// toDuration converts a positive count of unit, saturating instead of
// overflowing on a huge or infinite value.
func toDuration(count float64, unit time.Duration) time.Duration {
	if count >= float64(math.MaxInt64)/float64(unit) {
		return math.MaxInt64
	}

	return time.Duration(count * float64(unit))
}
