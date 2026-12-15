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

package evidencedescriber_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/evidencedescriber"
	"go.probo.inc/probo/pkg/llm"
)

// recorder answers every request and keeps the last one.
type recorder struct {
	request *llm.ChatCompletionRequest
}

func (r *recorder) ChatCompletion(_ context.Context, req *llm.ChatCompletionRequest) (*llm.ChatCompletionResponse, error) {
	r.request = req

	return &llm.ChatCompletionResponse{
		Message:      llm.Message{Role: llm.RoleAssistant, Parts: []llm.Part{llm.TextPart{Text: "A policy."}}},
		FinishReason: llm.FinishReasonStop,
	}, nil
}

func (r *recorder) ChatCompletionStream(context.Context, *llm.ChatCompletionRequest) (llm.ChatCompletionStream, error) {
	panic("the describer does not stream")
}

func TestDescriber_SendsATemperatureOnlyWhenSet(t *testing.T) {
	t.Parallel()

	for _, temp := range []*float64{nil, new(0.2)} {
		provider := &recorder{}
		describer := evidencedescriber.New(
			llm.NewClient(provider, "test"),
			evidencedescriber.Config{Model: "gpt-6-luna", Temp: temp, MaxTokens: 1024},
		)

		text, err := describer.Describe(context.Background(), "policy.pdf", "application/pdf", "JVBERi0=")
		require.NoError(t, err)

		assert.Equal(t, "A policy.", *text)
		assert.Equal(t, temp, provider.request.Temperature)
	}
}
