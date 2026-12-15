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
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
	"github.com/openai/openai-go/packages/param"
	"github.com/openai/openai-go/packages/ssestream"
	"github.com/openai/openai-go/responses"
	"github.com/openai/openai-go/shared"
	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/llm"
)

const (
	// ProviderName keys this provider's entry in
	// llm.ChatCompletionRequest.ProviderOptions.
	ProviderName = "openai"
)

type (
	Provider struct {
		client *openai.Client
		logger *log.Logger
		// warned holds the request changes already logged, so each is
		// logged once per model.
		warned sync.Map
	}

	// reasoningItem is replayed on the next turn since responses are not
	// stored. CallsBefore keeps its position relative to function calls.
	reasoningItem struct {
		ID               string `json:"id"`
		EncryptedContent string `json:"encrypted_content"`
		CallsBefore      int    `json:"calls_before,omitempty"`
	}

	Option func(*config)

	config struct {
		httpClient     *http.Client
		baseURL        string
		organization   string
		project        string
		requestTimeout time.Duration
		maxRetries     *int
		logger         *log.Logger
	}
)

func WithHTTPClient(c *http.Client) Option {
	return func(cfg *config) { cfg.httpClient = c }
}

func WithBaseURL(url string) Option {
	return func(cfg *config) { cfg.baseURL = url }
}

func WithOrganization(org string) Option {
	return func(cfg *config) { cfg.organization = org }
}

func WithProject(project string) Option {
	return func(cfg *config) { cfg.project = project }
}

func WithRequestTimeout(d time.Duration) Option {
	return func(cfg *config) { cfg.requestTimeout = d }
}

func WithMaxRetries(n int) Option {
	return func(cfg *config) { cfg.maxRetries = &n }
}

// WithLogger logs, once per model, each change made to fit a request to
// the model, such as a dropped temperature.
func WithLogger(l *log.Logger) Option {
	return func(cfg *config) { cfg.logger = l }
}

func NewProvider(apiKey string, opts ...Option) *Provider {
	cfg := config{logger: log.NewLogger(log.WithOutput(io.Discard))}
	for _, o := range opts {
		o(&cfg)
	}

	reqOpts := []option.RequestOption{
		option.WithAPIKey(apiKey),
	}

	if cfg.httpClient != nil {
		reqOpts = append(reqOpts, option.WithHTTPClient(cfg.httpClient))
	}

	if cfg.baseURL != "" {
		reqOpts = append(reqOpts, option.WithBaseURL(cfg.baseURL))
	}

	if cfg.organization != "" {
		reqOpts = append(reqOpts, option.WithOrganization(cfg.organization))
	}

	if cfg.project != "" {
		reqOpts = append(reqOpts, option.WithProject(cfg.project))
	}

	if cfg.requestTimeout > 0 {
		reqOpts = append(reqOpts, option.WithRequestTimeout(cfg.requestTimeout))
	}

	if cfg.maxRetries != nil {
		reqOpts = append(reqOpts, option.WithMaxRetries(*cfg.maxRetries))
	}

	client := openai.NewClient(reqOpts...)
	// openai-go appends per-request options onto this shared slice: clip
	// it so concurrent requests never write into the same array.
	client.Responses.Options = slices.Clip(client.Responses.Options)

	return &Provider{client: &client, logger: cfg.logger}
}

func (p *Provider) ChatCompletion(ctx context.Context, req *llm.ChatCompletionRequest) (*llm.ChatCompletionResponse, error) {
	params, changes, err := buildParams(req)
	if err != nil {
		return nil, fmt.Errorf("cannot build OpenAI response parameters: %w", err)
	}

	p.warn(ctx, req.Model, changes)

	response, err := p.client.Responses.New(ctx, params, requestOptions(req)...)
	if err != nil {
		return nil, mapError(err)
	}

	if response.Status == responses.ResponseStatusFailed {
		return nil, typeResponseError(
			response.Error.Code,
			fmt.Errorf("cannot complete OpenAI response: %s", response.Error.Message),
		)
	}

	return mapResponse(response), nil
}

