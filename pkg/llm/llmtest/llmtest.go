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

// Package llmtest provides a scripted llm.Provider for tests.
package llmtest

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sync"

	"go.probo.inc/probo/pkg/llm"
)

type (
	// Provider answers each call with the next scripted response or
	// stream, and fails once the script is used up. Set Responses and
	// Streams before the first call. It is safe for concurrent use.
	Provider struct {
		// Responses answer ChatCompletion calls, in order.
		Responses []*llm.ChatCompletionResponse
		// Streams answer ChatCompletionStream calls, in order. Each
		// entry holds the events of one stream.
		Streams [][]llm.ChatCompletionStreamEvent
		// Errors fail calls of either kind, by call number: call n fails
		// with Errors[n-1] when that entry is set, and uses up no
		// response or stream.
		Errors []error

		mu        sync.Mutex
		requests  []*llm.ChatCompletionRequest
		responses int
		streams   int
	}

	stream struct {
		events  []llm.ChatCompletionStreamEvent
		current llm.ChatCompletionStreamEvent
	}
)

var (
	_ llm.Provider             = (*Provider)(nil)
	_ llm.ChatCompletionStream = (*stream)(nil)
)

func (p *Provider) ChatCompletion(_ context.Context, req *llm.ChatCompletionRequest) (*llm.ChatCompletionResponse, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.requests = append(p.requests, sent(req))
	if err := p.scriptedError(); err != nil {
		return nil, err
	}

	p.responses++
	if p.responses > len(p.Responses) {
		return nil, fmt.Errorf("cannot complete chat: call %d has no scripted response", len(p.requests))
	}

	return p.Responses[p.responses-1], nil
}

func (p *Provider) ChatCompletionStream(_ context.Context, req *llm.ChatCompletionRequest) (llm.ChatCompletionStream, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.requests = append(p.requests, sent(req))
	if err := p.scriptedError(); err != nil {
		return nil, err
	}

	p.streams++
	if p.streams > len(p.Streams) {
		return nil, fmt.Errorf("cannot stream chat: call %d has no scripted stream", len(p.requests))
	}

	return &stream{events: p.Streams[p.streams-1]}, nil
}

func (p *Provider) scriptedError() error {
	if n := len(p.requests); n <= len(p.Errors) {
		return p.Errors[n-1]
	}

	return nil
}

// Calls returns how many times the provider was called, including calls
// it failed because the script was used up.
func (p *Provider) Calls() int {
	p.mu.Lock()
	defer p.mu.Unlock()

	return len(p.requests)
}

// Requests returns the requests the provider received, in call order,
// including those of failed calls, as they were when sent.
func (p *Provider) Requests() []*llm.ChatCompletionRequest {
	p.mu.Lock()
	defer p.mu.Unlock()

	return slices.Clone(p.requests)
}

// sent copies what the caller could still edit in place after the call,
// raw JSON included, so an edit of an earlier message or tool shows in a
// later request only.
func sent(req *llm.ChatCompletionRequest) *llm.ChatCompletionRequest {
	c := *req

	c.Messages = slices.Clone(req.Messages)
	for i := range c.Messages {
		c.Messages[i].Parts = slices.Clone(c.Messages[i].Parts)
		for j, part := range c.Messages[i].Parts {
			if opaque, ok := part.(llm.OpaquePart); ok {
				opaque.Raw = slices.Clone(opaque.Raw)
				c.Messages[i].Parts[j] = opaque
			}
		}

		c.Messages[i].ToolCalls = slices.Clone(c.Messages[i].ToolCalls)
	}

	c.Tools = slices.Clone(req.Tools)
	for i := range c.Tools {
		c.Tools[i].Parameters = slices.Clone(c.Tools[i].Parameters)
	}

	return &c
}

// StopResponse returns a final assistant answer carrying text.
func StopResponse(text string) *llm.ChatCompletionResponse {
	return &llm.ChatCompletionResponse{
		Model: "test-model",
		Message: llm.Message{
			Role:  llm.RoleAssistant,
			Parts: []llm.Part{llm.TextPart{Text: text}},
		},
		Usage:        llm.Usage{InputTokens: 10, OutputTokens: 5},
		FinishReason: llm.FinishReasonStop,
	}
}

