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

type (
	// DocumentFieldAttrs contains attributes for document field nodes. Name
	// selects the value filled in when the document is rendered.
	DocumentFieldAttrs struct {
		Name string `json:"name"`
	}

	// OrganizationLogoAttrs contains attributes for organization logo nodes.
	// Height is in CSS pixels; nil uses the default height.
	OrganizationLogoAttrs struct {
		Height *int `json:"height,omitempty"`
	}
)

// DocumentFieldAttrs parses and returns the document field attributes.
func (n Node) DocumentFieldAttrs() (DocumentFieldAttrs, error) {
	return decodeAttrs(n.Attrs, DocumentFieldAttrs{}, "document field")
}

// OrganizationLogoAttrs parses and returns the organization logo attributes.
func (n Node) OrganizationLogoAttrs() (OrganizationLogoAttrs, error) {
	return decodeAttrs(n.Attrs, OrganizationLogoAttrs{}, "organization logo")
}
