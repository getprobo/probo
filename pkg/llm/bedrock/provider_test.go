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

package bedrock

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime/types"
	smithyhttp "github.com/aws/smithy-go/transport/http"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/llm"
)

func TestAdditionalFields(t *testing.T) {
	t.Parallel()

	t.Run(
		"sends its own body entry",
		func(t *testing.T) {
			t.Parallel()

			fields, err := additionalFields(
				&llm.ChatCompletionRequest{
					ProviderOptions: map[string]llm.ProviderOptions{
						ProviderName: {Body: map[string]any{"anthropic_beta": []string{"test-beta"}}},
						"other":      {Body: map[string]any{"other_field": true}},
					},
				},
			)
			require.NoError(t, err)
			require.NotNil(t, fields)

			got, err := fields.MarshalSmithyDocument()
			require.NoError(t, err)
			assert.JSONEq(t, `{"anthropic_beta": ["test-beta"]}`, string(got))
		},
	)

	t.Run(
		"sends nothing without a body",
		func(t *testing.T) {
			t.Parallel()

			fields, err := additionalFields(&llm.ChatCompletionRequest{})
			require.NoError(t, err)
			assert.Nil(t, fields)
		},
	)

	t.Run(
		"rejects headers",
		func(t *testing.T) {
			t.Parallel()

			_, err := additionalFields(
				&llm.ChatCompletionRequest{
					ProviderOptions: map[string]llm.ProviderOptions{
						ProviderName: {Headers: map[string]string{"x-test": "value"}},
					},
				},
			)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "headers are not supported")
		},
	)
}

func TestProvider_SendsAdditionalModelRequestFields(t *testing.T) {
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
				_, err := p.ChatCompletionStream(context.Background(), req)

				return err
			},
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				var body map[string]any

				// Only the request matters, so the server rejects every call.
				server := httptest.NewServer(
					http.HandlerFunc(
						func(w http.ResponseWriter, r *http.Request) {
							err := json.NewDecoder(r.Body).Decode(&body)
							assert.NoError(t, err)

							w.Header().Set("Content-Type", "application/json")
							w.Header().Set("X-Amzn-Errortype", "ValidationException")
							w.WriteHeader(http.StatusBadRequest)
							_, err = fmt.Fprint(w, `{"message": "rejected"}`)
							assert.NoError(t, err)
						},
					),
				)
				t.Cleanup(server.Close)

				provider := NewProvider(
					aws.Config{
						Region:      "us-east-1",
						Credentials: credentials.NewStaticCredentialsProvider("id", "secret", ""),
					},
					WithIAM(server.URL),
				)

				err := tt.call(
					provider,
					&llm.ChatCompletionRequest{
						Model:    "test-model",
						Messages: []llm.Message{{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: "Hi"}}}},
						ProviderOptions: map[string]llm.ProviderOptions{
							ProviderName: {Body: map[string]any{"anthropic_beta": []string{"test-beta"}}},
						},
					},
				)

				require.Error(t, err)
				assert.Equal(t, map[string]any{"anthropic_beta": []any{"test-beta"}}, body["additionalModelRequestFields"])
			},
		)
	}
}

func TestMapError_TypesRetryableErrors(t *testing.T) {
	t.Parallel()

	responseError := func(status int) error {
		return &smithyhttp.ResponseError{
			Response: &smithyhttp.Response{Response: &http.Response{StatusCode: status}},
			Err:      errors.New("failed"),
		}
	}

	_, overloaded := errors.AsType[*llm.ErrOverloaded](mapError(responseError(http.StatusServiceUnavailable)))
	assert.True(t, overloaded, "503 is an overload")

	_, server := errors.AsType[*llm.ErrServer](mapError(responseError(http.StatusInternalServerError)))
	assert.True(t, server, "500 is a server error")

	// A stream reports its failures as bare exceptions.
	_, throttled := errors.AsType[*llm.ErrRateLimit](mapError(&types.ThrottlingException{}))
	assert.True(t, throttled, "a throttling exception is a rate limit")

	_, unavailable := errors.AsType[*llm.ErrOverloaded](mapError(&types.ServiceUnavailableException{}))
	assert.True(t, unavailable, "a service unavailable exception is an overload")

	_, internal := errors.AsType[*llm.ErrServer](mapError(&types.InternalServerException{}))
	assert.True(t, internal, "an internal server exception is a server error")

	_, streamErr := errors.AsType[*llm.ErrServer](mapError(&types.ModelStreamErrorException{}))
	assert.True(t, streamErr, "a model stream exception is a server error")
}

