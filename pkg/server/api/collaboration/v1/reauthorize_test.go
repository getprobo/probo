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

package collaboration_v1

import (
	"context"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/automerge"
	"go.probo.inc/probo/pkg/collaboration"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

type reauthorizeResult struct {
	canUpdate  bool
	canComment bool
	err        error
}

// scriptedReauthorize returns its results in order, then repeats the last.
type scriptedReauthorize struct {
	mu      sync.Mutex
	results []reauthorizeResult
	calls   int
}

func (s *scriptedReauthorize) reauthorize(context.Context) (bool, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	result := s.results[min(s.calls, len(s.results)-1)]
	s.calls++

	return result.canUpdate, result.canComment, result.err
}

func (s *scriptedReauthorize) callCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.calls
}

// openReauthorizedSocket joins a room as a peer with the given access and
// returns a channel that receives the socket's close status once it closes.
func openReauthorizedSocket(
	t *testing.T,
	canUpdate bool,
	canComment bool,
	maxStaleness time.Duration,
	script *scriptedReauthorize,
) <-chan websocket.StatusCode {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)

	tenantID := gid.NewTenantID()
	documentID := gid.New(tenantID, coredata.DocumentEntityType)

	room, err := automerge.New(automerge.ActorID{220})
	require.NoError(t, err)
	t.Cleanup(func() { _ = room.Close() })

	documents := &fakeDocumentCollaborationDocuments{
		opened:      &collaboration.DocumentCollaboration{Document: room, Revision: 1},
		persistedCh: make(chan struct{}, 8),
	}

	server := newRepoTestServerWithConfig(
		t,
		NewHub(documents, nil),
		coredata.NewScope(tenantID, gid.Nil),
		documentID,
		RepoConfig{
			Logger:                  log.NewLogger(log.WithOutput(io.Discard)),
			Shutdown:                context.Background(),
			CanUpdate:               canUpdate,
			CanComment:              canComment,
			Reauthorize:             script.reauthorize,
			ReauthorizeInterval:     10 * time.Millisecond,
			ReauthorizeMaxStaleness: maxStaleness,
		},
	)

	conn, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http"), nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.CloseNow() })

	writeRepoJoin(t, ctx, conn, "peer")

	closed := make(chan websocket.StatusCode, 1)

	go func() {
		for {
			if _, _, err := conn.Read(ctx); err != nil {
				closed <- websocket.CloseStatus(err)

				return
			}
		}
	}()

	return closed
}

func requireClosedWith(t *testing.T, closed <-chan websocket.StatusCode, want websocket.StatusCode) {
	t.Helper()

	select {
	case status := <-closed:
		assert.Equal(t, want, status)
	case <-time.After(5 * time.Second):
		require.Fail(t, "socket stayed open")
	}
}

func requireOpenAfterChecks(
	t *testing.T,
	closed <-chan websocket.StatusCode,
	script *scriptedReauthorize,
	checks int,
) {
	t.Helper()

	require.Eventually(
		t,
		func() bool { return script.callCount() >= checks },
		5*time.Second,
		5*time.Millisecond,
	)

	select {
	case status := <-closed:
		require.Failf(t, "socket closed", "close status %d", status)
	default:
	}
}

func TestServeRepoCollaboration_Reauthorize(t *testing.T) {
	t.Parallel()

	transient := errors.New("connection refused")

	t.Run(
		"closes an editor whose access is revoked",
		func(t *testing.T) {
			t.Parallel()

			script := &scriptedReauthorize{
				results: []reauthorizeResult{{err: ErrAccessRevoked}},
			}
			closed := openReauthorizedSocket(t, true, true, time.Minute, script)

			requireClosedWith(t, closed, websocket.StatusPolicyViolation)
		},
	)

	t.Run(
		"closes an editor demoted to commenter",
		func(t *testing.T) {
			t.Parallel()

			script := &scriptedReauthorize{
				results: []reauthorizeResult{{canComment: true}},
			}
			closed := openReauthorizedSocket(t, true, true, time.Minute, script)

			requireClosedWith(t, closed, websocket.StatusPolicyViolation)
		},
	)

	t.Run(
		"closes a viewer whose read access is revoked",
		func(t *testing.T) {
			t.Parallel()

			script := &scriptedReauthorize{
				results: []reauthorizeResult{{err: ErrAccessRevoked}},
			}
			closed := openReauthorizedSocket(t, false, false, time.Minute, script)

			requireClosedWith(t, closed, websocket.StatusPolicyViolation)
		},
	)

	t.Run(
		"keeps a commenter whose access is unchanged",
		func(t *testing.T) {
			t.Parallel()

			script := &scriptedReauthorize{
				results: []reauthorizeResult{{canComment: true}},
			}
			closed := openReauthorizedSocket(t, false, true, time.Minute, script)

			requireOpenAfterChecks(t, closed, script, 3)
		},
	)

	t.Run(
		"keeps a viewer that gained access",
		func(t *testing.T) {
			t.Parallel()

			script := &scriptedReauthorize{
				results: []reauthorizeResult{{canUpdate: true, canComment: true}},
			}
			closed := openReauthorizedSocket(t, false, false, time.Minute, script)

			requireOpenAfterChecks(t, closed, script, 3)
		},
	)

	t.Run(
		"keeps a socket through a transient check failure",
		func(t *testing.T) {
			t.Parallel()

			script := &scriptedReauthorize{
				results: []reauthorizeResult{
					{err: transient},
					{canUpdate: true, canComment: true},
				},
			}
			closed := openReauthorizedSocket(t, true, true, time.Minute, script)

			requireOpenAfterChecks(t, closed, script, 3)
		},
	)

	t.Run(
		"closes a socket whose checks keep failing",
		func(t *testing.T) {
			t.Parallel()

			script := &scriptedReauthorize{
				results: []reauthorizeResult{{err: transient}},
			}
			closed := openReauthorizedSocket(t, true, true, 30*time.Millisecond, script)

			requireClosedWith(t, closed, websocket.StatusTryAgainLater)
		},
	)
}
