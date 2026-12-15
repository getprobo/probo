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
	"io"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/automerge"
	collabpkg "go.probo.inc/probo/pkg/automerge/collaboration"
	"go.probo.inc/probo/pkg/collaboration"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

func seedActorDocument(t *testing.T, actor automerge.ActorID) *automerge.Document {
	t.Helper()

	document, err := automerge.New(actor)
	require.NoError(t, err)
	t.Cleanup(func() { _ = document.Close() })

	text, err := document.CreateText("body")
	require.NoError(t, err)
	require.NoError(t, text.Splice(0, 0, "kept"))

	_, err = document.Commit("seed", time.Unix(1786147200, 0).UTC())
	require.NoError(t, err)

	return document
}

func editAs(
	t *testing.T,
	source *automerge.Document,
	actor automerge.ActorID,
	suffix string,
) *automerge.Document {
	t.Helper()

	snapshot, err := source.Save()
	require.NoError(t, err)

	document, err := automerge.Load(snapshot, actor)
	require.NoError(t, err)
	t.Cleanup(func() { _ = document.Close() })

	text, err := document.Text("body")
	require.NoError(t, err)

	value, err := text.String()
	require.NoError(t, err)
	require.NoError(t, text.Splice(uint32(len(value)), 0, suffix))

	_, err = document.Commit("edit", time.Unix(1786147300, 0).UTC())
	require.NoError(t, err)

	return document
}

func fullSyncFrame(t *testing.T, document *automerge.Document, documentID gid.GID) []byte {
	t.Helper()

	empty, err := automerge.New(automerge.ActorID{0xEE})
	require.NoError(t, err)
	t.Cleanup(func() { _ = empty.Close() })

	sender, err := document.NewSyncState()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sender.Close() })

	receiver, err := empty.NewSyncState()
	require.NoError(t, err)
	t.Cleanup(func() { _ = receiver.Close() })

	request, ok, err := receiver.GenerateMessage()
	require.NoError(t, err)
	require.True(t, ok)
	require.NoError(t, sender.ReceiveMessage(request))

	message, ok, err := sender.GenerateMessage()
	require.NoError(t, err)
	require.True(t, ok)

	frame, err := collabpkg.EncodeMessage(
		collabpkg.Message{
			Type:       collabpkg.MessageSync,
			SenderID:   "client",
			TargetID:   "server",
			DocumentID: collabpkg.DeriveDocumentID(documentID.String()),
			Data:       message,
		},
	)
	require.NoError(t, err)

	return frame
}

func TestNewChangeActors(t *testing.T) {
	t.Parallel()

	documentID := gid.New(gid.NewTenantID(), coredata.DocumentEntityType)
	ownerActor := automerge.ActorID{1}
	editorActor := automerge.ActorID{2}

	t.Run(
		"skips changes the room already holds",
		func(t *testing.T) {
			t.Parallel()

			room := seedActorDocument(t, ownerActor)
			client := editAs(t, room, editorActor, "!")

			actors, err := newChangeActors(room, fullSyncFrame(t, client, documentID))
			require.NoError(t, err)

			assert.Equal(t, [][]byte{editorActor[:]}, actors)
		},
	)

	t.Run(
		"returns a reused actor on a new change",
		func(t *testing.T) {
			t.Parallel()

			room := seedActorDocument(t, ownerActor)
			forged := editAs(t, room, ownerActor, "!")

			actors, err := newChangeActors(room, fullSyncFrame(t, forged, documentID))
			require.NoError(t, err)

			assert.Equal(t, [][]byte{ownerActor[:]}, actors)
		},
	)

	t.Run(
		"returns nothing when every change is known",
		func(t *testing.T) {
			t.Parallel()

			room := seedActorDocument(t, ownerActor)

			actors, err := newChangeActors(room, fullSyncFrame(t, room, documentID))
			require.NoError(t, err)

			assert.Empty(t, actors)
		},
	)
}

// actorStore stands in for collaboration.Service.ClaimActors.
type actorStore struct {
	mu      sync.Mutex
	owned   map[string]string
	claimed [][]byte
	claims  int
	// onClaim runs inside every claim, while the room is not locked.
	onClaim func(claim int)
}