func TestMapUsage_CountsCachedInput(t *testing.T) {
	t.Parallel()

	usage := &types.TokenUsage{
		InputTokens:           aws.Int32(5),
		OutputTokens:          aws.Int32(7),
		CacheReadInputTokens:  aws.Int32(200),
		CacheWriteInputTokens: aws.Int32(100),
	}
	want := llm.Usage{InputTokens: 305, OutputTokens: 7, CacheReadInputTokens: 200, CacheWriteInputTokens: 100}

	resp, err := mapResponse(
		&bedrockruntime.ConverseOutput{
			Usage:      usage,
			StopReason: types.StopReasonEndTurn,
			Output:     &types.ConverseOutputMemberMessage{Value: types.Message{Role: types.ConversationRoleAssistant}},
		},
		&llm.ChatCompletionRequest{Model: "anthropic.claude-opus-5-5"},
	)
	require.NoError(t, err)
	assert.Equal(t, want, resp.Usage)

	event, ok := (&bedrockStream{started: true, finish: llm.FinishReasonStop}).mapEvent(&types.ConverseStreamOutputMemberMetadata{
		Value: types.ConverseStreamMetadataEvent{Usage: usage},
	})
	require.True(t, ok)
	assert.Equal(t, &want, event.Usage)
}

func TestBuildMessages_PlacesSystemMessages(t *testing.T) {
	t.Parallel()

	system := func(text string) llm.Message {
		return llm.Message{Role: llm.RoleSystem, Parts: []llm.Part{llm.TextPart{Text: text}}}
	}
	user := func(text string) llm.Message {
		return llm.Message{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: text}}}
	}
	assistant := func(text string) llm.Message {
		return llm.Message{Role: llm.RoleAssistant, Parts: []llm.Part{llm.TextPart{Text: text}}}
	}
	call := llm.Message{
		Role:      llm.RoleAssistant,
		ToolCalls: []llm.ToolCall{{ID: "tool_1", Function: llm.FunctionCall{Name: "search", Arguments: "{}"}}},
	}
	result := llm.Message{Role: llm.RoleTool, ToolCallID: "tool_1", Parts: []llm.Part{llm.TextPart{Text: "found"}}}
	r := llm.SystemReminder

	tests := []struct {
		name       string
		messages   []llm.Message
		wantSystem []string
		wantTurns  []string
	}{
		{
			name:       "the system messages before any other make the prompt",
			messages:   []llm.Message{system("Be brief."), system(" "), system("Today is Monday."), user("Hi")},
			wantSystem: []string{"Be brief.", "Today is Monday."},
			wantTurns:  []string{"user: Hi"},
		},
		{
			name:       "a later one joins the next user turn",
			messages:   []llm.Message{system("Be brief."), user("Hi"), assistant("Hello"), system("Bob is speaking."), user("Yo")},
			wantSystem: []string{"Be brief."},
			wantTurns:  []string{"user: Hi", "assistant: Hello", "user: " + r("Bob is speaking.") + " | Yo"},
		},
		{
			name:      "without a next user turn it joins the one before",
			messages:  []llm.Message{user("Hi"), system("Alice is speaking."), assistant("Hello")},
			wantTurns: []string{"user: Hi | " + r("Alice is speaking."), "assistant: Hello"},
		},
		{
			name:      "with no user turn next to it it takes its own",
			messages:  []llm.Message{user("Hi"), assistant("Hello"), system("Bob is speaking.")},
			wantTurns: []string{"user: Hi", "assistant: Hello", "user: " + r("Bob is speaking.")},
		},
		{
			name:      "one between a tool call and its result goes after the result",
			messages:  []llm.Message{user("Hi"), call, system("Skill loaded."), result, assistant("Done")},
			wantTurns: []string{"user: Hi", "assistant: tool_use tool_1", "user: tool_result tool_1 | " + r("Skill loaded."), "assistant: Done"},
		},
		{
			name:      "an empty one is left out",
			messages:  []llm.Message{user("Hi"), system(""), system(" "), assistant("Hello")},
			wantTurns: []string{"user: Hi", "assistant: Hello"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			prompt, rest := buildSystem(tt.messages)

			var gotSystem []string
			for _, b := range prompt {
				gotSystem = append(gotSystem, b.(*types.SystemContentBlockMemberText).Value)
			}

			var gotTurns []string

			messages, err := buildMessages(rest)
			require.NoError(t, err)

			for _, m := range messages {
				var blocks []string

				for _, c := range m.Content {
					switch c := c.(type) {
					case *types.ContentBlockMemberText:
						blocks = append(blocks, c.Value)
					case *types.ContentBlockMemberToolUse:
						blocks = append(blocks, "tool_use "+aws.ToString(c.Value.ToolUseId))
					case *types.ContentBlockMemberToolResult:
						blocks = append(blocks, "tool_result "+aws.ToString(c.Value.ToolUseId))
					}
				}

				gotTurns = append(gotTurns, string(m.Role)+": "+strings.Join(blocks, " | "))
			}

			assert.Equal(t, tt.wantSystem, gotSystem)
			assert.Equal(t, tt.wantTurns, gotTurns)
		})
	}
}

