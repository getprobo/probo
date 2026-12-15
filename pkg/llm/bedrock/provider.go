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
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime/document"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime/types"
	smithyhttp "github.com/aws/smithy-go/transport/http"
	"go.probo.inc/probo/pkg/llm"
)

type (
	Provider struct {
		client *bedrockruntime.Client
	}

	Option func(*bedrockruntime.Options)
)

// ProviderName keys this provider's entry in
// llm.ChatCompletionRequest.ProviderOptions.
const ProviderName = "bedrock"

// WithBaseEndpoint overrides the Bedrock service endpoint URL.
func WithBaseEndpoint(url string) Option {
	return func(o *bedrockruntime.Options) { o.BaseEndpoint = &url }
}

func NewProvider(cfg aws.Config, opts ...Option) *Provider {
	fns := make([]func(*bedrockruntime.Options), len(opts))
	for i, o := range opts {
		fns[i] = func(bo *bedrockruntime.Options) { o(bo) }
	}

	client := bedrockruntime.NewFromConfig(cfg, fns...)

	return &Provider{client: client}
}

func (p *Provider) ChatCompletion(ctx context.Context, req *llm.ChatCompletionRequest) (*llm.ChatCompletionResponse, error) {
	fields, err := additionalFields(req)
	if err != nil {
		return nil, fmt.Errorf("cannot build Bedrock request: %w", err)
	}

	input := buildInput(req)
	input.AdditionalModelRequestFields = fields

	output, err := p.client.Converse(ctx, input)
	if err != nil {
		return nil, mapError(err)
	}

	return mapResponse(output, req.Model), nil
}

func (p *Provider) ChatCompletionStream(ctx context.Context, req *llm.ChatCompletionRequest) (llm.ChatCompletionStream, error) {
	fields, err := additionalFields(req)
	if err != nil {
		return nil, fmt.Errorf("cannot build Bedrock request: %w", err)
	}

	system, messages := buildSystem(req.Messages)

	input := &bedrockruntime.ConverseStreamInput{
		ModelId:                      aws.String(req.Model),
		Messages:                     buildMessages(messages),
		InferenceConfig:              buildInferenceConfig(req),
		AdditionalModelRequestFields: fields,
	}

	if len(system) > 0 {
		input.System = system
	}

	if len(req.Tools) > 0 && (req.ToolChoice == nil || req.ToolChoice.Type != llm.ToolChoiceNone) {
		input.ToolConfig = buildToolConfig(req)
	}

	output, err := p.client.ConverseStream(ctx, input)
	if err != nil {
		return nil, mapError(err)
	}

	return newBedrockStream(output.GetStream(), req.Model), nil
}

// additionalFields returns this provider's Body option as Bedrock's
// additional model request fields. Bedrock takes provider settings in
// the body, so a Headers option is an error rather than dropped.
func additionalFields(req *llm.ChatCompletionRequest) (document.Interface, error) {
	opts := req.ProviderOptions[ProviderName]
	if len(opts.Headers) > 0 {
		return nil, errors.New("headers are not supported, use Body for additional model request fields")
	}

	if len(opts.Body) == 0 {
		return nil, nil
	}

	return document.NewLazyDocument(opts.Body), nil
}

func buildInput(req *llm.ChatCompletionRequest) *bedrockruntime.ConverseInput {
	system, messages := buildSystem(req.Messages)

	input := &bedrockruntime.ConverseInput{
		ModelId:         aws.String(req.Model),
		Messages:        buildMessages(messages),
		InferenceConfig: buildInferenceConfig(req),
	}

	if len(system) > 0 {
		input.System = system
	}

	if len(req.Tools) > 0 && (req.ToolChoice == nil || req.ToolChoice.Type != llm.ToolChoiceNone) {
		input.ToolConfig = buildToolConfig(req)
	}

	return input
}

func buildInferenceConfig(req *llm.ChatCompletionRequest) *types.InferenceConfiguration {
	cfg := &types.InferenceConfiguration{}

	if req.MaxTokens != nil {
		v := int32(*req.MaxTokens)
		cfg.MaxTokens = &v
	}

	if req.Temperature != nil {
		v := float32(*req.Temperature)
		cfg.Temperature = &v
	}

	if req.TopP != nil {
		v := float32(*req.TopP)
		cfg.TopP = &v
	}

	if len(req.StopSequences) > 0 {
		cfg.StopSequences = req.StopSequences
	}

	return cfg
}

