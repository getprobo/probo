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

package tag

import (
	"slices"
	"strings"

	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/searchquery"
	"go.probo.inc/probo/pkg/validator"
)

type InventoryAssetQuery struct {
	// Text is the case-insensitive name match. Nil when the query has no bare words.
	Text *string
	// TagNames are exact tag names. Every name must be present.
	TagNames []string
	// Exclude matches no rows. A tag: query that search would reject, or a
	// type: list that does not include asset, sets it.
	Exclude bool
}

// ParseInventoryAssetQuery reads the inventory list search box.
// A query with no tag: clause stays a name match, including other qualifiers.
// A tag: clause uses the same language as search: every tag:name must match,
// quoted names are kept, and type: other than asset matches nothing.
// An unquoted name keeps colons, so tag:aws/region:us-east-1 is one tag.
// Global search is unchanged.
// An illegal quote before tag: matches nothing. A quote with no tag: stays
// a name match.
func ParseInventoryAssetQuery(raw string) InventoryAssetQuery {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return InventoryAssetQuery{}
	}

	if !hasTagQualifier(trimmed) {
		return InventoryAssetQuery{Text: &trimmed}
	}

	parsed, err := ParseQuery(quoteColonTagNames(trimmed))
	if err != nil || !safeInventoryQuery(parsed) {
		return InventoryAssetQuery{Exclude: true}
	}

	if excludesAssets(parsed.EntityTypes) {
		return InventoryAssetQuery{Exclude: true}
	}

	query := InventoryAssetQuery{TagNames: selectorNames(parsed.Tags)}
	if parsed.Text != "" {
		query.Text = &parsed.Text
	}

	return query
}

// quoteColonTagNames quotes an unquoted tag name that contains a colon.
// The shared lexer ends an ident at the colon, so tag:aws/region:us-east-1
// would be rejected. Global search still uses that lexer unchanged.
func quoteColonTagNames(raw string) string {
	lexer := searchquery.NewLexer(raw)
	tokens := make([]searchquery.Token, 0)

	for {
		tok := lexer.Next()
		if tok.Kind == searchquery.Illegal {
			return raw
		}

		if tok.Kind == searchquery.EOF {
			break
		}

		tokens = append(tokens, tok)
	}

	var rewritten strings.Builder

	last := 0

	changed := false

	for i := 0; i < len(tokens); i++ {
		name, endToken, ok := colonTagName(tokens, i)
		if !ok {
			continue
		}

		start := tokens[i+2].Pos
		end := tokens[endToken].Pos + len(tokens[endToken].Literal)

		rewritten.WriteString(raw[last:start])
		rewritten.WriteString(quoteSearchString(name))

		last = end
		changed = true
		i = endToken
	}

	if !changed {
		return raw
	}

	rewritten.WriteString(raw[last:])

	return rewritten.String()
}

func colonTagName(tokens []searchquery.Token, keyword int) (string, int, bool) {
	if keyword+2 >= len(tokens) {
		return "", 0, false
	}

	if tokens[keyword].Kind != searchquery.Ident || tokens[keyword].Literal != "tag" {
		return "", 0, false
	}

	if tokens[keyword+1].Kind != searchquery.Colon || tokens[keyword+2].Kind != searchquery.Ident {
		return "", 0, false
	}

	parts := []string{tokens[keyword+2].Literal}
	end := keyword + 2

	for end+2 < len(tokens) &&
		tokens[end+1].Kind == searchquery.Colon &&
		tokens[end+2].Kind == searchquery.Ident &&
		adjacent(tokens[end], tokens[end+1]) &&
		adjacent(tokens[end+1], tokens[end+2]) {
		parts = append(parts, tokens[end+2].Literal)
		end += 2
	}

	if end == keyword+2 {
		return "", 0, false
	}

	return strings.Join(parts, ":"), end, true
}

func adjacent(left, right searchquery.Token) bool {
	return left.Pos+len(left.Literal) == right.Pos
}

func quoteSearchString(value string) string {
	var quoted strings.Builder

	quoted.WriteByte('"')

	for i := 0; i < len(value); i++ {
		switch value[i] {
		case '\\', '"':
			quoted.WriteByte('\\')
		}

		quoted.WriteByte(value[i])
	}

	quoted.WriteByte('"')

	return quoted.String()
}

func hasTagQualifier(raw string) bool {
	lexer := searchquery.NewLexer(raw)

	var previous searchquery.Token

	seen := false

	for {
		tok := lexer.Next()
		if seen && previous.Kind == searchquery.Ident && previous.Literal == "tag" && tok.Kind == searchquery.Colon {
			return true
		}

		if tok.Kind == searchquery.Illegal {
			return rawHasTagQualifier(raw[tok.Pos:])
		}

		if tok.Kind == searchquery.EOF {
			return false
		}

		previous = tok
		seen = true
	}
}

// rawHasTagQualifier reports a tag: clause inside text the lexer could not
// finish, such as an unterminated quote that swallowed the clause.
func rawHasTagQualifier(raw string) bool {
	for i := 0; i+len("tag:") <= len(raw); i++ {
		if raw[i:i+len("tag:")] != "tag:" {
			continue
		}

		if i == 0 || isTagBoundary(raw[i-1]) {
			return true
		}
	}

	return false
}

func isTagBoundary(ch byte) bool {
	switch ch {
	case ' ', '\t', '\r', '\n', ':', '=', '"':
		return true
	default:
		return false
	}
}

func safeInventoryQuery(parsed ParsedQuery) bool {
	v := validator.New()

	for _, selector := range parsed.Tags {
		v.Check(selector.Name, "query", validator.Required(), validator.SafeText(nameMaxLength))
	}

	if parsed.Text != "" {
		v.Check(parsed.Text, "query", validator.SafeText(nameMaxLength*4))
	}

	return v.Error() == nil
}

func excludesAssets(entityTypes []uint16) bool {
	if len(entityTypes) == 0 {
		return false
	}

	return !slices.Contains(entityTypes, coredata.AssetEntityType)
}

func selectorNames(selectors []coredata.TagSelector) []string {
	names := make([]string, len(selectors))
	for i, selector := range selectors {
		names[i] = selector.Name
	}

	return names
}
