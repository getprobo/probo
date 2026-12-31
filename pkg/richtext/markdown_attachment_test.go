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

package richtext

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/prosemirror"
	"go.probo.inc/probo/pkg/richtext/attachment"
)

func TestParseMarkdown_RestoresUploadedImageAndFile(t *testing.T) {
	t.Parallel()

	fileID := gid.New(gid.TenantID{}, coredata.FileEntityType).String()
	href := attachment.MarkdownHref(fileID)
	path := attachment.Path(fileID)

	doc, err := ParseMarkdown("![diagram](" + href + ")\n\n[policy.pdf](" + href + ")\n\nsee [policy.pdf](" + href + ") here")
	require.NoError(t, err)
	require.Len(t, doc.Content, 3)

	imageAttrs, err := doc.Content[0].ImageAttrs()
	require.NoError(t, err)
	require.NotNil(t, imageAttrs.FileID)
	assert.Equal(t, fileID, *imageAttrs.FileID)
	assert.Empty(t, imageAttrs.Src)

	assert.Equal(t, prosemirror.NodeFile, doc.Content[1].Type)
	fileAttrs, err := doc.Content[1].FileAttrs()
	require.NoError(t, err)
	assert.Equal(t, fileID, fileAttrs.FileID)
	assert.Equal(t, "policy.pdf", fileAttrs.FileName)

	assert.Equal(t, prosemirror.NodeParagraph, doc.Content[2].Type)

	short, err := ParseMarkdown("![diagram](" + href + ")\n\n[policy.pdf](" + href + ")")
	require.NoError(t, err)
	require.Len(t, short.Content, 2)
	assert.Equal(t, prosemirror.NodeFile, short.Content[1].Type)

	cellDoc, err := ParseMarkdown("| File |\n| --- |\n| [policy.pdf](" + href + ") |\n")
	require.NoError(t, err)
	require.NoError(t, DocumentSchema.Validate(cellDoc))
	cell := cellDoc.Content[0].Content[1].Content[0]
	require.Len(t, cell.Content, 1)
	assert.Equal(t, prosemirror.NodeFile, cell.Content[0].Type)
	cellAttrs, err := cell.Content[0].FileAttrs()
	require.NoError(t, err)
	assert.Equal(t, fileID, cellAttrs.FileID)

	refs := attachment.Referenced(cellDoc)
	require.Len(t, refs, 1)
	assert.Equal(t, fileID, refs[0].ID)

	legacy, err := ParseMarkdown("![diagram](" + path + ")\n\n[policy.pdf](" + path + ")")
	require.NoError(t, err)
	require.Len(t, legacy.Content, 2)
	legacyImage, err := legacy.Content[0].ImageAttrs()
	require.NoError(t, err)
	require.NotNil(t, legacyImage.FileID)
	assert.Equal(t, fileID, *legacyImage.FileID)
	assert.Equal(t, prosemirror.NodeFile, legacy.Content[1].Type)

	absolute, err := ParseMarkdown("![diagram](https://app.example/api/files/v1/" + fileID + ")")
	require.NoError(t, err)
	require.Len(t, absolute.Content, 1)
	absoluteAttrs, err := absolute.Content[0].ImageAttrs()
	require.NoError(t, err)
	require.NotNil(t, absoluteAttrs.FileID)
	assert.Equal(t, fileID, *absoluteAttrs.FileID)

	rendered, err := DocumentMarkdown.Render(short)
	require.NoError(t, err)
	assert.Contains(t, rendered, "![diagram]("+href+")")
	assert.Contains(t, rendered, "[policy.pdf]("+href+")")
}

func TestDocumentMarkdown_TableCellHTMLUsesProboHref(t *testing.T) {
	t.Parallel()

	fileID := gid.New(gid.TenantID{}, coredata.FileEntityType).String()
	href := attachment.MarkdownHref(fileID)

	doc, err := ParseMarkdown("| Image |\n| --- |\n| ![diagram](" + href + ") |\n")
	require.NoError(t, err)

	rendered, err := DocumentMarkdown.Render(doc)
	require.NoError(t, err)
	assert.Contains(t, rendered, href)
	assert.NotContains(t, rendered, attachment.Path(fileID))
}

func TestParseMarkdown_ProfileGIDIsNotAFile(t *testing.T) {
	t.Parallel()

	profileID := gid.New(gid.TenantID{}, coredata.MembershipProfileEntityType).String()
	href := "probo://" + profileID

	imageDoc, err := ParseMarkdown("![diagram](" + href + ")")
	require.NoError(t, err)
	require.Len(t, imageDoc.Content, 1)
	assert.Equal(t, prosemirror.NodeImage, imageDoc.Content[0].Type)
	imageAttrs, err := imageDoc.Content[0].ImageAttrs()
	require.NoError(t, err)
	assert.Nil(t, imageAttrs.FileID)
	assert.Equal(t, href, imageAttrs.Src)

	fileDoc, err := ParseMarkdown("[policy.pdf](" + href + ")")
	require.NoError(t, err)
	require.Len(t, fileDoc.Content, 1)
	assert.Equal(t, prosemirror.NodeParagraph, fileDoc.Content[0].Type)

	legacyPath := attachment.Path(profileID)
	legacyDoc, err := ParseMarkdown("[policy.pdf](" + legacyPath + ")")
	require.NoError(t, err)
	require.Len(t, legacyDoc.Content, 1)
	assert.Equal(t, prosemirror.NodeParagraph, legacyDoc.Content[0].Type)
}
