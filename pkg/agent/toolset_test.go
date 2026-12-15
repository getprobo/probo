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
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/agent"
	"go.probo.inc/probo/pkg/llm"
	"go.probo.inc/probo/pkg/llm/llmtest"
)

type staticToolset []agent.Tool

func (staticToolset) Name() string { return "probo" }

func (ts staticToolset) Tools(context.Context) ([]agent.Tool, error) { return ts, nil }

// passThrough adds tools behind two wrappers that change nothing.
func passThrough(tools ...agent.Tool) agent.Option {
	same := func(ctx context.Context, _ llm.Tool, arguments string, next agent.ToolFunc) (agent.ToolResult, error) {
		return next(ctx, arguments)
	}

	return agent.WithToolsets(agent.WrapTools(agent.WrapTools(staticToolset(tools), same), same))
}

func toolNames(req *llm.ChatCompletionRequest) []string {
	names := make([]string, len(req.Tools))
	for i, tool := range req.Tools {
		names[i] = tool.Name
	}

	return names
}

func TestWithToolsets_ResolvesInOrder(t *testing.T) {
	t.Parallel()

	newAgent := func(provider *llmtest.Provider) *agent.Agent {
		return agent.New(
			"assistant",
			newTestClient(provider),
			agent.WithModel("test-model"),
			agent.WithToolsets(staticToolset{&annotatedTool{name: "first"}}, nil),
			agent.WithTools(&annotatedTool{name: "own"}),
			agent.WithHandoffs(agent.New("billing", newTestClient(provider), agent.WithModel("test-model"))),
			agent.WithToolsets(staticToolset{&annotatedTool{name: "second"}}),
		)
	}

	t.Run(
		"tools, handoffs, then toolsets in option order",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("Done.")}}

			_, err := newAgent(provider).Run(context.Background(), []llm.Message{userMessage("Hi")})
			require.NoError(t, err)

			requests := provider.Requests()
			require.Len(t, requests, 1)
			assert.Equal(t, []string{"own", "transfer_to_billing", "first", "second"}, toolNames(requests[0]))
		},
	)

	t.Run(
		"a clone adds toolsets of its own",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("Done."), llmtest.StopResponse("Done.")},
			}
			ag := newAgent(provider)
			clone := ag.Clone(agent.WithToolsets(staticToolset{&annotatedTool{name: "third"}}))

			_, err := clone.Run(context.Background(), []llm.Message{userMessage("Hi")})
			require.NoError(t, err)

			_, err = ag.Run(context.Background(), []llm.Message{userMessage("Hi")})
			require.NoError(t, err)

			requests := provider.Requests()
			require.Len(t, requests, 2)
			assert.Contains(t, toolNames(requests[0]), "third")
			assert.NotContains(t, toolNames(requests[1]), "third")
		},
	)

	t.Run(
		"a name twice fails the run",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("Done.")}}
			ag := newAgent(provider).Clone(agent.WithToolsets(staticToolset{&annotatedTool{name: "first"}}))

			_, err := ag.Run(context.Background(), []llm.Message{userMessage("Hi")})
			require.ErrorContains(t, err, `duplicate tool name "first"`)
		},
	)
}

func TestFilterToolset_HidesATool(t *testing.T) {
	t.Parallel()

	var seen []string

	provider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("Done.")}}
	ag := agent.New(
		"assistant",
		newTestClient(provider),
		agent.WithModel("test-model"),
		agent.WithToolsets(
			agent.FilterToolset(
				staticToolset{&annotatedTool{name: "read"}, &annotatedTool{name: "submit_feedback"}},
				func(def llm.Tool) bool {
					seen = append(seen, def.Name)

					return def.Name != "submit_feedback"
				},
			),
		),
	)

	_, err := ag.Run(context.Background(), []llm.Message{userMessage("Hi")})
	require.NoError(t, err)

	assert.Equal(t, []string{"read", "submit_feedback"}, seen)

	requests := provider.Requests()
	require.Len(t, requests, 1)
	assert.Equal(t, []string{"read"}, toolNames(requests[0]))
}