func (p *Provider) ChatCompletionStream(ctx context.Context, req *llm.ChatCompletionRequest) (llm.ChatCompletionStream, error) {
	params, changes, err := buildParams(req)
	if err != nil {
		return nil, fmt.Errorf("cannot build OpenAI response parameters: %w", err)
	}

	p.warn(ctx, req.Model, changes)

	stream := p.client.Responses.NewStreaming(ctx, params, requestOptions(req)...)

	return &openaiStream{
		stream:      stream,
		toolIndexes: make(map[int64]int),
	}, nil
}

func (p *Provider) warn(ctx context.Context, model string, changes []string) {
	for _, change := range changes {
		if _, logged := p.warned.LoadOrStore(model+"\x00"+change, struct{}{}); !logged {
			p.logger.WarnCtx(
				ctx,
				"changed request to fit model",
				log.String("model", model),
				log.String("change", change),
			)
		}
	}
}

func requestOptions(req *llm.ChatCompletionRequest) []option.RequestOption {
	opts := req.ProviderOptions[ProviderName]
	reqOpts := make([]option.RequestOption, 0, len(opts.Headers)+len(opts.Body))

	// Sorted, so every request resolves keys that differ only in case
	// the same way.
	for _, key := range slices.Sorted(maps.Keys(opts.Headers)) {
		reqOpts = append(reqOpts, option.WithHeader(key, opts.Headers[key]))
	}

	// Sorted, so a field is set before a path inside it.
	for _, key := range slices.Sorted(maps.Keys(opts.Body)) {
		reqOpts = append(reqOpts, option.WithJSONSet(key, opts.Body[key]))
	}

	return reqOpts
}

// buildParams also returns the changes it made so the model takes the
// request.
func buildParams(req *llm.ChatCompletionRequest) (responses.ResponseNewParams, []string, error) {
	if len(req.StopSequences) > 0 {
		return responses.ResponseNewParams{}, nil, errors.New("stop sequences are not supported by OpenAI Responses API")
	}

	if req.FrequencyPenalty != nil {
		return responses.ResponseNewParams{}, nil, errors.New("frequency penalty is not supported by OpenAI Responses API")
	}

	if req.PresencePenalty != nil {
		return responses.ResponseNewParams{}, nil, errors.New("presence penalty is not supported by OpenAI Responses API")
	}

	params := responses.ResponseNewParams{
		Input: responses.ResponseNewParamsInputUnion{
			OfInputItemList: buildInput(req.Messages),
		},
		Model: shared.ResponsesModel(req.Model),
		Store: param.NewOpt(false),
	}

	if req.MaxTokens != nil {
		params.MaxOutputTokens = param.NewOpt(int64(*req.MaxTokens))
	}

	// Reasoning models such as GPT-6 reject sampling settings. A model the
	// registry does not know is judged by its name, as for effort, so a
	// gateway alias gets them as asked.
	var changes []string

	model, known := llm.DefaultRegistry().Lookup(req.Model)
	rejects := func(supported bool) bool {
		if known {
			return !supported
		}

		return isReasoningModel(req.Model)
	}

	if req.Temperature != nil {
		if rejects(model.Supports.Temperature) {
			changes = append(changes, "dropped temperature, which the model rejects")
		} else {
			params.Temperature = param.NewOpt(*req.Temperature)
		}
	}

	if req.TopP != nil {
		if rejects(model.Supports.TopP) {
			changes = append(changes, "dropped top_p, which the model rejects")
		} else {
			params.TopP = param.NewOpt(*req.TopP)
		}
	}

	if len(req.Tools) > 0 {
		tools, err := buildTools(req.Tools)
		if err != nil {
			return responses.ResponseNewParams{}, nil, fmt.Errorf("cannot build tools: %w", err)
		}

		params.Tools = tools
	}

	if req.ToolChoice != nil {
		params.ToolChoice = buildToolChoice(req.ToolChoice)
	}

	if req.ParallelToolCalls != nil {
		params.ParallelToolCalls = param.NewOpt(*req.ParallelToolCalls)
	}

	if req.ResponseFormat != nil {
		format, err := buildResponseFormat(req.ResponseFormat)
		if err != nil {
			return responses.ResponseNewParams{}, nil, fmt.Errorf("cannot build response format: %w", err)
		}

		params.Text.Format = format
	}

	effort := req.Effort
	if effort == "" && req.Thinking != nil && req.Thinking.Enabled {
		effort = budgetEffort(req.Thinking.BudgetTokens)
	}

	if effort != "" && isReasoningModel(req.Model) {
		// Not every reasoning model takes xhigh; high is the highest they
		// all take.
		if effort == llm.EffortXHigh || effort == llm.EffortMax {
			effort = llm.EffortHigh
		}

		params.Reasoning.Effort = shared.ReasoningEffort(effort)
	}

	return params, changes, nil
}

