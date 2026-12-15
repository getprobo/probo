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

package llm

import (
	"cmp"
	"encoding/json"
	"slices"
	"strings"
)

type (
	ChatCompletionRequest struct {
		Model             string
		Messages          []Message
		MaxTokens         *int
		Temperature       *float64
		TopP              *float64
		FrequencyPenalty  *float64
		PresencePenalty   *float64
		StopSequences     []string
		Tools             []Tool
		ToolChoice        *ToolChoice
		ParallelToolCalls *bool
		ResponseFormat    *ResponseFormat
		Thinking          *ThinkingConfig
		// Effort trades thoroughness for tokens, in thinking, tool calls
		// and text. Empty leaves the provider's default; on OpenAI, with
		// thinking on, the budget then sets the level. A model that does
		// not take the level gets the nearest lower one it takes, or none.
		Effort Effort
		// AutoCache asks the provider to cache the prompt up to its last
		// block, so a next request that starts with the same prompt reads
		// it back for less. It pays off for runs of several turns: a
		// one-shot request pays for the write and never reads it. Only
		// Anthropic takes it; OpenAI caches on its own.
		AutoCache *CacheHint
		// ProviderOptions carries settings this package does not model,
		// keyed by provider name, such as anthropic.ProviderName. Each
		// provider reads only its own entry.
		ProviderOptions map[string]ProviderOptions
	}

	// ProviderOptions are sent to one provider as they are, for settings
	// this package does not model. Use a typed request field when one
	// exists.
	ProviderOptions struct {
		// Headers are set on the HTTP request, such as "anthropic-beta".
		// Bedrock takes provider settings in the body and rejects them.
		Headers map[string]string
		// Body adds fields to the request body. Anthropic and OpenAI apply
		// each key, in sorted order, as a JSON path once the body is
		// built: "a.b" sets b inside a, and a field the provider set is
		// replaced. Body must not set "stream", which the call controls.
		// Bedrock sends Body as its additional model request fields.
		Body map[string]any
	}

	// ThinkingConfig asks the model to think before it answers. A model
	// that decides for itself how much to think ignores BudgetTokens; the
	// request's Effort steers it instead.
	ThinkingConfig struct {
		Enabled      bool
		BudgetTokens int
		// Display chooses whether thinking text comes back. Empty leaves
		// the provider's default, which on current Claude models omits it.
		Display ThinkingDisplay
	}

	Effort string

	ThinkingDisplay string

	ToolChoiceType string

	ToolChoice struct {
		Type     ToolChoiceType
		Function string // required when Type is ToolChoiceFunction
	}

	ResponseFormatType string

	ResponseFormat struct {
		Type       ResponseFormatType
		JSONSchema *JSONSchema // required when Type is ResponseFormatJSONSchema
	}

	JSONSchema struct {
		Name        string
		Description string
		Schema      json.RawMessage
		Strict      bool
	}

	FinishReason string

	// CacheHint asks for a prompt cache entry.
	CacheHint struct {
		// TTL is how long the entry lives, counted from the start of
		// the last request that wrote or read it, so the response's
		// generation time uses part of it. Empty leaves the provider's
		// default, 5 minutes on Anthropic.
		TTL CacheTTL
	}

	CacheTTL string

	// Usage counts tokens. InputTokens is the whole prompt, cached or
	// not; the cache fields are the parts of it read from and written to
	// the provider's prompt cache.
	Usage struct {
		InputTokens           int `json:"input_tokens"`
		OutputTokens          int `json:"output_tokens"`
		CacheReadInputTokens  int `json:"cache_read_input_tokens"`
		CacheWriteInputTokens int `json:"cache_write_input_tokens"`
	}

	ChatCompletionResponse struct {
		Model        string
		Message      Message
		Usage        Usage
		FinishReason FinishReason
		// StopDetails is set on a refusal.
		StopDetails *StopDetails
	}

	// StopDetails says why the model, or the provider's safety checks,
	// declined. Either field may be empty.
	StopDetails struct {
		// Category is the policy area, such as "cyber" on Anthropic.
		Category string
		// Explanation is the provider's text, which may change between
		// calls.
		Explanation string
	}

	// ChatCompletionStream is an iterator over streaming chat completion events.
	// Callers must call Close when done, even if Next returns false.
	// The typical usage pattern is:
	//
	//	stream, err := client.ChatCompletionStream(ctx, req)
	//	if err != nil { ... }
	//	defer stream.Close()
	//	for stream.Next() {
	//	    event := stream.Event()
	//	    // process event
	//	}
	//	if err := stream.Err(); err != nil { ... }
	ChatCompletionStream interface {
		Next() bool
		Event() ChatCompletionStreamEvent
		Err() error
		Close() error
	}

	ChatCompletionStreamEvent struct {
		Model        string // present on first event if provider supports it
		Delta        MessageDelta
		Usage        *Usage        // the usage so far, which replaces any earlier one
		FinishReason *FinishReason // present on final event
		StopDetails  *StopDetails  // present on the final event of a refusal
	}

	MessageDelta struct {
		// BlockIndex is the position of the delta's content block in the
		// message, for a provider that streams several blocks of one kind,
		// such as Anthropic thinking blocks. The accumulator builds one
		// part from the deltas of a kind and index, and orders parts by
		// index. A provider sets it on every delta, tool calls included,
		// or on none; parts then keep the order their first delta came.
		BlockIndex        int
		Content           string
		Thinking          string
		ThinkingSignature string
		ThinkingProvider  string
		// ThinkingRedacted marks an encrypted thinking block, carried in
		// ThinkingSignature.
		ThinkingRedacted bool
		ToolCalls        []ToolCallDelta
		// Opaque is a whole block this package does not model.
		Opaque *OpaquePart
	}

	ToolCallDelta struct {
		Index     int
		ID        string // set on first chunk for this tool call
		Name      string // set on first chunk for this tool call
		Arguments string // incremental JSON fragment
	}
)

