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

package anthropic

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/anthropics/anthropic-sdk-go/packages/param"
	"github.com/anthropics/anthropic-sdk-go/packages/ssestream"
	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/llm"
)

type (
	Provider struct {
		client *anthropic.Client
		logger *log.Logger
		// warned holds the request changes already logged, so each is
		// logged once per model.
		warned sync.Map
	}

	Option func(*config)

	config struct {
		httpClient     *http.Client
		baseURL        string
		requestTimeout time.Duration
		maxRetries     *int
		logger         *log.Logger
	}
)

const (
	anthropicThinkingMinBudgetTokens    = 1024
	anthropicThinkingOutputTokenReserve = 1024

	// statusOverloaded is Anthropic's non-standard "overloaded" status.
	statusOverloaded = 529

	// ProviderName keys this provider's entry in
	// llm.ChatCompletionRequest.ProviderOptions.
	ProviderName = "anthropic"
)

func WithHTTPClient(c *http.Client) Option {
	return func(cfg *config) { cfg.httpClient = c }
}

func WithBaseURL(url string) Option {
	return func(cfg *config) { cfg.baseURL = url }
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

	if cfg.requestTimeout > 0 {
		reqOpts = append(reqOpts, option.WithRequestTimeout(cfg.requestTimeout))
	}

	if cfg.maxRetries != nil {
		reqOpts = append(reqOpts, option.WithMaxRetries(*cfg.maxRetries))
	}

	client := anthropic.NewClient(reqOpts...)

	return &Provider{client: &client, logger: cfg.logger}
}

func (p *Provider) ChatCompletion(ctx context.Context, req *llm.ChatCompletionRequest) (*llm.ChatCompletionResponse, error) {
	params, changes, err := buildParams(req)
	if err != nil {
		return nil, err
	}

	p.warn(ctx, req.Model, changes)

	msg, err := p.client.Messages.New(ctx, params, requestOptions(ctx, req)...)
	if err != nil {
		return nil, mapError(err)
	}

	return mapResponse(msg), nil
}

