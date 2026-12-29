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
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime/document"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime/types"
	smithyhttp "github.com/aws/smithy-go/transport/http"
	"go.probo.inc/probo/pkg/llm"
	"go.probo.inc/probo/pkg/llm/internal/claude"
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

// WithIAM signs requests with the SDK credential chain. Neither a
// process-wide bearer token nor an SDK endpoint override may redirect
// a server configured for IAM. An empty endpoint uses the AWS resolver.
func WithIAM(endpoint string) Option {
	return func(o *bedrockruntime.Options) {
		o.BearerAuthTokenProvider = nil
		o.AuthSchemePreference = []string{"sigv4"}

		o.BaseEndpoint = nil
		if endpoint != "" {
			o.BaseEndpoint = &endpoint
		}
	}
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
	input, err := buildInput(req)
	if err != nil {
		return nil, fmt.Errorf("cannot build Bedrock request: %w", err)
	}

	output, err := p.client.Converse(ctx, input)
	if err != nil {
		return nil, modelError(req.Model, p.client.Options().Region, err)
	}

	return mapResponse(output, req.Model)
}

func (p *Provider) ChatCompletionStream(ctx context.Context, req *llm.ChatCompletionRequest) (llm.ChatCompletionStream, error) {
	input, err := buildInput(req)
	if err != nil {
		return nil, fmt.Errorf("cannot build Bedrock streaming request: %w", err)
	}

	output, err := p.client.ConverseStream(
		ctx,
		&bedrockruntime.ConverseStreamInput{
			ModelId:                      input.ModelId,
			Messages:                     input.Messages,
			System:                       input.System,
			InferenceConfig:              input.InferenceConfig,
			AdditionalModelRequestFields: input.AdditionalModelRequestFields,
			ToolConfig:                   input.ToolConfig,
			OutputConfig:                 input.OutputConfig,
		},
	)
	if err != nil {
		return nil, modelError(req.Model, p.client.Options().Region, err)
	}

	return newBedrockStream(output.GetStream(), req.Model, p.client.Options().Region), nil
}

func modelError(model, region string, err error) error {
	return fmt.Errorf("cannot invoke Bedrock model %q in %s: %w", model, region, mapError(err))
}

// additionalFields returns this provider's Body option as Bedrock's
// additional model request fields. Bedrock takes provider settings in
// the body, so a Headers option is an error rather than dropped.
func additionalFields(req *llm.ChatCompletionRequest) (document.Interface, error) {
	opts := req.ProviderOptions[ProviderName]
	if len(opts.Headers) > 0 {
		return nil, errors.New("headers are not supported, use Body for additional model request fields")
	}

	body := opts.Body
	if t := req.Thinking; t != nil && t.Enabled {
		if _, exists := body["thinking"]; exists {
			return nil, errors.New("cannot set thinking twice")
		}

		profile := claude.ProfileFor(req.Model)
		thinking := map[string]any{}

		switch {
		case profile.Adaptive && (!profile.Budget || t.BudgetTokens <= 0):
			thinking["type"] = "adaptive"
		case req.MaxTokens != nil:
			budget, ok := claude.ResolveThinkingBudget(*req.MaxTokens, t)
			if !ok {
				return nil, errors.New("cannot fit the thinking budget into max tokens")
			}

			thinking["type"] = "enabled"
			thinking["budget_tokens"] = budget
		default:
			return nil, errors.New("cannot enable budgeted thinking without max tokens")
		}

		if t.Display != "" {
			thinking["display"] = string(t.Display)
		}

		body = map[string]any{"thinking": thinking}
		maps.Copy(body, opts.Body)
	}

	if len(body) == 0 {
		return nil, nil
	}

	return document.NewLazyDocument(body), nil
}

func buildInput(req *llm.ChatCompletionRequest) (*bedrockruntime.ConverseInput, error) {
	fields, err := additionalFields(req)
	if err != nil {
		return nil, fmt.Errorf("cannot build model fields: %w", err)
	}

	system, rest := buildSystem(req.Messages)

	messages, err := buildMessages(rest)
	if err != nil {
		return nil, fmt.Errorf("cannot convert messages: %w", err)
	}

	input := &bedrockruntime.ConverseInput{
		ModelId:                      aws.String(req.Model),
		Messages:                     messages,
		System:                       system,
		InferenceConfig:              buildInferenceConfig(req),
		AdditionalModelRequestFields: fields,
	}

	if len(req.Tools) > 0 && (req.ToolChoice == nil || req.ToolChoice.Type != llm.ToolChoiceNone) {
		input.ToolConfig, err = buildToolConfig(req)
		if err != nil {
			return nil, fmt.Errorf("cannot configure tools: %w", err)
		}
	}

	// Vetting agents use a schema to extract their assessment.
	if f := req.ResponseFormat; f != nil && f.Type != llm.ResponseFormatText {
		if f.Type != llm.ResponseFormatJSONSchema || f.JSONSchema == nil || !json.Valid(f.JSONSchema.Schema) {
			return nil, errors.New("invalid JSON schema for Bedrock structured output")
		}

		schema := types.JsonSchemaDefinition{Schema: new(string(f.JSONSchema.Schema))}
		if f.JSONSchema.Name != "" {
			schema.Name = &f.JSONSchema.Name
		}

		if f.JSONSchema.Description != "" {
			schema.Description = &f.JSONSchema.Description
		}

		input.OutputConfig = &types.OutputConfig{
			TextFormat: &types.OutputFormat{
				Type:      types.OutputFormatTypeJsonSchema,
				Structure: &types.OutputFormatStructureMemberJsonSchema{Value: schema},
			},
		}
	}

	if effort := claude.ProfileFor(req.Model).Effort(req.Effort); effort != "" {
		if input.OutputConfig == nil {
			input.OutputConfig = &types.OutputConfig{}
		}

		input.OutputConfig.Effort = new(string(effort))
	}

	return input, nil
}

