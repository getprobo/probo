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
	"path"
	"regexp"
	"strings"
)

type (
	blockDelim struct {
		open  string
		close string
	}

	otherItem struct {
		start     int
		end       int
		startOff  int
		endOff    int
		raw       string
		trailing  bool
		block     bool
		directive bool
		makeHelp  bool
	}
)

var (
	hashLangs = map[string]bool{
		"yaml": true, "shell": true, "makefile": true, "docker": true, "graphql": true,
		"toml": true, "terraform": true, "config": true, "powershell": true,
	}

	lineMarkers = map[string][]string{
		"sql":       {"--"},
		"terraform": {"#", "//"},
		"swift":     {"//"},
		"rust":      {"//"},
		"css":       {},
		"template":  {},
	}

	blockDelims = map[string][]blockDelim{
		"sql":        {{"/*", "*/"}},
		"css":        {{"/*", "*/"}},
		"terraform":  {{"/*", "*/"}},
		"swift":      {{"/*", "*/"}},
		"rust":       {{"/*", "*/"}},
		"template":   {{"<!--", "-->"}, {"{{/*", "*/}}"}, {"{{- /*", "*/ -}}"}, {"{{- /*", "*/}}"}, {"{{/*", "*/ -}}"}},
		"powershell": {{"<#", "#>"}},
	}

	otherDirectiveRe = regexp.MustCompile(
		`(?i)^(#!|#\s*(typed:|frozen_string_literal:|shellcheck|yaml-language-server|syntax=|escape=|check=|hadolint|noqa|nosec|trivy:ignore|checkov:skip|tfsec:ignore|-\*-|@schema|prettier-ignore)` +
			`|(#|//|--)\s*(trufflehog:ignore|gitleaks:allow|nosemgrep|NOSONAR)|--\s*\+goose|--\s*name:|/\*\s*stylelint-|//\s*swift-format-ignore|//\s*swiftlint:|\{\{-?\s*/\*\s*vim:)`,
	)
	yamlBlockScalarRe = regexp.MustCompile(`(:|^\s*-)\s*[|>][-+0-9]*\s*(#.*)?$`)
	heredocRe         = regexp.MustCompile(`<<(-?)\s*['"]?([A-Za-z_][A-Za-z0-9_]*)['"]?`)
	configDocRe       = regexp.MustCompile(`(^|/)values[\w.-]*\.ya?ml(\.example)?$|\.example$|(^|/)\.env`)
)

func otherLang(file string) string {
	base := path.Base(file)
	ext := strings.TrimPrefix(path.Ext(base), ".")

	switch {
	case ext == "sql":
		return "sql"
	case ext == "yaml" || ext == "yml":
		return "yaml"
	case ext == "sh":
		return "shell"
	case ext == "ps1":
		return "powershell"
	case base == "GNUmakefile" || base == "Makefile" || ext == "mk":
		return "makefile"
	case base == "Dockerfile" || strings.HasPrefix(base, "Dockerfile."):
		return "docker"
	case ext == "graphql":
		return "graphql"
	case ext == "toml":
		return "toml"
	case ext == "tf":
		return "terraform"
	case ext == "css":
		return "css"
	case ext == "html" || ext == "tmpl" || ext == "tpl" || ext == "wxs":
		return "template"
	case ext == "swift":
		return "swift"
	case ext == "rs":
		return "rust"
	}

	switch base {
	case ".gitignore", ".dockerignore", ".helmignore", ".gitattributes", ".npmrc", ".shellcheckrc", "Caddyfile", ".gitmodules":
		return "config"
	}

	if ext == "example" {
		return "config"
	}

	return ""
}

func stripStrings(line, quotes string) string {
	var (
		b   strings.Builder
		q   rune
		esc bool
	)

	for _, ch := range line {
		switch {
		case q != 0 && esc:
			esc = false

			b.WriteRune(' ')
		case q != 0 && ch == '\\':
			esc = true

			b.WriteRune(' ')
		case q != 0 && ch == q:
			q = 0

			b.WriteRune(ch)
		case q != 0:
			b.WriteRune(' ')
		default:
			if strings.ContainsRune(quotes, ch) {
				q = ch
			}

			b.WriteRune(ch)
		}
	}

	return b.String()
}

func findLineComment(line, marker, lang string) int {
	quotes := `"'`
	if lang == "makefile" || lang == "docker" || lang == "config" {
		quotes = `"`
	}

	s := stripStrings(line, quotes)

	if marker == "#" {
		for i := 0; i < len(s); i++ {
			if s[i] != '#' || (i > 0 && s[i-1] != ' ' && s[i-1] != '\t') {
				continue
			}

			if lang == "shell" && i > 0 && s[i-1] == '$' {
				continue
			}

			return i
		}

		return -1
	}

	for i := strings.Index(s, marker); i >= 0; {
		if marker == "//" && i > 0 && s[i-1] == ':' {
			next := strings.Index(s[i+2:], marker)
			if next < 0 {
				return -1
			}

			i += 2 + next

			continue
		}

		return i
	}

	return -1
}