const (
	EffortLow    Effort = "low"
	EffortMedium Effort = "medium"
	EffortHigh   Effort = "high"
	EffortXHigh  Effort = "xhigh"
	EffortMax    Effort = "max"

	ThinkingDisplaySummarized ThinkingDisplay = "summarized"
	ThinkingDisplayOmitted    ThinkingDisplay = "omitted"

	CacheTTL5m CacheTTL = "5m"
	CacheTTL1h CacheTTL = "1h"

	ToolChoiceAuto     ToolChoiceType = "auto"
	ToolChoiceNone     ToolChoiceType = "none"
	ToolChoiceRequired ToolChoiceType = "required"
	ToolChoiceFunction ToolChoiceType = "function"
)

const (
	ResponseFormatText       ResponseFormatType = "text"
	ResponseFormatJSONObject ResponseFormatType = "json_object"
	ResponseFormatJSONSchema ResponseFormatType = "json_schema"
)

const (
	FinishReasonStop          FinishReason = "stop"
	FinishReasonToolCalls     FinishReason = "tool_calls"
	FinishReasonLength        FinishReason = "length"
	FinishReasonContentFilter FinishReason = "content_filter"
	// FinishReasonRefusal is an answer the model, or the provider's
	// safety checks, declined. What it wrote before is partial and is
	// not an answer.
	FinishReasonRefusal FinishReason = "refusal"
	// FinishReasonContextExceeded is an answer cut off because the
	// conversation filled the model's context window.
	FinishReasonContextExceeded FinishReason = "context_exceeded"
	// FinishReasonPaused is a turn the provider paused while running
	// its own tools. Sending the conversation back as it is, with
	// nothing after the turn, continues it.
	FinishReasonPaused FinishReason = "paused"
)

func (u Usage) Add(other Usage) Usage {
	return Usage{
		InputTokens:           u.InputTokens + other.InputTokens,
		OutputTokens:          u.OutputTokens + other.OutputTokens,
		CacheReadInputTokens:  u.CacheReadInputTokens + other.CacheReadInputTokens,
		CacheWriteInputTokens: u.CacheWriteInputTokens + other.CacheWriteInputTokens,
	}
}

// StreamAccumulator wraps a ChatCompletionStream and reassembles the
// streamed deltas into a full ChatCompletionResponse. It proxies
// Next/Event/Err/Close transparently so callers can still observe
// individual deltas while accumulating the final result.
//
// The response keeps the blocks in order: one part per kind and
// BlockIndex of text or thinking, and a ToolCallPart for each tool call,
// sorted by BlockIndex. Deltas of open blocks may interleave.
//
// After the stream is exhausted (Next returns false), call Response
// to get the fully assembled ChatCompletionResponse.
type StreamAccumulator struct {
	stream       ChatCompletionStream
	current      ChatCompletionStreamEvent
	blocks       []*streamBlock
	open         map[blockKey]*streamBlock
	toolCalls    map[int]*ToolCall
	usage        Usage
	finishReason FinishReason
	stopDetails  *StopDetails
	model        string
}

// streamBlock is a part being assembled.
type streamBlock struct {
	kind blockKind
	// index is the delta's BlockIndex, or the tool call's index.
	index int
	// position is the delta's BlockIndex.
	position  int
	text      strings.Builder
	signature string
	provider  string
	redacted  bool
	opaque    *OpaquePart
}

