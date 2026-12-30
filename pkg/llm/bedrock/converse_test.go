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
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/llm"
)

func TestProvider_IAMAndEvidence(t *testing.T) {
	t.Parallel()

	const model = "arn:aws:bedrock:us-east-1:123456789012:inference-profile/us.anthropic.claude-haiku-4-5-20251001-v1:0"

	for _, stream := range []bool{false, true} {
		t.Run(
			fmt.Sprintf("stream=%t", stream),
			func(t *testing.T) {
				t.Parallel()

				op := "converse"
				if stream {
					op = "converse-stream"
				}

				server := httptest.NewServer(
					http.HandlerFunc(
						func(w http.ResponseWriter, r *http.Request) {
							assert.Equal(t, "/model/"+model+"/"+op, r.URL.Path)
							assert.Contains(t, r.URL.EscapedPath(), "inference-profile%2Fus.anthropic.")
							assert.Contains(t, r.Header.Get("Authorization"), "AWS4-HMAC-SHA256 Credential=role/")
							assert.Contains(t, r.Header.Get("Authorization"), "/us-east-1/bedrock/aws4_request")
							assert.Equal(t, "session", r.Header.Get("X-Amz-Security-Token"))

							var body map[string]json.RawMessage
							assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
							assert.JSONEq(
								t,
								`[{"role":"user","content":[
									{"text":"Describe this evidence."},
									{"document":{"name":"Document 1","format":"pdf","source":{"bytes":"cGRm"}}},
									{"document":{"name":"Document 2","format":"csv","source":{"bytes":"YSxi"}}},
									{"document":{"name":"Document 3","format":"csv","source":{"bytes":"YSxi"}}},
									{"image":{"format":"png","source":{"bytes":"cG5n"}}}
								]}]`,
								string(body["messages"]),
							)

							w.Header().Set("Content-Type", "application/json")

							if stream {
								w.Header().Set("X-Amzn-Errortype", "AccessDeniedException")
								w.WriteHeader(http.StatusForbidden)
								_, err := io.WriteString(w, `{"message":"not enabled"}`)
								assert.NoError(t, err)

								return
							}

							_, err := io.WriteString(
								w,
								`{"stopReason":"end_turn","output":{"message":{"role":"assistant","content":[{"text":"Evidence received"}]}}}`,
							)
							assert.NoError(t, err)
						},
					),
				)
				t.Cleanup(server.Close)

				p := NewProvider(
					aws.Config{
						Region:       "us-east-1",
						Credentials:  credentials.NewStaticCredentialsProvider("role", "secret", "session"),
						BaseEndpoint: new("https://storage.invalid"),
					},
					WithIAM(server.URL),
				)
				req := &llm.ChatCompletionRequest{
					Model: model,
					Messages: []llm.Message{{
						Role: llm.RoleUser,
						Parts: []llm.Part{
							llm.TextPart{Text: "Describe this evidence."},
							llm.FilePart{MimeType: "application/pdf", Data: "cGRm", Filename: "untrusted.file_name.pdf"},
							llm.FilePart{MimeType: "application/csv; charset=utf-8", Data: "YSxi"},
							llm.FilePart{MimeType: "text/csv", Data: "YSxi"},
							llm.FilePart{MimeType: "image/png", Data: "cG5n"},
						},
					}},
				}

				if stream {
					_, err := p.ChatCompletionStream(t.Context(), req)
					require.ErrorContains(t, err, model)
					require.ErrorContains(t, err, "in us-east-1")
					assert.ErrorAs(t, err, new(*llm.ErrAuthentication))

					return
				}

				reply, err := p.ChatCompletion(t.Context(), req)
				require.NoError(t, err)
				assert.Equal(t, "Evidence received", reply.Message.Text())
				assert.Equal(t, llm.FinishReasonStop, reply.FinishReason)
			},
		)
	}
}

func TestBuildInput_RejectsInvalidFiles(t *testing.T) {
	t.Parallel()

	for _, part := range []llm.Part{
		llm.FilePart{MimeType: "application/pdf", Data: "not base64"},
		llm.FilePart{MimeType: "application/zip", Data: "cGRm"},
		llm.ImagePart{URL: "https://example.com/private"},
	} {
		_, err := buildInput(
			&llm.ChatCompletionRequest{
				Messages: []llm.Message{{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart{Text: "Describe"}, part}}},
			},
		)
		require.Error(t, err)
	}
}

func TestBuildInput_RejectsNonObjectSchema(t *testing.T) {
	t.Parallel()

	for _, schema := range []string{"", "{", "null", "[]", "true", "42", `"text"`} {
		_, err := buildInput(&llm.ChatCompletionRequest{
			ResponseFormat: &llm.ResponseFormat{
				Type:       llm.ResponseFormatJSONSchema,
				JSONSchema: &llm.JSONSchema{Schema: json.RawMessage(schema)},
			},
		})
		require.ErrorContains(t, err, "invalid JSON schema", "schema %q", schema)
	}
}

func TestBuildInput_NonClaudeModels(t *testing.T) {
	t.Parallel()

	for _, model := range []string{
		"amazon.nova-lite-v1:0",
		"arn:aws:bedrock:us-east-1:123456789012:application-inference-profile/abcdefghijkl",
	} {
		in, err := buildInput(&llm.ChatCompletionRequest{
			Model:       model,
			Thinking:    &llm.ThinkingConfig{Enabled: true, BudgetTokens: 2048},
			Effort:      llm.EffortHigh,
			MaxTokens:   new(4096),
			Temperature: new(0.25),
			TopP:        new(0.75),
		})
		require.NoError(t, err)
		assert.Nil(t, in.AdditionalModelRequestFields, model)
		assert.Nil(t, in.OutputConfig, model)
		assert.Equal(t, new(float32(0.25)), in.InferenceConfig.Temperature, model)
		assert.Equal(t, new(float32(0.75)), in.InferenceConfig.TopP, model)
	}
}

