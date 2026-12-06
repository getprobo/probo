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

package guardrail

import (
	"context"
	_ "embed"
	"slices"
	"strings"

	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/agent"
	"go.probo.inc/probo/pkg/llm"
)

//go:embed prompt_injection_classifier.txt
var promptInjectionClassifierPrompt string

type PromptInjectionGuardrail struct {
	client *llm.Client
	model  string
	logger *log.Logger
}

// NewPromptInjectionGuardrail classifies new user messages with model,
// which client's provider must serve: a failed call lets every message
// through. It panics on an empty model, which would fail every call.
func NewPromptInjectionGuardrail(client *llm.Client, model string, logger *log.Logger) *PromptInjectionGuardrail {
	if model == "" {
		panic("guardrail: prompt injection guardrail needs a model")
	}

	return &PromptInjectionGuardrail{client: client, model: model, logger: logger}
}

func (g *PromptInjectionGuardrail) Name() string {
	return "prompt-injection"
}

func (g *PromptInjectionGuardrail) Check(ctx context.Context, messages []llm.Message) (*agent.GuardrailResult, error) {
	if len(messages) == 0 {
		return &agent.GuardrailResult{Tripwire: false}, nil
	}

	// Classify the user messages since the model's last turn: the new
	// ones, of which a resumed run may add several.
	var texts []string

	for i := len(messages) - 1; i >= 0 && messages[i].Role != llm.RoleAssistant && messages[i].Role != llm.RoleTool; i-- {
		if text := messages[i].Text(); messages[i].Role == llm.RoleUser && text != "" {
			texts = append(texts, text)
		}
	}

	slices.Reverse(texts)

	userText := strings.Join(texts, "\n\n")
	if userText == "" {
		return &agent.GuardrailResult{Tripwire: false}, nil
	}

	resp, err := g.client.ChatCompletion(
		ctx,
		&llm.ChatCompletionRequest{
			Model: g.model,
			Messages: []llm.Message{
				{
					Role:  llm.RoleSystem,
					Parts: []llm.Part{llm.TextPart{Text: promptInjectionClassifierPrompt}},
				},
				{
					Role:  llm.RoleUser,
					Parts: []llm.Part{llm.TextPart{Text: userText}},
				},
			},
			// Reasoning tokens count against MaxTokens, so the budget
			// leaves room for them before the one-word answer.
			MaxTokens: new(4096),
			Effort:    llm.EffortLow,
		},
	)
	if err != nil {
		// FTR: If the classifier fails, allow the message through rather than
		// blocking legitimate users. The system prompt hardening and
		// tool-level authorization provide defense in depth.
		g.logger.WarnCtx(
			ctx,
			"prompt injection classifier failed, allowing message through",
			llm.ErrorAttr(ctx, err),
		)

		return &agent.GuardrailResult{Tripwire: false}, nil
	}

	responseText := strings.TrimSpace(resp.Message.Text())
	if responseText == "" {
		g.logger.WarnCtx(
			ctx,
			"prompt injection classifier gave no answer, allowing message through",
			log.String("finish_reason", string(resp.FinishReason)),
		)

		return &agent.GuardrailResult{Tripwire: false}, nil
	}

	if strings.EqualFold(responseText, "UNSAFE") {
		return &agent.GuardrailResult{
			Tripwire: true,
			Message:  "message classified as prompt injection attempt",
		}, nil
	}

	return &agent.GuardrailResult{Tripwire: false}, nil
}
