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

package commentlint

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"strings"
)

type (
	goOwner struct {
		name     string
		kind     string
		exported bool
		blank    bool
	}

	goItem struct {
		c         *ast.Comment
		start     int
		end       int
		trailing  bool
		block     bool
		directive bool
	}
)

var (
	goDirectiveRe = regexp.MustCompile(`^//(go:|line |export |extern |nolint|lint:|gosec|#nosec|\s*\+build)|^//\s*(nolint|trufflehog:ignore|gitleaks:allow|nosemgrep|NOSONAR)`)
	goOutputRe    = regexp.MustCompile(`^//\s*(Unordered output|Output):`)

	// FTR: gqlgen and mcpgen write these doc comments and copy them through
	// on every regeneration, so deleting or tagging them does not stick.
	goCodegenRe = regexp.MustCompile(
		`^// (\w+ is the resolver for the \w+ field\.` +
			`|\w+ returns \w+\.\w+ implementation\.` +
			`|\w+Tool handles the \w+ tool` +
			`|This file will be automatically regenerated` +
			`|will be copied through when generating)`,
	)
)

// ScanGo returns the comments of a Go source file. Generated files
// return no comments, except gqlgen resolver files, which hold
// hand-written code.
func ScanGo(file string, src []byte) ([]Comment, error) {
	fset := token.NewFileSet()

	f, err := parser.ParseFile(fset, file, src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, fmt.Errorf("cannot parse %s: %w", file, err)
	}

	if ast.IsGenerated(f) && !strings.HasSuffix(file, "resolvers.go") {
		return nil, nil
	}

	lines := strings.Split(string(src), "\n")
	owners := goOwners(f)

	var items []goItem

	for _, cg := range f.Comments {
		for _, c := range cg.List {
			p := fset.Position(c.Slash)
			e := fset.Position(c.End())
			before := lines[p.Line-1][:p.Column-1]
			block := strings.HasPrefix(c.Text, "/*")

			items = append(
				items,
				goItem{
					c:         c,
					start:     p.Line,
					end:       e.Line,
					trailing:  strings.TrimSpace(before) != "",
					block:     block,
					directive: !block && goDirectiveRe.MatchString(c.Text),
				},
			)
		}
	}

	var (
		out   []Comment
		group []goItem
	)

	flush := func() {
		if len(group) > 0 {
			out = append(out, goComment(fset, file, lines, owners, group))
		}

		group = nil
	}

	for _, it := range items {
		if len(group) > 0 {
			prev := group[len(group)-1]
			joined := !it.trailing && !it.block && !prev.trailing && !prev.block &&
				it.directive == prev.directive && it.start == prev.end+1

			if !joined {
				flush()
			}
		}

		group = append(group, it)
	}

	flush()

	return out, nil
}

func goComment(
	fset *token.FileSet,
	file string,
	lines []string,
	owners map[token.Pos]goOwner,
	group []goItem,
) Comment {
	first, last := group[0], group[len(group)-1]
	texts := make([]string, 0, len(group))

	for _, it := range group {
		texts = append(texts, it.c.Text)
	}

	c := Comment{
		File:        file,
		Lang:        "go",
		Start:       first.start,
		End:         last.end,
		StartOffset: fset.Position(first.c.Slash).Offset,
		EndOffset:   fset.Position(last.c.End()).Offset,
		Style:       "line",
		Trailing:    first.trailing,
		Text:        strings.Join(texts, "\n"),
	}

	if first.block {
		c.Style = "block"
	}

	o, owned := owners[first.c.Slash]

	switch {
	case owned:
		c.Kind, c.Owner = o.kind, o.name
	case c.Trailing:
		c.Kind = "trailing"
	default:
		c.Kind = "inline"
	}

	if c.Trailing {
		c.Next = strings.TrimSpace(lines[first.start-1][:fset.Position(first.c.Slash).Column-1])
	} else {
		c.Next = nextCode(lines, c.End, "//")
	}

	switch {
	case first.directive:
		c.Exempt = ExemptDirective
	case goCodegenRe.MatchString(texts[0]):
		c.Exempt = ExemptCodegen
	case goOutputRe.MatchString(texts[0]):
		c.Exempt = ExemptTestOutput
	case owned && o.blank:
		c.Exempt = ExemptPlaceholder
	case owned && o.exported:
		c.Exempt = ExemptExportedDoc
	}

	finish(&c)

	return c
}

