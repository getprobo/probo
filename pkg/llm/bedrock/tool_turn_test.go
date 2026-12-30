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

package bedrock_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/agent"
	"go.probo.inc/probo/pkg/llm"
	"go.probo.inc/probo/pkg/llm/bedrock"
)

type toolTurn struct {
	secondID    string
	secondName  string
	secondInput string
	reuseIndex  bool
	interleaved bool
	omitUsage   bool
	wrongRole   bool
	omitStart   bool
}

func (turn toolTurn) role() string {
	if turn.wrongRole {
		return "user"
	}

	return "assistant"
}

func (turn toolTurn) writeStream(t *testing.T, w http.ResponseWriter, first bool) {
	t.Helper()

	w.Header().Set("Content-Type", "application/vnd.amazon.eventstream")

	encoder := eventstream.NewEncoder()

	emit := func(name, payload string) {
		t.Helper()

		msg := eventstream.Message{Payload: []byte(payload)}
		msg.Headers.Set(":message-type", eventstream.StringValue("event"))
		msg.Headers.Set(":event-type", eventstream.StringValue(name))
		msg.Headers.Set(":content-type", eventstream.StringValue("application/json"))
		assert.NoError(t, encoder.Encode(w, msg))
	}

	if !turn.omitStart {
		emit("messageStart", fmt.Sprintf(`{"role":%q}`, turn.role()))
	}

	if first {
		start := func(index int, id, name string) {
			emit("contentBlockStart", fmt.Sprintf(`{"contentBlockIndex":%d,"start":{"toolUse":{"toolUseId":%q,"name":%q}}}`, index, id, name))
		}
		end := func(index int, input string) {
			emit("contentBlockDelta", fmt.Sprintf(`{"contentBlockIndex":%d,"delta":{"toolUse":{"input":%q}}}`, index, input))
			emit("contentBlockStop", fmt.Sprintf(`{"contentBlockIndex":%d}`, index))
		}

		second := 1
		if turn.reuseIndex {
			second = 0
		}

		start(0, "one", "lookup")

		if !turn.interleaved {
			end(0, `{"city":"Boston"}`)
		}

		start(second, turn.secondID, turn.secondName)
		end(second, turn.secondInput)

		if turn.interleaved {
			end(0, `{"city":"Boston"}`)
		}

		emit("messageStop", `{"stopReason":"tool_use"}`)
	} else {
		emit("contentBlockDelta", `{"contentBlockIndex":0,"delta":{"text":"Done"}}`)
		emit("contentBlockStop", `{"contentBlockIndex":0}`)
		emit("messageStop", `{"stopReason":"end_turn"}`)
	}

	if !turn.omitUsage {
		emit("metadata", `{"usage":{"inputTokens":6,"outputTokens":5,"totalTokens":11},"metrics":{"latencyMs":5}}`)
	}
}

func (turn toolTurn) writeReply(t *testing.T, w http.ResponseWriter, first bool) {
	t.Helper()

	w.Header().Set("Content-Type", "application/json")

	if !first {
		_, err := io.WriteString(w, `{"output":{"message":{"role":"assistant","content":[{"text":"Done"}]}},"stopReason":"end_turn"}`)
		assert.NoError(t, err)

		return
	}

	_, err := fmt.Fprintf(
		w,
		`{"output":{"message":{"role":%q,"content":[
			{"toolUse":{"toolUseId":"one","name":"lookup","input":{"city":"Boston"}}},
			{"toolUse":{"toolUseId":%q,"name":%q,"input":%s}}
		]}},"stopReason":"tool_use"}`,
		turn.role(), turn.secondID, turn.secondName, turn.secondInput,
	)
	assert.NoError(t, err)
}