func TestMapStopReason(t *testing.T) {
	t.Parallel()

	for reason, want := range map[types.StopReason]llm.FinishReason{
		types.StopReasonEndTurn:             llm.FinishReasonStop,
		"":                                  "",
		types.StopReasonMaxTokens:           llm.FinishReasonLength,
		types.StopReasonGuardrailIntervened: llm.FinishReasonContentFilter,
		types.StopReasonModelContextWindowExceeded: llm.FinishReasonContextExceeded,
		types.StopReasonMalformedToolUse:           "malformed_tool_use",
	} {
		assert.Equal(t, want, mapStopReason(reason), reason)
	}
}

func TestBuild_IgnoresToolSearch(t *testing.T) {
	t.Parallel()

	tool := llm.Tool{Name: "update", Parameters: json.RawMessage(`{"type":"object"}`)}
	deferred := tool
	deferred.DeferLoading = true
	eagerConfig, err := buildToolConfig(&llm.ChatCompletionRequest{Tools: []llm.Tool{tool}})
	require.NoError(t, err)
	deferredConfig, err := buildToolConfig(&llm.ChatCompletionRequest{Tools: []llm.Tool{deferred}})
	require.NoError(t, err)
	assert.Equal(t, eagerConfig, deferredConfig, "a deferred tool is sent as any other")

	user := llm.Message{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: "hi"}}}
	answer := llm.Message{Role: llm.RoleAssistant, Parts: []llm.Part{llm.TextPart{Text: "ok"}}}
	withBlocks := llm.Message{
		Role:  llm.RoleAssistant,
		Parts: []llm.Part{llm.OpaquePart{Provider: "anthropic", Raw: json.RawMessage(`{"type":"server_tool_use"}`)}, llm.TextPart{Text: "ok"}},
	}
	want, err := buildMessages([]llm.Message{user, answer})
	require.NoError(t, err)
	got, err := buildMessages([]llm.Message{user, withBlocks})
	require.NoError(t, err)
	assert.Equal(t, want, got, "another provider's blocks are left out")
}
