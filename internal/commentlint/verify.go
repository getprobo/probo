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
	"bytes"
	"errors"
	"fmt"
	"go/scanner"
	"go/token"
	"io"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

type (
	// VerifyResult lists the modified files checked by Verify.
	VerifyResult struct {
		Checked []string
		Skipped []string
		Changed []string
	}

	goToken struct {
		tok token.Token
		lit string
	}
)

// Verify checks that every file modified since rev differs from rev
// only in its comments. Go files are compared token by token; files read
// by the line scanner are compared with all comments and blank space
// removed, and YAML files are also compared after decoding. Other files
// are returned as skipped.
func Verify(root, rev string) (VerifyResult, error) {
	var res VerifyResult

	out, err := git(root, "diff", "--name-only", "--diff-filter=M", "--no-renames", "-z", rev, "--")
	if err != nil {
		return res, fmt.Errorf("cannot list modified files: %w", err)
	}

	for file := range strings.SplitSeq(string(out), "\x00") {
		if file == "" {
			continue
		}

		before, err := git(root, "show", rev+":"+file)
		if err != nil {
			return res, fmt.Errorf("cannot read %s at %s: %w", file, rev, err)
		}

		after, err := os.ReadFile(filepath.Join(root, file))
		if err != nil {
			return res, fmt.Errorf("cannot read %s: %w", file, err)
		}

		same, handled, err := sameCode(file, before, after)
		if err != nil {
			return res, err
		}

		switch {
		case !handled:
			res.Skipped = append(res.Skipped, file)
		case same:
			res.Checked = append(res.Checked, file)
		default:
			res.Changed = append(res.Changed, file)
		}
	}

	return res, nil
}

func sameCode(file string, before, after []byte) (same bool, handled bool, err error) {
	if path.Ext(file) == ".go" {
		return slices.Equal(goTokens(before), goTokens(after)), true, nil
	}

	lang := otherLang(file)
	if lang == "" {
		return false, false, nil
	}

	if stripComments(file, lang, before) != stripComments(file, lang, after) {
		return false, true, nil
	}

	if lang == "yaml" {
		b, errB := decodeYAML(before)
		a, errA := decodeYAML(after)

		if errB != nil || errA != nil {
			return errB != nil && errA != nil, true, nil
		}

		return reflect.DeepEqual(b, a), true, nil
	}

	return true, true, nil
}

func goTokens(src []byte) []goToken {
	fset := token.NewFileSet()
	f := fset.AddFile("", fset.Base(), len(src))

	var (
		s   scanner.Scanner
		out []goToken
	)

	s.Init(f, src, nil, 0)

	for {
		_, tok, lit := s.Scan()
		if tok == token.EOF {
			return out
		}

		if tok == token.SEMICOLON && lit == "\n" {
			lit = ""
		}

		out = append(out, goToken{tok: tok, lit: lit})
	}
}

func stripComments(file, lang string, src []byte) string {
	text := string(src)
	comments := scanOther(file, lang, src)

	if comments == nil && generatedHeader(strings.Split(text, "\n")) {
		return text
	}

	var b strings.Builder

	prev := 0

	for _, c := range comments {
		b.WriteString(text[prev:c.StartOffset])
		prev = c.EndOffset
	}

	b.WriteString(text[prev:])

	return strings.Join(strings.Fields(b.String()), " ")
}

func decodeYAML(src []byte) ([]any, error) {
	dec := yaml.NewDecoder(bytes.NewReader(src))

	var docs []any

	for {
		var v any

		err := dec.Decode(&v)
		if errors.Is(err, io.EOF) {
			return docs, nil
		}

		if err != nil {
			return nil, fmt.Errorf("cannot decode yaml: %w", err)
		}

		docs = append(docs, v)
	}
}
