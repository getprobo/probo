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

package agentexecution_test

import (
	"context"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/internal/test"
	"go.probo.inc/probo/pkg/agent"
	"go.probo.inc/probo/pkg/agentexecution"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/llm"
	"go.probo.inc/probo/pkg/llm/llmtest"
	"go.probo.inc/probo/pkg/mail"
)

const steerReason = "Not run: the person answered with a message."

// newSteerAgent returns an agent that asks to run the gated "danger"
// tool, then answers, and reports whether the tool ran.
func newSteerAgent(opts ...agent.Option) (*agent.Agent, *llmtest.Provider, *atomic.Bool) {
	var executed atomic.Bool

	dangerTool := agent.FunctionTool[struct{}](
		"danger",
		"Performs a dangerous action",
		func(_ context.Context, _ struct{}) (agent.ToolResult, error) {
			executed.Store(true)

			return agent.ToolResult{Content: "danger executed"}, nil
		},
	)

	provider := &llmtest.Provider{
		Responses: []*llm.ChatCompletionResponse{
			llmtest.ToolCallResponse(llm.ToolCall{
				ID:       "tc_danger",
				Function: llm.FunctionCall{Name: "danger", Arguments: `{}`},
			}),
			llmtest.StopResponse("took the other way"),
		},
	}

	ag := agent.New(
		"steer-agent",
		newTestClient(provider),
		append(
			[]agent.Option{
				agent.WithModel("test-model"),
				agent.WithTools(dangerTool),
				agent.WithApproval(agent.ApprovalConfig{ToolNames: []string{"danger"}}),
			},
			opts...,
		)...,
	)

	return ag, provider, &executed
}

// runWorkerUntil runs a worker on ag until done holds, then stops it.
func runWorkerUntil(t *testing.T, client *pg.Client, ag *agent.Agent, done func() bool) {
	t.Helper()

	w := newTestWorker(client, &simpleRegistry{agents: map[string]*agent.Agent{ag.Name(): ag}})

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	exited := make(chan struct{})

	go func() {
		defer close(exited)

		_ = w.Run(ctx)
	}()

	require.Eventually(t, done, 10*time.Second, 100*time.Millisecond)

	cancel()
	<-exited
}

// parkOnApproval starts a turn on ag from a new identity and returns once
// the run is parked on approval, with no worker left running.
func parkOnApproval(t *testing.T, client *pg.Client, ag *agent.Agent) (coredata.AgentExecution, coredata.AgentInput, gid.GID) {
	t.Helper()

	run, input := insertPendingTurn(t, client, ag.Name(), "do the dangerous thing")
	person := newIdentity(t, client, run)
	setInputIdentity(t, client, input.ID, &person)

	runWorkerUntil(
		t,
		client,
		ag,
		func() bool {
			r, err := tryLoadAgentExecution(client, run.ID)

			return err == nil && r.Status == coredata.AgentExecutionStatusAwaitingApproval
		},
	)

	return loadAgentExecution(t, client, run.ID), loadAgentInput(t, client, input.ID), person
}

func newIdentity(t *testing.T, client *pg.Client, run coredata.AgentExecution) gid.GID {
	t.Helper()

	id := gid.New(run.ID.TenantID(), coredata.IdentityEntityType)
	email, err := mail.ParseAddr(id.String() + "@example.com")
	require.NoError(t, err)

	now := time.Now()
	identity := coredata.Identity{
		ID:                   id,
		EmailAddress:         email,
		FullName:             "Steer Test",
		EmailAddressVerified: true,
		CreatedAt:            now,
		UpdatedAt:            now,
	}

	require.NoError(
		t,
		client.WithTx(
			context.Background(),
			func(ctx context.Context, tx pg.Tx) error { return identity.Insert(ctx, tx) },
		),
	)
	t.Cleanup(
		func() {
			_ = client.WithTx(
				context.Background(),
				func(ctx context.Context, tx pg.Tx) error { return identity.Delete(ctx, tx) },
			)
		},
	)

	return id
}

func setInputIdentity(t *testing.T, client *pg.Client, inputID gid.GID, identity *gid.GID) {
	t.Helper()

	var value *string

	if identity != nil {
		s := identity.String()
		value = &s
	}

	require.NoError(
		t,
		client.WithConn(
			context.Background(),
			func(ctx context.Context, conn pg.Querier) error {
				_, err := conn.Exec(ctx, "UPDATE agent_inputs SET identity_id = $2 WHERE id = $1", inputID.String(), value)

				return err
			},
		),
	)
}