func buildInput(messages []llm.Message) responses.ResponseInputParam {
	input := make(responses.ResponseInputParam, 0, len(messages))

	for _, msg := range messages {
		switch msg.Role {
		case llm.RoleSystem:
			input = append(
				input,
				responses.ResponseInputItemParamOfMessage(
					msg.Text(),
					responses.EasyInputMessageRoleSystem,
				),
			)
		case llm.RoleUser:
			input = append(
				input,
				responses.ResponseInputItemParamOfMessage(
					buildUserContent(msg.Parts),
					responses.EasyInputMessageRoleUser,
				),
			)
		case llm.RoleAssistant:
			reasoning := reasoningItems(msg.Parts)

			input = append(input, buildReasoningInput(reasoning, 0, 1)...)

			if text := msg.Text(); text != "" {
				input = append(
					input,
					responses.ResponseInputItemParamOfMessage(
						text,
						responses.EasyInputMessageRoleAssistant,
					),
				)
			}

			for i, tc := range msg.ToolCalls {
				if i > 0 {
					input = append(input, buildReasoningInput(reasoning, i, i+1)...)
				}

				input = append(
					input,
					responses.ResponseInputItemParamOfFunctionCall(
						tc.Function.Arguments,
						tc.ID,
						tc.Function.Name,
					),
				)
			}

			input = append(
				input,
				buildReasoningInput(reasoning, max(len(msg.ToolCalls), 1), math.MaxInt)...,
			)
		case llm.RoleTool:
			input = append(
				input,
				responses.ResponseInputItemParamOfFunctionCallOutput(
					msg.ToolCallID,
					msg.Text(),
				),
			)
		}
	}

	return input
}

func reasoningItems(parts []llm.Part) []reasoningItem {
	var items []reasoningItem

	for _, part := range parts {
		thinking, ok := part.(llm.ThinkingPart)
		if !ok || thinking.Provider != ProviderName {
			continue
		}

		var decoded []reasoningItem
		if err := json.Unmarshal([]byte(thinking.Signature), &decoded); err != nil {
			continue
		}

		for _, item := range decoded {
			if item.ID != "" && item.EncryptedContent != "" {
				items = append(items, item)
			}
		}
	}

	return items
}

func buildReasoningInput(items []reasoningItem, from, to int) responses.ResponseInputParam {
	var input responses.ResponseInputParam

	for _, item := range items {
		if item.CallsBefore < from || item.CallsBefore >= to {
			continue
		}

		reasoning := responses.ResponseInputItemParamOfReasoning(
			item.ID,
			[]responses.ResponseReasoningItemSummaryParam{},
		)
		reasoning.OfReasoning.EncryptedContent = param.NewOpt(item.EncryptedContent)

		input = append(input, reasoning)
	}

	return input
}

func buildUserContent(parts []llm.Part) responses.ResponseInputMessageContentListParam {
	content := make(responses.ResponseInputMessageContentListParam, 0, len(parts))

	for _, part := range parts {
		switch part := part.(type) {
		case llm.TextPart:
			content = append(content, responses.ResponseInputContentParamOfInputText(part.Text))
		case llm.ImagePart:
			image := responses.ResponseInputImageParam{
				Detail:   responses.ResponseInputImageDetailAuto,
				ImageURL: param.NewOpt(part.URL),
			}
			content = append(content, responses.ResponseInputContentUnionParam{OfInputImage: &image})
		case llm.FilePart:
			content = append(content, buildFilePart(part))
		}
	}

	return content
}

func buildTools(tools []llm.Tool) ([]responses.ToolUnionParam, error) {
	out := make([]responses.ToolUnionParam, len(tools))
	for i, t := range tools {
		tool := responses.ToolParamOfFunction(t.Name, nil, strictSchema(t.Parameters))
		if t.Parameters != nil {
			if err := validateSchema(t.Parameters); err != nil {
				return nil, fmt.Errorf("cannot decode parameters of tool %q: %w", t.Name, err)
			}

			tool.OfFunction.SetExtraFields(map[string]any{"parameters": t.Parameters})
		}

		if t.Description != "" {
			tool.OfFunction.Description = param.NewOpt(t.Description)
		}

		out[i] = tool
	}

	return out, nil
}

