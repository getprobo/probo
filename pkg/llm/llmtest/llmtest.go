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

	p.requests = append(p.requests, req)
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

	p.requests = append(p.requests, req)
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
// including those of failed calls.
func (p *Provider) Requests() []*llm.ChatCompletionRequest {
	p.mu.Lock()
	defer p.mu.Unlock()

	return slices.Clone(p.requests)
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