func scanOther(file, lang string, src []byte) []Comment {
	text := string(src)
	lines := strings.Split(text, "\n")

	if generatedHeader(lines) {
		return nil
	}

	offsets := make([]int, len(lines)+1)
	for i, l := range lines {
		offsets[i+1] = offsets[i] + len(l) + 1
	}

	markers, ok := lineMarkers[lang]
	if !ok && hashLangs[lang] {
		markers = []string{"#"}
	}

	quotes := `"'`

	switch lang {
	case "sql":
		quotes = `'`
	case "template":
		quotes = ""
	}

	var (
		items        []otherItem
		scalarIndent = -1
		heredocEnd   string
		heredocTrim  bool
	)

	for i := 0; i < len(lines); i++ {
		line := lines[i]

		if heredocEnd != "" {
			t := line
			if heredocTrim {
				t = strings.TrimLeft(line, "\t")
			}

			if t == heredocEnd {
				heredocEnd = ""
			}

			continue
		}

		if scalarIndent >= 0 {
			if strings.TrimSpace(line) == "" || indentOf(line) > scalarIndent {
				continue
			}

			scalarIndent = -1
		}

		if item, j, ok := blockComment(text, lines, offsets, i, lang, quotes); ok {
			items = append(items, item)
			i = j

			continue
		}

		best := -1

		for _, m := range markers {
			c := findLineComment(line, m, lang)
			if c >= 0 && (best < 0 || c < best) {
				best = c
			}
		}

		code := line
		if best >= 0 {
			raw := strings.TrimRight(line[best:], " \t\r")
			code = line[:best]

			items = append(
				items,
				otherItem{
					start:     i + 1,
					end:       i + 1,
					startOff:  offsets[i] + best,
					endOff:    offsets[i] + best + len(raw),
					raw:       raw,
					trailing:  strings.TrimSpace(code) != "",
					directive: otherDirectiveRe.MatchString(raw),
					makeHelp:  lang == "makefile" && strings.HasPrefix(raw, "##"),
				},
			)
		}

		switch lang {
		case "yaml":
			if yamlBlockScalarRe.MatchString(strings.TrimRight(code, " \t")) || yamlBlockScalarRe.MatchString(line) {
				scalarIndent = indentOf(line)
			}
		case "shell", "docker", "makefile":
			if m := heredocRe.FindStringSubmatch(stripStrings(code, `"`)); m != nil && !strings.Contains(code, "<<<") {
				heredocEnd, heredocTrim = m[2], m[1] == "-"
			}
		}
	}

	return groupOther(file, lang, lines, offsets, items)
}

func blockComment(
	text string,
	lines []string,
	offsets []int,
	i int,
	lang string,
	quotes string,
) (otherItem, int, bool) {
	line := lines[i]

	for _, d := range blockDelims[lang] {
		col := strings.Index(stripStrings(line, quotes), d.open)
		if col < 0 {
			continue
		}

		j := i
		rest := line[col+len(d.open):]
		endCol := strings.Index(rest, d.close)

		if endCol >= 0 {
			endCol += col + len(d.open)
		}

		for endCol < 0 && j+1 < len(lines) {
			j++
			endCol = strings.Index(lines[j], d.close)
		}

		endOff := offsets[j] + len(lines[j])
		if endCol >= 0 {
			endOff = offsets[j] + endCol + len(d.close)
		}

		startOff := offsets[i] + col
		raw := text[startOff:endOff]

		return otherItem{
			start:     i + 1,
			end:       j + 1,
			startOff:  startOff,
			endOff:    endOff,
			raw:       raw,
			trailing:  strings.TrimSpace(line[:col]) != "",
			block:     true,
			directive: otherDirectiveRe.MatchString(raw),
		}, j, true
	}

	return otherItem{}, i, false
}

func groupOther(
	file string,
	lang string,
	lines []string,
	offsets []int,
	items []otherItem,
) []Comment {
	var (
		out   []Comment
		group []otherItem
	)

	flush := func() {
		if len(group) == 0 {
			return
		}

		first, last := group[0], group[len(group)-1]
		raws := make([]string, 0, len(group))

		for _, it := range group {
			raws = append(raws, it.raw)
		}

		c := Comment{
			File:        file,
			Lang:        lang,
			Start:       first.start,
			End:         last.end,
			StartOffset: first.startOff,
			EndOffset:   last.endOff,
			Style:       "line",
			Trailing:    first.trailing,
			Kind:        "inline",
			Text:        strings.Join(raws, "\n"),
		}

		if first.block {
			c.Style = "block"
		}

		if c.Trailing {
			c.Kind = "trailing"
			c.Next = strings.TrimSpace(lines[first.start-1][:first.startOff-offsets[first.start-1]])
		} else {
			c.Next = nextCode(lines, c.End, commentPrefix(lang))
		}

		switch {
		case first.directive:
			c.Exempt = ExemptDirective
		case first.makeHelp:
			c.Exempt = ExemptMakeHelp
		case lang == "sql" && strings.Contains(file, "/migrations/"):
			c.Exempt = ExemptMigration
		case lang == "config" || configDocRe.MatchString(file):
			c.Exempt = ExemptConfigDoc
		}

		finish(&c)
		out = append(out, c)
		group = nil
	}

	for _, it := range items {
		if len(group) > 0 {
			prev := group[len(group)-1]
			joined := !it.block && !prev.block && !it.trailing && !prev.trailing &&
				it.directive == prev.directive && it.makeHelp == prev.makeHelp && it.start == prev.end+1

			if !joined {
				flush()
			}
		}

		group = append(group, it)
	}

	flush()

	return out
}

func commentPrefix(lang string) string {
	switch lang {
	case "sql":
		return "--"
	case "swift", "rust":
		return "//"
	case "css", "template":
		return ""
	}

	return "#"
}

func indentOf(line string) int {
	return len(line) - len(strings.TrimLeft(line, " \t"))
}

func generatedHeader(lines []string) bool {
	for i, l := range lines {
		if i >= 5 {
			break
		}

		if strings.Contains(l, "DO NOT EDIT") || strings.Contains(l, "@generated") {
			return true
		}
	}

	return false
}
