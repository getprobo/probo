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

package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/responses"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/agent"
	"go.probo.inc/probo/pkg/llm"
)

func TestProvider_UsesResponsesEndpoint(t *testing.T) {
	t.Parallel()

	var requestBody map[string]any

	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/v1/responses", r.URL.Path)

				err := json.NewDecoder(r.Body).Decode(&requestBody)
				require.NoError(t, err)

				w.Header().Set("Content-Type", "application/json")
				_, err = fmt.Fprint(
					w,
					`{
						"id": "resp_1",
						"object": "response",
						"created_at": 1,
						"status": "completed",
						"model": "gpt-5.6",
						"output": [
							{
								"id": "msg_1",
								"type": "message",
								"status": "completed",
								"role": "assistant",
								"content": [
									{"type": "output_text", "text": "done", "annotations": []}
								]
							},
							{
								"id": "fc_1",
								"type": "function_call",
								"status": "completed",
								"call_id": "call_2",
								"name": "lookup",
								"arguments": "{\"id\":\"2\"}"
							}
						],
						"usage": {
							"input_tokens": 12,
							"output_tokens": 4,
							"total_tokens": 16,
							"input_tokens_details": {"cached_tokens": 4, "cache_write_tokens": 3},
							"output_tokens_details": {"reasoning_tokens": 0}
						}
					}`,
				)
				require.NoError(t, err)
			},
		),
	)
	t.Cleanup(server.Close)

	maxTokens := 2048
	temperature := 0.4
	topP := 0.9
	parallelToolCalls := true
	provider := NewProvider(
		"test-key",
		WithBaseURL(server.URL+"/v1"),
		WithMaxRetries(0),
	)

	response, err := provider.ChatCompletion(
		context.Background(),
		&llm.ChatCompletionRequest{
			Model: "gpt-5.6",
			Messages: []llm.Message{
				{
					Role:  llm.RoleSystem,
					Parts: []llm.Part{llm.TextPart{Text: "Follow instructions."}},
				},
				{
					Role: llm.RoleUser,
					Parts: []llm.Part{
						llm.TextPart{Text: "Review this."},
						llm.ImagePart{URL: "https://example.com/image.png"},
						llm.FilePart{
							Data:     "cGRm",
							MimeType: "application/pdf",
							Filename: "report.pdf",
						},
					},
				},
				{
					Role: llm.RoleAssistant,
					ToolCalls: []llm.ToolCall{
						{
							ID: "call_1",
							Function: llm.FunctionCall{
								Name:      "lookup",
								Arguments: `{"id":"1"}`,
							},
						},
					},
				},
				{
					Role:       llm.RoleTool,
					Parts:      []llm.Part{llm.TextPart{Text: `{"name":"Probo"}`}},
					ToolCallID: "call_1",
				},
			},
			MaxTokens:         &maxTokens,
			Temperature:       &temperature,
			TopP:              &topP,
			ParallelToolCalls: &parallelToolCalls,
			Tools: []llm.Tool{
				{
					Name:        "lookup",
					Description: "Look up a record",
					Parameters:  json.RawMessage(`{"type":"object"}`),
				},
			},
			ToolChoice: &llm.ToolChoice{
				Type:     llm.ToolChoiceFunction,
				Function: "lookup",
			},
			ResponseFormat: &llm.ResponseFormat{
				Type: llm.ResponseFormatJSONSchema,
				JSONSchema: &llm.JSONSchema{
					Name:   "result",
					Schema: json.RawMessage(`{"type":"object"}`),
					Strict: true,
				},
			},
			Thinking: &llm.ThinkingConfig{
				Enabled:      true,
				BudgetTokens: 4096,
			},
		},
	)

	require.NoError(t, err)
	require.NotNil(t, response)
	assert.Equal(t, "gpt-5.6", response.Model)
	assert.Equal(t, "done", response.Message.Text())
	assert.Equal(t, llm.FinishReasonToolCalls, response.FinishReason)
	assert.Equal(t, llm.Usage{InputTokens: 12, OutputTokens: 4, CacheReadInputTokens: 4, CacheWriteInputTokens: 3}, response.Usage)
	assert.Equal(
		t,
		[]llm.ToolCall{
			{
				ID: "call_2",
				Function: llm.FunctionCall{
					Name:      "lookup",
					Arguments: `{"id":"2"}`,
				},
			},
		},
		response.Message.ToolCalls,
	)

	assert.Equal(t, "gpt-5.6", requestBody["model"])
	assert.Equal(t, false, requestBody["store"])
	assert.Equal(t, float64(maxTokens), requestBody["max_output_tokens"])
	assert.Equal(t, "medium", requestBody["reasoning"].(map[string]any)["effort"])
	assert.Equal(t, "json_schema", requestBody["text"].(map[string]any)["format"].(map[string]any)["type"])

	input, ok := requestBody["input"].([]any)
	require.True(t, ok)
	require.Len(t, input, 4)
	assert.Equal(t, "system", input[0].(map[string]any)["role"])
	assert.Equal(t, "user", input[1].(map[string]any)["role"])
	assert.Equal(t, "function_call", input[2].(map[string]any)["type"])
	assert.Equal(t, "function_call_output", input[3].(map[string]any)["type"])

	userContent := input[1].(map[string]any)["content"].([]any)
	require.Len(t, userContent, 3)
	assert.Equal(t, "input_image", userContent[1].(map[string]any)["type"])
	assert.Equal(t, "input_file", userContent[2].(map[string]any)["type"])
	assert.Equal(
		t,
		"data:application/pdf;base64,cGRm",
		userContent[2].(map[string]any)["file_data"],
	)
}

