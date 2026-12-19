// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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

package validator

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	htmlTagRegex            = regexp.MustCompile(`</?[a-zA-Z][^>]*>|<![^>]*>`)
	unsafeCSSDirectiveRe    = regexp.MustCompile(`@(?:import|charset|namespace)\b`)
	unsafeCSSFunctionRe     = regexp.MustCompile(`(?:^|[^a-z0-9_-])(?:url|image-set|-webkit-image-set|expression|src)\s*\(`)
	unsafeCSSPropertyRe     = regexp.MustCompile(`(?:^|[^a-z0-9_-])(?:behavior|-moz-binding)\s*:`)
	unsafeCSSHTMLBreakoutRe = regexp.MustCompile(`</|<!--|-->`)
)

// NoHTML validates that a string does not contain HTML tags.
// It rejects:
// - HTML tags (e.g., <script>, <b>, <div>, etc.)
//
// Plain angle brackets used outside of HTML tags (e.g., "5 < 10") are allowed.
// This helps prevent XSS attacks and ensures user input doesn't contain HTML markup.
// Combine with PrintableText() for comprehensive text field validation.
func NoHTML() ValidatorFunc {
	return func(value any) *ValidationError {
		actualValue, isNil := dereferenceValue(value)
		if isNil {
			return nil
		}

		str, ok := actualValue.(string)
		if !ok {
			return newValidationError(ErrorCodeInvalidFormat, "value must be a string")
		}

		if str == "" {
			return nil
		}

		if htmlTagRegex.MatchString(str) {
			return newValidationError(ErrorCodeInvalidFormat, "must not contain HTML tags")
		}

		return nil
	}
}

// PrintableText validates that a string contains only printable UTF-8 characters.
// It rejects:
// - Control characters (0x00-0x1F and 0x7F-0x9F, including null bytes and tabs, but allows newlines and carriage returns)
// - Unicode direction override characters (RLO, LRO, PDF, etc.)
// - Zero-width characters (ZWSP, ZWNJ, ZWJ, etc.)
// - Other invisible or formatting characters
// - Private use area characters
// - Replacement characters
//
// This validator does NOT check for HTML tags - use NoHTML() for that.
// This validator allows line breaks (newline and carriage return) for multi-line text fields.
// Use NoNewLine() or SafeTextNoNewLine() for single-line fields that should reject line breaks.
func PrintableText() ValidatorFunc {
	return func(value any) *ValidationError {
		actualValue, isNil := dereferenceValue(value)
		if isNil {
			return nil
		}

		str, ok := actualValue.(string)
		if !ok {
			return newValidationError(ErrorCodeInvalidFormat, "value must be a string")
		}

		if str == "" {
			return nil
		}

		// Check each rune for invisible or problematic characters
		for i, r := range str {
			if err := validatePrintableRune(i, r, false); err != nil {
				return err
			}
		}

		return nil
	}
}

func validatePrintableRune(i int, r rune, allowTab bool) *ValidationError {
	// Allow normal space
	if r == ' ' {
		return nil
	}

	// Allow newline (0x0A) and carriage return (0x0D) for multi-line text
	if r == '\n' || r == '\r' {
		return nil
	}

	if allowTab && r == '\t' {
		return nil
	}

	// Reject control characters (0x00-0x1F and 0x7F-0x9F), except allowed whitespace
	if r < 0x20 || (r >= 0x7F && r < 0xA0) {
		return newValidationError(ErrorCodeInvalidFormat, fmt.Sprintf("contains invalid control character at position %d", i))
	}

	// Reject Unicode direction override and formatting characters
	// U+200E LEFT-TO-RIGHT MARK (LRM)
	// U+200F RIGHT-TO-LEFT MARK (RLM)
	// U+202A LEFT-TO-RIGHT EMBEDDING (LRE)
	// U+202B RIGHT-TO-LEFT EMBEDDING (RLE)
	// U+202C POP DIRECTIONAL FORMATTING (PDF)
	// U+202D LEFT-TO-RIGHT OVERRIDE (LRO)
	// U+202E RIGHT-TO-LEFT OVERRIDE (RLO)
	// U+2066 LEFT-TO-RIGHT ISOLATE (LRI)
	// U+2067 RIGHT-TO-LEFT ISOLATE (RLI)
	// U+2068 FIRST STRONG ISOLATE (FSI)
	// U+2069 POP DIRECTIONAL ISOLATE (PDI)
	if r >= 0x200E && r <= 0x200F || r >= 0x202A && r <= 0x202E || r >= 0x2066 && r <= 0x2069 {
		return newValidationError(ErrorCodeInvalidFormat, fmt.Sprintf("contains bidirectional override character at position %d", i))
	}

	// Reject zero-width characters
	// U+200B ZERO WIDTH SPACE (ZWSP)
	// U+200C ZERO WIDTH NON-JOINER (ZWNJ)
	// U+200D ZERO WIDTH JOINER (ZWJ)
	// U+FEFF ZERO WIDTH NO-BREAK SPACE (BOM)
	if r == 0x200B || r == 0x200C || r == 0x200D || r == 0xFEFF {
		return newValidationError(ErrorCodeInvalidFormat, fmt.Sprintf("contains zero-width character at position %d", i))
	}

	// Reject other format characters (Cf category)
	// U+00AD SOFT HYPHEN
	// U+2060 WORD JOINER
	// U+180E MONGOLIAN VOWEL SEPARATOR (deprecated but still problematic)
	if r == 0x00AD || r == 0x2060 || r == 0x180E {
		return newValidationError(ErrorCodeInvalidFormat, fmt.Sprintf("contains invisible formatting character at position %d", i))
	}

	// Reject private use area characters (often used for exploits)
	// U+E000-U+F8FF Private Use Area
	// U+F0000-U+FFFFD Supplementary Private Use Area-A
	// U+100000-U+10FFFD Supplementary Private Use Area-B
	if (r >= 0xE000 && r <= 0xF8FF) || (r >= 0xF0000 && r <= 0xFFFFD) || (r >= 0x100000 && r <= 0x10FFFD) {
		return newValidationError(ErrorCodeInvalidFormat, fmt.Sprintf("contains private use character at position %d", i))
	}

	// Reject replacement character (often indicates encoding issues)
	if r == 0xFFFD {
		return newValidationError(ErrorCodeInvalidFormat, fmt.Sprintf("contains replacement character at position %d", i))
	}

	return nil
}