// buildSystem returns the system messages before any other, which make
// the system prompt, and the conversation after them. A blank one is
// left out, as Converse rejects a blank text block.
func buildSystem(messages []llm.Message) ([]types.SystemContentBlock, []llm.Message) {
	var system []types.SystemContentBlock

	for len(messages) > 0 && messages[0].Role == llm.RoleSystem {
		if text := messages[0].Text(); strings.TrimSpace(text) != "" {
			system = append(system, &types.SystemContentBlockMemberText{Value: text})
		}

		messages = messages[1:]
	}

	return system, messages
}

// buildMessages keeps a later system message in its place as user text,
// since Converse takes system text only at the start. The text joins the
// next user turn, or else the one before it, or else takes a turn of its
// own. One between a tool call and its results goes after the results,
// which must come first.
func buildMessages(messages []llm.Message) []types.Message {
	var (
		out    []types.Message
		system []types.ContentBlock
	)

	flushSystem := func() {
		if len(system) == 0 {
			return
		}

		if n := len(out); n > 0 && out[n-1].Role == types.ConversationRoleUser {
			out[n-1].Content = append(out[n-1].Content, system...)
		} else {
			out = append(out, types.Message{Role: types.ConversationRoleUser, Content: system})
		}

		system = nil
	}

	for _, msg := range messages {
		switch msg.Role {
		case llm.RoleSystem:
			// A blank reminder says nothing.
			if text := msg.Text(); strings.TrimSpace(text) != "" {
				system = append(system, &types.ContentBlockMemberText{Value: llm.SystemReminder(text)})
			}
		case llm.RoleUser:
			content := system
			system = nil

			for _, p := range msg.Parts {
				if tp, ok := p.(llm.TextPart); ok {
					content = append(content, &types.ContentBlockMemberText{Value: tp.Text})
				}
			}

			out = append(
				out, types.Message{
					Role:    types.ConversationRoleUser,
					Content: content,
				},
			)

		case llm.RoleAssistant:
			flushSystem()

			var content []types.ContentBlock
			if text := msg.Text(); text != "" {
				content = append(content, &types.ContentBlockMemberText{Value: text})
			}

			for _, tc := range msg.ToolCalls {
				var input any

				_ = json.Unmarshal([]byte(tc.Function.Arguments), &input)
				content = append(
					content,
					&types.ContentBlockMemberToolUse{
						Value: types.ToolUseBlock{
							ToolUseId: aws.String(tc.ID),
							Name:      aws.String(tc.Function.Name),
							Input:     document.NewLazyDocument(input),
						},
					},
				)
			}

			out = append(
				out, types.Message{
					Role:    types.ConversationRoleAssistant,
					Content: content,
				},
			)

		case llm.RoleTool:
			out = append(out, types.Message{
				Role: types.ConversationRoleUser,
				Content: []types.ContentBlock{
					&types.ContentBlockMemberToolResult{
						Value: types.ToolResultBlock{
							ToolUseId: aws.String(msg.ToolCallID),
							Content: []types.ToolResultContentBlock{
								&types.ToolResultContentBlockMemberText{Value: msg.Text()},
							},
						},
					},
				},
			})
		}
	}

	flushSystem()

	return out
}

func buildToolConfig(req *llm.ChatCompletionRequest) *types.ToolConfiguration {
	config := &types.ToolConfiguration{}

	tools := make([]types.Tool, len(req.Tools))
	for i, t := range req.Tools {
		spec := types.ToolSpecification{
			Name:        aws.String(t.Name),
			Description: aws.String(t.Description),
		}
		if t.Parameters != nil {
			var schema any

			_ = json.Unmarshal(t.Parameters, &schema)
			spec.InputSchema = &types.ToolInputSchemaMemberJson{
				Value: document.NewLazyDocument(schema),
			}
		}

		tools[i] = &types.ToolMemberToolSpec{Value: spec}
	}

	config.Tools = tools

	if req.ToolChoice != nil {
		config.ToolChoice = buildToolChoice(req.ToolChoice)
	}

	return config
}