func TestProvider_RejectsStopSequences(t *testing.T) {
	t.Parallel()

	req := &llm.ChatCompletionRequest{
		Model:         "gpt-4o",
		StopSequences: []string{"STOP"},
	}
	provider := &Provider{}

	t.Run(
		"chat completion",
		func(t *testing.T) {
			t.Parallel()

			response, err := provider.ChatCompletion(context.Background(), req)

			require.Error(t, err)
			assert.Nil(t, response)
			assert.ErrorContains(t, err, "stop sequences are not supported by OpenAI Responses API")
		},
	)

	t.Run(
		"streaming chat completion",
		func(t *testing.T) {
			t.Parallel()

			stream, err := provider.ChatCompletionStream(context.Background(), req)

			require.Error(t, err)
			assert.Nil(t, stream)
			assert.ErrorContains(t, err, "stop sequences are not supported by OpenAI Responses API")
		},
	)
}

func TestProvider_StreamsResponsesEvents(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/v1/responses", r.URL.Path)

				w.Header().Set("Content-Type", "text/event-stream")
				_, err := fmt.Fprint(
					w,
					"data: "+`{"type":"response.created","sequence_number":0,"response":{"model":"gpt-5.6"}}`+"\n\n"+
						"data: "+`{"type":"response.output_item.added","sequence_number":1,"output_index":1,"item":{"id":"fc_1","type":"function_call","call_id":"call_1","name":"lookup","arguments":""}}`+"\n\n"+
						"data: "+`{"type":"response.function_call_arguments.delta","sequence_number":2,"output_index":1,"item_id":"fc_1","delta":"{\"id\":"}`+"\n\n"+
						"data: "+`{"type":"response.function_call_arguments.delta","sequence_number":3,"output_index":1,"item_id":"fc_1","delta":"\"1\"}"}`+"\n\n"+
						"data: "+`{"type":"response.output_text.delta","sequence_number":4,"output_index":2,"content_index":0,"item_id":"msg_1","delta":"done"}`+"\n\n"+
						"data: "+`{"type":"response.completed","sequence_number":5,"response":{"model":"gpt-5.6","status":"completed","output":[{"type":"function_call","call_id":"call_1","name":"lookup","arguments":"{\"id\":\"1\"}"}],"usage":{"input_tokens":8,"output_tokens":3,"total_tokens":11,"input_tokens_details":{"cached_tokens":5},"output_tokens_details":{"reasoning_tokens":0}}}}`+"\n\n"+
						"data: [DONE]\n\n",
				)
				require.NoError(t, err)
			},
		),
	)
	t.Cleanup(server.Close)

	provider := NewProvider(
		"test-key",
		WithBaseURL(server.URL+"/v1"),
		WithMaxRetries(0),
	)
	stream, err := provider.ChatCompletionStream(
		context.Background(),
		&llm.ChatCompletionRequest{
			Model: "gpt-5.6",
			Messages: []llm.Message{
				{
					Role:  llm.RoleUser,
					Parts: []llm.Part{llm.TextPart{Text: "Look it up."}},
				},
			},
		},
	)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, stream.Close()) })

	var events []llm.ChatCompletionStreamEvent
	for stream.Next() {
		events = append(events, stream.Event())
	}

	require.NoError(t, stream.Err())
	require.Len(t, events, 6)
	assert.Equal(t, "gpt-5.6", events[0].Model)
	assert.Equal(t, 0, events[1].Delta.ToolCalls[0].Index)
	assert.Equal(t, "call_1", events[1].Delta.ToolCalls[0].ID)
	assert.Equal(t, "lookup", events[1].Delta.ToolCalls[0].Name)
	assert.Equal(t, `{"id":`, events[2].Delta.ToolCalls[0].Arguments)
	assert.Equal(t, `"1"}`, events[3].Delta.ToolCalls[0].Arguments)
	assert.Equal(t, "done", events[4].Delta.Content)
	assert.Equal(t, &llm.Usage{InputTokens: 8, OutputTokens: 3, CacheReadInputTokens: 5}, events[5].Usage)
	assert.Equal(t, new(llm.FinishReasonToolCalls), events[5].FinishReason)
}

func TestBuildParams_RejectsUnsupportedParameters(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		req     *llm.ChatCompletionRequest
		wantErr string
	}{
		{
			name:    "frequency penalty",
			req:     &llm.ChatCompletionRequest{Model: "gpt-4o", FrequencyPenalty: new(0.5)},
			wantErr: "frequency penalty is not supported by OpenAI Responses API",
		},
		{
			name:    "presence penalty",
			req:     &llm.ChatCompletionRequest{Model: "gpt-4o", PresencePenalty: new(0.5)},
			wantErr: "presence penalty is not supported by OpenAI Responses API",
		},
		{
			name: "invalid tool parameters",
			req: &llm.ChatCompletionRequest{
				Model: "gpt-4o",
				Tools: []llm.Tool{{Name: "lookup", Parameters: json.RawMessage(`{"type":`)}},
			},
			wantErr: `cannot decode parameters of tool "lookup"`,
		},
		{
			name: "non-object tool parameters",
			req: &llm.ChatCompletionRequest{
				Model: "gpt-4o",
				Tools: []llm.Tool{{Name: "lookup", Parameters: json.RawMessage(`null`)}},
			},
			wantErr: `cannot decode parameters of tool "lookup"`,
		},
		{
			name: "invalid response schema",
			req: &llm.ChatCompletionRequest{
				Model: "gpt-4o",
				ResponseFormat: &llm.ResponseFormat{
					Type:       llm.ResponseFormatJSONSchema,
					JSONSchema: &llm.JSONSchema{Name: "result", Schema: json.RawMessage(`[]`)},
				},
			},
			wantErr: `cannot decode JSON schema "result"`,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				_, _, err := buildParams(tt.req)

				require.Error(t, err)
				assert.ErrorContains(t, err, tt.wantErr)
			},
		)
	}
}