func goOwners(f *ast.File) map[token.Pos]goOwner {
	owners := map[token.Pos]goOwner{}

	set := func(cg *ast.CommentGroup, o goOwner) {
		if cg == nil {
			return
		}

		for _, c := range cg.List {
			if _, ok := owners[c.Slash]; !ok {
				owners[c.Slash] = o
			}
		}
	}

	set(f.Doc, goOwner{name: f.Name.Name, kind: "package_doc", exported: true})

	ast.Inspect(
		f,
		func(n ast.Node) bool {
			switch d := n.(type) {
			case *ast.FuncDecl:
				name := d.Name.Name
				if d.Recv != nil && len(d.Recv.List) > 0 {
					name = goRecvName(d.Recv.List[0].Type) + "." + name
				}

				set(d.Doc, goOwner{name: name, kind: docKind(d.Name.IsExported()), exported: d.Name.IsExported()})
			case *ast.GenDecl:
				goGenDeclOwner(d, set)
			case *ast.TypeSpec:
				o := goOwner{name: d.Name.Name, kind: docKind(d.Name.IsExported()), exported: d.Name.IsExported()}
				set(d.Doc, o)
				set(d.Comment, o)
			case *ast.ValueSpec:
				o := goValueOwner(d.Names)
				set(d.Doc, o)
				set(d.Comment, o)
			case *ast.Field:
				o := goFieldOwner(d)
				set(d.Doc, o)
				set(d.Comment, o)
			}

			return true
		},
	)

	return owners
}

func goGenDeclOwner(d *ast.GenDecl, set func(*ast.CommentGroup, goOwner)) {
	if d.Tok == token.CONST {
		for _, spec := range d.Specs {
			s, ok := spec.(*ast.ValueSpec)
			if ok && goBlankNames(s.Names) {
				o := goOwner{name: "_", kind: "placeholder", blank: true}
				set(s.Doc, o)
				set(s.Comment, o)
			}
		}
	}

	if d.Doc == nil {
		return
	}

	if len(d.Specs) == 1 {
		switch s := d.Specs[0].(type) {
		case *ast.TypeSpec:
			set(d.Doc, goOwner{name: s.Name.Name, kind: docKind(s.Name.IsExported()), exported: s.Name.IsExported()})
		case *ast.ValueSpec:
			set(d.Doc, goValueOwner(s.Names))
		default:
			set(d.Doc, goOwner{kind: "doc_unexported"})
		}

		return
	}

	o := goOwner{name: "(group)", kind: "doc_group"}

	for _, spec := range d.Specs {
		switch s := spec.(type) {
		case *ast.TypeSpec:
			o.exported = o.exported || s.Name.IsExported()
		case *ast.ValueSpec:
			o.exported = o.exported || goValueOwner(s.Names).exported
		}
	}

	set(d.Doc, o)
}

func goValueOwner(names []*ast.Ident) goOwner {
	o := goOwner{name: names[0].Name}

	for _, n := range names {
		o.exported = o.exported || n.IsExported()
	}

	o.kind = docKind(o.exported)

	return o
}

func goBlankNames(names []*ast.Ident) bool {
	for _, n := range names {
		if n.Name != "_" {
			return false
		}
	}

	return true
}

func goFieldOwner(f *ast.Field) goOwner {
	if len(f.Names) == 0 {
		name := goRecvName(f.Type)

		return goOwner{name: name, kind: "field_doc", exported: ast.IsExported(name)}
	}

	o := goOwner{name: f.Names[0].Name, kind: "field_doc"}

	for _, n := range f.Names {
		o.exported = o.exported || n.IsExported()
	}

	return o
}

func docKind(exported bool) string {
	if exported {
		return "doc_exported"
	}

	return "doc_unexported"
}

func goRecvName(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.StarExpr:
		return goRecvName(t.X)
	case *ast.Ident:
		return t.Name
	case *ast.SelectorExpr:
		return t.Sel.Name
	case *ast.IndexExpr:
		return goRecvName(t.X)
	case *ast.IndexListExpr:
		return goRecvName(t.X)
	}

	return "?"
}