// SafeCSS validates that a string is bounded, valid UTF-8, contains only
// printable characters suitable for a CSS stylesheet, and excludes constructs
// that load external resources, execute legacy script bindings, or break out
// of HTML style contexts. Unlike SafeText, it permits tab indentation and CSS
// combinators such as '>'.
func SafeCSS(maxLen int) ValidatorFunc {
	maxLenValidator := MaxLen(maxLen)

	return func(value any) *ValidationError {
		actualValue, isNil := dereferenceValue(value)
		if isNil {
			return nil
		}

		str, ok := actualValue.(string)
		if !ok {
			return newValidationError(ErrorCodeInvalidFormat, "value must be a string")
		}

		if err := maxLenValidator(str); err != nil {
			return err
		}

		if !utf8.ValidString(str) {
			return newValidationError(ErrorCodeInvalidFormat, "must be valid UTF-8")
		}

		for i, r := range str {
			if err := validatePrintableRune(i, r, true); err != nil {
				return err
			}
		}

		if str == "" {
			return nil
		}

		return validateCSSContent(str)
	}
}

func validateCSSContent(raw string) *ValidationError {
	spaced, collapsed, err := normalizeCSS(raw)
	if err != nil {
		return err
	}

	candidates := []string{
		strings.ToLower(raw),
		spaced,
		collapsed,
	}

	for _, candidate := range candidates {
		if unsafeCSSHTMLBreakoutRe.MatchString(candidate) {
			return newValidationError(ErrorCodeInvalidFormat, "CSS must not contain HTML tags or comment delimiters")
		}
		if unsafeCSSDirectiveRe.MatchString(candidate) {
			return newValidationError(ErrorCodeInvalidFormat, "CSS must not contain @import, @charset, or @namespace rules")
		}
		if unsafeCSSFunctionRe.MatchString(candidate) {
			return newValidationError(ErrorCodeInvalidFormat, "CSS must not contain url(), image-set(), src(), or expression() functions")
		}
		if unsafeCSSPropertyRe.MatchString(candidate) {
			return newValidationError(ErrorCodeInvalidFormat, "CSS must not contain behavior or -moz-binding properties")
		}
	}

	return nil
}