func TestBuildParams_FitsSamplingToTheModel(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		model           string
		wantTemperature bool
		wantTopP        bool
		wantChanges     []string
	}{
		{
			name:  "a model that rejects them drops them",
			model: "gpt-6.2-sol",
			wantChanges: []string{
				"dropped temperature, which the model rejects",
				"dropped top_p, which the model rejects",
			},
		},
		{
			name:            "a model that takes them keeps them",
			model:           "gpt-4o",
			wantTemperature: true,
			wantTopP:        true,
		},
		{
			name:            "a model that takes only temperature keeps only it",
			model:           "anthropic/claude-opus-4.5",
			wantTemperature: true,
			wantChanges:     []string{"dropped top_p, which the model rejects"},
		},
		{
			name:  "a reasoning model the registry does not know yet drops them",
			model: "gpt-6.3-nova",
			wantChanges: []string{
				"dropped temperature, which the model rejects",
				"dropped top_p, which the model rejects",
			},
		},
		{
			name:  "a provider prefix does not hide a reasoning model",
			model: "openai/gpt-6.3-nova",
			wantChanges: []string{
				"dropped temperature, which the model rejects",
				"dropped top_p, which the model rejects",
			},
		},
		{
			name:            "a model the registry does not know keeps them",
			model:           "gateway-alias",
			wantTemperature: true,
			wantTopP:        true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			params, changes, err := buildParams(
				&llm.ChatCompletionRequest{
					Model:       tt.model,
					Temperature: new(0.1),
					TopP:        new(0.9),
				},
			)
			require.NoError(t, err)

			assert.Equal(t, tt.wantTemperature, params.Temperature.Valid())
			assert.Equal(t, tt.wantTopP, params.TopP.Valid())
			assert.Equal(t, tt.wantChanges, changes)
		})
	}
}

func TestProvider_LogsEachChangeOnce(t *testing.T) {
	t.Parallel()

	var bodies []map[string]any

	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				var body map[string]any
				assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))

				bodies = append(bodies, body)

				w.Header().Set("Content-Type", "application/json")
				_, err := fmt.Fprint(w, `{"id": "resp_1", "object": "response", "status": "completed", "model": "gpt-6.2-sol", "output": []}`)
				assert.NoError(t, err)
			},
		),
	)
	t.Cleanup(server.Close)

	var logs bytes.Buffer

	provider := NewProvider(
		"test-key",
		WithBaseURL(server.URL),
		WithMaxRetries(0),
		WithLogger(log.NewLogger(log.WithOutput(&logs))),
	)

	for range 2 {
		_, err := provider.ChatCompletion(
			context.Background(),
			&llm.ChatCompletionRequest{
				Model:       "gpt-6.2-sol",
				Messages:    []llm.Message{{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: "Hi"}}}},
				Temperature: new(0.1),
			},
		)
		require.NoError(t, err)
	}

	require.Len(t, bodies, 2)
	assert.NotContains(t, bodies[1], "temperature")
	assert.Equal(t, 1, strings.Count(logs.String(), "dropped temperature"))
}

func TestBuildParams_SetsReasoningEffort(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		model    string
		thinking *llm.ThinkingConfig
		effort   llm.Effort
		want     string
	}{
		{
			name:     "a budget picks the effort",
			model:    "gpt-5.4",
			thinking: &llm.ThinkingConfig{Enabled: true, BudgetTokens: 4000},
			want:     "medium",
		},
		{
			name:     "an explicit effort wins over the budget",
			model:    "gpt-5.4",
			thinking: &llm.ThinkingConfig{Enabled: true, BudgetTokens: 4000},
			effort:   llm.EffortLow,
			want:     "low",
		},
		{
			name:   "effort above high is sent as high",
			model:  "gpt-6.1-sol",
			effort: llm.EffortMax,
			want:   "high",
		},
		{
			name:   "the registry knows reasoning models without a known prefix",
			model:  "gpt-6-luna",
			effort: llm.EffortMedium,
			want:   "medium",
		},
		{
			name:   "a gpt-6 model the registry does not know still gets an effort",
			model:  "gpt-6.9-nova",
			effort: llm.EffortLow,
			want:   "low",
		},
		{
			name:   "a model that does not reason gets no effort",
			model:  "gpt-4.1",
			effort: llm.EffortHigh,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			params, _, err := buildParams(
				&llm.ChatCompletionRequest{
					Model:    tt.model,
					Thinking: tt.thinking,
					Effort:   tt.effort,
				},
			)
			require.NoError(t, err)

			assert.Equal(t, tt.want, string(params.Reasoning.Effort))
		})
	}
}