// ToolCallResponse returns an assistant turn that calls toolCalls.
func ToolCallResponse(toolCalls ...llm.ToolCall) *llm.ChatCompletionResponse {
	return &llm.ChatCompletionResponse{
		Model: "test-model",
		Message: llm.Message{
			Role:      llm.RoleAssistant,
			ToolCalls: toolCalls,
		},
		Usage:        llm.Usage{InputTokens: 10, OutputTokens: 5},
		FinishReason: llm.FinishReasonToolCalls,
	}
}

func (s *stream) Next() bool {
	if len(s.events) == 0 {
		return false
	}

	s.current = s.events[0]
	s.events = s.events[1:]

	return true
}

func (s *stream) Event() llm.ChatCompletionStreamEvent { return s.current }
func (s *stream) Err() error                           { return nil }
func (s *stream) Close() error                         { return nil }

// CheckAppendOnly returns an error when a request does not extend the one
// before it: the same leading system messages, the same tools by name,
// and the earlier request's other messages at its start. Only the earlier
// request's last assistant turn may have grown, as a paused turn does when
// its continuation joins it. A deferred tool may be added once the earlier
// request had deferred tools, since nothing can have loaded it yet; one
// changed or removed is reported, since a search may have loaded it.
// Messages and tools compare as JSON, without the tool annotations, which
// providers do not send. Providers bind thinking to what came before it,
// and refuse it once that changed. To skip a deliberate change, such as a
// handoff, pass the requests after it.
func CheckAppendOnly(requests []*llm.ChatCompletionRequest) error {
	for i := 1; i < len(requests); i++ {
		if diff := extends(requests[i-1], requests[i]); diff != "" {
			return fmt.Errorf("request %d does not extend request %d: %s", i, i-1, diff)
		}
	}

	return nil
}

// extends returns what in next does not extend prev, or "".
func extends(prev, next *llm.ChatCompletionRequest) string {
	prevSystem, prevRest := splitSystem(prev.Messages)
	nextSystem, nextRest := splitSystem(next.Messages)

	if !sameJSON(prevSystem, nextSystem) {
		return "system messages changed"
	}

	before, after := toolsByName(prev.Tools), toolsByName(next.Tools)
	for _, tool := range prev.Tools {
		if t, ok := after[tool.Name]; !ok || !sameJSON(before[tool.Name], t) {
			return fmt.Sprintf("tool %q changed or removed", tool.Name)
		}
	}

	deferred := slices.ContainsFunc(prev.Tools, func(t llm.Tool) bool { return t.DeferLoading })
	for _, tool := range next.Tools {
		if _, ok := before[tool.Name]; !ok && (!tool.DeferLoading || !deferred) {
			return fmt.Sprintf("tool %q added", tool.Name)
		}
	}

	if len(nextRest) < len(prevRest) {
		return "history shortened"
	}

	for i, m := range prevRest {
		n := nextRest[i]
		// A paused turn comes back with its continuation joined to it.
		if i == len(prevRest)-1 && m.Role == llm.RoleAssistant && len(m.Parts) <= len(n.Parts) && len(m.ToolCalls) <= len(n.ToolCalls) {
			n.Parts, n.ToolCalls = n.Parts[:len(m.Parts)], n.ToolCalls[:len(m.ToolCalls)]
		}

		if !sameJSON(m, n) {
			return fmt.Sprintf("message %d changed", len(prevSystem)+i)
		}
	}

	return ""
}

func splitSystem(messages []llm.Message) ([]llm.Message, []llm.Message) {
	i := 0
	for i < len(messages) && messages[i].Role == llm.RoleSystem {
		i++
	}

	return messages[:i], messages[i:]
}

func toolsByName(tools []llm.Tool) map[string]llm.Tool {
	byName := make(map[string]llm.Tool, len(tools))
	for _, tool := range tools {
		tool.Annotations = llm.ToolAnnotations{}
		byName[tool.Name] = tool
	}

	return byName
}

func sameJSON(a, b any) bool {
	ja, errA := json.Marshal(a)
	jb, errB := json.Marshal(b)

	return errA == nil && errB == nil && string(ja) == string(jb)
}