func (p *Provider) ChatCompletionStream(ctx context.Context, req *llm.ChatCompletionRequest) (llm.ChatCompletionStream, error) {
	params, changes, err := buildParams(req)
	if err != nil {
		return nil, err
	}

	p.warn(ctx, req.Model, changes)

	stream := p.client.Messages.NewStreaming(ctx, params, requestOptions(ctx, req)...)

	return &anthropicStream{stream: stream}, nil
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

func requestOptions(ctx context.Context, req *llm.ChatCompletionRequest) []option.RequestOption {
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

	// The SDK traces each call itself, with the messages when
	// ANTHROPIC_OPEN_TELEMETRY_TRACES_CONTENT_MODE asks for them.
	if !llm.ContentLogging(ctx) {
		reqOpts = append(reqOpts, option.WithOpenTelemetryTracesContentMode(option.OpenTelemetryContentModeMetadataOnly))
	}

	return reqOpts
}

// buildParams also returns the changes it made so the model takes the
// request.
func buildParams(req *llm.ChatCompletionRequest) (anthropic.MessageNewParams, []string, error) {
	if req.MaxTokens == nil {
		return anthropic.MessageNewParams{}, nil, errors.New("MaxTokens is required for Anthropic")
	}

	system, messages := extractSystem(req.Messages)
	profile := profileFor(req.Model)

	var changes []string

	params := anthropic.MessageNewParams{
		Model:     anthropic.Model(req.Model),
		MaxTokens: int64(*req.MaxTokens),
		Messages:  buildMessages(messages, profile.systemTurns),
	}

	if len(system) > 0 {
		blocks := make([]anthropic.TextBlockParam, len(system))
		for i, s := range system {
			blocks[i] = anthropic.TextBlockParam{Text: s}
		}

		params.System = blocks
	}

	if len(req.StopSequences) > 0 {
		params.StopSequences = req.StopSequences
	}

	if len(req.Tools) > 0 {
		params.Tools = buildTools(req.Tools)
	}

	if req.ToolChoice != nil {
		params.ToolChoice = buildToolChoice(req.ToolChoice)
	}

	if c := req.AutoCache; c != nil {
		// The constructor sets the type: a zero param is left out of the
		// body, which would leave caching off.
		params.CacheControl = anthropic.NewCacheControlEphemeralParam()
		params.CacheControl.TTL = anthropic.CacheControlEphemeralTTL(c.TTL)
	}

	if t := req.Thinking; t != nil && t.Enabled {
		if profile.adaptive && (t.BudgetTokens <= 0 || !profile.budget) {
			params.Thinking = anthropic.ThinkingConfigParamUnion{
				OfAdaptive: &anthropic.ThinkingConfigAdaptiveParam{
					Display: anthropic.ThinkingConfigAdaptiveDisplay(t.Display),
				},
			}

			// A budget's size says nothing about the effort the caller
			// wants, so the model keeps its default unless the request
			// sets one.
			if t.BudgetTokens > 0 {
				changes = append(changes, "replaced the thinking budget with adaptive thinking")
			}
		} else if budgetTokens, ok := resolveThinkingBudget(*req.MaxTokens, t); ok {
			params.Thinking = anthropic.ThinkingConfigParamUnion{
				OfEnabled: &anthropic.ThinkingConfigEnabledParam{
					BudgetTokens: int64(budgetTokens),
					Display:      anthropic.ThinkingConfigEnabledDisplay(t.Display),
				},
			}
		} else {
			changes = append(changes, "dropped thinking, which the model takes only with a budget that fits in max_tokens")
		}
	}

	// With thinking on, Claude takes only the default temperature and a
	// top_p near 1.
	var rejected string

	switch {
	case !profile.sampling:
		rejected = "which the model rejects"
	case params.Thinking.OfEnabled != nil || params.Thinking.OfAdaptive != nil:
		rejected = "which the model rejects with thinking"
	}

	if req.Temperature != nil {
		if rejected == "" {
			params.Temperature = param.NewOpt(*req.Temperature)
		} else {
			changes = append(changes, "dropped temperature, "+rejected)
		}
	}

	if req.TopP != nil {
		if rejected == "" {
			params.TopP = param.NewOpt(*req.TopP)
		} else {
			changes = append(changes, "dropped top_p, "+rejected)
		}
	}

	if effort := req.Effort; effort != "" {
		taken := profile.effort(effort)
		switch {
		case taken == "":
			changes = append(changes, fmt.Sprintf("dropped %s effort, which the model does not take", effort))
		case taken != effort:
			changes = append(changes, fmt.Sprintf("lowered %s effort to %s, the highest the model takes", effort, taken))
		}

		if taken != "" {
			params.OutputConfig.Effort = anthropic.OutputConfigEffort(taken)
		}
	}

	if req.ResponseFormat != nil {
		switch req.ResponseFormat.Type {
		case llm.ResponseFormatJSONSchema:
			if req.ResponseFormat.JSONSchema == nil {
				return anthropic.MessageNewParams{}, nil, fmt.Errorf("cannot apply JSON schema output format: schema is nil")
			}

			var schema map[string]any
			if err := json.Unmarshal(req.ResponseFormat.JSONSchema.Schema, &schema); err != nil {
				return anthropic.MessageNewParams{}, nil, fmt.Errorf("cannot unmarshal JSON schema for output format: %w", err)
			}

			params.OutputConfig.Format = anthropic.JSONOutputFormatParam{Schema: schema}
		case llm.ResponseFormatJSONObject:
			return anthropic.MessageNewParams{}, nil, fmt.Errorf("anthropic does not support json_object response format without a schema; use json_schema instead")
		case llm.ResponseFormatText:
			// default behaviour, nothing to set
		}
	}

	return params, changes, nil
}

func resolveThinkingBudget(maxTokens int, thinking *llm.ThinkingConfig) (int, bool) {
	if thinking == nil || !thinking.Enabled || thinking.BudgetTokens <= 0 {
		return 0, false
	}

	if maxTokens <= anthropicThinkingMinBudgetTokens {
		return 0, false
	}

	maxBudgetTokens := maxTokens - anthropicThinkingOutputTokenReserve
	if maxBudgetTokens < anthropicThinkingMinBudgetTokens {
		maxBudgetTokens = maxTokens - 1
	}

	budgetTokens := max(min(thinking.BudgetTokens, maxBudgetTokens), anthropicThinkingMinBudgetTokens)
	if budgetTokens >= maxTokens {
		return 0, false
	}

	return budgetTokens, true
}

// extractSystem returns the system messages before any other, which make
// the system prompt, and the conversation after them. A blank one is
// left out, as the API rejects a blank text block.
func extractSystem(messages []llm.Message) (system []string, rest []llm.Message) {
	for len(messages) > 0 && messages[0].Role == llm.RoleSystem {
		if text := messages[0].Text(); strings.TrimSpace(text) != "" {
			system = append(system, text)
		}

		messages = messages[1:]
	}

	return system, messages
}

// buildMessages keeps a later system message in its place. The model
// takes one as a system turn after a user turn, before an assistant turn
// or at the end, and only when systemTurns is set; anywhere else it goes
// as user text. One between a tool call and its results goes after the
// results, which must come first.
func buildMessages(messages []llm.Message, systemTurns bool) []anthropic.MessageParam {
	out := make([]anthropic.MessageParam, 0, len(messages))

	var system []string

	flushSystem := func(next anthropic.MessageParamRole) {
		if len(system) == 0 {
			return
		}

		afterUser := len(out) > 0 && out[len(out)-1].Role == anthropic.MessageParamRoleUser

		role := anthropic.MessageParamRoleUser
		if systemTurns && afterUser && next != anthropic.MessageParamRoleUser {
			role = anthropic.MessageParamRoleSystem
		}

		blocks := make([]anthropic.ContentBlockParamUnion, len(system))
		for i, text := range system {
			if role == anthropic.MessageParamRoleUser {
				text = llm.SystemReminder(text)
			}

			blocks[i] = anthropic.NewTextBlock(text)
		}

		out = append(out, anthropic.MessageParam{Role: role, Content: blocks})
		system = nil
	}

	for _, msg := range messages {
		switch msg.Role {
		case llm.RoleSystem:
			// The API rejects a blank text block.
			if text := msg.Text(); strings.TrimSpace(text) != "" {
				system = append(system, text)
			}
		case llm.RoleUser:
			flushSystem(anthropic.MessageParamRoleUser)

			blocks := make([]anthropic.ContentBlockParamUnion, 0, len(msg.Parts))
			for _, p := range msg.Parts {
				switch p := p.(type) {
				case llm.TextPart:
					blocks = append(blocks, anthropic.NewTextBlock(p.Text))
				case llm.ImagePart:
					blocks = append(
						blocks,
						anthropic.NewImageBlock(
							anthropic.URLImageSourceParam{
								URL: p.URL,
							},
						),
					)
				case llm.FilePart:
					blocks = append(blocks, buildFilePart(p))
				}
			}

			out = append(out, anthropic.NewUserMessage(blocks...))
		case llm.RoleAssistant:
			// The API rejects thinking blocks that are not sent back in
			// their place, so the blocks follow the parts' order.
			var blocks []anthropic.ContentBlockParamUnion

			placed := make(map[string]bool, len(msg.ToolCalls))

			for _, p := range msg.Parts {
				switch part := p.(type) {
				case llm.ThinkingPart:
					// Anthropic cannot verify another provider's thinking.
					if part.Provider != "" && part.Provider != ProviderName {
						continue
					}

					if part.Redacted {
						blocks = append(blocks, anthropic.NewRedactedThinkingBlock(part.Signature))
					} else {
						blocks = append(blocks, anthropic.NewThinkingBlock(part.Signature, part.Text))
					}
				case llm.TextPart:
					if part.Text != "" {
						blocks = append(blocks, anthropic.NewTextBlock(part.Text))
					}
				case llm.OpaquePart:
					// The API expects its own blocks back unchanged.
					if part.Provider == ProviderName {
						blocks = append(blocks, param.Override[anthropic.ContentBlockParamUnion](part.Raw))
					}
				case llm.ToolCallPart:
					i := slices.IndexFunc(msg.ToolCalls, func(tc llm.ToolCall) bool { return tc.ID == part.ID })
					if i >= 0 && !placed[part.ID] {
						blocks = append(blocks, toolUseBlock(msg.ToolCalls[i]))
						placed[part.ID] = true
					}
				}
			}

			// Calls without a marker, as in older messages, come last.
			for _, tc := range msg.ToolCalls {
				if !placed[tc.ID] {
					blocks = append(blocks, toolUseBlock(tc))
				}
			}

			if len(blocks) == 0 {
				continue
			}

			flushSystem(anthropic.MessageParamRoleAssistant)

			out = append(out, anthropic.NewAssistantMessage(blocks...))
		case llm.RoleTool:
			out = append(
				out,
				anthropic.NewUserMessage(
					anthropic.NewToolResultBlock(
						msg.ToolCallID,
						msg.Text(),
						msg.IsError,
					),
				),
			)
		}
	}

	flushSystem("")

	return out
}

func toolUseBlock(tc llm.ToolCall) anthropic.ContentBlockParamUnion {
	var input any
	if err := json.Unmarshal([]byte(tc.Function.Arguments), &input); err != nil || input == nil {
		input = map[string]any{}
	}

	return anthropic.NewToolUseBlock(tc.ID, input, tc.Function.Name)
}

func buildTools(tools []llm.Tool) []anthropic.ToolUnionParam {
	out := make([]anthropic.ToolUnionParam, len(tools))
	deferred := false

	for i, t := range tools {
		tool := anthropic.ToolParam{
			Name:        t.Name,
			Description: param.NewOpt(t.Description),
		}

		if t.DeferLoading {
			tool.DeferLoading = param.NewOpt(true)
			deferred = true
		}

		var schema map[string]any
		if err := json.Unmarshal(t.Parameters, &schema); err != nil || schema == nil {
			// A tool without a schema, such as an MCP tool listed
			// without one, takes no input; Anthropic still requires
			// an object schema.
			schema = map[string]any{}
		}

		schema["type"] = "object"
		// A map is encoded with sorted keys. The schema's extra fields
		// would be written in map order, changing the tools' bytes, and
		// so the cached prompt, on each request.
		tool.InputSchema = param.Override[anthropic.ToolInputSchemaParam](schema)

		out[i] = anthropic.ToolUnionParam{OfTool: &tool}
	}

	// The search tool stays loaded, which the API requires of at least
	// one tool, and comes last so the tools before it keep their bytes.
	if deferred {
		out = append(
			out,
			anthropic.ToolUnionParam{
				OfToolSearchToolRegex20251119: &anthropic.ToolSearchToolRegex20251119Param{
					Type: anthropic.ToolSearchToolRegex20251119TypeToolSearchToolRegex20251119,
				},
			},
		)
	}

	return out
}

func buildToolChoice(tc *llm.ToolChoice) anthropic.ToolChoiceUnionParam {
	switch tc.Type {
	case llm.ToolChoiceAuto:
		return anthropic.ToolChoiceUnionParam{OfAuto: &anthropic.ToolChoiceAutoParam{}}
	case llm.ToolChoiceNone:
		return anthropic.ToolChoiceUnionParam{OfNone: &anthropic.ToolChoiceNoneParam{}}
	case llm.ToolChoiceRequired:
		return anthropic.ToolChoiceUnionParam{OfAny: &anthropic.ToolChoiceAnyParam{}}
	case llm.ToolChoiceFunction:
		return anthropic.ToolChoiceUnionParam{OfTool: &anthropic.ToolChoiceToolParam{Name: tc.Function}}
	default:
		return anthropic.ToolChoiceUnionParam{}
	}
}

// mapUsage counts cached tokens in the input, which Anthropic reports
// apart.
func mapUsage(u anthropic.Usage) llm.Usage {
	return llm.Usage{
		InputTokens:           int(u.InputTokens + u.CacheCreationInputTokens + u.CacheReadInputTokens),
		OutputTokens:          int(u.OutputTokens),
		CacheReadInputTokens:  int(u.CacheReadInputTokens),
		CacheWriteInputTokens: int(u.CacheCreationInputTokens),
	}
}

func mapResponse(msg *anthropic.Message) *llm.ChatCompletionResponse {
	resp := &llm.ChatCompletionResponse{
		Model:        string(msg.Model),
		FinishReason: mapStopReason(msg.StopReason),
		StopDetails:  mapStopDetails(msg.StopReason, msg.StopDetails),
		Usage:        mapUsage(msg.Usage),
		Message: llm.Message{
			Role: llm.RoleAssistant,
		},
	}

	for _, block := range msg.Content {
		switch block.Type {
		case "thinking":
			tb := block.AsThinking()
			resp.Message.Parts = append(resp.Message.Parts, llm.ThinkingPart{
				Text:      tb.Thinking,
				Signature: tb.Signature,
				Provider:  ProviderName,
			})
		case "redacted_thinking":
			resp.Message.Parts = append(
				resp.Message.Parts,
				llm.ThinkingPart{
					Signature: block.AsRedactedThinking().Data,
					Provider:  ProviderName,
					Redacted:  true,
				},
			)
		case "text":
			resp.Message.Parts = append(resp.Message.Parts, llm.TextPart{Text: block.Text})
		case "server_tool_use", "tool_search_tool_result":
			resp.Message.Parts = append(resp.Message.Parts, llm.OpaquePart{Provider: ProviderName, Raw: json.RawMessage(block.RawJSON())})
		case "tool_use":
			tu := block.AsToolUse()
			resp.Message.Parts = append(resp.Message.Parts, llm.ToolCallPart{ID: tu.ID})
			resp.Message.ToolCalls = append(resp.Message.ToolCalls, llm.ToolCall{
				ID: tu.ID,
				Function: llm.FunctionCall{
					Name:      tu.Name,
					Arguments: string(tu.Input),
				},
			})
		}
	}

	return resp
}

// mapStopReason passes a reason it does not know on as it is, so the
// caller does not take what may be a partial answer for a whole one.
func mapStopReason(reason anthropic.StopReason) llm.FinishReason {
	switch reason {
	case anthropic.StopReasonEndTurn, anthropic.StopReasonStopSequence:
		return llm.FinishReasonStop
	case anthropic.StopReasonMaxTokens:
		return llm.FinishReasonLength
	case anthropic.StopReasonToolUse:
		return llm.FinishReasonToolCalls
	case anthropic.StopReasonRefusal:
		return llm.FinishReasonRefusal
	case anthropic.StopReasonModelContextWindowExceeded:
		return llm.FinishReasonContextExceeded
	case anthropic.StopReasonPauseTurn:
		return llm.FinishReasonPaused
	default:
		return llm.FinishReason(reason)
	}
}

func mapStopDetails(reason anthropic.StopReason, details anthropic.RefusalStopDetails) *llm.StopDetails {
	if reason != anthropic.StopReasonRefusal {
		return nil
	}

	return &llm.StopDetails{Category: string(details.Category), Explanation: details.Explanation}
}

func mapError(err error) error {
	// The Anthropic SDK refuses non-streaming requests client-side when
	// the expected response time exceeds 10 minutes (large max_tokens or
	// model-specific non-streaming token limits). It returns a plain
	// fmt.Errorf, not an *anthropic.Error, so we must match on the
	// message before attempting the type assertion.
	if err != nil && strings.Contains(err.Error(), "streaming is required") {
		return &llm.ErrStreamingRequired{Err: err}
	}

	apiErr, ok := errors.AsType[*anthropic.Error](err)
	if !ok {
		return err
	}

	// An error event inside a stream arrives after HTTP 200, so the
	// error type in its body is the only sign of what failed.
	errType := apiErr.Type()

	switch {
	case apiErr.StatusCode == http.StatusTooManyRequests || errType == anthropic.ErrorTypeRateLimitError:
		return &llm.ErrRateLimit{RetryAfter: llm.ParseRetryAfter(apiErr.Response), Err: err}
	case apiErr.StatusCode == http.StatusUnauthorized:
		return &llm.ErrAuthentication{Err: err}
	case apiErr.StatusCode == statusOverloaded ||
		apiErr.StatusCode == http.StatusServiceUnavailable ||
		errType == anthropic.ErrorTypeOverloadedError:
		return &llm.ErrOverloaded{RetryAfter: llm.ParseRetryAfter(apiErr.Response), Err: err}
	case apiErr.StatusCode >= http.StatusInternalServerError ||
		apiErr.StatusCode == http.StatusRequestTimeout ||
		apiErr.StatusCode == http.StatusConflict ||
		errType == anthropic.ErrorTypeAPIError:
		// 408 and 409 (a lock conflict) are transient too: the SDK
		// retries them when its own retries are on.
		return &llm.ErrServer{RetryAfter: llm.ParseRetryAfter(apiErr.Response), Err: err}
	case strings.Contains(apiErr.RawJSON(), "bound to a different conversation"):
		// A tampered or unreadable signature gives the same 400 without
		// this sentence and stays a plain error.
		return &llm.ErrThinkingBinding{Err: err}
	case strings.Contains(apiErr.RawJSON(), "prompt is too long"):
		// Only the message tells a prompt over the context window from
		// another invalid request. A 413 request_too_large is a byte
		// limit on the body and stays a plain error.
		return &llm.ErrContextLength{Err: err}
	default:
		return err
	}
}

// anthropicStream adapts an Anthropic SSE stream to our ChatCompletionStream interface.
type anthropicStream struct {
	stream  *ssestream.Stream[anthropic.MessageStreamEventUnion]
	current llm.ChatCompletionStreamEvent
	// calls counts the tool calls started so far.
	calls int
	// tools holds, by block index, the tool calls still streaming.
	tools map[int64]*toolBlock
	// opaque holds, by index, the server blocks still streaming.
	opaque map[int64]*opaqueBlock
	// usage is the message's usage so far.
	usage anthropic.Usage
}

// toolBlock is a tool call being streamed: its call index, and whether
// any delta carried input.
type toolBlock struct {
	call  int
	input bool
}

// opaqueBlock is a server block being streamed: its start, and the input
// its deltas carry.
type opaqueBlock struct {
	start string
	input strings.Builder
}

func (s *anthropicStream) Next() bool {
	for s.stream.Next() {
		event := s.stream.Current()

		mapped, ok := s.mapStreamEvent(&event)
		if ok {
			s.current = mapped
			return true
		}
	}

	return false
}

func (s *anthropicStream) Event() llm.ChatCompletionStreamEvent {
	return s.current
}

func (s *anthropicStream) Err() error {
	err := s.stream.Err()
	if err != nil {
		return mapError(err)
	}

	return nil
}

func (s *anthropicStream) Close() error {
	return s.stream.Close()
}

func (s *anthropicStream) mapStreamEvent(event *anthropic.MessageStreamEventUnion) (llm.ChatCompletionStreamEvent, bool) {
	switch event.Type {
	case "content_block_start":
		cb := event.ContentBlock
		switch cb.Type {
		case "tool_use":
			if s.tools == nil {
				s.tools = make(map[int64]*toolBlock)
			}

			tb := &toolBlock{call: s.calls}
			s.tools[event.Index] = tb
			s.calls++
			tu := cb.AsToolUse()

			return llm.ChatCompletionStreamEvent{
				Delta: llm.MessageDelta{
					BlockIndex: int(event.Index),
					ToolCalls: []llm.ToolCallDelta{{
						Index: tb.call,
						ID:    tu.ID,
						Name:  tu.Name,
					}},
				},
			}, true
		case "server_tool_use", "tool_search_tool_result":
			if s.opaque == nil {
				s.opaque = make(map[int64]*opaqueBlock)
			}

			s.opaque[event.Index] = &opaqueBlock{start: cb.RawJSON()}

			return llm.ChatCompletionStreamEvent{}, false
		case "redacted_thinking":
			// The block arrives whole, with no deltas.
			return llm.ChatCompletionStreamEvent{
				Delta: llm.MessageDelta{
					BlockIndex:        int(event.Index),
					ThinkingSignature: cb.AsRedactedThinking().Data,
					ThinkingProvider:  ProviderName,
					ThinkingRedacted:  true,
				},
			}, true
		}

		return llm.ChatCompletionStreamEvent{}, false

	case "content_block_delta":
		delta := event.Delta
		index := int(event.Index)

		switch delta.Type {
		case "text_delta":
			return llm.ChatCompletionStreamEvent{
				Delta: llm.MessageDelta{BlockIndex: index, Content: delta.Text},
			}, true
		case "thinking_delta":
			return llm.ChatCompletionStreamEvent{
				Delta: llm.MessageDelta{BlockIndex: index, Thinking: delta.Thinking},
			}, true
		case "signature_delta":
			return llm.ChatCompletionStreamEvent{
				Delta: llm.MessageDelta{
					BlockIndex:        index,
					ThinkingSignature: delta.Signature,
					ThinkingProvider:  ProviderName,
				},
			}, true
		case "input_json_delta":
			// A server tool's input is not a call of ours.
			if b, ok := s.opaque[event.Index]; ok {
				b.input.WriteString(delta.PartialJSON)

				return llm.ChatCompletionStreamEvent{}, false
			}

			tb, ok := s.tools[event.Index]
			if !ok {
				return llm.ChatCompletionStreamEvent{}, false
			}

			tb.input = tb.input || delta.PartialJSON != ""

			return llm.ChatCompletionStreamEvent{
				Delta: llm.MessageDelta{
					BlockIndex: index,
					ToolCalls: []llm.ToolCallDelta{{
						Index:     tb.call,
						Arguments: delta.PartialJSON,
					}},
				},
			}, true
		}

		return llm.ChatCompletionStreamEvent{}, false

	case "content_block_stop":
		if b, ok := s.opaque[event.Index]; ok {
			delete(s.opaque, event.Index)

			return llm.ChatCompletionStreamEvent{
				Delta: llm.MessageDelta{
					BlockIndex: int(event.Index),
					Opaque:     &llm.OpaquePart{Provider: ProviderName, Raw: b.raw()},
				},
			}, true
		}

		if tb, ok := s.tools[event.Index]; ok {
			delete(s.tools, event.Index)

			// A call without arguments streams one empty input delta;
			// the blocking answer, like the block's start, has {}.
			if !tb.input {
				return llm.ChatCompletionStreamEvent{
					Delta: llm.MessageDelta{
						BlockIndex: int(event.Index),
						ToolCalls:  []llm.ToolCallDelta{{Index: tb.call, Arguments: "{}"}},
					},
				}, true
			}
		}

		return llm.ChatCompletionStreamEvent{}, false

	case "message_delta":
		reason := anthropic.StopReason(event.Delta.StopReason)
		fr := mapStopReason(reason)

		// Delta counts are totals for the whole message. A count the
		// delta leaves out keeps its message_start value, as in the
		// SDK's Message.Accumulate.
		s.usage.OutputTokens = event.Usage.OutputTokens
		if event.Usage.JSON.InputTokens.Valid() {
			s.usage.InputTokens = event.Usage.InputTokens
		}

		if event.Usage.JSON.CacheCreationInputTokens.Valid() {
			s.usage.CacheCreationInputTokens = event.Usage.CacheCreationInputTokens
		}

		if event.Usage.JSON.CacheReadInputTokens.Valid() {
			s.usage.CacheReadInputTokens = event.Usage.CacheReadInputTokens
		}

		usage := mapUsage(s.usage)

		return llm.ChatCompletionStreamEvent{
			FinishReason: &fr,
			StopDetails:  mapStopDetails(reason, event.Delta.StopDetails),
			Usage:        &usage,
		}, true

	case "message_start":
		s.usage = event.Message.Usage
		usage := mapUsage(s.usage)

		return llm.ChatCompletionStreamEvent{Model: string(event.Message.Model), Usage: &usage}, true

	default:
		return llm.ChatCompletionStreamEvent{}, false
	}
}

// raw is the block as a response would hold it, with its streamed input.
func (b *opaqueBlock) raw() json.RawMessage {
	raw := json.RawMessage(b.start)
	if b.input.Len() == 0 {
		return raw
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return raw
	}

	fields["input"] = json.RawMessage(b.input.String())

	// A cut-off input is not JSON; the block then keeps the start's.
	if data, err := json.Marshal(fields); err == nil {
		return data
	}

	return raw
}

func buildFilePart(p llm.FilePart) anthropic.ContentBlockParamUnion {
	switch {
	case strings.HasPrefix(p.MimeType, "image/"):
		return anthropic.NewImageBlockBase64(p.MimeType, p.Data)
	case p.MimeType == "application/pdf":
		return anthropic.NewDocumentBlock(anthropic.Base64PDFSourceParam{
			Data: p.Data,
		})
	case strings.HasPrefix(p.MimeType, "text/"):
		decoded, err := base64.StdEncoding.DecodeString(p.Data)
		if err != nil {
			return anthropic.NewTextBlock(fmt.Sprintf("[file: %s, type: %s, error decoding content]", p.Filename, p.MimeType))
		}

		return anthropic.NewDocumentBlock(anthropic.PlainTextSourceParam{
			Data: string(decoded),
		})
	default:
		return anthropic.NewTextBlock(fmt.Sprintf("[file: %s, type: %s, unsupported format]", p.Filename, p.MimeType))
	}
}