func (c *actorStore) claim(identity string) func(context.Context, [][]byte) error {
	return func(_ context.Context, actors [][]byte) error {
		c.mu.Lock()
		defer c.mu.Unlock()

		c.claims++

		if c.onClaim != nil {
			c.onClaim(c.claims)
		}

		for _, actor := range actors {
			if owner, ok := c.owned[string(actor)]; ok && owner != identity {
				return collaboration.ErrCollaborationActorNotOwned
			}
		}

		for _, actor := range actors {
			c.owned[string(actor)] = identity
			c.claimed = append(c.claimed, actor)
		}

		return nil
	}
}

func (c *actorStore) snapshot() ([][]byte, int) {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.claimed, c.claims
}

// editOverSocket returns the server's close status, or -1 when the socket
// stays open.
func editOverSocket(
	t *testing.T,
	server *httptest.Server,
	documentID gid.GID,
	actor automerge.ActorID,
	edits int,
) websocket.StatusCode {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	document, err := automerge.New(actor)
	require.NoError(t, err)
	t.Cleanup(func() { _ = document.Close() })

	syncState, err := document.NewSyncState()
	require.NoError(t, err)
	t.Cleanup(func() { _ = syncState.Close() })

	driver, err := collabpkg.NewClientConn(
		collabpkg.ClientConfig{
			ClientPeerID: "editor",
			DocumentID:   collabpkg.DeriveDocumentID(documentID.String()),
			StartsEmpty:  true,
		},
		syncState,
	)
	require.NoError(t, err)

	conn, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http"), nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.CloseNow() })
	conn.SetReadLimit(1 << 20)

	type read struct {
		data []byte
		err  error
	}

	reads := make(chan read, 8)

	go func() {
		for {
			_, data, readErr := conn.Read(ctx)

			select {
			case reads <- read{data: data, err: readErr}:
			case <-ctx.Done():
				return
			}

			if readErr != nil {
				return
			}
		}
	}()

	write := func(payload []byte) {
		t.Helper()

		require.NoError(t, conn.Write(ctx, websocket.MessageBinary, payload))
	}

	join, err := driver.Start()
	require.NoError(t, err)
	write(join)

	exchange := func(timeout time.Duration) (websocket.StatusCode, bool) {
		t.Helper()

		select {
		case next := <-reads:
			if next.err != nil {
				status := websocket.CloseStatus(next.err)
				require.NotEqual(t, websocket.StatusCode(-1), status, "socket failed: %v", next.err)

				return status, false
			}

			inbound, err := driver.Receive(next.data)
			require.NoError(t, err)

			for _, outgoing := range inbound.Outgoing {
				write(outgoing)
			}

			return -1, true
		case <-time.After(timeout):
			return -1, false
		}
	}

	deadline := time.Now().Add(10 * time.Second)

	for {
		if text, err := document.Text("body"); err == nil {
			if value, err := text.String(); err == nil && value == "kept" {
				break
			}
		}

		require.True(t, time.Now().Before(deadline), "editor did not receive the document")

		_, ok := exchange(2 * time.Second)
		require.True(t, ok)
	}

	for {
		if _, ok := exchange(300 * time.Millisecond); !ok {
			break
		}
	}

	for i := range edits {
		text, err := document.Text("body")
		require.NoError(t, err)
		require.NoError(t, text.Splice(uint32(4+i), 0, "!"))

		_, err = document.Commit("edit", time.Unix(1786147300+int64(i), 0).UTC())
		require.NoError(t, err)

		outgoing, err := driver.SyncChanged()
		require.NoError(t, err)
		require.NotEmpty(t, outgoing)

		for _, frame := range outgoing {
			write(frame)
		}

		for {
			status, ok := exchange(500 * time.Millisecond)
			if ok {
				continue
			}

			if status != -1 {
				return status
			}

			break
		}
	}

	return -1
}