func TestBuildParams_SendsSchemasVerbatim(t *testing.T) {
	t.Parallel()

	schema := `{"type":"integer","enum":[9007199254740993]}`
	params, _, err := buildParams(
		&llm.ChatCompletionRequest{
			Model: "gpt-4o",
			Tools: []llm.Tool{
				{Name: "lookup", Parameters: json.RawMessage(schema)},
			},
			ResponseFormat: &llm.ResponseFormat{
				Type:       llm.ResponseFormatJSONSchema,
				JSONSchema: &llm.JSONSchema{Name: "result", Schema: json.RawMessage(schema)},
			},
		},
	)
	require.NoError(t, err)

	body, err := json.Marshal(params)
	require.NoError(t, err)

	var request struct {
		Tools []struct {
			Parameters json.RawMessage `json:"parameters"`
		} `json:"tools"`
		Text struct {
			Format struct {
				Schema json.RawMessage `json:"schema"`
			} `json:"format"`
		} `json:"text"`
	}
	require.NoError(t, json.Unmarshal(body, &request))
	require.Len(t, request.Tools, 1)
	assert.JSONEq(t, schema, string(request.Tools[0].Parameters))
	assert.Contains(t, string(request.Tools[0].Parameters), "9007199254740993")
	assert.Contains(t, string(request.Text.Format.Schema), "9007199254740993")
}

func TestProvider_ReplaysReasoningItems(t *testing.T) {
	t.Parallel()

	var requestBody map[string]any

	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				err := json.NewDecoder(r.Body).Decode(&requestBody)
				assert.NoError(t, err)

				w.Header().Set("Content-Type", "application/json")
				_, err = fmt.Fprint(
					w,
					`{
						"id": "resp_2",
						"object": "response",
						"created_at": 1,
						"status": "completed",
						"model": "gpt-5.4",
						"output": [
							{"id": "rs_a", "type": "reasoning", "summary": [], "encrypted_content": "enc-a"},
							{"id": "fc_a", "type": "function_call", "status": "completed", "call_id": "call_a", "name": "lookup", "arguments": "{}"},
							{"id": "rs_b", "type": "reasoning", "summary": [], "encrypted_content": "enc-b"},
							{"id": "fc_b", "type": "function_call", "status": "completed", "call_id": "call_b", "name": "lookup", "arguments": "{}"}
						],
						"usage": {"input_tokens": 1, "output_tokens": 1, "total_tokens": 2}
					}`,
				)
				assert.NoError(t, err)
			},
		),
	)
	t.Cleanup(server.Close)

	provider := NewProvider(
		"test-key",
		WithBaseURL(server.URL+"/v1"),
		WithMaxRetries(0),
	)

	response, err := provider.ChatCompletion(
		context.Background(),
		&llm.ChatCompletionRequest{
			Model: "gpt-5.4",
			Messages: []llm.Message{
				{
					Role:  llm.RoleUser,
					Parts: []llm.Part{llm.TextPart{Text: "Look it up."}},
				},
				{
					Role: llm.RoleAssistant,
					Parts: []llm.Part{
						llm.ThinkingPart{
							Signature: `[` +
								`{"id":"rs_1","encrypted_content":"enc-1"},` +
								`{"id":"rs_2","encrypted_content":"enc-2","calls_before":1},` +
								`{"id":"rs_3","encrypted_content":"enc-3","calls_before":2}` +
								`]`,
							Provider: "openai",
						},
						llm.ThinkingPart{Text: "legacy anthropic", Signature: "sig"},
						llm.ThinkingPart{Text: "anthropic", Signature: "sig", Provider: "anthropic"},
						llm.TextPart{Text: "Checking."},
					},
					ToolCalls: []llm.ToolCall{
						{
							ID:       "call_1",
							Function: llm.FunctionCall{Name: "lookup", Arguments: `{"id":"1"}`},
						},
						{
							ID:       "call_2",
							Function: llm.FunctionCall{Name: "lookup", Arguments: `{"id":"2"}`},
						},
					},
				},
				{
					Role:       llm.RoleTool,
					Parts:      []llm.Part{llm.TextPart{Text: "found 1"}},
					ToolCallID: "call_1",
				},
				{
					Role:       llm.RoleTool,
					Parts:      []llm.Part{llm.TextPart{Text: "found 2"}},
					ToolCallID: "call_2",
				},
			},
		},
	)
	require.NoError(t, err)

	assert.NotContains(t, requestBody, "include")

	input, ok := requestBody["input"].([]any)
	require.True(t, ok)

	reasoning := func(id, encryptedContent string) map[string]any {
		return map[string]any{
			"type":              "reasoning",
			"id":                id,
			"summary":           []any{},
			"encrypted_content": encryptedContent,
		}
	}
	functionCall := func(callID, arguments string) map[string]any {
		return map[string]any{
			"type":      "function_call",
			"call_id":   callID,
			"name":      "lookup",
			"arguments": arguments,
		}
	}

	assert.Equal(
		t,
		[]any{
			map[string]any{
				"role":    "user",
				"content": []any{map[string]any{"type": "input_text", "text": "Look it up."}},
			},
			reasoning("rs_1", "enc-1"),
			map[string]any{"role": "assistant", "content": "Checking."},
			functionCall("call_1", `{"id":"1"}`),
			reasoning("rs_2", "enc-2"),
			functionCall("call_2", `{"id":"2"}`),
			reasoning("rs_3", "enc-3"),
			map[string]any{"type": "function_call_output", "call_id": "call_1", "output": "found 1"},
			map[string]any{"type": "function_call_output", "call_id": "call_2", "output": "found 2"},
		},
		input,
	)

	require.NotEmpty(t, response.Message.Parts)
	assert.Equal(
		t,
		llm.ThinkingPart{
			Signature: `[{"id":"rs_a","encrypted_content":"enc-a"},{"id":"rs_b","encrypted_content":"enc-b","calls_before":1}]`,
			Provider:  "openai",
		},
		response.Message.Parts[0],
	)
}

