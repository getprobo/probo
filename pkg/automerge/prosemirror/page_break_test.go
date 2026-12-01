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

package prosemirror_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/automerge"
	automergeprosemirror "go.probo.inc/probo/pkg/automerge/prosemirror"
)

func TestPageBreak_RoundTrip(t *testing.T) {
	t.Parallel()

	const raw = `{"type":"doc","content":[` +
		`{"type":"paragraph","content":[{"type":"text","text":"First"}]},` +
		`{"type":"pageBreak"},` +
		`{"type":"paragraph","content":[{"type":"text","text":"Second"}]}` +
		`]}`

	spans, err := automergeprosemirror.ToSpans(raw)
	require.NoError(t, err)

	actorID, err := automerge.NewActorID()
	require.NoError(t, err)

	document, err := automerge.New(actorID)
	require.NoError(t, err)

	defer func() { _ = document.Close() }()

	text, err := document.CreateText("body")
	require.NoError(t, err)
	require.NoError(t, text.UpdateSpans(spans, automergeprosemirror.UpdateSpansConfig()))

	readback, err := text.Spans()
	require.NoError(t, err)

	rendered, err := automergeprosemirror.Render(readback)
	require.NoError(t, err)
	assert.JSONEq(t, raw, rendered)
}

func TestPageBreak_RenderDropsNestedBreak(t *testing.T) {
	t.Parallel()

	content, err := automergeprosemirror.Render(
		[]automerge.Span{
			{
				Type: automerge.SpanTypeBlock,
				Block: map[string]any{
					"type":    "blockquote",
					"parents": []any{},
				},
			},
			{Type: automerge.SpanTypeText, Text: "Quote"},
			{
				Type: automerge.SpanTypeBlock,
				Block: map[string]any{
					"type":    "page-break",
					"parents": []any{"blockquote"},
				},
			},
		},
	)

	require.NoError(t, err)
	assert.JSONEq(
		t,
		`{
			"type": "doc",
			"content": [{
				"type": "blockquote",
				"content": [{
					"type": "paragraph",
					"content": [{"type": "text", "text": "Quote"}]
				}]
			}]
		}`,
		content,
	)
}