type (
	blockKind int

	blockKey struct {
		kind  blockKind
		index int
	}
)

const (
	textBlock blockKind = iota
	thinkingBlock
	toolCallBlock
	opaqueBlock
)

func NewStreamAccumulator(stream ChatCompletionStream) *StreamAccumulator {
	return &StreamAccumulator{
		stream:    stream,
		open:      make(map[blockKey]*streamBlock),
		toolCalls: make(map[int]*ToolCall),
	}
}

func (a *StreamAccumulator) Next() bool {
	if !a.stream.Next() {
		return false
	}

	a.current = a.stream.Event()
	a.accumulate(a.current)

	return true
}

func (a *StreamAccumulator) Event() ChatCompletionStreamEvent {
	return a.current
}

func (a *StreamAccumulator) Err() error {
	return a.stream.Err()
}

func (a *StreamAccumulator) Close() error {
	return a.stream.Close()
}

// Response returns the fully assembled ChatCompletionResponse after
// the stream has been exhausted. Must only be called after Next
// returns false and Err returns nil.
func (a *StreamAccumulator) Response() *ChatCompletionResponse {
	toolCalls := make([]ToolCall, 0, len(a.toolCalls))
	for i := 0; i < len(a.toolCalls); i++ {
		if tc, ok := a.toolCalls[i]; ok {
			toolCalls = append(toolCalls, *tc)
		}
	}

	// The sort is stable: without block indexes, parts keep the order
	// their first delta came.
	slices.SortStableFunc(a.blocks, func(x, y *streamBlock) int { return cmp.Compare(x.position, y.position) })

	var parts []Part

	for _, b := range a.blocks {
		switch b.kind {
		case textBlock:
			parts = append(parts, TextPart{Text: b.text.String()})
		case thinkingBlock:
			parts = append(
				parts,
				ThinkingPart{
					Text:      b.text.String(),
					Signature: b.signature,
					Provider:  b.provider,
					Redacted:  b.redacted,
				},
			)
		case toolCallBlock:
			if id := a.toolCalls[b.index].ID; id != "" {
				parts = append(parts, ToolCallPart{ID: id})
			}
		case opaqueBlock:
			parts = append(parts, *b.opaque)
		}
	}

	return &ChatCompletionResponse{
		Model: a.model,
		Message: Message{
			Role:      RoleAssistant,
			Parts:     parts,
			ToolCalls: toolCalls,
		},
		Usage:        a.usage,
		FinishReason: a.finishReason,
		StopDetails:  a.stopDetails,
	}
}

func (a *StreamAccumulator) accumulate(event ChatCompletionStreamEvent) {
	if a.model == "" && event.Model != "" {
		a.model = event.Model
	}

	d := event.Delta

	if d.Thinking != "" || d.ThinkingSignature != "" {
		b := a.block(thinkingBlock, d.BlockIndex)
		b.text.WriteString(d.Thinking)
		b.redacted = b.redacted || d.ThinkingRedacted

		if d.ThinkingSignature != "" {
			b.signature = d.ThinkingSignature
		}

		if d.ThinkingProvider != "" {
			b.provider = d.ThinkingProvider
		}
	}

	if d.Content != "" {
		a.block(textBlock, d.BlockIndex).text.WriteString(d.Content)
	}

	if d.Opaque != nil {
		a.blocks = append(a.blocks, &streamBlock{kind: opaqueBlock, position: d.BlockIndex, opaque: d.Opaque})
	}

	for _, tcd := range event.Delta.ToolCalls {
		tc, ok := a.toolCalls[tcd.Index]
		if !ok {
			tc = &ToolCall{}
			a.toolCalls[tcd.Index] = tc
			a.blocks = append(a.blocks, &streamBlock{kind: toolCallBlock, index: tcd.Index, position: d.BlockIndex})
		}

		if tcd.ID != "" {
			tc.ID = tcd.ID
		}

		if tcd.Name != "" {
			tc.Function.Name = tcd.Name
		}

		tc.Function.Arguments += tcd.Arguments
	}

	if event.Usage != nil {
		a.usage = *event.Usage
	}

	if event.FinishReason != nil {
		a.finishReason = *event.FinishReason
	}

	if event.StopDetails != nil {
		a.stopDetails = event.StopDetails
	}
}

// block returns the block a delta of kind and index extends, starting
// it if it is new.
func (a *StreamAccumulator) block(kind blockKind, index int) *streamBlock {
	key := blockKey{kind: kind, index: index}
	if b, ok := a.open[key]; ok {
		return b
	}

	b := &streamBlock{kind: kind, index: index, position: index}
	a.blocks = append(a.blocks, b)
	a.open[key] = b

	return b
}