// enqueueAs queues a user message on run from identity.
func enqueueAs(
	t *testing.T,
	client *pg.Client,
	run coredata.AgentExecution,
	eventID string,
	text string,
	identity gid.GID,
) coredata.AgentInput {
	t.Helper()

	input := enqueueAgentInput(t, client, run, eventID, userMessage(text))
	setInputIdentity(t, client, input.ID, &identity)

	return loadAgentInput(t, client, input.ID)
}

func retireAgentInput(t *testing.T, client *pg.Client, id gid.GID, column string) {
	t.Helper()

	require.NoError(
		t,
		client.WithConn(
			context.Background(),
			func(ctx context.Context, conn pg.Querier) error {
				_, err := conn.Exec(
					ctx,
					fmt.Sprintf("UPDATE agent_inputs SET %s = now() WHERE id = $1", column),
					id.String(),
				)

				return err
			},
		),
	)
}

func TestService_Steer_ResumesWithMessage(t *testing.T) {
	client := test.PGClient(t)
	svc := agentexecution.NewService(client)
	ag, provider, executed := newSteerAgent()

	run, x, person := parkOnApproval(t, client, ag)
	y := enqueueAs(t, client, run, "steer", "use the safe one instead", person)

	require.NoError(t, svc.Steer(context.Background(), coredata.NewNoScope(), run.ID, y.ID, steerReason))

	assert.NotNil(t, loadAgentInput(t, client, y.ID).ProcessedAt, "the steering input is processed at once")
	assert.Nil(t, loadAgentInput(t, client, x.ID).ProcessedAt, "the parked turn's input waits for its commit")

	requeued := loadAgentExecution(t, client, run.ID)
	assert.Equal(t, coredata.AgentExecutionStatusIdle, requeued.Status)
	assert.Nil(t, requeued.StartedAt)
	assert.NotNil(t, requeued.Checkpoint)

	runWorkerUntil(
		t,
		client,
		ag,
		func() bool { return conversationSettled(client, run.ID, x.ID) },
	)

	assert.False(t, executed.Load(), "the gated tool must not run")
	assert.Equal(t, 2, provider.Calls(), "the steering input must not start a turn of its own")

	requests := provider.Requests()
	require.Len(t, requests, 2)

	msgs := requests[1].Messages
	require.GreaterOrEqual(t, len(msgs), 2)

	denied := msgs[len(msgs)-2]
	assert.Equal(t, llm.RoleTool, denied.Role)
	assert.Equal(t, "tc_danger", denied.ToolCallID)
	assert.Contains(t, denied.Text(), steerReason)

	last := msgs[len(msgs)-1]
	assert.Equal(t, llm.RoleUser, last.Role)
	assert.Equal(t, "use the safe one instead", last.Text())

	completed := loadAgentExecution(t, client, run.ID)
	assert.Equal(t, coredata.AgentExecutionStatusIdle, completed.Status)
	assert.Nil(t, completed.Checkpoint)
	assert.Nil(t, completed.ErrorMessage)
}