func buildInferenceConfig(req *llm.ChatCompletionRequest) *types.InferenceConfiguration {
	cfg := &types.InferenceConfiguration{}

	if req.MaxTokens != nil {
		v := int32(*req.MaxTokens)
		cfg.MaxTokens = &v
	}

	// Claude rejects sampling parameters with extended thinking.
	sampling := claude.ProfileFor(req.Model).Sampling && (req.Thinking == nil || !req.Thinking.Enabled)
	if req.Temperature != nil && sampling {
		v := float32(*req.Temperature)
		cfg.Temperature = &v
	}

	if req.TopP != nil && sampling {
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
func buildMessages(messages []llm.Message) ([]types.Message, error) {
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
			blocks, err := userBlocks(msg)
			if err != nil {
				return nil, fmt.Errorf("cannot build user content: %w", err)
			}

			out = append(out, types.Message{Role: types.ConversationRoleUser, Content: append(system, blocks...)})
			system = nil
		case llm.RoleAssistant:
			flushSystem()

			blocks, err := assistantBlocks(msg)
			if err != nil {
				return nil, fmt.Errorf("cannot build assistant content: %w", err)
			}

			out = append(out, types.Message{Role: types.ConversationRoleAssistant, Content: blocks})
		case llm.RoleTool:
			result, err := toolResult(msg)
			if err != nil {
				return nil, fmt.Errorf("cannot build tool result: %w", err)
			}

			// All results for a parallel tool call belong in one user turn.
			if len(out) == 0 || out[len(out)-1].Role != types.ConversationRoleUser {
				out = append(out, types.Message{Role: types.ConversationRoleUser})
			}

			last := &out[len(out)-1]
			last.Content = append(last.Content, &types.ContentBlockMemberToolResult{Value: result})
		default:
			return nil, fmt.Errorf("unsupported message role %q", msg.Role)
		}
	}

	flushSystem()

	return out, nil
}

