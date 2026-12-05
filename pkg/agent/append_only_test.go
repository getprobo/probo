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
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/agent"
	"go.probo.inc/probo/pkg/llm"
	"go.probo.inc/probo/pkg/llm/llmtest"
)

// thought puts a thinking block signed sig before resp's parts.
func thought(sig string, resp *llm.ChatCompletionResponse) *llm.ChatCompletionResponse {
	resp.Message.Parts = append([]llm.Part{llm.ThinkingPart{Text: "plan", Signature: sig, Provider: "anthropic"}}, resp.Message.Parts...)

	return resp
}

// thinkingIn returns the signatures of the thinking blocks in messages.
func thinkingIn(messages []llm.Message) []string {
	var sigs []string

	for _, m := range messages {
		for _, p := range m.Parts {
			if tp, ok := p.(llm.ThinkingPart); ok {
				sigs = append(sigs, tp.Signature)
			}
		}
	}

	return sigs
}

// stored returns messages through JSON, as the agent execution worker
// stores a conversation between turns.
func stored(t *testing.T, messages []llm.Message) []llm.Message {
	t.Helper()

	data, err := json.Marshal(messages)
	require.NoError(t, err)

	var out []llm.Message
	require.NoError(t, json.Unmarshal(data, &out))

	return out
}

func TestRun_AppendOnly(t *testing.T) {
	t.Parallel()

	t.Run(
		"through an approval, a steer, a restore and a wrap-up",
		func(t *testing.T) {
			t.Parallel()

			_, updateTool, readTool := tools()
			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					thought("t1", llmtest.ToolCallResponse(call("a", "read"))),
					thought("t2", llmtest.ToolCallResponse(call("b", "update"))),
					thought("t3", llmtest.ToolCallResponse(call("c", "update"))),
					thought("t4", llmtest.StopResponse("Updated.")),
					thought("t5", llmtest.ToolCallResponse(call("d", "read"))),
					thought("t6", llmtest.StopResponse("Out of turns.")),
				},
			}
			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithInstructions("Be brief."),
				agent.WithTools(readTool, updateTool),
				agent.WithApproval(policy()),
				agent.WithWrapUpAtMaxTurns(true),
			)
			registry := &simpleRegistry{agents: map[string]*agent.Agent{"assistant": ag}}
			store := newJSONCheckpointer()

			_, err := ag.Run(context.Background(), []llm.Message{userMessage("Fix it")}, agent.WithCheckpointer(store, "run"))
			_, ok := errors.AsType[*agent.InterruptedError](err)
			require.True(t, ok, "got %v", err)

			store.raw["run"], err = agent.MergeApprovalDecisions(store.raw["run"], map[string]agent.ApprovalResult{"b": {Approved: true}})
			require.NoError(t, err)

			_, err = agent.Restore(context.Background(), store, "run", registry)
			_, ok = errors.AsType[*agent.InterruptedError](err)
			require.True(t, ok, "got %v", err)

			result, err := agent.Restore(context.Background(), steered(t, store.raw["run"], steer), "run", registry)
			require.NoError(t, err)

			// The next turn of the conversation, as the worker runs it.
			result, err = ag.Run(context.Background(), append(stored(t, result.Messages), userMessage("And the rest?")), agent.WithRunMaxTurns(1))
			require.NoError(t, err)
			assert.Equal(t, agent.StopReasonMaxTurns, result.StopReason)

			requests := provider.Requests()
			require.Len(t, requests, 6)
			assert.Equal(t, int32(1), updateTool.runs.Load())
			lastIsSteer(t, requests[3].Messages)
			assert.Equal(t, []string{"t1", "t2", "t3", "t4", "t5"}, thinkingIn(requests[5].Messages))
			assert.NoError(t, llmtest.CheckAppendOnly(requests))
		},
	)

	t.Run(
		"through a structured output synthesis",
		func(t *testing.T) {
			t.Parallel()

			type Info struct {
				Name string `json:"name"`
			}

			infoType, err := agent.NewOutputType[Info]("info")
			require.NoError(t, err)

			thinkingOnly := llmtest.StopResponse("")
			thinkingOnly.Message.Parts = nil

			_, _, readTool := tools()
			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					thought("t1", llmtest.ToolCallResponse(call("a", "read"))),
					thought("t2", thinkingOnly),
					thought("t3", llmtest.StopResponse(`{"name":"x"}`)),
				},
			}
			ag := agent.New("typed", newTestClient(provider), agent.WithModel("test-model"), agent.WithTools(readTool), agent.WithOutputType(infoType))

			result, err := agent.RunTyped[Info](context.Background(), ag, []llm.Message{userMessage("Go")})
			require.NoError(t, err)
			assert.Equal(t, "x", result.Output.Name)

			require.Equal(t, 3, provider.Calls())
			assert.NoError(t, llmtest.CheckAppendOnly(provider.Requests()))
		},
	)

	t.Run(
		"reports new instructions",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{
					thought("t1", llmtest.StopResponse("Hi.")),
					thought("t2", llmtest.StopResponse("Hi again.")),
				},
			}
			ag := agent.New("assistant", newTestClient(provider), agent.WithModel("test-model"), agent.WithInstructions("Be brief."))

			result, err := ag.Run(context.Background(), []llm.Message{userMessage("Hi")})
			require.NoError(t, err)

			_, err = ag.Clone(agent.WithInstructions("Be long.")).Run(context.Background(), append(stored(t, result.Messages), userMessage("Hi")))
			require.NoError(t, err)

			assert.EqualError(t, llmtest.CheckAppendOnly(provider.Requests()), "request 1 does not extend request 0: system messages changed")
		},
	)
}