func TestProvider_StreamCarriesReasoningSignature(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/event-stream")
				_, err := fmt.Fprint(
					w,
					"data: "+`{"type":"response.created","sequence_number":0,"response":{"model":"gpt-5.4"}}`+"\n\n"+
						"data: "+`{"type":"response.output_text.delta","sequence_number":1,"output_index":1,"content_index":0,"item_id":"msg_1","delta":"done"}`+"\n\n"+
						"data: "+`{"type":"response.completed","sequence_number":2,"response":{"model":"gpt-5.4","status":"completed","output":[{"id":"rs_1","type":"reasoning","summary":[],"encrypted_content":"enc-1"},{"id":"msg_1","type":"message","role":"assistant","status":"completed","content":[{"type":"output_text","text":"done","annotations":[]}]}],"usage":{"input_tokens":2,"output_tokens":1,"total_tokens":3}}}`+"\n\n",
				)
				assert.NoError(t, err)
			},
		),
	)
	t.Cleanup(server.Close)

	provider := NewProvider(
		"test-key",
		WithBaseURL(server.URL+"/v1"),
		WithMaxRetries(0),
	)
	stream, err := provider.ChatCompletionStream(
		context.Background(),
		&llm.ChatCompletionRequest{
			Model: "gpt-5.4",
			Messages: []llm.Message{
				{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: "Hi."}}},
			},
		},
	)
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, stream.Close()) })

	accumulator := llm.NewStreamAccumulator(stream)
	for accumulator.Next() {
	}

	require.NoError(t, accumulator.Err())

	// The reasoning arrives with the completed response, after the text.
	response := accumulator.Response()
	assert.Equal(
		t,
		[]llm.Part{
			llm.TextPart{Text: "done"},
			llm.ThinkingPart{
				Signature: `[{"id":"rs_1","encrypted_content":"enc-1"}]`,
				Provider:  "openai",
			},
		},
		response.Message.Parts,
	)
}

func TestBuildParams_SendsStrictOnlyWhenTheSchemaAllows(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		schema string
		strict bool
	}{
		{
			name:   "engine schema",
			schema: `{"type":"object","additionalProperties":false,"properties":{"query":{"type":"string"},"inner":{"type":["object","null"],"additionalProperties":false,"properties":{"count":{"type":["integer","null"]}},"required":["count"]},"list":{"type":"array","items":{"type":"object","additionalProperties":false,"properties":{"name":{"type":"string"}},"required":["name"]}}},"required":["query","inner","list"]}`,
			strict: true,
		},
		{
			name:   "optional property",
			schema: `{"type":"object","additionalProperties":false,"properties":{"query":{"type":"string"},"limit":{"type":"integer"}},"required":["query"]}`,
		},
		{
			name:   "open object",
			schema: `{"type":"object","properties":{"query":{"type":"string"}},"required":["query"]}`,
		},
		{
			name:   "optional property in an array item",
			schema: `{"type":"object","additionalProperties":false,"properties":{"list":{"type":"array","items":{"type":"object","additionalProperties":false,"properties":{"name":{"type":"string"},"note":{"type":"string"}},"required":["name"]}}},"required":["list"]}`,
		},
		{
			name:   "open object in a definition",
			schema: `{"type":"object","additionalProperties":false,"properties":{"item":{"$ref":"#/$defs/item"}},"required":["item"],"$defs":{"item":{"type":"object"}}}`,
		},
		{
			name:   "open nullable object",
			schema: `{"type":"object","additionalProperties":false,"properties":{"meta":{"type":["object","null"]}},"required":["meta"]}`,
		},
		{
			name:   "open object in a union",
			schema: `{"type":"object","additionalProperties":false,"properties":{"value":{"anyOf":[{"type":"string"},{"type":"object","properties":{}}]}},"required":["value"]}`,
		},
		{
			name:   "reference and allowed format",
			schema: `{"type":"object","additionalProperties":false,"properties":{"item":{"$ref":"#/$defs/item"},"count":{"type":"integer","minimum":0,"maximum":9}},"required":["item","count"],"$defs":{"item":{"type":"string","format":"date-time"}}}`,
			strict: true,
		},
		{
			// As zod-to-json-schema writes z.object({q: z.string().min(1)}).
			name:   "zod schema",
			schema: `{"$schema":"http://json-schema.org/draft-07/schema#","type":"object","additionalProperties":false,"properties":{"q":{"type":"string","minLength":1}},"required":["q"]}`,
			strict: true,
		},
		{
			name:   "keyword strict mode refuses",
			schema: `{"type":"object","additionalProperties":false,"properties":{"tags":{"type":"array","items":{"type":"string"},"uniqueItems":true}},"required":["tags"]}`,
		},
		{
			name:   "composition strict mode refuses",
			schema: `{"type":"object","additionalProperties":false,"properties":{"q":{"type":"string","not":{"enum":[""]}}},"required":["q"]}`,
		},
		{
			name:   "format strict mode refuses",
			schema: `{"type":"object","additionalProperties":false,"properties":{"url":{"type":"string","format":"uri"}},"required":["url"]}`,
		},
		{
			name:   "reference with a description",
			schema: `{"type":"object","additionalProperties":false,"properties":{"item":{"$ref":"#/$defs/item","description":"the item"}},"required":["item"],"$defs":{"item":{"type":"string"}}}`,
		},
		{
			name:   "untyped property",
			schema: `{"type":"object","additionalProperties":false,"properties":{"value":{}},"required":["value"]}`,
		},
		{
			name:   "root union",
			schema: `{"anyOf":[{"type":"object","additionalProperties":false,"properties":{"a":{"type":"string"}},"required":["a"]},{"type":"object","additionalProperties":false,"properties":{"b":{"type":"string"}},"required":["b"]}]}`,
		},
		{
			name:   "boolean property schema",
			schema: `{"type":"object","additionalProperties":false,"properties":{"value":true},"required":["value"]}`,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				params, _, err := buildParams(
					&llm.ChatCompletionRequest{
						Model: "gpt-4o",
						Tools: []llm.Tool{{Name: "lookup", Parameters: json.RawMessage(tt.schema)}},
					},
				)
				require.NoError(t, err)

				body, err := json.Marshal(params)
				require.NoError(t, err)

				var request struct {
					Tools []struct {
						Strict bool `json:"strict"`
					} `json:"tools"`
				}
				require.NoError(t, json.Unmarshal(body, &request))
				require.Len(t, request.Tools, 1)
				assert.Equal(t, tt.strict, request.Tools[0].Strict)
			},
		)
	}
}