func TestServeRepoCollaboration_ActorAttribution(t *testing.T) {
	t.Parallel()

	ownerActor := automerge.ActorID{210}
	editorActor := automerge.ActorID{211}

	newServer := func(t *testing.T, store *actorStore) (*httptest.Server, *automerge.Document, gid.GID) {
		t.Helper()

		tenantID := gid.NewTenantID()
		documentID := gid.New(tenantID, coredata.DocumentEntityType)
		room := seedActorDocument(t, ownerActor)

		documents := &fakeDocumentCollaborationDocuments{
			opened:      &collaboration.DocumentCollaboration{Document: room, Revision: 1},
			persistedCh: make(chan struct{}, 32),
		}

		scope := coredata.NewScope(tenantID, gid.Nil)
		hub := NewHub(documents, nil)

		// The hub closes the document once its last peer leaves. Holding a
		// lease keeps the room open so the test can still read the document
		// after the socket under test has been closed.
		lease, err := hub.Acquire(context.Background(), scope, documentID, "test-observer")
		require.NoError(t, err)
		t.Cleanup(lease.Close)

		server := newRepoTestServerWithConfig(
			t,
			hub,
			scope,
			documentID,
			RepoConfig{
				Logger:      log.NewLogger(log.WithOutput(io.Discard)),
				Shutdown:    context.Background(),
				CanUpdate:   true,
				CanComment:  true,
				ClaimActors: store.claim("editor"),
			},
		)

		return server, room, documentID
	}

	newStore := func() *actorStore {
		return &actorStore{
			owned: map[string]string{string(ownerActor[:]): "owner"},
		}
	}

	roomBody := func(t *testing.T, room *automerge.Document) string {
		t.Helper()

		text, err := room.Text("body")
		require.NoError(t, err)

		value, err := text.String()
		require.NoError(t, err)

		return value
	}

	t.Run(
		"rejects a change under another identity's actor",
		func(t *testing.T) {
			t.Parallel()

			store := newStore()
			server, room, documentID := newServer(t, store)

			status := editOverSocket(t, server, documentID, ownerActor, 1)

			claimed, _ := store.snapshot()

			assert.Equal(t, websocket.StatusPolicyViolation, status)
			assert.Equal(t, "kept", roomBody(t, room))
			assert.Empty(t, claimed)
		},
	)

	t.Run(
		"claims the actor once per connection",
		func(t *testing.T) {
			t.Parallel()

			store := newStore()
			server, room, documentID := newServer(t, store)

			status := editOverSocket(t, server, documentID, editorActor, 3)

			claimed, claims := store.snapshot()

			assert.Equal(t, websocket.StatusCode(-1), status)
			assert.Equal(t, "kept!!!", roomBody(t, room))
			assert.Equal(t, 1, claims)
			assert.Equal(t, [][]byte{editorActor[:]}, claimed)
		},
	)

	t.Run(
		"claims the actor before the change is visible",
		func(t *testing.T) {
			t.Parallel()

			store := newStore()
			server, room, documentID := newServer(t, store)

			var bodyAtClaim string

			store.onClaim = func(int) {
				bodyAtClaim = roomBody(t, room)
			}

			status := editOverSocket(t, server, documentID, editorActor, 1)

			assert.Equal(t, websocket.StatusCode(-1), status)
			assert.Equal(t, "kept", bodyAtClaim)
			assert.Equal(t, "kept!", roomBody(t, room))
		},
	)

	t.Run(
		"accepts a relay that lands during the claim",
		func(t *testing.T) {
			t.Parallel()

			store := newStore()
			server, room, documentID := newServer(t, store)

			// The owner's connection applies the change the relayer is about
			// to send, between the relayer's claim and its apply.
			landed := editAs(t, room, ownerActor, "!")
			store.onClaim = func(claim int) {
				if claim == 1 {
					_, err := room.Merge(landed)
					require.NoError(t, err)
				}
			}

			status := editOverSocket(t, server, documentID, ownerActor, 1)

			claimed, claims := store.snapshot()

			assert.Equal(t, websocket.StatusCode(-1), status)
			assert.Equal(t, "kept!", roomBody(t, room))
			assert.Equal(t, 1, claims)
			assert.Empty(t, claimed)
		},
	)
}