func buildToolChoice(tc *llm.ToolChoice) responses.ResponseNewParamsToolChoiceUnion {
	switch tc.Type {
	case llm.ToolChoiceAuto:
		return responses.ResponseNewParamsToolChoiceUnion{
			OfToolChoiceMode: param.NewOpt(responses.ToolChoiceOptionsAuto),
		}
	case llm.ToolChoiceNone:
		return responses.ResponseNewParamsToolChoiceUnion{
			OfToolChoiceMode: param.NewOpt(responses.ToolChoiceOptionsNone),
		}
	case llm.ToolChoiceRequired:
		return responses.ResponseNewParamsToolChoiceUnion{
			OfToolChoiceMode: param.NewOpt(responses.ToolChoiceOptionsRequired),
		}
	case llm.ToolChoiceFunction:
		return responses.ResponseNewParamsToolChoiceUnion{
			OfFunctionTool: &responses.ToolChoiceFunctionParam{Name: tc.Function},
		}
	default:
		return responses.ResponseNewParamsToolChoiceUnion{}
	}
}

func buildResponseFormat(rf *llm.ResponseFormat) (responses.ResponseFormatTextConfigUnionParam, error) {
	switch rf.Type {
	case llm.ResponseFormatText:
		return responses.ResponseFormatTextConfigUnionParam{
			OfText: &shared.ResponseFormatTextParam{},
		}, nil
	case llm.ResponseFormatJSONObject:
		return responses.ResponseFormatTextConfigUnionParam{
			OfJSONObject: &shared.ResponseFormatJSONObjectParam{},
		}, nil
	case llm.ResponseFormatJSONSchema:
		if rf.JSONSchema != nil {
			format := responses.ResponseFormatTextJSONSchemaConfigParam{
				Name:   rf.JSONSchema.Name,
				Strict: param.NewOpt(rf.JSONSchema.Strict),
			}
			if rf.JSONSchema.Schema != nil {
				if err := validateSchema(rf.JSONSchema.Schema); err != nil {
					return responses.ResponseFormatTextConfigUnionParam{}, fmt.Errorf(
						"cannot decode JSON schema %q: %w",
						rf.JSONSchema.Name,
						err,
					)
				}

				format.SetExtraFields(map[string]any{"schema": rf.JSONSchema.Schema})
			}

			if rf.JSONSchema.Description != "" {
				format.Description = param.NewOpt(rf.JSONSchema.Description)
			}

			return responses.ResponseFormatTextConfigUnionParam{
				OfJSONSchema: &format,
			}, nil
		}

		return responses.ResponseFormatTextConfigUnionParam{}, nil
	default:
		return responses.ResponseFormatTextConfigUnionParam{}, nil
	}
}

// validateSchema checks a schema sent raw, keeping integer precision.
func validateSchema(schema json.RawMessage) error {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(schema, &object); err != nil {
		return fmt.Errorf("cannot unmarshal schema: %w", err)
	}

	if object == nil {
		return errors.New("schema must be a JSON object")
	}

	return nil
}

// strictSchema reports whether strict mode accepts schema. OpenAI refuses
// a strict tool unless every object in its schema is closed and requires
// all of its properties, and it accepts only some keywords. The schemas
// the engine generates qualify; an MCP server's often do not, and are
// sent non-strict: a strict tool OpenAI refuses fails the whole request,
// while a non-strict one only loses the guarantee on its arguments.
func strictSchema(schema json.RawMessage) bool {
	// Strict mode also wants an object at the root, where OpenAI takes a
	// root anyOf only non-strict.
	var root map[string]any
	if err := json.Unmarshal(schema, &root); err != nil || root["type"] != "object" {
		return false
	}

	return strictNode(root)
}

var (
	strictKeywords = map[string]bool{
		"$schema": true, "type": true, "description": true, "title": true,
		"default": true, "examples": true, "properties": true,
		"required": true, "additionalProperties": true, "items": true,
		"enum": true, "const": true, "anyOf": true, "$ref": true,
		"$defs": true, "definitions": true, "pattern": true, "format": true,
		"minLength": true, "maxLength": true, "minimum": true,
		"maximum": true, "exclusiveMinimum": true, "exclusiveMaximum": true,
		"multipleOf": true, "minItems": true, "maxItems": true,
	}

	strictFormats = []any{
		"date-time", "time", "date", "duration", "email", "hostname",
		"ipv4", "ipv6", "uuid",
	}
)