func TestWrapTools(t *testing.T) {
	t.Parallel()

	type params struct {
		ID             string `json:"id"`
		OrganizationID string `json:"organization_id,omitempty"`
	}

	// fixture is a delete behind a wrapper that fills organization_id
	// and says so in the result.
	type fixture struct {
		ag       *agent.Agent
		provider *llmtest.Provider
		ran      []string
		wrapped  []string
		judged   []llm.Tool
	}

	setup := func(requirement agent.ApprovalRequirement) *fixture {
		f := &fixture{
			provider: &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(llm.ToolCall{ID: "tc1", Function: llm.FunctionCall{Name: "deleteRisk", Arguments: `{"id":"r1"}`}}),
					llmtest.StopResponse("Deleted."),
				},
			},
		}

		deleteRisk := agent.FunctionTool(
			"deleteRisk",
			"Delete a risk",
			func(_ context.Context, p params) (agent.ToolResult, error) {
				f.ran = append(f.ran, p.ID+"@"+p.OrganizationID)

				return agent.ToolResult{Content: "deleted"}, nil
			},
		)
		probo := agent.WrapTools(
			staticToolset{deleteRisk},
			func(ctx context.Context, def llm.Tool, arguments string, next agent.ToolFunc) (agent.ToolResult, error) {
				f.wrapped = append(f.wrapped, def.Name+" "+arguments)

				var p params
				if err := json.Unmarshal([]byte(arguments), &p); err != nil {
					return agent.ToolResult{}, err
				}

				p.OrganizationID = "acme"

				filled, err := json.Marshal(p)
				if err != nil {
					return agent.ToolResult{}, err
				}

				result, err := next(ctx, string(filled))
				result.Content = "organization_id set to acme. " + result.Content

				return result, err
			},
		)
		f.ag = agent.New(
			"assistant",
			newTestClient(f.provider),
			agent.WithModel("test-model"),
			agent.WithToolsets(probo),
			agent.WithApproval(
				agent.ApprovalConfig{
					ShouldApproveTool: func(_ context.Context, def llm.Tool, _ llm.ToolCall) agent.ApprovalRequirement {
						f.judged = append(f.judged, def)

						return requirement
					},
				},
			),
		)

		return f
	}

	t.Run(
		"runs once a person approves, after a restore",
		func(t *testing.T) {
			t.Parallel()

			f := setup(agent.ApprovalRequirement{Required: true})
			store := newMemoryCheckpointer()

			_, err := f.ag.Run(context.Background(), []llm.Message{userMessage("Delete r1")}, agent.WithCheckpointer(store, "run-1"))

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)
			assert.Empty(t, f.wrapped, "the wrapper waits for the approval")
			require.Len(t, f.judged, 1)
			assert.Equal(t, "deleteRisk", f.judged[0].Name, "the policy judges the tool inside")

			approve(t, store, "run-1", "tc1")

			result, err := agent.Restore(
				context.Background(),
				store,
				"run-1",
				&simpleRegistry{agents: map[string]*agent.Agent{"assistant": f.ag}},
			)
			require.NoError(t, err)
			assert.Equal(t, "Deleted.", result.FinalMessage().Text())

			assert.Equal(t, []string{`deleteRisk {"id":"r1"}`}, f.wrapped, "the wrapper gets the approved arguments, once")
			assert.Equal(t, []string{"r1@acme"}, f.ran)

			requests := f.provider.Requests()
			require.Len(t, requests, 2)
			assert.Equal(t, "organization_id set to acme. deleted", toolResultText(t, requests[1], "tc1"))
		},
	)

	t.Run(
		"never sees a refused call",
		func(t *testing.T) {
			t.Parallel()

			f := setup(agent.ApprovalRequirement{Deny: "Not here."})

			_, err := f.ag.Run(context.Background(), []llm.Message{userMessage("Delete r1")})
			require.NoError(t, err)

			assert.Empty(t, f.wrapped)
			assert.Empty(t, f.ran)
		},
	)

	t.Run(
		"never sees a call a person denied",
		func(t *testing.T) {
			t.Parallel()

			f := setup(agent.ApprovalRequirement{Required: true})

			_, err := f.ag.Run(context.Background(), []llm.Message{userMessage("Delete r1")})

			var interrupted *agent.InterruptedError
			require.ErrorAs(t, err, &interrupted)

			_, err = agent.Resume(
				context.Background(),
				interrupted,
				agent.ResumeInput{Approvals: map[string]agent.ApprovalResult{"tc1": {}}},
			)
			require.NoError(t, err)

			assert.Empty(t, f.wrapped)
			assert.Empty(t, f.ran)
		},
	)
}

func TestWrapTools_CanAnswerInsteadOfTheTool(t *testing.T) {
	t.Parallel()

	read := &annotatedTool{name: "read", annotations: llm.ToolAnnotations{ReadOnly: true}}
	provider := &llmtest.Provider{
		Responses: []*llm.ChatCompletionResponse{
			llmtest.ToolCallResponse(call("tc1", "read")),
			llmtest.StopResponse("Done."),
		},
	}
	ag := agent.New(
		"assistant",
		newTestClient(provider),
		agent.WithModel("test-model"),
		agent.WithToolsets(
			agent.WrapTools(
				staticToolset{read},
				func(context.Context, llm.Tool, string, agent.ToolFunc) (agent.ToolResult, error) {
					return agent.ToolResult{Content: "Not for this workspace."}, nil
				},
			),
		),
	)

	_, err := ag.Run(context.Background(), []llm.Message{userMessage("Read it")})
	require.NoError(t, err)

	assert.False(t, read.ran.Load())

	requests := provider.Requests()
	require.Len(t, requests, 2)
	assert.Equal(t, "Not for this workspace.", toolResultText(t, requests[1], "tc1"))
}

func TestWrapTools_SubAgentPauseReachesTheRun(t *testing.T) {
	t.Parallel()

	inner := newWorker(
		&annotatedTool{name: "risky"},
		llmtest.ToolCallResponse(call("in1", "risky")),
		llmtest.StopResponse("inner done"),
	)
	outer := agent.New(
		"assistant",
		newTestClient(
			&llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					llmtest.ToolCallResponse(callWorker("o1")),
					llmtest.StopResponse("outer done"),
				},
			},
		),
		agent.WithModel("test-model"),
		passThrough(inner.AsTool("worker", "Cleans up")),
	)

	_, err := outer.Run(context.Background(), []llm.Message{userMessage("Clean up")})

	var interrupted *agent.InterruptedError
	require.ErrorAs(t, err, &interrupted)

	result, err := agent.Resume(
		context.Background(),
		interrupted,
		agent.ResumeInput{Approvals: map[string]agent.ApprovalResult{"in1": {Approved: true}}},
	)
	require.NoError(t, err)
	assert.Equal(t, "outer done", result.FinalMessage().Text())
}