func buildToolConfig(req *llm.ChatCompletionRequest) (*types.ToolConfiguration, error) {
	config := &types.ToolConfiguration{}

	for _, t := range req.Tools {
		var schema map[string]any
		if t.Parameters == nil {
			schema = map[string]any{"type": "object", "properties": map[string]any{}}
		} else {
			if err := json.Unmarshal(t.Parameters, &schema); err != nil || schema == nil {
				return nil, fmt.Errorf("cannot parse schema for tool %q", t.Name)
			}
		}

		spec := types.ToolSpecification{
			Name:        aws.String(t.Name),
			InputSchema: &types.ToolInputSchemaMemberJson{Value: document.NewLazyDocument(schema)},
		}
		if t.Description != "" {
			spec.Description = &t.Description
		}

		config.Tools = append(config.Tools, &types.ToolMemberToolSpec{Value: spec})
	}

	if req.ToolChoice != nil {
		config.ToolChoice = buildToolChoice(req.ToolChoice)
	}

	return config, nil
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

func mapResponse(output *bedrockruntime.ConverseOutput, model string) (*llm.ChatCompletionResponse, error) {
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

	msg, ok := output.Output.(*types.ConverseOutputMemberMessage)
	if !ok {
		return nil, errors.New("missing Bedrock response message")
	}

	for _, block := range msg.Value.Content {
		switch b := block.(type) {
		case *types.ContentBlockMemberText:
			resp.Message.Parts = append(resp.Message.Parts, llm.TextPart{Text: b.Value})
		case *types.ContentBlockMemberReasoningContent:
			part := llm.ThinkingPart{Provider: ProviderName}

			switch v := b.Value.(type) {
			case *types.ReasoningContentBlockMemberReasoningText:
				part.Text = aws.ToString(v.Value.Text)
				part.Signature = aws.ToString(v.Value.Signature)
			case *types.ReasoningContentBlockMemberRedactedContent:
				part.Redacted = true
				part.Signature = base64.StdEncoding.EncodeToString(v.Value)
			default:
				return nil, fmt.Errorf("unsupported Bedrock reasoning content %T", v)
			}

			resp.Message.Parts = append(resp.Message.Parts, part)
		case *types.ContentBlockMemberToolUse:
			id := aws.ToString(b.Value.ToolUseId)

			name := aws.ToString(b.Value.Name)
			if id == "" || name == "" || b.Value.Input == nil {
				return nil, errors.New("incomplete Bedrock tool call")
			}

			args, err := b.Value.Input.MarshalSmithyDocument()
			if err != nil {
				return nil, fmt.Errorf("cannot decode Bedrock tool arguments: %w", err)
			}

			if !validArguments(args) {
				return nil, errors.New("invalid Bedrock tool arguments")
			}

			resp.Message.Parts = append(resp.Message.Parts, llm.ToolCallPart{ID: id})
			resp.Message.ToolCalls = append(
				resp.Message.ToolCalls,
				llm.ToolCall{
					ID:       id,
					Function: llm.FunctionCall{Name: name, Arguments: string(args)},
				},
			)
		default:
			return nil, fmt.Errorf("unsupported Bedrock response content %T", b)
		}
	}

	return resp, nil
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
		if strings.Contains(msg, "context length") || strings.Contains(msg, "too many input tokens") {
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
	region      string
	stopped     bool
	redacted    []byte
	arguments   bytes.Buffer
	modelSent   bool
	toolIndex   int
	inToolUse   bool
}

func newBedrockStream(eventStream *bedrockruntime.ConverseStreamEventStream, model, region string) *bedrockStream {
	return &bedrockStream{
		eventStream: eventStream,
		events:      eventStream.Events(),
		model:       model,
		region:      region,
	}
}

func (s *bedrockStream) Next() bool {
	if s.err != nil {
		return false
	}

	for event := range s.events {
		mapped, ok := s.mapEvent(event)
		if s.err != nil {
			return false
		}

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
		s.err = modelError(s.model, s.region, err)
	} else if !s.stopped {
		s.err = errors.New("incomplete Bedrock stream without messageStop")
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
			if s.inToolUse || aws.ToString(start.Value.ToolUseId) == "" || aws.ToString(start.Value.Name) == "" {
				s.err = errors.New("invalid Bedrock tool call start")
				return llm.ChatCompletionStreamEvent{}, false
			}

			s.arguments.Reset()
			s.inToolUse = true

			return llm.ChatCompletionStreamEvent{
				Delta: llm.MessageDelta{
					BlockIndex: int(aws.ToInt32(e.Value.ContentBlockIndex)),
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
		delta := llm.MessageDelta{BlockIndex: int(aws.ToInt32(e.Value.ContentBlockIndex))}
		switch d := e.Value.Delta.(type) {
		case *types.ContentBlockDeltaMemberText:
			delta.Content = d.Value
		case *types.ContentBlockDeltaMemberReasoningContent:
			delta.ThinkingProvider = ProviderName

			switch v := d.Value.(type) {
			case *types.ReasoningContentBlockDeltaMemberText:
				delta.Thinking = v.Value
			case *types.ReasoningContentBlockDeltaMemberSignature:
				delta.ThinkingSignature = v.Value
			case *types.ReasoningContentBlockDeltaMemberRedactedContent:
				s.redacted = append(s.redacted, v.Value...)
				return llm.ChatCompletionStreamEvent{}, false
			default:
				s.err = fmt.Errorf("unsupported Bedrock reasoning delta %T", v)
			}
		case *types.ContentBlockDeltaMemberToolUse:
			if !s.inToolUse {
				s.err = errors.New("unexpected Bedrock tool delta without a tool start")
				return llm.ChatCompletionStreamEvent{}, false
			}

			args := aws.ToString(d.Value.Input)
			s.arguments.WriteString(args)
			delta.ToolCalls = []llm.ToolCallDelta{{Index: s.toolIndex, Arguments: args}}
		default:
			s.err = fmt.Errorf("unsupported Bedrock content delta %T", d)
		}

		return llm.ChatCompletionStreamEvent{Delta: delta}, true

	case *types.ConverseStreamOutputMemberContentBlockStop:
		if s.inToolUse {
			if !validArguments(s.arguments.Bytes()) {
				s.err = errors.New("invalid streamed Bedrock tool arguments")
			}

			s.toolIndex++
			s.inToolUse = false
		}

		if len(s.redacted) > 0 {
			delta := llm.MessageDelta{
				BlockIndex:        int(aws.ToInt32(e.Value.ContentBlockIndex)),
				ThinkingSignature: base64.StdEncoding.EncodeToString(s.redacted),
				ThinkingProvider:  ProviderName,
				ThinkingRedacted:  true,
			}
			s.redacted = nil

			return llm.ChatCompletionStreamEvent{Delta: delta}, true
		}

		return llm.ChatCompletionStreamEvent{}, false

	case *types.ConverseStreamOutputMemberMessageStop:
		if s.inToolUse || len(s.redacted) > 0 || e.Value.StopReason == "" {
			s.err = errors.New("incomplete Bedrock message")
			return llm.ChatCompletionStreamEvent{}, false
		}

		s.stopped = true
		fr := mapStopReason(e.Value.StopReason)

		return llm.ChatCompletionStreamEvent{FinishReason: &fr}, true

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