func strictNode(node map[string]any) bool {
	for key := range node {
		if !strictKeywords[key] {
			return false
		}
	}

	// Strict mode refuses a $ref with other keywords beside it, and a
	// node with no type, which would accept anything.
	if _, ok := node["$ref"]; ok {
		return len(node) == 1
	}

	if node["type"] == nil && node["anyOf"] == nil {
		return false
	}

	if format, ok := node["format"]; ok && !slices.Contains(strictFormats, format) {
		return false
	}

	types, _ := node["type"].([]any)
	properties, _ := node["properties"].(map[string]any)

	if properties != nil || node["type"] == "object" || slices.Contains(types, any("object")) {
		if node["additionalProperties"] != false {
			return false
		}

		required, _ := node["required"].([]any)
		for name := range properties {
			if !slices.Contains(required, any(name)) {
				return false
			}
		}
	}

	var children []any

	for _, key := range []string{"properties", "$defs", "definitions"} {
		schemas, _ := node[key].(map[string]any)
		for _, child := range schemas {
			children = append(children, child)
		}
	}

	anyOf, _ := node["anyOf"].([]any)
	children = append(children, anyOf...)

	if items, ok := node["items"]; ok {
		children = append(children, items)
	}

	for _, child := range children {
		if child, ok := child.(map[string]any); !ok || !strictNode(child) {
			return false
		}
	}

	return true
}

func mapResponse(response *responses.Response) *llm.ChatCompletionResponse {
	var parts []llm.Part
	if signature := reasoningSignature(response); signature != "" {
		parts = append(
			parts,
			llm.ThinkingPart{
				Signature: signature,
				Provider:  ProviderName,
			},
		)
	}

	parts = append(parts, llm.TextPart{Text: response.OutputText()})

	resp := &llm.ChatCompletionResponse{
		Model: string(response.Model),
		Message: llm.Message{
			Role:  llm.RoleAssistant,
			Parts: parts,
		},
		Usage:        mapUsage(response.Usage),
		FinishReason: mapFinishReason(response),
		StopDetails:  refusal(response),
	}

	for _, output := range response.Output {
		if output.Type == "function_call" {
			resp.Message.ToolCalls = append(
				resp.Message.ToolCalls,
				llm.ToolCall{
					ID: output.CallID,
					Function: llm.FunctionCall{
						Name:      output.Name,
						Arguments: output.Arguments,
					},
				},
			)
		}
	}

	return resp
}

func reasoningSignature(response *responses.Response) string {
	var (
		items []reasoningItem
		calls int
	)

	for _, output := range response.Output {
		switch {
		case output.Type == "function_call":
			calls++
		case output.Type == "reasoning" && output.EncryptedContent != "":
			items = append(
				items,
				reasoningItem{
					ID:               output.ID,
					EncryptedContent: output.EncryptedContent,
					CallsBefore:      calls,
				},
			)
		}
	}

	if len(items) == 0 {
		return ""
	}

	signature, err := json.Marshal(items)
	if err != nil {
		return ""
	}

	return string(signature)
}

func mapFinishReason(response *responses.Response) llm.FinishReason {
	// A refusal cut off by the output limit is still a refusal.
	if refusal(response) != nil {
		return llm.FinishReasonRefusal
	}

	if response.IncompleteDetails.Reason == "max_output_tokens" {
		return llm.FinishReasonLength
	}

	if response.IncompleteDetails.Reason == "content_filter" {
		return llm.FinishReasonContentFilter
	}

	for _, output := range response.Output {
		if output.Type == "function_call" {
			return llm.FinishReasonToolCalls
		}
	}

	return llm.FinishReasonStop
}

// refusal returns the model's refusal, if its answer has one.
func refusal(response *responses.Response) *llm.StopDetails {
	for _, output := range response.Output {
		for _, content := range output.Content {
			if content.Type == "refusal" {
				return &llm.StopDetails{Explanation: content.Refusal}
			}
		}
	}

	return nil
}