func buildToolChoice(tc *llm.ToolChoice) types.ToolChoice {
	switch tc.Type {
	case llm.ToolChoiceAuto:
		return &types.ToolChoiceMemberAuto{Value: types.AutoToolChoice{}}
	case llm.ToolChoiceRequired:
		return &types.ToolChoiceMemberAny{Value: types.AnyToolChoice{}}
	case llm.ToolChoiceFunction:
		return &types.ToolChoiceMemberTool{
			Value: types.SpecificToolChoice{
				Name: aws.String(tc.Function),
			},
		}
	case llm.ToolChoiceNone:
		// Bedrock doesn't have a "none" tool choice; omit tools instead.
		return nil
	default:
		return nil
	}
}

// mapUsage counts cached tokens in the input, which Converse reports
// apart.
func mapUsage(u *types.TokenUsage) llm.Usage {
	read := int(aws.ToInt32(u.CacheReadInputTokens))
	write := int(aws.ToInt32(u.CacheWriteInputTokens))

	return llm.Usage{
		InputTokens:           int(aws.ToInt32(u.InputTokens)) + read + write,
		OutputTokens:          int(aws.ToInt32(u.OutputTokens)),
		CacheReadInputTokens:  read,
		CacheWriteInputTokens: write,
	}
}

func mapResponse(output *bedrockruntime.ConverseOutput, model string) *llm.ChatCompletionResponse {
	resp := &llm.ChatCompletionResponse{
		Model:        model,
		FinishReason: mapStopReason(output.StopReason),
		Message: llm.Message{
			Role: llm.RoleAssistant,
		},
	}

	if output.Usage != nil {
		resp.Usage = mapUsage(output.Usage)
	}

	// Extract message content from the response output union.
	if msgOutput, ok := output.Output.(*types.ConverseOutputMemberMessage); ok {
		for _, block := range msgOutput.Value.Content {
			switch b := block.(type) {
			case *types.ContentBlockMemberText:
				resp.Message.Parts = append(resp.Message.Parts, llm.TextPart{Text: b.Value})
			case *types.ContentBlockMemberToolUse:
				var args any
				if b.Value.Input != nil {
					_ = b.Value.Input.UnmarshalSmithyDocument(&args)
				}

				argsJSON, _ := json.Marshal(args)
				resp.Message.ToolCalls = append(resp.Message.ToolCalls, llm.ToolCall{
					ID: aws.ToString(b.Value.ToolUseId),
					Function: llm.FunctionCall{
						Name:      aws.ToString(b.Value.Name),
						Arguments: string(argsJSON),
					},
				})
			}
		}
	}

	return resp
}

// mapStopReason passes a reason it does not know on as it is, so the
// caller does not take what may be a partial answer for a whole one.
func mapStopReason(reason types.StopReason) llm.FinishReason {
	switch reason {
	case types.StopReasonEndTurn, types.StopReasonStopSequence:
		return llm.FinishReasonStop
	case types.StopReasonMaxTokens:
		return llm.FinishReasonLength
	case types.StopReasonToolUse:
		return llm.FinishReasonToolCalls
	case types.StopReasonContentFiltered, types.StopReasonGuardrailIntervened:
		return llm.FinishReasonContentFilter
	case types.StopReasonModelContextWindowExceeded:
		return llm.FinishReasonContextExceeded
	default:
		return llm.FinishReason(reason)
	}
}

func mapError(err error) error {
	// A stream reports its failures as bare exceptions, with no HTTP
	// response to read a status from.
	if _, ok := errors.AsType[*types.ThrottlingException](err); ok {
		return &llm.ErrRateLimit{Err: err}
	}

	if _, ok := errors.AsType[*types.ServiceUnavailableException](err); ok {
		return &llm.ErrOverloaded{Err: err}
	}

	if _, ok := errors.AsType[*types.InternalServerException](err); ok {
		return &llm.ErrServer{Err: err}
	}

	if _, ok := errors.AsType[*types.ModelStreamErrorException](err); ok {
		return &llm.ErrServer{Err: err}
	}

	respErr, ok := errors.AsType[*smithyhttp.ResponseError](err)
	if !ok {
		msg := err.Error()
		if strings.Contains(msg, "throttling") || strings.Contains(msg, "ThrottlingException") {
			return &llm.ErrRateLimit{Err: err}
		}

		return err
	}

	switch respErr.HTTPStatusCode() {
	case 429:
		return &llm.ErrRateLimit{Err: err}
	case 401, 403:
		return &llm.ErrAuthentication{Err: err}
	case 503:
		return &llm.ErrOverloaded{RetryAfter: llm.ParseRetryAfter(respErr.Response.Response), Err: err}
	case 400:
		msg := err.Error()
		if strings.Contains(msg, "context") || strings.Contains(msg, "token") {
			return &llm.ErrContextLength{Err: err}
		}

		return err
	default:
		if respErr.HTTPStatusCode() >= 500 {
			return &llm.ErrServer{RetryAfter: llm.ParseRetryAfter(respErr.Response.Response), Err: err}
		}

		return err
	}
}

