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

package llmtest_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/llm"
	"go.probo.inc/probo/pkg/llm/llmtest"
)

func TestProvider_Script(t *testing.T) {
	t.Parallel()

	t.Run(
		"serves responses in order then fails",
		func(t *testing.T) {
			t.Parallel()

			first := &llm.ChatCompletionResponse{Model: "first"}
			provider := &llmtest.Provider{
				Responses: []*llm.ChatCompletionResponse{first},
			}
			firstReq := &llm.ChatCompletionRequest{Model: "a"}
			secondReq := &llm.ChatCompletionRequest{Model: "b"}

			resp, err := provider.ChatCompletion(context.Background(), firstReq)
			require.NoError(t, err)
			assert.Same(t, first, resp)

			_, err = provider.ChatCompletion(context.Background(), secondReq)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "call 2 has no scripted response")
			assert.Equal(t, 2, provider.Calls())
			assert.Equal(t, []*llm.ChatCompletionRequest{firstReq, secondReq}, provider.Requests())
		},
	)

	t.Run(
		"fails the scripted calls without using up responses",
		func(t *testing.T) {
			t.Parallel()

			failure := errors.New("overloaded")
			answer := llmtest.StopResponse("done")
			provider := &llmtest.Provider{
				Errors:    []error{failure, nil},
				Responses: []*llm.ChatCompletionResponse{answer},
			}

			_, err := provider.ChatCompletion(context.Background(), &llm.ChatCompletionRequest{})
			assert.Same(t, failure, err)

			resp, err := provider.ChatCompletion(context.Background(), &llm.ChatCompletionRequest{})
			require.NoError(t, err)
			assert.Same(t, answer, resp)
		},
	)

	t.Run(
		"serves each response once under concurrent calls",
		func(t *testing.T) {
			t.Parallel()

			const n = 8

			responses := make([]*llm.ChatCompletionResponse, n)
			for i := range responses {
				responses[i] = llmtest.StopResponse(fmt.Sprintf("answer %d", i))
			}

			provider := &llmtest.Provider{Responses: responses}
			served := make([]*llm.ChatCompletionResponse, n)

			var wg sync.WaitGroup
			for i := range n {
				wg.Go(
					func() {
						resp, err := provider.ChatCompletion(context.Background(), &llm.ChatCompletionRequest{})
						assert.NoError(t, err)

						served[i] = resp
					},
				)
			}

			wg.Wait()

			assert.ElementsMatch(t, responses, served)
			assert.Equal(t, n, provider.Calls())
		},
	)

	t.Run(
		"streams events in order",
		func(t *testing.T) {
			t.Parallel()

			provider := &llmtest.Provider{
				Streams: [][]llm.ChatCompletionStreamEvent{
					{
						{Delta: llm.MessageDelta{Content: "a"}},
						{Delta: llm.MessageDelta{Content: "b"}},
					},
				},
			}

			stream, err := provider.ChatCompletionStream(context.Background(), &llm.ChatCompletionRequest{})
			require.NoError(t, err)

			var text string

			for stream.Next() {
				event := stream.Event()
				assert.Equal(t, event, stream.Event(), "Event must not advance the stream")
				text += event.Delta.Content
			}

			assert.Equal(t, "ab", text)
			assert.NoError(t, stream.Err())
			assert.NoError(t, stream.Close())

			_, err = provider.ChatCompletionStream(context.Background(), &llm.ChatCompletionRequest{})
			require.Error(t, err)
			assert.Equal(t, 2, provider.Calls())
		},
	)
}
