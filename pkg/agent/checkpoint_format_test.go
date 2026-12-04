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
	"os"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/agent"
	"go.probo.inc/probo/pkg/llm"
	"go.probo.inc/probo/pkg/llm/llmtest"
)

// jsonCheckpointer stores checkpoints as JSON, as a database would.
type jsonCheckpointer struct {
	mu  sync.Mutex
	raw map[string][]byte
}

func (s *jsonCheckpointer) Save(_ context.Context, runID string, cp *agent.Checkpoint) error {
	data, err := json.Marshal(cp)
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.raw[runID] = data

	return nil
}

func (s *jsonCheckpointer) Load(_ context.Context, runID string) (*agent.Checkpoint, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	cp := new(agent.Checkpoint)

	return cp, json.Unmarshal(s.raw[runID], cp)
}

// storedCheckpoint reads a checkpoint saved before checkpoints had a
// version, in the JSON this package wrote then.
func storedCheckpoint(t *testing.T, name string) []byte {
	t.Helper()

	data, err := os.ReadFile("testdata/checkpoint_v0_" + name + ".json")
	require.NoError(t, err)

	return data
}

func TestCheckpoint_StoredBeforeVersions(t *testing.T) {
	t.Parallel()

	t.Run(
		"keeps every field through a load and a save",
		func(t *testing.T) {
			t.Parallel()

			for _, name := range []string{"suspended", "approval", "approval_decided", "nested_approval"} {
				stored := storedCheckpoint(t, name)

				var cp agent.Checkpoint
				require.NoError(t, json.Unmarshal(stored, &cp))

				saved, err := json.Marshal(&cp)
				require.NoError(t, err)

				var before, after any
				require.NoError(t, json.Unmarshal(stored, &before))
				require.NoError(t, json.Unmarshal(saved, &after))
				assert.Equal(t, before, withoutNewFields(after), name)
			}
		},
	)

	t.Run(
		"restores a suspended run",
		func(t *testing.T) {
			t.Parallel()

			_, _, readTool := tools()
			provider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("Nothing is left.")}}
			ag := agent.New("assistant", newTestClient(provider), agent.WithModel("test-model"), agent.WithTools(readTool))
			store := &jsonCheckpointer{raw: map[string][]byte{"run": storedCheckpoint(t, "suspended")}}

			result, err := agent.Restore(context.Background(), store, "run", &simpleRegistry{agents: map[string]*agent.Agent{"assistant": ag}})
			require.NoError(t, err)
			assert.Equal(t, "Nothing is left.", result.FinalMessage().Text())
			assert.Equal(t, 2, result.Turns)
			assert.Equal(t, "read done", toolResultText(t, provider.Requests()[0], "tc0"))
		},
	)

	t.Run(
		"restores a decided approval",
		func(t *testing.T) {
			t.Parallel()

			deleteTool, updateTool, readTool := tools()
			provider := &llmtest.Provider{Responses: []*llm.ChatCompletionResponse{llmtest.StopResponse("Tidied.")}}
			ag := agent.New(
				"assistant",
				newTestClient(provider),
				agent.WithModel("test-model"),
				agent.WithTools(deleteTool, updateTool, readTool),
				agent.WithApproval(policy()),
			)
			store := &jsonCheckpointer{raw: map[string][]byte{"run": storedCheckpoint(t, "approval_decided")}}

			result, err := agent.Restore(context.Background(), store, "run", &simpleRegistry{agents: map[string]*agent.Agent{"assistant": ag}})
			require.NoError(t, err)
			assert.Equal(t, "Tidied.", result.FinalMessage().Text())
			assert.True(t, updateTool.ran.Load(), "the approved call ran")
			assert.False(t, deleteTool.ran.Load(), "the denied call did not")

			request := provider.Requests()[0]
			assert.Equal(t, "update done", toolResultText(t, request, "tc1"))
			assert.Equal(t, refusal, toolResultText(t, request, "tc2"))
			assert.Equal(t, "read done", toolResultText(t, request, "tc0"))
		},
	)

	t.Run(
		"takes approval decisions for a sub-agent",
		func(t *testing.T) {
			t.Parallel()

			stored := storedCheckpoint(t, "nested_approval")

			merged, err := agent.MergeApprovalDecisions(stored, map[string]agent.ApprovalResult{"in1": {Approved: true}})
			require.NoError(t, err)

			var before, after agent.Checkpoint
			require.NoError(t, json.Unmarshal(stored, &before))
			require.NoError(t, json.Unmarshal(merged, &after))
			assert.Equal(t, map[string]agent.ApprovalResult{"in1": {Approved: true}}, after.ApprovalInput)

			after.ApprovalInput = nil
			assert.Equal(t, before, after, "nothing else changes")
		},
	)
}

// withoutNewFields drops, at every level, the checkpoint fields added
// since the stored checkpoints were written.
func withoutNewFields(v any) any {
	switch v := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))

		for k, e := range v {
			switch k {
			case "Version", "Synthesis", "EmptyOutputRetries", "Extensions":
				continue
			}

			out[k] = withoutNewFields(e)
		}

		return out

	case []any:
		out := make([]any, len(v))
		for i, e := range v {
			out[i] = withoutNewFields(e)
		}

		return out

	default:
		return v
	}
}
