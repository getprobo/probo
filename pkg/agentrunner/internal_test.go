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
	"encoding/json"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/agent"
)

func TestSanitizeError(t *testing.T) {
	t.Parallel()

	t.Run(
		"short message unchanged",
		func(t *testing.T) {
			t.Parallel()

			err := errors.New("short")
			assert.Equal(t, "short", sanitizeError(err))
		},
	)

	t.Run(
		"boundary length unchanged",
		func(t *testing.T) {
			t.Parallel()

			msg := strings.Repeat("a", errorMessageMaxLen)
			assert.Equal(t, msg, sanitizeError(errors.New(msg)))
		},
	)

	t.Run(
		"long utf8 message is rune safe and suffixed",
		func(t *testing.T) {
			t.Parallel()

			// The limit falls inside the last rune.
			prefix := strings.Repeat("a", errorMessageMaxLen-1)
			sanitized := sanitizeError(errors.New(prefix + "é"))

			assert.Equal(t, prefix+"…", sanitized)
		},
	)
}

func TestNewWorker_HeartbeatIntervalFloor(t *testing.T) {
	t.Parallel()

	t.Run(
		"halves stale after when heartbeat is not smaller",
		func(t *testing.T) {
			t.Parallel()

			w := NewWorker[struct{}, struct{}](
				"test",
				nil,
				nil,
				log.NewLogger(),
				Config{HeartbeatInterval: 2 * time.Minute, StaleAfter: 2 * time.Minute},
			)
			assert.Equal(t, time.Minute, w.handler.heartbeatInterval)
		},
	)

	t.Run(
		"floors heartbeat at one millisecond",
		func(t *testing.T) {
			t.Parallel()

			w := NewWorker[struct{}, struct{}](
				"test",
				nil,
				nil,
				log.NewLogger(),
				Config{HeartbeatInterval: time.Nanosecond, StaleAfter: time.Nanosecond},
			)
			assert.Equal(t, time.Millisecond, w.handler.heartbeatInterval)
		},
	)
}

// beatStore counts heartbeats and gives one input; a call to any other
// method panics.
type beatStore struct {
	Store[struct{}, struct{}]

	beats atomic.Int64
}

func (s *beatStore) Heartbeat(context.Context, Lease) (bool, error) {
	s.beats.Add(1)

	return false, nil
}

func (s *beatStore) LoadInputs(context.Context, *Execution[struct{}], int) ([]*Input[struct{}], error) {
	return []*Input[struct{}]{{ID: "input", MaxAttempts: 1}}, nil
}

type panicPreparer struct{}

func (panicPreparer) Prepare(
	context.Context,
	*Execution[struct{}],
	*Input[struct{}],
) (context.Context, agent.AgentRegistry, []agent.RunOption, error) {
	panic("prepare failed")
}

func TestProcess_PanicEndsHeartbeat(t *testing.T) {
	t.Parallel()

	store := &beatStore{}
	h := &handler[struct{}, struct{}]{
		store:             store,
		preparer:          panicPreparer{},
		logger:            log.NewLogger(),
		heartbeatInterval: time.Millisecond,
		staleAfter:        time.Minute,
		shutdownCh:        make(chan struct{}),
	}

	assert.Panics(
		t,
		func() {
			_ = h.Process(context.Background(), &Execution[struct{}]{MaxAttempts: 1})
		},
	)

	beats := store.beats.Load()

	time.Sleep(20 * time.Millisecond)
	assert.Equal(t, beats, store.beats.Load(), "a beat after the turn would keep its lease forever")
}

// stopStore reports a stop at each heartbeat and counts commits.
type stopStore struct {
	beatStore

	commits atomic.Int64
}

func (*stopStore) Heartbeat(context.Context, Lease) (bool, error) {
	return true, nil
}

func (s *stopStore) Commit(context.Context, *Execution[struct{}], []*Input[struct{}], json.RawMessage) error {
	s.commits.Add(1)

	return nil
}

type waitingPreparer struct{}

func (waitingPreparer) Prepare(
	ctx context.Context,
	_ *Execution[struct{}],
	_ *Input[struct{}],
) (context.Context, agent.AgentRegistry, []agent.RunOption, error) {
	<-ctx.Done()

	return nil, nil, nil, ctx.Err()
}

func TestProcess_StopDuringPrepareCommits(t *testing.T) {
	t.Parallel()

	store := &stopStore{}
	h := &handler[struct{}, struct{}]{
		store:             store,
		preparer:          waitingPreparer{},
		logger:            log.NewLogger(),
		heartbeatInterval: time.Millisecond,
		staleAfter:        time.Minute,
		shutdownCh:        make(chan struct{}),
	}

	execution := &Execution[struct{}]{
		MaxAttempts: 1,
		Checkpoint:  json.RawMessage(`{"Messages":[]}`),
	}

	assert.NoError(t, h.Process(context.Background(), execution))
	assert.Equal(t, int64(1), store.commits.Load(), "a stop that cancels Prepare ends the turn, not an attempt")
}
