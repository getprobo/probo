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

package richtext_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/prosemirror"
	"go.probo.inc/probo/pkg/richtext"
	"go.probo.inc/probo/pkg/richtext/mention"
)

func TestParseMarkdown_Mentions(t *testing.T) {
	t.Parallel()

	tenantID := gid.NewTenantID()
	profileID := gid.New(tenantID, coredata.MembershipProfileEntityType)
	taskID := gid.New(tenantID, coredata.TaskEntityType)
	profileHref := "probo://" + profileID.String()

	t.Run("at-before-bracket mention", func(t *testing.T) {
		t.Parallel()

		doc, err := richtext.ParseMarkdown("Hi @[Jane Doe](" + profileHref + "), please review.")
		require.NoError(t, err)

		raw, err := json.Marshal(doc)
		require.NoError(t, err)

		require.NoError(t, richtext.CommentSchema.Validate(doc))

		ids, err := mention.ProfileIDs(string(raw))
		require.NoError(t, err)
		assert.Equal(t, []gid.GID{profileID}, ids)

		rendered, err := richtext.DocumentMarkdown.Render(doc)
		require.NoError(t, err)
		assert.Equal(t, "Hi @[Jane Doe]("+profileHref+"), please review.\n", rendered)
	})

	t.Run("at-before-bracket at start of paragraph", func(t *testing.T) {
		t.Parallel()

		doc, err := richtext.ParseMarkdown("@[Jane Doe](" + profileHref + ") check this")
		require.NoError(t, err)

		require.Len(t, doc.Content, 1)
		require.Len(t, doc.Content[0].Content, 2)
		assert.Equal(t, prosemirror.NodeMention, doc.Content[0].Content[0].Type)

		attrs, err := doc.Content[0].Content[0].MentionAttrs()
		require.NoError(t, err)
		assert.Equal(t, profileID.String(), attrs.ID)
		assert.Equal(t, "Jane Doe", attrs.Label)
	})

	t.Run("at-inside-bracket mention", func(t *testing.T) {
		t.Parallel()

		doc, err := richtext.ParseMarkdown("Ping [@Jane Doe](" + profileHref + ")")
		require.NoError(t, err)

		raw, err := json.Marshal(doc)
		require.NoError(t, err)

		ids, err := mention.ProfileIDs(string(raw))
		require.NoError(t, err)
		assert.Equal(t, []gid.GID{profileID}, ids)
	})

	mentions := []struct {
		name     string
		markdown string
		label    string
	}{
		{name: "label with an underscore", markdown: "@[Jane_Doe](%s)", label: "Jane_Doe"},
		{name: "label wrapped over two lines", markdown: "@[Jane\nDoe](%s)", label: "Jane Doe"},
		{name: "mention inside bold text", markdown: "**@[Jane Doe](%s)**", label: "Jane Doe"},
	}

	for _, tt := range mentions {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			doc, err := richtext.ParseMarkdown(fmt.Sprintf(tt.markdown, profileHref))
			require.NoError(t, err)

			require.Len(t, doc.Content, 1)
			require.Len(t, doc.Content[0].Content, 1)

			node := doc.Content[0].Content[0]
			require.Equal(t, prosemirror.NodeMention, node.Type)

			attrs, err := node.MentionAttrs()
			require.NoError(t, err)
			assert.Equal(t, profileID.String(), attrs.ID)
			assert.Equal(t, tt.label, attrs.Label)
		})
	}

	longLabel := strings.Repeat("a", prosemirror.MaxMentionLabelBytes+1)

	links := []struct {
		name     string
		markdown string
		href     string
		before   string
		label    []string
	}{
		{name: "non-profile GID", markdown: "@[Some Task](%s)", href: "probo://" + taskID.String(), before: "@", label: []string{"Some Task"}},
		{name: "overlong label", markdown: "@[" + longLabel + "](%s)", href: profileHref, before: "@", label: []string{longLabel}},
		{name: "no at sign", markdown: "[Jane Doe](%s)", href: profileHref, label: []string{"Jane Doe"}},
		{name: "code label with at inside", markdown: "[`@Jane Doe`](%s)", href: profileHref, label: []string{"@Jane Doe"}},
		{name: "code label with at before", markdown: "@[`Jane Doe`](%s)", href: profileHref, before: "@", label: []string{"Jane Doe"}},
		{name: "bold label", markdown: "[**@Jane Doe**](%s)", href: profileHref, label: []string{"@Jane Doe"}},
		{name: "partly bold label", markdown: "@[Jane **Doe**](%s)", href: profileHref, before: "@", label: []string{"Jane ", "Doe"}},
		{name: "code at sign before link", markdown: "`@`[Jane Doe](%s)", href: profileHref, before: "@", label: []string{"Jane Doe"}},
	}

	for _, tt := range links {
		t.Run(tt.name+" stays a link", func(t *testing.T) {
			t.Parallel()

			doc, err := richtext.ParseMarkdown(fmt.Sprintf(tt.markdown, tt.href))
			require.NoError(t, err)
			require.Len(t, doc.Content, 1)

			nodes := doc.Content[0].Content

			if tt.before != "" {
				require.NotEmpty(t, nodes)
				assert.Equal(t, tt.before, nodes[0].Text)
				nodes = nodes[1:]
			}

			require.Len(t, nodes, len(tt.label))

			for i, node := range nodes {
				assertLink(t, node, tt.label[i], tt.href)
			}
		})
	}

	t.Run("adjacent links to the same profile stay separate", func(t *testing.T) {
		t.Parallel()

		doc, err := richtext.ParseMarkdown(fmt.Sprintf("[@Jane](%[1]s)[Doe](%[1]s)", profileHref))
		require.NoError(t, err)
		require.Len(t, doc.Content, 1)

		nodes := doc.Content[0].Content
		require.Len(t, nodes, 2)
		require.Equal(t, prosemirror.NodeMention, nodes[0].Type)

		attrs, err := nodes[0].MentionAttrs()
		require.NoError(t, err)
		assert.Equal(t, "Jane", attrs.Label)
		assertLink(t, nodes[1], "Doe", profileHref)
	})

	t.Run("linked at sign before a link stays a link", func(t *testing.T) {
		t.Parallel()

		doc, err := richtext.ParseMarkdown(fmt.Sprintf("[@](https://example.com)[Jane](%s)", profileHref))
		require.NoError(t, err)
		require.Len(t, doc.Content, 1)

		nodes := doc.Content[0].Content
		require.Len(t, nodes, 2)
		assertLink(t, nodes[0], "@", "https://example.com")
		assertLink(t, nodes[1], "Jane", profileHref)
	})

	t.Run("label with a hard break stays a link", func(t *testing.T) {
		t.Parallel()

		doc, err := richtext.ParseMarkdown(fmt.Sprintf("[@Jane  \nDoe](%s)", profileHref))
		require.NoError(t, err)
		require.Len(t, doc.Content, 1)

		nodes := doc.Content[0].Content
		require.Len(t, nodes, 3)
		assertLink(t, nodes[0], "@Jane", profileHref)
		assert.Equal(t, prosemirror.NodeHardBreak, nodes[1].Type)
		assertLink(t, nodes[2], "Doe", profileHref)
	})

	t.Run("label with an image stays a link", func(t *testing.T) {
		t.Parallel()

		doc, err := richtext.ParseMarkdown(fmt.Sprintf("[@Jane![x](https://example.com/x.png)Doe](%s)", profileHref))
		require.NoError(t, err)
		require.Len(t, doc.Content, 3)

		require.Len(t, doc.Content[0].Content, 1)
		assertLink(t, doc.Content[0].Content[0], "@Jane", profileHref)
		assert.Equal(t, prosemirror.NodeImage, doc.Content[1].Type)
		require.Len(t, doc.Content[2].Content, 1)
		assertLink(t, doc.Content[2].Content[0], "Doe", profileHref)
	})

	t.Run("mention inside a list item", func(t *testing.T) {
		t.Parallel()

		doc, err := richtext.ParseMarkdown(fmt.Sprintf("- ask @[Jane](%s)", profileHref))
		require.NoError(t, err)

		raw, err := json.Marshal(doc)
		require.NoError(t, err)

		ids, err := mention.ProfileIDs(string(raw))
		require.NoError(t, err)
		assert.Equal(t, []gid.GID{profileID}, ids)
	})

	t.Run("hard break after a mention is kept", func(t *testing.T) {
		t.Parallel()

		doc, err := richtext.ParseMarkdown(fmt.Sprintf("@[Jane](%[1]s).  \n@[Doe](%[1]s)", profileHref))
		require.NoError(t, err)
		require.Len(t, doc.Content, 1)

		nodes := doc.Content[0].Content
		require.Len(t, nodes, 4)
		assert.Equal(t, prosemirror.NodeMention, nodes[0].Type)
		assert.Equal(t, prosemirror.NodeHardBreak, nodes[2].Type)
		assert.Equal(t, prosemirror.NodeMention, nodes[3].Type)
	})

	t.Run("probo href mention", func(t *testing.T) {
		t.Parallel()

		doc, err := richtext.ParseMarkdown("Hi @[Jane Doe](" + profileHref + ")")
		require.NoError(t, err)

		raw, err := json.Marshal(doc)
		require.NoError(t, err)

		ids, err := mention.ProfileIDs(string(raw))
		require.NoError(t, err)
		assert.Equal(t, []gid.GID{profileID}, ids)
	})

	t.Run("bare profile id stays a link", func(t *testing.T) {
		t.Parallel()

		doc, err := richtext.ParseMarkdown("@[Jane Doe](" + profileID.String() + ")")
		require.NoError(t, err)
		require.Len(t, doc.Content, 1)

		nodes := doc.Content[0].Content
		require.Len(t, nodes, 2)
		assert.Equal(t, "@", nodes[0].Text)
		assertLink(t, nodes[1], "Jane Doe", profileID.String())
	})

	t.Run("markdown round trip keeps the profile id", func(t *testing.T) {
		t.Parallel()

		doc, err := richtext.ParseMarkdown("Hi @[Jane Doe](probo://" + profileID.String() + ")")
		require.NoError(t, err)

		rendered, err := richtext.DocumentMarkdown.Render(doc)
		require.NoError(t, err)
		assert.Equal(t, "Hi @[Jane Doe](probo://"+profileID.String()+")\n", rendered)

		roundTrip, err := richtext.ParseMarkdown(rendered)
		require.NoError(t, err)

		raw, err := json.Marshal(roundTrip)
		require.NoError(t, err)

		ids, err := mention.ProfileIDs(string(raw))
		require.NoError(t, err)
		assert.Equal(t, []gid.GID{profileID}, ids)
	})

	t.Run("comment markdown round trip keeps the profile id", func(t *testing.T) {
		t.Parallel()

		doc, err := richtext.ParseMarkdown("Hi @[Jane Doe](probo://" + profileID.String() + ")")
		require.NoError(t, err)
		require.NoError(t, richtext.CommentSchema.Validate(doc))

		rendered, err := richtext.CommentMarkdown.Render(doc)
		require.NoError(t, err)
		assert.Equal(t, "Hi @[Jane Doe](probo://"+profileID.String()+")\n", rendered)
	})

	t.Run("label starting with at sign round trips", func(t *testing.T) {
		t.Parallel()

		doc, err := richtext.ParseMarkdown("[@@Jane](" + profileHref + ")")
		require.NoError(t, err)
		require.Len(t, doc.Content, 1)
		require.Len(t, doc.Content[0].Content, 1)
		assert.Equal(t, prosemirror.NodeMention, doc.Content[0].Content[0].Type)

		attrs, err := doc.Content[0].Content[0].MentionAttrs()
		require.NoError(t, err)
		assert.Equal(t, "@Jane", attrs.Label)
		assert.Equal(t, profileID.String(), attrs.ID)

		rendered, err := richtext.DocumentMarkdown.Render(doc)
		require.NoError(t, err)
		assert.Equal(t, "[@@Jane]("+profileHref+")\n", rendered)
	})

	t.Run("enrollment href stays a link", func(t *testing.T) {
		t.Parallel()

		doc, err := richtext.ParseMarkdown("@[Jane Doe](probo://enroll)")
		require.NoError(t, err)
		require.Len(t, doc.Content, 1)

		nodes := doc.Content[0].Content
		require.Len(t, nodes, 2)
		assert.Equal(t, "@", nodes[0].Text)
		assertLink(t, nodes[1], "Jane Doe", "probo://enroll")
	})
}

func assertLink(t *testing.T, node prosemirror.Node, text string, href string) {
	t.Helper()

	require.Equal(t, prosemirror.NodeText, node.Type)
	assert.Equal(t, text, node.Text)
	require.NotEmpty(t, node.Marks)
	require.Equal(t, prosemirror.MarkLink, node.Marks[0].Type)

	attrs, err := node.Marks[0].LinkAttrs()
	require.NoError(t, err)
	assert.Equal(t, href, attrs.Href)
}