// normalizeCSS decodes CSS backslash escapes, strips comments, and checks for
// unclosed comments or string literals. It returns both a comment-spaced and a
// comment-collapsed lowercase representation so obfuscated tokens are caught.
func normalizeCSS(input string) (string, string, *ValidationError) {
	var (
		spaced    strings.Builder
		collapsed strings.Builder
		quote     byte
	)

	spaced.Grow(len(input))
	collapsed.Grow(len(input))

	for i := 0; i < len(input); {
		ch := input[i]

		if quote != 0 {
			if ch == '\\' {
				if i+1 >= len(input) {
					return "", "", newValidationError(ErrorCodeInvalidFormat, "CSS contains unterminated escape sequence")
				}
				// Escaped newline continues a CSS string literal.
				if input[i+1] == '\n' {
					i += 2
					continue
				}
				if input[i+1] == '\r' {
					if i+2 < len(input) && input[i+2] == '\n' {
						i += 3
					} else {
						i += 2
					}
					continue
				}
				decoded, next := decodeCSSEscape(input, i)
				lower := unicode.ToLower(decoded)
				spaced.WriteRune(lower)
				collapsed.WriteRune(lower)
				i = next
				continue
			}

			if ch == '\n' || ch == '\r' {
				return "", "", newValidationError(ErrorCodeInvalidFormat, "CSS contains unterminated string literal")
			}

			r, size := utf8.DecodeRuneInString(input[i:])
			lower := unicode.ToLower(r)
			spaced.WriteRune(lower)
			collapsed.WriteRune(lower)
			if ch == quote {
				quote = 0
			}
			i += size
			continue
		}

		if ch == '/' && i+1 < len(input) && input[i+1] == '*' {
			end := strings.Index(input[i+2:], "*/")
			if end < 0 {
				return "", "", newValidationError(ErrorCodeInvalidFormat, "CSS contains unclosed comment")
			}
			spaced.WriteByte(' ')
			i += 2 + end + 2
			continue
		}

		if ch == '"' || ch == '\'' {
			quote = ch
			spaced.WriteByte(ch)
			collapsed.WriteByte(ch)
			i++
			continue
		}

		if ch == '\\' {
			if i+1 >= len(input) {
				return "", "", newValidationError(ErrorCodeInvalidFormat, "CSS contains unterminated escape sequence")
			}
			decoded, next := decodeCSSEscape(input, i)
			lower := unicode.ToLower(decoded)
			spaced.WriteRune(lower)
			collapsed.WriteRune(lower)
			i = next
			continue
		}

		r, size := utf8.DecodeRuneInString(input[i:])
		lower := unicode.ToLower(r)
		spaced.WriteRune(lower)
		collapsed.WriteRune(lower)
		i += size
	}

	if quote != 0 {
		return "", "", newValidationError(ErrorCodeInvalidFormat, "CSS contains unterminated string literal")
	}

	return spaced.String(), collapsed.String(), nil
}

func decodeCSSEscape(input string, backslashIdx int) (rune, int) {
	j := backslashIdx + 1
	hexEnd := j
	for hexEnd < len(input) && hexEnd-j < 6 && isHexDigit(input[hexEnd]) {
		hexEnd++
	}

	if hexEnd > j {
		codepoint, err := strconv.ParseUint(input[j:hexEnd], 16, 32)
		next := hexEnd
		// Per CSS Syntax Level 3, a single whitespace character after a hex escape is consumed.
		if next < len(input) {
			switch input[next] {
			case ' ', '\t', '\n', '\f':
				next++
			case '\r':
				next++
				if next < len(input) && input[next] == '\n' {
					next++
				}
			}
		}

		if err != nil || codepoint == 0 || codepoint > utf8.MaxRune || (codepoint >= 0xD800 && codepoint <= 0xDFFF) {
			return unicode.ReplacementChar, next
		}

		return rune(codepoint), next
	}

	r, size := utf8.DecodeRuneInString(input[j:])
	return r, j + size
}

func isHexDigit(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')
}

// NoNewLine validates that a string does not contain newline or carriage return characters.
// It rejects:
// - Newline characters (\n, 0x0A)
// - Carriage return characters (\r, 0x0D)
//
// This is useful for validating single-line fields like names and titles where line breaks
// should not be allowed.
func NoNewLine() ValidatorFunc {
	return func(value any) *ValidationError {
		actualValue, isNil := dereferenceValue(value)
		if isNil {
			return nil
		}

		str, ok := actualValue.(string)
		if !ok {
			return newValidationError(ErrorCodeInvalidFormat, "value must be a string")
		}

		if str == "" {
			return nil
		}

		for i, r := range str {
			if r == '\n' {
				return newValidationError(ErrorCodeInvalidFormat, fmt.Sprintf("contains newline character at position %d", i))
			}

			if r == '\r' {
				return newValidationError(ErrorCodeInvalidFormat, fmt.Sprintf("contains carriage return character at position %d", i))
			}
		}

		return nil
	}
}

// SafeText validates that a string is non-empty, bounded, and contains only safe content.
// It combines NotEmpty, MaxLen, NoHTML, and PrintableText validators.
// This allows newlines and carriage returns for multi-line text fields.
// Use SafeTextNoNewLine for single-line field validation that should reject line breaks.
func SafeText(maxLen int) ValidatorFunc {
	validators := []ValidatorFunc{
		NotEmpty(),
		MaxLen(maxLen),
		NoHTML(),
		PrintableText(),
	}

	return func(value any) *ValidationError {
		for _, validator := range validators {
			if err := validator(value); err != nil {
				return err
			}
		}

		return nil
	}
}

// SafeTextNoNewLine validates that a string is non-empty, bounded, and contains only safe content
// without newlines or carriage returns. It combines NotEmpty, MaxLen, NoHTML, PrintableText, and NoNewLine validators.
// This is ideal for validating single-line fields like names, titles, and display names.
func SafeTextNoNewLine(maxLen int) ValidatorFunc {
	validators := []ValidatorFunc{
		NotEmpty(),
		MaxLen(maxLen),
		NoHTML(),
		PrintableText(),
		NoNewLine(),
	}

	return func(value any) *ValidationError {
		for _, validator := range validators {
			if err := validator(value); err != nil {
				return err
			}
		}

		return nil
	}
}