func TestBuildParams_KeepsEngineToolsStrict(t *testing.T) {
	t.Parallel()

	type item struct {
		Name string  `json:"name"`
		Note *string `json:"note,omitempty"`
	}

	type params struct {
		Query string    `json:"query" jsonschema:"what to look for"`
		Limit int       `json:"limit,omitempty"`
		Inner *item     `json:"inner,omitempty"`
		Items []item    `json:"items"`
		Pair  [2]string `json:"pair"`
	}

	tool := agent.FunctionTool(
		"lookup",
		"Look something up.",
		func(context.Context, params) (agent.ToolResult, error) { return agent.ToolResult{}, nil },
	)

	schema := tool.Definition().Parameters
	assert.True(t, strictSchema(schema), "%s", schema)
}

func TestProvider_StreamStopsOnError(t *testing.T) {
	t.Parallel()

	isServer := func(err error) bool {
		_, ok := errors.AsType[*llm.ErrServer](err)

		return ok
	}

	tests := []struct {
		name    string
		event   string
		wantErr string
		typed   func(error) bool
	}{
		{
			name:    "error event",
			event:   `{"type":"error","sequence_number":1,"code":"server_error","message":"boom","param":null}`,
			wantErr: "provider server error: cannot stream OpenAI response: boom",
			typed:   isServer,
		},
		{
			name:    "failed response",
			event:   `{"type":"response.failed","sequence_number":1,"response":{"status":"failed","error":{"code":"server_error","message":"failed"}}}`,
			wantErr: "provider server error: cannot stream OpenAI response: failed",
			typed:   isServer,
		},
		{
			// OpenAI leaves code null on a server error.
			name:    "nested error event",
			event:   `{"type":"error","sequence_number":1,"error":{"type":"server_error","code":null,"message":"boom","param":null}}`,
			wantErr: "provider server error: cannot stream OpenAI response: boom",
			typed:   isServer,
		},
		{
			name:    "nested error without a message",
			event:   `{"type":"error","sequence_number":1,"error":{"type":"server_error","code":"server_error"}}`,
			wantErr: `provider server error: cannot stream OpenAI response: {"type":"server_error","code":"server_error"}`,
			typed:   isServer,
		},
		{
			name:    "nested rate limit",
			event:   `{"type":"error","sequence_number":1,"error":{"type":"tokens","code":"rate_limit_exceeded","message":"slow down","param":null}}`,
			wantErr: "rate limited: cannot stream OpenAI response: slow down",
			typed: func(err error) bool {
				_, ok := errors.AsType[*llm.ErrRateLimit](err)

				return ok
			},
		},
		{
			// As OpenAI streams it when the account has no credits left.
			name:    "nested exhausted quota",
			event:   `{"type":"error","sequence_number":2,"error":{"type":"insufficient_quota","code":"credit_balance_exhausted","message":"You have no credits remaining.","param":null}}`,
			wantErr: "cannot stream OpenAI response: You have no credits remaining.",
			typed: func(err error) bool {
				_, rateLimit := errors.AsType[*llm.ErrRateLimit](err)

				return !rateLimit && !isServer(err)
			},
		},
		{
			name:    "context too long",
			event:   `{"type":"response.failed","sequence_number":1,"response":{"status":"failed","error":{"code":"context_length_exceeded","message":"too long"}}}`,
			wantErr: "context length exceeded: cannot stream OpenAI response: too long",
			typed: func(err error) bool {
				_, ok := errors.AsType[*llm.ErrContextLength](err)

				return ok
			},
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				server := httptest.NewServer(
					http.HandlerFunc(
						func(w http.ResponseWriter, r *http.Request) {
							w.Header().Set("Content-Type", "text/event-stream")
							_, err := fmt.Fprint(
								w,
								"data: "+tt.event+"\n\n"+
									"data: "+`{"type":"response.output_text.delta","sequence_number":2,"output_index":0,"content_index":0,"item_id":"msg_1","delta":"late"}`+"\n\n"+
									"data: "+`{"type":"error","sequence_number":3,"code":"server_error","message":"later","param":null}`+"\n\n",
							)
							assert.NoError(t, err)
						},
					),
				)
				t.Cleanup(server.Close)

				provider := NewProvider(
					"test-key",
					WithBaseURL(server.URL+"/v1"),
					WithMaxRetries(0),
				)
				stream, err := provider.ChatCompletionStream(
					context.Background(),
					&llm.ChatCompletionRequest{Model: "gpt-4o"},
				)
				require.NoError(t, err)
				t.Cleanup(func() { assert.NoError(t, stream.Close()) })

				assert.False(t, stream.Next())
				assert.False(t, stream.Next())
				assert.EqualError(t, stream.Err(), tt.wantErr)
				assert.True(t, tt.typed(stream.Err()), "%T", errors.Unwrap(stream.Err()))
			},
		)
	}
}