// bedrockStream adapts a Bedrock ConverseStream to our ChatCompletionStream interface.
type bedrockStream struct {
	eventStream *bedrockruntime.ConverseStreamEventStream
	events      <-chan types.ConverseStreamOutput
	current     llm.ChatCompletionStreamEvent
	err         error
	model       string
	modelSent   bool
	toolIndex   int
	inToolUse   bool
}

func newBedrockStream(eventStream *bedrockruntime.ConverseStreamEventStream, model string) *bedrockStream {
	return &bedrockStream{
		eventStream: eventStream,
		events:      eventStream.Events(),
		model:       model,
	}
}

func (s *bedrockStream) Next() bool {
	for event := range s.events {
		mapped, ok := s.mapEvent(event)
		if ok {
			if !s.modelSent {
				mapped.Model = s.model
				s.modelSent = true
			}

			s.current = mapped

			return true
		}
	}

	if err := s.eventStream.Err(); err != nil {
		s.err = mapError(err)
	}

	return false
}

func (s *bedrockStream) Event() llm.ChatCompletionStreamEvent {
	return s.current
}

func (s *bedrockStream) Err() error {
	return s.err
}

func (s *bedrockStream) Close() error {
	return s.eventStream.Close()
}

func (s *bedrockStream) mapEvent(event types.ConverseStreamOutput) (llm.ChatCompletionStreamEvent, bool) {
	switch e := event.(type) {
	case *types.ConverseStreamOutputMemberContentBlockStart:
		if start, ok := e.Value.Start.(*types.ContentBlockStartMemberToolUse); ok {
			s.inToolUse = true

			return llm.ChatCompletionStreamEvent{
				Delta: llm.MessageDelta{
					ToolCalls: []llm.ToolCallDelta{{
						Index: s.toolIndex,
						ID:    aws.ToString(start.Value.ToolUseId),
						Name:  aws.ToString(start.Value.Name),
					}},
				},
			}, true
		}

		s.inToolUse = false

		return llm.ChatCompletionStreamEvent{}, false

	case *types.ConverseStreamOutputMemberContentBlockDelta:
		switch d := e.Value.Delta.(type) {
		case *types.ContentBlockDeltaMemberText:
			return llm.ChatCompletionStreamEvent{
				Delta: llm.MessageDelta{Content: d.Value},
			}, true
		case *types.ContentBlockDeltaMemberToolUse:
			return llm.ChatCompletionStreamEvent{
				Delta: llm.MessageDelta{
					ToolCalls: []llm.ToolCallDelta{{
						Index:     s.toolIndex,
						Arguments: aws.ToString(d.Value.Input),
					}},
				},
			}, true
		}

		return llm.ChatCompletionStreamEvent{}, false

	case *types.ConverseStreamOutputMemberContentBlockStop:
		if s.inToolUse {
			s.toolIndex++
			s.inToolUse = false
		}

		return llm.ChatCompletionStreamEvent{}, false

	case *types.ConverseStreamOutputMemberMessageStop:
		fr := mapStopReason(e.Value.StopReason)

		return llm.ChatCompletionStreamEvent{
			FinishReason: &fr,
		}, true

	case *types.ConverseStreamOutputMemberMetadata:
		if e.Value.Usage != nil {
			return llm.ChatCompletionStreamEvent{
				Usage: new(mapUsage(e.Value.Usage)),
			}, true
		}

		return llm.ChatCompletionStreamEvent{}, false

	default:
		return llm.ChatCompletionStreamEvent{}, false
	}
}