func TestBuildInput_Vetting(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		model  string
		want   string
		effort *string
	}{
		{"us.anthropic.claude-haiku-4-5-20251001-v1:0", `{"thinking":{"type":"enabled","budget_tokens":3072}}`, nil},
		{"global.anthropic.claude-opus-4-7", `{"thinking":{"type":"adaptive"}}`, new("high")},
		{"arn:aws:bedrock:us-east-1:123456789012:inference-profile/global.anthropic.claude-opus-4-7", `{"thinking":{"type":"adaptive"}}`, new("high")},
	} {
		req := &llm.ChatCompletionRequest{
			Model:       tt.model,
			MaxTokens:   new(4096),
			Temperature: new(0.1),
			TopP:        new(0.9),
			Effort:      llm.EffortHigh,
			Thinking:    &llm.ThinkingConfig{Enabled: true, BudgetTokens: 40000},
			ResponseFormat: &llm.ResponseFormat{
				Type: llm.ResponseFormatJSONSchema,
				JSONSchema: &llm.JSONSchema{
					Name:   "assessment",
					Schema: json.RawMessage(`{"type":"object","properties":{},"additionalProperties":false}`),
				},
			},
		}

		in, err := buildInput(req)
		require.NoError(t, err)
		assert.Nil(t, in.InferenceConfig.Temperature)
		assert.Nil(t, in.InferenceConfig.TopP)
		require.NotNil(t, in.AdditionalModelRequestFields)
		fields, err := in.AdditionalModelRequestFields.MarshalSmithyDocument()
		require.NoError(t, err)
		assert.JSONEq(t, tt.want, string(fields))
		require.NotNil(t, in.OutputConfig)
		assert.Equal(t, tt.effort, in.OutputConfig.Effort)

		schema := in.OutputConfig.TextFormat.Structure.(*types.OutputFormatStructureMemberJsonSchema).Value
		assert.Equal(t, "assessment", *schema.Name)
		assert.JSONEq(t, string(req.ResponseFormat.JSONSchema.Schema), *schema.Schema)
	}
}

func TestBuildMessages_ParallelToolsWithThinking(t *testing.T) {
	t.Parallel()

	answer := llm.Message{
		Role: llm.RoleAssistant,
		Parts: []llm.Part{
			llm.ThinkingPart{Text: "synthetic", Signature: "signed", Provider: ProviderName},
			llm.ToolCallPart{ID: "first"},
			llm.TextPart{Text: "next"},
			llm.ThinkingPart{Provider: ProviderName, Redacted: true, Signature: "YWJj"},
		},
		ToolCalls: []llm.ToolCall{
			{ID: "first", Function: llm.FunctionCall{Name: "lookup", Arguments: "{}"}},
			{ID: "second", Function: llm.FunctionCall{Name: "lookup", Arguments: "{}"}},
		},
	}
	messages, err := buildMessages(
		[]llm.Message{
			answer,
			{Role: llm.RoleTool, ToolCallID: "first", Parts: []llm.Part{llm.TextPart{Text: "one"}}},
			{Role: llm.RoleTool, ToolCallID: "second", IsError: true, Parts: []llm.Part{llm.TextPart{Text: "failed"}}},
		},
	)
	require.NoError(t, err)
	require.Len(t, messages, 2)

	blocks := messages[0].Content
	require.Len(t, blocks, 5)
	reasoning := blocks[0].(*types.ContentBlockMemberReasoningContent).Value
	assert.Equal(t, "signed", *reasoning.(*types.ReasoningContentBlockMemberReasoningText).Value.Signature)
	assert.Equal(t, "first", *blocks[1].(*types.ContentBlockMemberToolUse).Value.ToolUseId)
	assert.Equal(t, "next", blocks[2].(*types.ContentBlockMemberText).Value)
	redacted := blocks[3].(*types.ContentBlockMemberReasoningContent).Value
	assert.Equal(t, []byte("abc"), redacted.(*types.ReasoningContentBlockMemberRedactedContent).Value)
	assert.Equal(t, "second", *blocks[4].(*types.ContentBlockMemberToolUse).Value.ToolUseId)
	require.Len(t, messages[1].Content, 2)
	assert.Equal(t, types.ToolResultStatusError, messages[1].Content[1].(*types.ContentBlockMemberToolResult).Value.Status)

	answer.ToolCalls[1].Function.Arguments = "{"
	_, err = buildMessages([]llm.Message{answer})
	require.Error(t, err)
}

func TestBedrockStream_ThinkingAndInvalidToolInput(t *testing.T) {
	t.Parallel()

	s := &bedrockStream{started: true}
	event, ok := s.mapEvent(
		&types.ConverseStreamOutputMemberContentBlockDelta{
			Value: types.ContentBlockDeltaEvent{
				ContentBlockIndex: new(int32(2)),
				Delta: &types.ContentBlockDeltaMemberReasoningContent{
					Value: &types.ReasoningContentBlockDeltaMemberSignature{Value: "signed"},
				},
			},
		},
	)
	require.True(t, ok)
	assert.Equal(t, 2, event.Delta.BlockIndex)
	assert.Equal(t, ProviderName, event.Delta.ThinkingProvider)
	assert.Equal(t, "signed", event.Delta.ThinkingSignature)

	s.mapEvent(
		&types.ConverseStreamOutputMemberContentBlockDelta{
			Value: types.ContentBlockDeltaEvent{
				Delta: &types.ContentBlockDeltaMemberToolUse{Value: types.ToolUseBlockDelta{Input: new("{}")}},
			},
		},
	)
	require.Error(t, s.Err())
}
