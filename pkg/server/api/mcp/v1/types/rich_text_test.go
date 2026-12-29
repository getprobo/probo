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

package types

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/richtext"
)

func TestRichTextToMarkdown(t *testing.T) {
	t.Parallel()

	doc, err := richtext.ParseMarkdown("MCP **comment**")
	require.NoError(t, err)

	encoded, err := json.Marshal(doc)
	require.NoError(t, err)

	t.Run("empty", func(t *testing.T) {
		t.Parallel()

		got, err := richTextToMarkdown("")
		require.NoError(t, err)
		assert.Equal(t, "", got)
	})

	t.Run("prosemirror json", func(t *testing.T) {
		t.Parallel()

		got, err := richTextToMarkdown(string(encoded))
		require.NoError(t, err)
		assert.Equal(t, "MCP **comment**\n", got)
	})

	t.Run("legacy plain text", func(t *testing.T) {
		t.Parallel()

		_, err := richTextToMarkdown("Oldest MCP comment")
		require.Error(t, err)
	})

	t.Run("render error", func(t *testing.T) {
		t.Parallel()

		_, err := richTextToMarkdown(`{"type":"doc","content":[{"type":"unknownWidget"}]}`)
		require.Error(t, err)
	})

	t.Run("task mention keeps profile id", func(t *testing.T) {
		t.Parallel()

		profileID := gid.New(gid.NewTenantID(), coredata.MembershipProfileEntityType).String()
		content := `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"mention","attrs":{"id":"` + profileID + `","label":"Jane Doe"}}]}]}`

		plain, err := richTextToMarkdown(content)
		require.NoError(t, err)
		assert.Equal(t, "@Jane Doe\n", plain)

		got, err := taskRichTextToMarkdown(content)
		require.NoError(t, err)
		assert.Equal(t, "@[Jane Doe]("+profileID+")\n", got)
	})
}