func buildFilePart(part llm.FilePart) responses.ResponseInputContentUnionParam {
	dataURL := (&url.URL{
		Scheme: "data",
		Opaque: part.MimeType + ";base64," + part.Data,
	}).String()

	if strings.HasPrefix(part.MimeType, "image/") {
		image := responses.ResponseInputImageParam{
			Detail:   responses.ResponseInputImageDetailAuto,
			ImageURL: param.NewOpt(dataURL),
		}

		return responses.ResponseInputContentUnionParam{OfInputImage: &image}
	}

	file := responses.ResponseInputFileParam{
		FileData: param.NewOpt(dataURL),
		Filename: param.NewOpt(part.Filename),
	}

	return responses.ResponseInputContentUnionParam{OfInputFile: &file}
}

// budgetEffort is the effort for a thinking budget.
func budgetEffort(budgetTokens int) llm.Effort {
	switch {
	case budgetTokens <= 1024:
		return llm.EffortLow
	case budgetTokens <= 8192:
		return llm.EffortMedium
	default:
		return llm.EffortHigh
	}
}

func isReasoningModel(model string) bool {
	if m, ok := llm.DefaultRegistry().Lookup(model); ok {
		return m.Supports.Reasoning
	}

	// A gateway may route by a provider-prefixed ID, such as
	// openai/gpt-6.3-nova.
	model = model[strings.LastIndex(model, "/")+1:]

	for _, prefix := range []string{"o1", "o3", "o4", "gpt-5", "gpt-6"} {
		if model == prefix || strings.HasPrefix(model, prefix+"-") || strings.HasPrefix(model, prefix+".") {
			return true
		}
	}

	return false
}

func mapError(err error) error {
	apiErr, ok := errors.AsType[*openai.Error](err)
	if !ok {
		return err
	}

	switch apiErr.StatusCode {
	case http.StatusTooManyRequests:
		// An exhausted quota also answers 429, but waiting does not
		// refill it. Its code varies: credit_balance_exhausted, for one.
		if apiErr.Type == "insufficient_quota" || apiErr.Code == "insufficient_quota" {
			return err
		}

		return &llm.ErrRateLimit{RetryAfter: llm.ParseRetryAfter(apiErr.Response), Err: err}
	case http.StatusUnauthorized:
		return &llm.ErrAuthentication{Err: err}
	case http.StatusBadRequest:
		if apiErr.Code == "context_length_exceeded" {
			return &llm.ErrContextLength{Err: err}
		}

		if apiErr.Code == "content_filter" {
			return &llm.ErrContentFilter{Err: err}
		}

		return err
	case http.StatusServiceUnavailable:
		return &llm.ErrOverloaded{RetryAfter: llm.ParseRetryAfter(apiErr.Response), Err: err}
	case http.StatusRequestTimeout, http.StatusConflict:
		// Transient too: the SDK retries them when its own retries are
		// on.
		return &llm.ErrServer{RetryAfter: llm.ParseRetryAfter(apiErr.Response), Err: err}
	default:
		if apiErr.StatusCode >= http.StatusInternalServerError {
			return &llm.ErrServer{RetryAfter: llm.ParseRetryAfter(apiErr.Response), Err: err}
		}

		return err
	}
}

type openaiStream struct {
	stream      *ssestream.Stream[responses.ResponseStreamEventUnion]
	current     llm.ChatCompletionStreamEvent
	toolIndexes map[int64]int
	err         error
}

func (s *openaiStream) Next() bool {
	if s.err != nil {
		return false
	}

	for s.stream.Next() {
		event, ok := s.mapEvent(s.stream.Current())
		if s.err != nil {
			return false
		}

		if !ok {
			continue
		}

		s.current = event

		return true
	}

	return false
}

func (s *openaiStream) Event() llm.ChatCompletionStreamEvent {
	return s.current
}

func (s *openaiStream) Err() error {
	if s.err != nil {
		return s.err
	}

	err := s.stream.Err()
	if err == nil {
		return nil
	}

	// openai-go reads an error event that nests its error before this
	// stream sees the event, and reports it as plain text.
	if body, ok := strings.CutPrefix(err.Error(), "received error while streaming: "); ok {
		var event struct {
			Type    string `json:"type"`
			Code    string `json:"code"`
			Message string `json:"message"`
		}
		if json.Unmarshal([]byte(body), &event) == nil {
			code := event.Code
			if code == "" {
				code = event.Type
			}

			return typeResponseError(
				responses.ResponseErrorCode(code),
				fmt.Errorf("cannot stream OpenAI response: %s", cmp.Or(event.Message, body)),
			)
		}
	}

	return mapError(err)
}