func TestBuildInput_ReplaysReasoningInOrder(t *testing.T) {
	t.Parallel()

	toolCall := func(id string) llm.ToolCall {
		return llm.ToolCall{ID: id, Function: llm.FunctionCall{Name: "lookup", Arguments: "{}"}}
	}

	tests := []struct {
		name      string
		parts     []llm.Part
		toolCalls []llm.ToolCall
		want      []string
	}{
		{
			name: "no tool calls with trailing reasoning",
			parts: []llm.Part{
				llm.ThinkingPart{
					Signature: `[{"id":"rs_1","encrypted_content":"e"},{"id":"rs_2","encrypted_content":"e","calls_before":1}]`,
					Provider:  "openai",
				},
				llm.TextPart{Text: "answer"},
			},
			want: []string{"rs_1", "text", "rs_2"},
		},
		{
			name: "reasoning after the only call",
			parts: []llm.Part{
				llm.ThinkingPart{
					Signature: `[{"id":"rs_1","encrypted_content":"e"},{"id":"rs_2","encrypted_content":"e","calls_before":1}]`,
					Provider:  "openai",
				},
			},
			toolCalls: []llm.ToolCall{toolCall("call_1")},
			want:      []string{"rs_1", "call_1", "rs_2"},
		},
		{
			name: "position beyond the call count with a gap",
			parts: []llm.Part{
				llm.ThinkingPart{
					Signature: `[{"id":"rs_1","encrypted_content":"e","calls_before":3}]`,
					Provider:  "openai",
				},
			},
			toolCalls: []llm.ToolCall{toolCall("call_1")},
			want:      []string{"call_1", "rs_1"},
		},
		{
			name: "several thinking parts keep their relative order",
			parts: []llm.Part{
				llm.ThinkingPart{
					Signature: `[{"id":"rs_1","encrypted_content":"e"},{"id":"rs_3","encrypted_content":"e","calls_before":1}]`,
					Provider:  "openai",
				},
				llm.ThinkingPart{
					Signature: `[{"id":"rs_2","encrypted_content":"e"}]`,
					Provider:  "openai",
				},
			},
			toolCalls: []llm.ToolCall{toolCall("call_1"), toolCall("call_2")},
			want:      []string{"rs_1", "rs_2", "call_1", "rs_3", "call_2"},
		},
		{
			name: "undecodable and incomplete items are skipped",
			parts: []llm.Part{
				llm.ThinkingPart{Signature: "not json", Provider: "openai"},
				llm.ThinkingPart{Signature: `[{"id":"rs_1"},{"encrypted_content":"e"}]`, Provider: "openai"},
			},
			toolCalls: []llm.ToolCall{toolCall("call_1")},
			want:      []string{"call_1"},
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				input := buildInput(
					[]llm.Message{
						{
							Role:      llm.RoleAssistant,
							Parts:     tt.parts,
							ToolCalls: tt.toolCalls,
						},
					},
				)

				got := make([]string, 0, len(input))
				for _, item := range input {
					switch {
					case item.OfReasoning != nil:
						got = append(got, item.OfReasoning.ID)
					case item.OfFunctionCall != nil:
						got = append(got, item.OfFunctionCall.CallID)
					case item.OfMessage != nil:
						got = append(got, "text")
					}
				}

				assert.Equal(t, tt.want, got)
			},
		)
	}
}

func TestProvider_SendsProviderOptions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		call func(p *Provider, req *llm.ChatCompletionRequest) error
	}{
		{
			name: "blocking",
			call: func(p *Provider, req *llm.ChatCompletionRequest) error {
				_, err := p.ChatCompletion(context.Background(), req)

				return err
			},
		},
		{
			name: "streaming",
			call: func(p *Provider, req *llm.ChatCompletionRequest) error {
				stream, err := p.ChatCompletionStream(context.Background(), req)
				if err != nil {
					return err
				}

				for stream.Next() {
				}

				return errors.Join(stream.Err(), stream.Close())
			},
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				var (
					header http.Header
					body   map[string]any
				)

				server := httptest.NewServer(
					http.HandlerFunc(
						func(w http.ResponseWriter, r *http.Request) {
							header = r.Header

							err := json.NewDecoder(r.Body).Decode(&body)
							assert.NoError(t, err)

							// Only the request matters: a stream may end at once.
							if body["stream"] == true {
								w.Header().Set("Content-Type", "text/event-stream")

								return
							}

							w.Header().Set("Content-Type", "application/json")
							_, err = fmt.Fprint(w, `{"id": "resp_1", "object": "response", "created_at": 1, "status": "completed", "model": "gpt-5.6", "output": [{"id": "msg_1", "type": "message", "status": "completed", "role": "assistant", "content": [{"type": "output_text", "text": "done", "annotations": []}]}], "usage": {"input_tokens": 1, "output_tokens": 1, "total_tokens": 2, "input_tokens_details": {"cached_tokens": 0}, "output_tokens_details": {"reasoning_tokens": 0}}}`)
							assert.NoError(t, err)
						},
					),
				)
				t.Cleanup(server.Close)

				provider := NewProvider("test-key", WithBaseURL(server.URL+"/v1"), WithMaxRetries(0))

				err := tt.call(
					provider,
					&llm.ChatCompletionRequest{
						Model:    "gpt-5.6",
						Messages: []llm.Message{{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: "Hi"}}}},
						ProviderOptions: map[string]llm.ProviderOptions{
							ProviderName: {
								Headers: map[string]string{"x-test": "sent"},
								Body:    map[string]any{"service_tier": "flex"},
							},
							"other": {
								Headers: map[string]string{"x-other": "ignored"},
								Body:    map[string]any{"other_field": true},
							},
						},
					},
				)

				require.NoError(t, err)
				assert.Equal(t, "sent", header.Get("x-test"))
				assert.Empty(t, header.Get("x-other"))
				assert.Equal(t, "gpt-5.6", body["model"])
				assert.Equal(t, "flex", body["service_tier"])
				assert.NotContains(t, body, "other_field")
			},
		)
	}
}