func TestService_Steer_Rejects(t *testing.T) {
	client := test.PGClient(t)
	svc := agentexecution.NewService(client)
	ctx := context.Background()
	scope := coredata.NewNoScope()
	ag, _, _ := newSteerAgent()

	run, x, person := parkOnApproval(t, client, ag)
	require.Contains(t, run.ProcessingInputIDs, x.ID.String())

	t.Run(
		"run not awaiting approval",
		func(t *testing.T) {
			idle := insertIdleExecution(t, client, "steer-agent")
			err := svc.Steer(ctx, scope, idle.ID, x.ID, steerReason)
			assert.ErrorIs(t, err, agentexecution.ErrNotAwaitingApproval)

			suspended, _ := insertPendingTurn(t, client, "steer-agent", "go")
			require.NoError(
				t,
				client.WithConn(
					ctx,
					func(ctx context.Context, conn pg.Querier) error {
						_, err := conn.Exec(
							ctx,
							"UPDATE agent_executions SET status = 'SUSPENDED', checkpoint = $2 WHERE id = $1",
							suspended.ID.String(),
							run.Checkpoint,
						)

						return err
					},
				),
			)

			err = svc.Steer(ctx, scope, suspended.ID, x.ID, steerReason)
			assert.ErrorIs(t, err, agentexecution.ErrNotAwaitingApproval)

			missing := gid.New(run.ID.TenantID(), coredata.AgentExecutionEntityType)
			err = svc.Steer(ctx, scope, missing, x.ID, steerReason)
			assert.ErrorIs(t, err, agentexecution.ErrAgentExecutionNotFound)
		},
	)

	t.Run(
		"input not pending",
		func(t *testing.T) {
			_, other := insertPendingTurn(t, client, "steer-agent", "elsewhere")

			processed := enqueueAgentInput(t, client, run, "processed", userMessage("old"))
			retireAgentInput(t, client, processed.ID, "processed_at")

			deadLettered := enqueueAgentInput(t, client, run, "dead-lettered", userMessage("lost"))
			retireAgentInput(t, client, deadLettered.ID, "dead_lettered_at")

			for _, tt := range []struct {
				name string
				id   gid.GID
			}{
				{"parked turn's own input", x.ID},
				{"another run's input", other.ID},
				{"processed input", processed.ID},
				{"dead-lettered input", deadLettered.ID},
				{"unknown input", gid.New(run.ID.TenantID(), coredata.AgentInputEntityType)},
			} {
				err := svc.Steer(ctx, scope, run.ID, tt.id, steerReason)
				assert.ErrorIs(t, err, agentexecution.ErrInputNotPending, tt.name)
			}

			parked := loadAgentExecution(t, client, run.ID)
			assert.Equal(t, coredata.AgentExecutionStatusAwaitingApproval, parked.Status)
			assert.JSONEq(t, string(run.Checkpoint), string(parked.Checkpoint))
			assert.Nil(t, loadAgentInput(t, client, x.ID).ProcessedAt)
		},
	)

	t.Run(
		"input from another identity",
		func(t *testing.T) {
			stranger := enqueueAgentInputWithIdentity(
				t,
				client,
				run,
				"stranger",
				userMessage("do it anyway"),
				gid.New(run.ID.TenantID(), coredata.IdentityEntityType),
			)

			err := svc.Steer(ctx, scope, run.ID, stranger.ID, steerReason)
			assert.ErrorIs(t, err, agentexecution.ErrInputIdentityMismatch)
			assert.Nil(t, loadAgentInput(t, client, stranger.ID).ProcessedAt)

			retireAgentInput(t, client, stranger.ID, "dead_lettered_at")

			anonymous := enqueueAgentInput(t, client, run, "anonymous", userMessage("do it anyway"))

			err = svc.Steer(ctx, scope, run.ID, anonymous.ID, steerReason)
			assert.ErrorIs(t, err, agentexecution.ErrInputIdentityMismatch, "an input without identity proves nothing")

			retireAgentInput(t, client, anonymous.ID, "dead_lettered_at")
		},
	)

	t.Run(
		"checkpoint too large",
		func(t *testing.T) {
			huge := enqueueAs(t, client, run, "huge", strings.Repeat("a", 11<<20), person)

			err := svc.Steer(ctx, scope, run.ID, huge.ID, steerReason)
			require.ErrorContains(t, err, "exceeds limit")

			parked := loadAgentExecution(t, client, run.ID)
			assert.Equal(t, coredata.AgentExecutionStatusAwaitingApproval, parked.Status)
			assert.JSONEq(t, string(run.Checkpoint), string(parked.Checkpoint))
			assert.Nil(t, loadAgentInput(t, client, huge.ID).ProcessedAt)

			retireAgentInput(t, client, huge.ID, "dead_lettered_at")
		},
	)

	t.Run(
		"once steered",
		func(t *testing.T) {
			first := enqueueAs(t, client, run, "first", "not that", person)
			second := enqueueAs(t, client, run, "second", "nor that", person)

			err := svc.Steer(ctx, scope, run.ID, second.ID, steerReason)
			assert.ErrorIs(t, err, agentexecution.ErrInputNotPending, "an older input is still queued")
			assert.Nil(t, loadAgentInput(t, client, second.ID).ProcessedAt)

			require.NoError(t, svc.Steer(ctx, scope, run.ID, first.ID, steerReason))

			_, err = svc.SubmitApproval(
				ctx,
				scope,
				run.ID,
				map[string]agent.ApprovalResult{"tc_danger": {Approved: true}},
			)
			assert.ErrorIs(t, err, agentexecution.ErrNotAwaitingApproval)

			err = svc.Steer(ctx, scope, run.ID, second.ID, steerReason)
			assert.ErrorIs(t, err, agentexecution.ErrNotAwaitingApproval)
			assert.Nil(t, loadAgentInput(t, client, second.ID).ProcessedAt)
		},
	)
}