func (s *openaiStream) Close() error {
	return s.stream.Close()
}

func (s *openaiStream) mapEvent(raw responses.ResponseStreamEventUnion) (llm.ChatCompletionStreamEvent, bool) {
	switch event := raw.AsAny().(type) {
	case responses.ResponseCreatedEvent:
		return llm.ChatCompletionStreamEvent{
			Model: string(event.Response.Model),
		}, true
	case responses.ResponseTextDeltaEvent:
		return llm.ChatCompletionStreamEvent{
			Delta: llm.MessageDelta{Content: event.Delta},
		}, true
	case responses.ResponseOutputItemAddedEvent:
		if event.Item.Type != "function_call" {
			return llm.ChatCompletionStreamEvent{}, false
		}

		toolIndex := len(s.toolIndexes)
		s.toolIndexes[event.OutputIndex] = toolIndex

		return llm.ChatCompletionStreamEvent{
			Delta: llm.MessageDelta{
				ToolCalls: []llm.ToolCallDelta{
					{
						Index: toolIndex,
						ID:    event.Item.CallID,
						Name:  event.Item.Name,
					},
				},
			},
		}, true
	case responses.ResponseFunctionCallArgumentsDeltaEvent:
		toolIndex, ok := s.toolIndexes[event.OutputIndex]
		if !ok {
			return llm.ChatCompletionStreamEvent{}, false
		}

		return llm.ChatCompletionStreamEvent{
			Delta: llm.MessageDelta{
				ToolCalls: []llm.ToolCallDelta{
					{
						Index:     toolIndex,
						Arguments: event.Delta,
					},
				},
			},
		}, true
	case responses.ResponseCompletedEvent:
		return finalStreamEvent(&event.Response), true
	case responses.ResponseIncompleteEvent:
		return finalStreamEvent(&event.Response), true
	case responses.ResponseErrorEvent:
		s.err = typeResponseError(
			responses.ResponseErrorCode(event.Code),
			fmt.Errorf("cannot stream OpenAI response: %s", event.Message),
		)

		return llm.ChatCompletionStreamEvent{}, false
	case responses.ResponseFailedEvent:
		s.err = typeResponseError(
			event.Response.Error.Code,
			fmt.Errorf("cannot stream OpenAI response: %s", event.Response.Error.Message),
		)

		return llm.ChatCompletionStreamEvent{}, false
	default:
		return llm.ChatCompletionStreamEvent{}, false
	}
}

// typeResponseError types err by the code of a failure reported inside a
// response or stream, where no HTTP status tells what failed.
func typeResponseError(code responses.ResponseErrorCode, err error) error {
	switch code {
	case responses.ResponseErrorCodeServerError:
		return &llm.ErrServer{Err: err}
	case responses.ResponseErrorCodeRateLimitExceeded:
		return &llm.ErrRateLimit{Err: err}
	case "context_length_exceeded":
		return &llm.ErrContextLength{Err: err}
	default:
		return err
	}
}

func finalStreamEvent(response *responses.Response) llm.ChatCompletionStreamEvent {
	finishReason := mapFinishReason(response)

	return llm.ChatCompletionStreamEvent{
		Model: string(response.Model),
		Delta: llm.MessageDelta{
			ThinkingSignature: reasoningSignature(response),
			ThinkingProvider:  ProviderName,
		},
		Usage:        new(mapUsage(response.Usage)),
		FinishReason: &finishReason,
		StopDetails:  refusal(response),
	}
}

// mapUsage keeps OpenAI's input count, which already includes cached
// tokens.
func mapUsage(u responses.ResponseUsage) llm.Usage {
	usage := llm.Usage{
		InputTokens:          int(u.InputTokens),
		OutputTokens:         int(u.OutputTokens),
		CacheReadInputTokens: int(u.InputTokensDetails.CachedTokens),
	}

	// shortcut: openai-go v1.12.0 has no field for the cache writes newer
	// models report; read it raw until the SDK has one.
	if f, ok := u.InputTokensDetails.JSON.ExtraFields["cache_write_tokens"]; ok {
		usage.CacheWriteInputTokens, _ = strconv.Atoi(f.Raw())
	}

	return usage
}