// Not parallel: the SDK reads these variables, and they leave spare
// capacity in the client's option slice that per-request options would
// otherwise share between concurrent calls.
func TestNewProvider_ClipsSharedRequestOptions(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "env-key")
	t.Setenv("OPENAI_BASE_URL", "http://localhost")

	provider := NewProvider("test-key", WithHTTPClient(http.DefaultClient))

	opts := provider.client.Responses.Options
	assert.Equal(t, len(opts), cap(opts))
}

func TestMapError_TypesRetryableErrors(t *testing.T) {
	t.Parallel()

	apiError := func(status int, code string) *openai.Error {
		return &openai.Error{
			StatusCode: status,
			Code:       code,
			Response:   &http.Response{Header: http.Header{"Retry-After-Ms": {"250"}}},
		}
	}

	t.Run(
		"429 is a rate limit",
		func(t *testing.T) {
			t.Parallel()

			e, ok := errors.AsType[*llm.ErrRateLimit](mapError(apiError(http.StatusTooManyRequests, "")))
			require.True(t, ok)
			assert.Equal(t, 250*time.Millisecond, e.RetryAfter)
		},
	)

	t.Run(
		"an exhausted quota is not a rate limit",
		func(t *testing.T) {
			t.Parallel()

			err := apiError(http.StatusTooManyRequests, "insufficient_quota")

			assert.Same(t, err, mapError(err))
		},
	)

	t.Run(
		"an exhausted credit balance is not a rate limit",
		func(t *testing.T) {
			t.Parallel()

			err := apiError(http.StatusTooManyRequests, "credit_balance_exhausted")
			err.Type = "insufficient_quota"

			assert.Same(t, err, mapError(err))
		},
	)

	t.Run(
		"503 is an overload",
		func(t *testing.T) {
			t.Parallel()

			_, ok := errors.AsType[*llm.ErrOverloaded](mapError(apiError(http.StatusServiceUnavailable, "")))
			assert.True(t, ok)
		},
	)

	t.Run(
		"408 and 409 are server errors",
		func(t *testing.T) {
			t.Parallel()

			for _, status := range []int{http.StatusRequestTimeout, http.StatusConflict} {
				_, ok := errors.AsType[*llm.ErrServer](mapError(apiError(status, "")))
				assert.True(t, ok, "status %d", status)
			}
		},
	)

	t.Run(
		"502 is a server error",
		func(t *testing.T) {
			t.Parallel()

			_, ok := errors.AsType[*llm.ErrServer](mapError(apiError(http.StatusBadGateway, "")))
			assert.True(t, ok)
		},
	)
}

func TestMapResponse_TypesARefusal(t *testing.T) {
	t.Parallel()

	const message = `{
		"type": "message",
		"id": "msg_1",
		"role": "assistant",
		"status": "completed",
		"content": [{"type": "refusal", "refusal": "I can't help with that."}]
	}`

	tests := []struct {
		name string
		body string
	}{
		{
			name: "a whole refusal",
			body: `{"id": "resp_1", "object": "response", "status": "completed", "model": "gpt-5.6", "output": [` + message + `]}`,
		},
		{
			name: "a refusal the output limit cut off",
			body: `{"id": "resp_1", "object": "response", "status": "incomplete", "model": "gpt-5.6",` +
				`"incomplete_details": {"reason": "max_output_tokens"}, "output": [` + message + `]}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var response responses.Response
			require.NoError(t, json.Unmarshal([]byte(tt.body), &response))

			want := &llm.StopDetails{Explanation: "I can't help with that."}

			resp := mapResponse(&response)
			assert.Equal(t, llm.FinishReasonRefusal, resp.FinishReason)
			assert.Equal(t, want, resp.StopDetails)

			event := finalStreamEvent(&response)
			assert.Equal(t, new(llm.FinishReasonRefusal), event.FinishReason)
			assert.Equal(t, want, event.StopDetails)
		})
	}
}

func TestBuild_IgnoresToolSearch(t *testing.T) {
	t.Parallel()

	tool := llm.Tool{Name: "update", Parameters: json.RawMessage(`{"type":"object"}`)}
	deferred := tool
	deferred.DeferLoading = true

	plain, err := buildTools([]llm.Tool{tool})
	require.NoError(t, err)

	got, err := buildTools([]llm.Tool{deferred})
	require.NoError(t, err)
	assert.Equal(t, plain, got, "a deferred tool is sent as any other")

	user := llm.Message{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: "hi"}}}
	answer := llm.Message{Role: llm.RoleAssistant, Parts: []llm.Part{llm.TextPart{Text: "ok"}}}
	withBlocks := llm.Message{
		Role:  llm.RoleAssistant,
		Parts: []llm.Part{llm.OpaquePart{Provider: "anthropic", Raw: json.RawMessage(`{"type":"server_tool_use"}`)}, llm.TextPart{Text: "ok"}},
	}
	assert.Equal(t, buildInput([]llm.Message{user, answer}), buildInput([]llm.Message{user, withBlocks}), "another provider's blocks are left out")
}
