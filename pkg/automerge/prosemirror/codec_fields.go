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

package prosemirror

import "go.probo.inc/probo/pkg/prosemirror"

type (
	// documentFieldCodec and organizationLogoCodec are inline embeds, like
	// mentionCodec: they live inside a text block and Render is never
	// consulted.
	documentFieldCodec    struct{ baseCodec }
	organizationLogoCodec struct{ baseCodec }
)

func (documentFieldCodec) Node() prosemirror.NodeType { return prosemirror.NodeDocumentField }

func (documentFieldCodec) Block() string { return blockTypeDocumentField }

func (documentFieldCodec) Role() blockRole { return roleInlineEmbed }

func (documentFieldCodec) ToAttrs(attrs map[string]any) map[string]any {
	return attachmentAttributes(attrs, "name")
}

func (documentFieldCodec) Render(_ block, children []node) ([]node, string) {
	return append([]node{{Type: blockNodeNames[blockTypeDocumentField]}}, children...), ""
}

func (organizationLogoCodec) Node() prosemirror.NodeType { return prosemirror.NodeOrganizationLogo }

func (organizationLogoCodec) Block() string { return blockTypeOrganizationLogo }

func (organizationLogoCodec) Role() blockRole { return roleInlineEmbed }

func (organizationLogoCodec) ToAttrs(attrs map[string]any) map[string]any {
	return attachmentAttributes(attrs, "height")
}

func (organizationLogoCodec) Render(_ block, children []node) ([]node, string) {
	return append([]node{{Type: blockNodeNames[blockTypeOrganizationLogo]}}, children...), ""
}