func TestProvider_ToolTurn(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name       string
		turn       toolTurn
		streamOnly bool
		valid      bool
	}{
		{name: "valid pair", turn: toolTurn{secondID: "two", secondName: "lookup", secondInput: `{"city":"Paris"}`}, valid: true},
		{name: "unknown sibling", turn: toolTurn{secondID: "two", secondName: "unavailable", secondInput: `{}`}},
		{name: "missing required argument", turn: toolTurn{secondID: "two", secondName: "lookup", secondInput: `{}`}},
		{name: "duplicate ID", turn: toolTurn{secondID: "one", secondName: "lookup", secondInput: `{"city":"Paris"}`}},
		{name: "closed index", turn: toolTurn{secondID: "two", secondName: "lookup", secondInput: `{"city":"Paris"}`, reuseIndex: true}, streamOnly: true},
		{name: "missing metadata", turn: toolTurn{secondID: "two", secondName: "lookup", secondInput: `{"city":"Paris"}`, omitUsage: true}, streamOnly: true},
		{name: "user role", turn: toolTurn{secondID: "two", secondName: "lookup", secondInput: `{"city":"Paris"}`, wrongRole: true}},
		{name: "missing start", turn: toolTurn{secondID: "two", secondName: "lookup", secondInput: `{"city":"Paris"}`, omitStart: true}, streamOnly: true},
		{name: "reverse stop order", turn: toolTurn{secondID: "two", secondName: "lookup", secondInput: `{"city":"Paris"}`, interleaved: true}, streamOnly: true, valid: true},
	} {
		for _, stream := range []bool{false, true} {
			if tc.streamOnly && !stream {
				continue
			}

			t.Run(
				fmt.Sprintf("%s/stream=%t", tc.name, stream),
				func(t *testing.T) {
					t.Parallel()

					var requests, calls atomic.Int32

					server := httptest.NewServer(
						http.HandlerFunc(
							func(w http.ResponseWriter, r *http.Request) {
								first := requests.Add(1) == 1
								if !first {
									var body struct {
										Messages []json.RawMessage `json:"messages"`
									}
									assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))

									if assert.Len(t, body.Messages, 3) {
										assert.JSONEq(t, `{"role":"user","content":[{"text":"Lookup"}]}`, string(body.Messages[0]))
										assert.JSONEq(t, `{"role":"assistant","content":[
										    {"toolUse":{"toolUseId":"one","name":"lookup","input":{"city":"Boston"}}},
										    {"toolUse":{"toolUseId":"two","name":"lookup","input":{"city":"Paris"}}}
										]}`, string(body.Messages[1]))
										assert.JSONEq(t, `{"role":"user","content":[
										    {"toolResult":{"toolUseId":"one","content":[{"text":"Boston"}]}},
										    {"toolResult":{"toolUseId":"two","content":[{"text":"Paris"}]}}
										]}`, string(body.Messages[2]))
									}
								}

								if stream {
									tc.turn.writeStream(t, w, first)
								} else {
									tc.turn.writeReply(t, w, first)
								}
							},
						),
					)
					t.Cleanup(server.Close)

					p := bedrock.NewProvider(
						aws.Config{Region: "us-east-1", Credentials: credentials.NewStaticCredentialsProvider("role", "secret", "session")},
						bedrock.WithIAM(server.URL),
					)

					type params struct {
						City string `json:"city"`
					}

					tool := agent.FunctionTool(
						"lookup", "Look up a synthetic city",
						func(_ context.Context, p params) (agent.ToolResult, error) {
							calls.Add(1)
							return agent.ToolResult{Content: p.City}, nil
						},
					)
					a := agent.New(
						"assistant", llm.NewClient(p, bedrock.ProviderName),
						agent.WithModel("us.anthropic.claude-haiku-4-5-20251001-v1:0"),
						agent.WithTools(tool),
					)
					input := []llm.Message{{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: "Lookup"}}}}

					var (
						res *agent.Result
						err error
					)

					if stream {
						run := a.RunStreamed(t.Context(), input)
						for range run.Events {
						}

						res, err = run.Wait()
					} else {
						res, err = a.Run(t.Context(), input)
					}

					if tc.valid {
						require.NoError(t, err)
						assert.Equal(t, int32(2), calls.Load())
						assert.Equal(t, "Done", res.FinalMessage().Text())
					} else {
						assert.Zero(t, calls.Load())
						require.Error(t, err)
					}
				},
			)
		}
	}
}
