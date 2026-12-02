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

// Package field defines the nodes of document headers and footers whose
// content is filled in when the document is rendered: the document fields
// (page number, title, version...) and the organization logo.
package field

import (
	"fmt"
	"slices"

	"go.probo.inc/probo/pkg/prosemirror"
)

type (
	// Name selects the value a document field shows.
	Name string

	documentFieldSpec    struct{}
	organizationLogoSpec struct{}
)

const (
	NamePageNumber     Name = "pageNumber"
	NameTotalPages     Name = "totalPages"
	NameTitle          Name = "title"
	NameVersion        Name = "version"
	NameClassification Name = "classification"
	NamePublishedAt    Name = "publishedAt"
)

const (
	// LogoDefaultHeight is the height of a logo node without a height attr.
	LogoDefaultHeight = 32
	LogoMinHeight     = 8
	LogoMaxHeight     = 200
)

var names = []Name{
	NamePageNumber,
	NameTotalPages,
	NameTitle,
	NameVersion,
	NameClassification,
	NamePublishedAt,
}

// Names returns the document field names, in the order the editor lists them.
func Names() []Name {
	return slices.Clone(names)
}

// Valid reports whether n is a known document field name.
func (n Name) Valid() bool {
	return slices.Contains(names, n)
}

// DocumentField is an inline atom that shows a value of the rendered
// document, selected by its name attr.
func DocumentField() prosemirror.NodeSpec {
	return documentFieldSpec{}
}

func (documentFieldSpec) Name() prosemirror.NodeType {
	return prosemirror.NodeDocumentField
}

func (documentFieldSpec) Group() prosemirror.Group {
	return prosemirror.GroupInline
}

func (documentFieldSpec) Content() prosemirror.ContentRule {
	return prosemirror.ContentRule{}
}

func (documentFieldSpec) Visible() bool {
	return true
}

func (documentFieldSpec) Check(n *prosemirror.Node, mode prosemirror.CheckMode) error {
	if err := prosemirror.ValidateLeaf(n); err != nil {
		return fmt.Errorf("cannot validate document field node: %w", err)
	}

	attrs, err := n.DocumentFieldAttrs()
	if err != nil {
		return fmt.Errorf("cannot validate document field node: %w", err)
	}

	if !Name(attrs.Name).Valid() {
		return fmt.Errorf("cannot validate document field node: invalid name %q", attrs.Name)
	}

	if mode != prosemirror.CheckSanitize {
		return nil
	}

	if err := n.SetAttrs(attrs); err != nil {
		return fmt.Errorf("cannot validate document field node: %w", err)
	}

	return nil
}

// OrganizationLogo is an inline atom that shows the organization's
// horizontal logo.
func OrganizationLogo() prosemirror.NodeSpec {
	return organizationLogoSpec{}
}

func (organizationLogoSpec) Name() prosemirror.NodeType {
	return prosemirror.NodeOrganizationLogo
}

func (organizationLogoSpec) Group() prosemirror.Group {
	return prosemirror.GroupInline
}

func (organizationLogoSpec) Content() prosemirror.ContentRule {
	return prosemirror.ContentRule{}
}

func (organizationLogoSpec) Visible() bool {
	return true
}

func (organizationLogoSpec) Check(n *prosemirror.Node, mode prosemirror.CheckMode) error {
	if err := prosemirror.ValidateLeaf(n); err != nil {
		return fmt.Errorf("cannot validate organization logo node: %w", err)
	}

	attrs, err := n.OrganizationLogoAttrs()
	if err != nil {
		return fmt.Errorf("cannot validate organization logo node: %w", err)
	}

	if attrs.Height != nil && (*attrs.Height < LogoMinHeight || *attrs.Height > LogoMaxHeight) {
		return fmt.Errorf(
			"cannot validate organization logo node: height must be between %d and %d",
			LogoMinHeight,
			LogoMaxHeight,
		)
	}

	if mode != prosemirror.CheckSanitize {
		return nil
	}

	if err := n.SetAttrs(attrs); err != nil {
		return fmt.Errorf("cannot validate organization logo node: %w", err)
	}

	return nil
}

// LogoHeight returns the height a logo node renders at.
func LogoHeight(attrs prosemirror.OrganizationLogoAttrs) int {
	if attrs.Height == nil {
		return LogoDefaultHeight
	}

	return *attrs.Height
}
