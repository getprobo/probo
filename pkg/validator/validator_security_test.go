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
	"strings"
	"testing"
)

func TestNoHTML(t *testing.T) {
	t.Run("valid text without HTML", func(t *testing.T) {
		str := "This is a normal text"

		err := NoHTML()(&str)
		if err != nil {
			t.Errorf("expected no error, got: %v", err)
		}
	})

	t.Run("valid text with special characters", func(t *testing.T) {
		str := "Price: $10.99 - 20% off!"

		err := NoHTML()(&str)
		if err != nil {
			t.Errorf("expected no error, got: %v", err)
		}
	})

	t.Run("valid UTF-8 text", func(t *testing.T) {
		str := "José García 张伟"

		err := NoHTML()(&str)
		if err != nil {
			t.Errorf("expected no error, got: %v", err)
		}
	})

	t.Run("valid text with emojis", func(t *testing.T) {
		str := "Hello World 🌍"

		err := NoHTML()(&str)
		if err != nil {
			t.Errorf("expected no error, got: %v", err)
		}
	})

	t.Run("invalid - script tag XSS", func(t *testing.T) {
		str := "<script>alert('xss')</script>"

		err := NoHTML()(&str)
		if err == nil {
			t.Fatal("expected validation error for script tag")
		} else if !strings.Contains(err.Message, "HTML tags") {
			t.Errorf("unexpected error message: %s", err.Message)
		}
	})

	t.Run("invalid - simple bold tag", func(t *testing.T) {
		str := "Hello <b>World</b>"

		err := NoHTML()(&str)
		if err == nil {
			t.Fatal("expected validation error for bold tag")
		} else if !strings.Contains(err.Message, "HTML tags") {
			t.Errorf("unexpected error message: %s", err.Message)
		}
	})

	t.Run("invalid - div tag", func(t *testing.T) {
		str := "<div>Content</div>"

		err := NoHTML()(&str)
		if err == nil {
			t.Error("expected validation error for div tag")
		}
	})

	t.Run("invalid - self-closing tag", func(t *testing.T) {
		str := "Line break<br/>here"

		err := NoHTML()(&str)
		if err == nil {
			t.Error("expected validation error for self-closing tag")
		}
	})

	t.Run("invalid - img tag", func(t *testing.T) {
		str := `<img src="x" onerror="alert(1)">`

		err := NoHTML()(&str)
		if err == nil {
			t.Error("expected validation error for img tag")
		}
	})

	t.Run("invalid - anchor tag", func(t *testing.T) {
		str := `<a href="javascript:alert(1)">Click</a>`

		err := NoHTML()(&str)
		if err == nil {
			t.Error("expected validation error for anchor tag")
		}
	})

	t.Run("valid - less than symbol", func(t *testing.T) {
		str := "5 < 10"

		err := NoHTML()(&str)
		if err != nil {
			t.Errorf("expected no error for bare angle bracket, got: %v", err)
		}
	})

	t.Run("valid - greater than symbol", func(t *testing.T) {
		str := "10 > 5"

		err := NoHTML()(&str)
		if err != nil {
			t.Errorf("expected no error for bare angle bracket, got: %v", err)
		}
	})

	t.Run("valid - both angle brackets", func(t *testing.T) {
		str := "5 < x > 10"

		err := NoHTML()(&str)
		if err != nil {
			t.Errorf("expected no error for bare angle brackets, got: %v", err)
		}
	})

	t.Run("valid - incomplete tag", func(t *testing.T) {
		str := "text <incomplete"

		err := NoHTML()(&str)
		if err != nil {
			t.Errorf("expected no error for incomplete tag, got: %v", err)
		}
	})

	t.Run("invalid - encoded attempt", func(t *testing.T) {
		str := "<ScRiPt>alert(1)</ScRiPt>"

		err := NoHTML()(&str)
		if err == nil {
			t.Error("expected validation error for mixed case script tag")
		}
	})

	t.Run("invalid - svg onload XSS", func(t *testing.T) {
		str := `<svg onload=alert(1)>`

		err := NoHTML()(&str)
		if err == nil {
			t.Error("expected validation error for svg tag")
		}
	})

	t.Run("invalid - svg with slash", func(t *testing.T) {
		str := `<svg/onload=alert(1)>`

		err := NoHTML()(&str)
		if err == nil {
			t.Error("expected validation error for svg/onload tag")
		}
	})

	t.Run("invalid - iframe tag", func(t *testing.T) {
		str := `<iframe src="javascript:alert(1)">`

		err := NoHTML()(&str)
		if err == nil {
			t.Error("expected validation error for iframe tag")
		}
	})

	t.Run("invalid - style tag", func(t *testing.T) {
		str := `<style>body{background:url(evil)}</style>`

		err := NoHTML()(&str)
		if err == nil {
			t.Error("expected validation error for style tag")
		}
	})

	t.Run("invalid - HTML comment", func(t *testing.T) {
		str := `<!-- comment -->`

		err := NoHTML()(&str)
		if err == nil {
			t.Error("expected validation error for HTML comment")
		}
	})

	t.Run("invalid - DOCTYPE", func(t *testing.T) {
		str := `<!DOCTYPE html>`

		err := NoHTML()(&str)
		if err == nil {
			t.Error("expected validation error for DOCTYPE")
		}
	})

	t.Run("invalid - details ontoggle XSS", func(t *testing.T) {
		str := `<details open ontoggle=alert(1)>`

		err := NoHTML()(&str)
		if err == nil {
			t.Error("expected validation error for details tag")
		}
	})

	t.Run("invalid - body onload XSS", func(t *testing.T) {
		str := `<body onload=alert(1)>`

		err := NoHTML()(&str)
		if err == nil {
			t.Error("expected validation error for body tag")
		}
	})

	t.Run("invalid - object tag", func(t *testing.T) {
		str := `<object data="evil.swf">`

		err := NoHTML()(&str)
		if err == nil {
			t.Error("expected validation error for object tag")
		}
	})

	t.Run("invalid - embed tag", func(t *testing.T) {
		str := `<embed src="evil.swf">`

		err := NoHTML()(&str)
		if err == nil {
			t.Error("expected validation error for embed tag")
		}
	})

	t.Run("invalid - meta refresh", func(t *testing.T) {
		str := `<meta http-equiv="refresh" content="0;url=evil">`

		err := NoHTML()(&str)
		if err == nil {
			t.Error("expected validation error for meta tag")
		}
	})

	t.Run("invalid - input with autofocus XSS", func(t *testing.T) {
		str := `<input onfocus=alert(1) autofocus>`

		err := NoHTML()(&str)
		if err == nil {
			t.Error("expected validation error for input tag")
		}
	})

	t.Run("invalid - tag with newlines in attributes", func(t *testing.T) {
		str := "<img\nsrc=x\nonerror=alert(1)>"

		err := NoHTML()(&str)
		if err == nil {
			t.Error("expected validation error for tag with newlines")
		}
	})

	t.Run("valid - math expression", func(t *testing.T) {
		str := "if x < 10 then y = 20"

		err := NoHTML()(&str)
		if err != nil {
			t.Errorf("expected no error for math expression, got: %v", err)
		}
	})

	t.Run("valid - arrow notation", func(t *testing.T) {
		str := "use -> or => for arrows"

		err := NoHTML()(&str)
		if err != nil {
			t.Errorf("expected no error for arrow notation, got: %v", err)
		}
	})

	t.Run("empty string", func(t *testing.T) {
		str := ""

		err := NoHTML()(&str)
		if err != nil {
			t.Errorf("expected no error for empty string, got: %v", err)
		}
	})

	t.Run("nil pointer", func(t *testing.T) {
		var str *string

		err := NoHTML()(str)
		if err != nil {
			t.Errorf("expected no error for nil, got: %v", err)
		}
	})

	t.Run("not a string", func(t *testing.T) {
		num := 123

		err := NoHTML()(&num)
		if err == nil {
			t.Fatal("expected validation error for non-string")
		} else if !strings.Contains(err.Message, "must be a string") {
			t.Errorf("unexpected error message: %s", err.Message)
		}
	})

	t.Run("combined with other validators", func(t *testing.T) {
		v := New()
		title := "Product Title 2024"
		v.Check(&title, "title", Required(), NoHTML(), MinLen(3), MaxLen(100))

		if v.Error() != nil {
			t.Errorf("expected no errors, got: %v", v.Error())
		}
	})

	t.Run("combined with PrintableText", func(t *testing.T) {
		v := New()
		title := "José García-O'Brien"
		v.Check(&title, "title", Required(), NoHTML(), PrintableText(), MinLen(3), MaxLen(100))

		if v.Error() != nil {
			t.Errorf("expected no errors, got: %v", v.Error())
		}
	})

	t.Run("combined validators catch XSS", func(t *testing.T) {
		v := New()
		malicious := "<script>alert('xss')</script>"
		v.Check(&malicious, "content", Required(), NoHTML(), PrintableText())

		if v.Error() == nil {
			t.Error("expected validation errors")
		}

		// Should have error from NoHTML
		errors := v.Error().(ValidationErrors)
		found := false

		for _, err := range errors {
			if strings.Contains(err.Message, "HTML tags") {
				found = true
				break
			}
		}

		if !found {
			t.Error("expected error about HTML tags")
		}
	})

	t.Run("combined validators catch invisible chars and HTML", func(t *testing.T) {
		v := New()
		malicious := "<b>test\x00text</b>"
		v.Check(&malicious, "content", NoHTML(), PrintableText())

		if v.Error() == nil {
			t.Error("expected validation errors")
		}

		// Should have at least one error (NoHTML will catch it first)
		if ve := v.Error(); ve == nil || len(ve.(ValidationErrors)) < 1 {
			t.Error("expected at least one validation error")
		}
	})
}

func TestPrintableText(t *testing.T) {
	t.Run("valid UTF-8 text with accents", func(t *testing.T) {
		str := "José García"

		err := PrintableText()(&str)
		if err != nil {
			t.Errorf("expected no error for valid UTF-8 name, got: %v", err)
		}
	})

	t.Run("valid text with emojis", func(t *testing.T) {
		str := "Hello World 🌍"

		err := PrintableText()(&str)
		if err != nil {
			t.Errorf("expected no error for emojis, got: %v", err)
		}
	})

	t.Run("valid Chinese characters", func(t *testing.T) {
		str := "张伟"

		err := PrintableText()(&str)
		if err != nil {
			t.Errorf("expected no error for Chinese characters, got: %v", err)
		}
	})

	t.Run("valid Arabic text", func(t *testing.T) {
		str := "محمد"

		err := PrintableText()(&str)
		if err != nil {
			t.Errorf("expected no error for Arabic text, got: %v", err)
		}
	})

	t.Run("valid Cyrillic text", func(t *testing.T) {
		str := "Александр"

		err := PrintableText()(&str)
		if err != nil {
			t.Errorf("expected no error for Cyrillic text, got: %v", err)
		}
	})

	t.Run("valid text with apostrophe and hyphen", func(t *testing.T) {
		str := "O'Brien-Smith"

		err := PrintableText()(&str)
		if err != nil {
			t.Errorf("expected no error for apostrophe and hyphen, got: %v", err)
		}
	})

	t.Run("valid text with numbers", func(t *testing.T) {
		str := "Product 2024"

		err := PrintableText()(&str)
		if err != nil {
			t.Errorf("expected no error for text with numbers, got: %v", err)
		}
	})

	t.Run("valid text with punctuation", func(t *testing.T) {
		str := "Hello, World! How are you?"

		err := PrintableText()(&str)
		if err != nil {
			t.Errorf("expected no error for punctuation, got: %v", err)
		}
	})

	t.Run("valid text with angle brackets", func(t *testing.T) {
		str := "5 < 10 > 3"

		err := PrintableText()(&str)
		if err != nil {
			t.Errorf("expected no error for angle brackets (HTML checking is separate), got: %v", err)
		}
	})

	t.Run("invalid - RLO character", func(t *testing.T) {
		str := "test\u202Eexe.txt"

		err := PrintableText()(&str)
		if err == nil {
			t.Fatal("expected validation error for RLO character")
		} else if !strings.Contains(err.Message, "bidirectional override") {
			t.Errorf("unexpected error message: %s", err.Message)
		}
	})

	t.Run("invalid - LRO character", func(t *testing.T) {
		str := "test\u202Dtext"

		err := PrintableText()(&str)
		if err == nil {
			t.Error("expected validation error for LRO character")
		}
	})

	t.Run("invalid - zero-width space", func(t *testing.T) {
		str := "test\u200Btext"

		err := PrintableText()(&str)
		if err == nil {
			t.Fatal("expected validation error for zero-width space")
		} else if !strings.Contains(err.Message, "zero-width") {
			t.Errorf("unexpected error message: %s", err.Message)
		}
	})

	t.Run("invalid - zero-width non-joiner", func(t *testing.T) {
		str := "test\u200Ctext"

		err := PrintableText()(&str)
		if err == nil {
			t.Error("expected validation error for zero-width non-joiner")
		}
	})

	t.Run("invalid - zero-width joiner", func(t *testing.T) {
		str := "test\u200Dtext"

		err := PrintableText()(&str)
		if err == nil {
			t.Error("expected validation error for zero-width joiner")
		}
	})

	t.Run("invalid - BOM character", func(t *testing.T) {
		str := "\uFEFFtest"

		err := PrintableText()(&str)
		if err == nil {
			t.Error("expected validation error for BOM character")
		}
	})

	t.Run("invalid - null byte", func(t *testing.T) {
		str := "test\x00text"

		err := PrintableText()(&str)
		if err == nil {
			t.Fatal("expected validation error for null byte")
		} else if !strings.Contains(err.Message, "control character") {
			t.Errorf("unexpected error message: %s", err.Message)
		}
	})

	t.Run("invalid - tab character", func(t *testing.T) {
		str := "test\ttext"

		err := PrintableText()(&str)
		if err == nil {
			t.Error("expected validation error for tab character")
		}
	})

	t.Run("valid - newline character", func(t *testing.T) {
		str := "test\ntext"

		err := PrintableText()(&str)
		if err != nil {
			t.Errorf("expected no error for newline character, got: %v", err)
		}
	})

	t.Run("valid - carriage return", func(t *testing.T) {
		str := "test\rtext"

		err := PrintableText()(&str)
		if err != nil {
			t.Errorf("expected no error for carriage return, got: %v", err)
		}
	})

	t.Run("valid - multiple newlines", func(t *testing.T) {
		str := "hello foo\nbar\n\njd"

		err := PrintableText()(&str)
		if err != nil {
			t.Errorf("expected no error for multiple newlines, got: %v", err)
		}
	})

	t.Run("invalid - soft hyphen", func(t *testing.T) {
		str := "test\u00ADtext"

		err := PrintableText()(&str)
		if err == nil {
			t.Fatal("expected validation error for soft hyphen")
		} else if !strings.Contains(err.Message, "invisible formatting") {
			t.Errorf("unexpected error message: %s", err.Message)
		}
	})

	t.Run("invalid - word joiner", func(t *testing.T) {
		str := "test\u2060text"

		err := PrintableText()(&str)
		if err == nil {
			t.Error("expected validation error for word joiner")
		}
	})

	t.Run("invalid - private use area character", func(t *testing.T) {
		str := "test\uE000text"

		err := PrintableText()(&str)
		if err == nil {
			t.Fatal("expected validation error for private use area")
		} else if !strings.Contains(err.Message, "private use") {
			t.Errorf("unexpected error message: %s", err.Message)
		}
	})

	t.Run("invalid - replacement character", func(t *testing.T) {
		str := "test\uFFFDtext"

		err := PrintableText()(&str)
		if err == nil {
			t.Fatal("expected validation error for replacement character")
		} else if !strings.Contains(err.Message, "replacement character") {
			t.Errorf("unexpected error message: %s", err.Message)
		}
	})

	t.Run("invalid - DEL control character", func(t *testing.T) {
		str := "test\x7Ftext"

		err := PrintableText()(&str)
		if err == nil {
			t.Error("expected validation error for DEL control character")
		}
	})

	t.Run("invalid - C1 control character", func(t *testing.T) {
		str := "test\u0080text"

		err := PrintableText()(&str)
		if err == nil {
			t.Error("expected validation error for C1 control character")
		}
	})

	t.Run("invalid - LTR mark", func(t *testing.T) {
		str := "test\u200Etext"

		err := PrintableText()(&str)
		if err == nil {
			t.Error("expected validation error for LTR mark")
		}
	})

	t.Run("invalid - RTL mark", func(t *testing.T) {
		str := "test\u200Ftext"

		err := PrintableText()(&str)
		if err == nil {
			t.Error("expected validation error for RTL mark")
		}
	})

	t.Run("valid with pointer", func(t *testing.T) {
		str := "Valid Name"

		err := PrintableText()(&str)
		if err != nil {
			t.Errorf("expected no error, got: %v", err)
		}
	})

	t.Run("empty string", func(t *testing.T) {
		str := ""

		err := PrintableText()(&str)
		if err != nil {
			t.Errorf("expected no error for empty string, got: %v", err)
		}
	})

	t.Run("nil pointer", func(t *testing.T) {
		var str *string

		err := PrintableText()(str)
		if err != nil {
			t.Errorf("expected no error for nil, got: %v", err)
		}
	})

	t.Run("not a string", func(t *testing.T) {
		num := 123

		err := PrintableText()(&num)
		if err == nil {
			t.Fatal("expected validation error for non-string")
		} else if !strings.Contains(err.Message, "must be a string") {
			t.Errorf("unexpected error message: %s", err.Message)
		}
	})

	t.Run("combined with other validators", func(t *testing.T) {
		v := New()
		title := "Product Title 2024"
		v.Check(&title, "title", Required(), PrintableText(), MinLen(3), MaxLen(100))

		if v.Error() != nil {
			t.Errorf("expected no errors, got: %v", v.Error())
		}
	})

	t.Run("position reported correctly", func(t *testing.T) {
		str := "abc\x00def"

		err := PrintableText()(&str)
		if err == nil {
			t.Fatal("expected validation error")
		} else if !strings.Contains(err.Message, "position 3") {
			t.Errorf("expected position 3 in error message, got: %s", err.Message)
		}
	})

	t.Run("UTF-8 position counting", func(t *testing.T) {
		// Test that position is counted correctly with UTF-8 characters
		// The range loop in Go iterates by runes, so position will be rune index
		str := "abc\x00"

		err := PrintableText()(&str)
		if err == nil {
			t.Fatal("expected validation error")
		} else if !strings.Contains(err.Message, "position 3") {
			// The null byte is at rune position 3 (after 'a', 'b', 'c')
			t.Errorf("expected position 3 in error message, got: %s", err.Message)
		}
	})
}

func TestSafeText(t *testing.T) {
	t.Run("valid text", func(t *testing.T) {
		str := "Product Name 2024"

		err := SafeText(100)(&str)
		if err != nil {
			t.Errorf("expected no error, got: %v", err)
		}
	})

	t.Run("valid UTF-8 text", func(t *testing.T) {
		str := "José García"

		err := SafeText(50)(&str)
		if err != nil {
			t.Errorf("expected no error, got: %v", err)
		}
	})

	t.Run("valid text with emoji", func(t *testing.T) {
		str := "Hello World 🌍"

		err := SafeText(50)(&str)
		if err != nil {
			t.Errorf("expected no error, got: %v", err)
		}
	})

	t.Run("valid text with apostrophe and hyphen", func(t *testing.T) {
		str := "O'Brien-Smith"

		err := SafeText(50)(&str)
		if err != nil {
			t.Errorf("expected no error, got: %v", err)
		}
	})

	t.Run("invalid - empty string", func(t *testing.T) {
		str := ""

		err := SafeText(100)(&str)
		if err == nil {
			t.Fatal("expected validation error for empty string")
		} else if !strings.Contains(err.Message, "empty") && !strings.Contains(err.Message, "required") {
			t.Errorf("unexpected error message: %s", err.Message)
		}
	})

	t.Run("invalid - exceeds max length", func(t *testing.T) {
		str := "This is a very long string that exceeds the maximum length"

		err := SafeText(10)(&str)
		if err == nil {
			t.Fatal("expected validation error for exceeding max length")
		} else if !strings.Contains(err.Message, "at most") {
			t.Errorf("unexpected error message: %s", err.Message)
		}
	})

	t.Run("invalid - contains HTML tags", func(t *testing.T) {
		str := "Hello <b>World</b>"

		err := SafeText(100)(&str)
		if err == nil {
			t.Fatal("expected validation error for HTML tags")
		} else if !strings.Contains(err.Message, "HTML tags") {
			t.Errorf("unexpected error message: %s", err.Message)
		}
	})

	t.Run("invalid - contains script tag", func(t *testing.T) {
		str := "<script>alert('xss')</script>"

		err := SafeText(100)(&str)
		if err == nil {
			t.Error("expected validation error for script tag")
		}
	})

	t.Run("valid - contains angle brackets", func(t *testing.T) {
		str := "5 < 10"

		err := SafeText(100)(&str)
		if err != nil {
			t.Errorf("expected no error for bare angle brackets, got: %v", err)
		}
	})

	t.Run("invalid - contains null byte", func(t *testing.T) {
		str := "test\x00text"

		err := SafeText(100)(&str)
		if err == nil {
			t.Fatal("expected validation error for null byte")
		} else if !strings.Contains(err.Message, "control character") {
			t.Errorf("unexpected error message: %s", err.Message)
		}
	})

	t.Run("invalid - contains tab character", func(t *testing.T) {
		str := "test\ttext"

		err := SafeText(100)(&str)
		if err == nil {
			t.Error("expected validation error for tab character")
		}
	})

	t.Run("valid - contains newline", func(t *testing.T) {
		str := "test\ntext"

		err := SafeText(100)(&str)
		if err != nil {
			t.Errorf("expected no error for newline, got: %v", err)
		}
	})

	t.Run("valid - contains multiple newlines", func(t *testing.T) {
		str := "hello foo\nbar\n\njd"

		err := SafeText(100)(&str)
		if err != nil {
			t.Errorf("expected no error for multiple newlines, got: %v", err)
		}
	})

	t.Run("invalid - contains zero-width space", func(t *testing.T) {
		str := "test\u200Btext"

		err := SafeText(100)(&str)
		if err == nil {
			t.Fatal("expected validation error for zero-width space")
		} else if !strings.Contains(err.Message, "zero-width") {
			t.Errorf("unexpected error message: %s", err.Message)
		}
	})

	t.Run("invalid - contains RLO character", func(t *testing.T) {
		str := "test\u202Eexe.txt"

		err := SafeText(100)(&str)
		if err == nil {
			t.Fatal("expected validation error for RLO character")
		} else if !strings.Contains(err.Message, "bidirectional override") {
			t.Errorf("unexpected error message: %s", err.Message)
		}
	})

	t.Run("invalid - contains private use area character", func(t *testing.T) {
		str := "test\uE000text"

		err := SafeText(100)(&str)
		if err == nil {
			t.Fatal("expected validation error for private use area")
		} else if !strings.Contains(err.Message, "private use") {
			t.Errorf("unexpected error message: %s", err.Message)
		}
	})

	t.Run("nil pointer", func(t *testing.T) {
		var str *string

		err := SafeText(100)(str)
		if err != nil {
			t.Errorf("expected no error for nil pointer, got: %v", err)
		}
	})

	t.Run("not a string", func(t *testing.T) {
		num := 123

		err := SafeText(100)(&num)
		if err == nil {
			t.Fatal("expected validation error for non-string")
		} else if !strings.Contains(err.Message, "must be a string") {
			t.Errorf("unexpected error message: %s", err.Message)
		}
	})

	t.Run("combined with validator struct", func(t *testing.T) {
		v := New()
		title := "Product Title 2024"
		v.Check(&title, "title", SafeText(100))

		if v.Error() != nil {
			t.Errorf("expected no errors, got: %v", v.Error())
		}
	})

	t.Run("combined with validator struct - invalid", func(t *testing.T) {
		v := New()
		malicious := "<script>alert('xss')</script>"
		v.Check(&malicious, "content", SafeText(100))

		if v.Error() == nil {
			t.Error("expected validation errors")
		}

		errors := v.Error().(ValidationErrors)
		found := false

		for _, err := range errors {
			if strings.Contains(err.Message, "HTML tags") {
				found = true
				break
			}
		}

		if !found {
			t.Error("expected error about HTML tags")
		}
	})

	t.Run("edge case - exactly at max length", func(t *testing.T) {
		str := "12345"

		err := SafeText(5)(&str)
		if err != nil {
			t.Errorf("expected no error for string at max length, got: %v", err)
		}
	})

	t.Run("edge case - one character over max length", func(t *testing.T) {
		str := "123456"

		err := SafeText(5)(&str)
		if err == nil {
			t.Error("expected validation error for string over max length")
		}
	})
}

func TestNoNewLine(t *testing.T) {
	t.Run("valid text without newlines", func(t *testing.T) {
		str := "Product Name 2024"

		err := NoNewLine()(&str)
		if err != nil {
			t.Errorf("expected no error, got: %v", err)
		}
	})

	t.Run("invalid - contains newline", func(t *testing.T) {
		str := "Line 1\nLine 2"

		err := NoNewLine()(&str)
		if err == nil {
			t.Fatal("expected validation error for newline")
		} else if !strings.Contains(err.Message, "newline") {
			t.Errorf("unexpected error message: %s", err.Message)
		}
	})

	t.Run("invalid - contains carriage return", func(t *testing.T) {
		str := "Line 1\rLine 2"

		err := NoNewLine()(&str)
		if err == nil {
			t.Fatal("expected validation error for carriage return")
		} else if !strings.Contains(err.Message, "carriage return") {
			t.Errorf("unexpected error message: %s", err.Message)
		}
	})

	t.Run("invalid - contains both newline and carriage return", func(t *testing.T) {
		str := "Line 1\n\rLine 3"

		err := NoNewLine()(&str)
		if err == nil {
			t.Error("expected validation error for newline or carriage return")
		}
	})

	t.Run("nil pointer", func(t *testing.T) {
		var str *string

		err := NoNewLine()(str)
		if err != nil {
			t.Errorf("expected no error for nil pointer, got: %v", err)
		}
	})

	t.Run("empty string", func(t *testing.T) {
		str := ""

		err := NoNewLine()(&str)
		if err != nil {
			t.Errorf("expected no error for empty string, got: %v", err)
		}
	})
}

func TestSafeTextNoNewLine(t *testing.T) {
	t.Run("valid text", func(t *testing.T) {
		str := "Product Name 2024"

		err := SafeTextNoNewLine(100)(&str)
		if err != nil {
			t.Errorf("expected no error, got: %v", err)
		}
	})

	t.Run("valid UTF-8 text", func(t *testing.T) {
		str := "José García"

		err := SafeTextNoNewLine(50)(&str)
		if err != nil {
			t.Errorf("expected no error, got: %v", err)
		}
	})

	t.Run("invalid - contains newline", func(t *testing.T) {
		str := "Line 1\nLine 2"

		err := SafeTextNoNewLine(100)(&str)
		if err == nil {
			t.Fatal("expected validation error for newline")
		} else if !strings.Contains(err.Message, "newline") {
			t.Errorf("unexpected error message: %s", err.Message)
		}
	})

	t.Run("invalid - contains carriage return", func(t *testing.T) {
		str := "Line 1\rLine 2"

		err := SafeTextNoNewLine(100)(&str)
		if err == nil {
			t.Fatal("expected validation error for carriage return")
		} else if !strings.Contains(err.Message, "carriage return") {
			t.Errorf("unexpected error message: %s", err.Message)
		}
	})

	t.Run("invalid - empty string", func(t *testing.T) {
		str := ""

		err := SafeTextNoNewLine(100)(&str)
		if err == nil {
			t.Fatal("expected validation error for empty string")
		} else if !strings.Contains(err.Message, "empty") && !strings.Contains(err.Message, "required") {
			t.Errorf("unexpected error message: %s", err.Message)
		}
	})

	t.Run("invalid - exceeds max length", func(t *testing.T) {
		str := "This is a very long string that exceeds the maximum length"

		err := SafeTextNoNewLine(10)(&str)
		if err == nil {
			t.Fatal("expected validation error for exceeding max length")
		} else if !strings.Contains(err.Message, "at most") {
			t.Errorf("unexpected error message: %s", err.Message)
		}
	})

	t.Run("invalid - contains HTML tags", func(t *testing.T) {
		str := "Hello <b>World</b>"

		err := SafeTextNoNewLine(100)(&str)
		if err == nil {
			t.Fatal("expected validation error for HTML tags")
		} else if !strings.Contains(err.Message, "HTML tags") {
			t.Errorf("unexpected error message: %s", err.Message)
		}
	})

	t.Run("invalid - contains tab character", func(t *testing.T) {
		str := "test\ttext"

		err := SafeTextNoNewLine(100)(&str)
		if err == nil {
			t.Error("expected validation error for tab character")
		}
	})

	t.Run("nil pointer", func(t *testing.T) {
		var str *string

		err := SafeTextNoNewLine(100)(str)
		if err != nil {
			t.Errorf("expected no error for nil pointer, got: %v", err)
		}
	})

	t.Run("edge case - exactly at max length", func(t *testing.T) {
		str := "12345"

		err := SafeTextNoNewLine(5)(&str)
		if err != nil {
			t.Errorf("expected no error for string at max length, got: %v", err)
		}
	})
}

func TestSafeCSS(t *testing.T) {
	t.Parallel()

	t.Run("valid - theme overrides with child combinators and tabs", func(t *testing.T) {
		t.Parallel()

		css := ":root {\n\t--gold-9: #2563eb;\n}\nheader > div > a:first-child { color: var(--gold-9); }"

		err := SafeCSS(1024)(&css)
		if err != nil {
			t.Errorf("expected no error for valid CSS, got: %v", err)
		}
	})

	t.Run("valid - empty string", func(t *testing.T) {
		t.Parallel()

		css := ""

		err := SafeCSS(1024)(&css)
		if err != nil {
			t.Errorf("expected no error for empty CSS, got: %v", err)
		}
	})

	t.Run("valid - nil pointer", func(t *testing.T) {
		t.Parallel()

		var css *string

		err := SafeCSS(1024)(css)
		if err != nil {
			t.Errorf("expected no error for nil pointer, got: %v", err)
		}
	})

	t.Run("invalid - exceeds max length", func(t *testing.T) {
		t.Parallel()

		css := strings.Repeat("a", 11)

		err := SafeCSS(10)(&css)
		if err == nil {
			t.Fatal("expected validation error for exceeding max length")
		}
	})

	t.Run("invalid - contains NUL byte", func(t *testing.T) {
		t.Parallel()

		css := "body { color: red;\x00 }"

		err := SafeCSS(1024)(&css)
		if err == nil {
			t.Fatal("expected validation error for NUL byte")
		}
	})

	t.Run("invalid - contains bidi override", func(t *testing.T) {
		t.Parallel()

		css := "body { /* \u202e */ color: red; }"

		err := SafeCSS(1024)(&css)
		if err == nil {
			t.Fatal("expected validation error for bidi override")
		}
	})

	t.Run("invalid - invalid UTF-8", func(t *testing.T) {
		t.Parallel()

		css := "body { content: \"\xff\"; }"

		err := SafeCSS(1024)(&css)
		if err == nil {
			t.Fatal("expected validation error for invalid UTF-8")
		}
	})

	t.Run("valid - media query, comments, gradients, and unicode content", func(t *testing.T) {
		t.Parallel()

		css := "/* Accent header */\n@media (min-width: 768px) {\n\theader > nav { background: linear-gradient(135deg, #091323, #101c30); }\n\t.arrow::after { content: \"→\"; }\n}"

		err := SafeCSS(1024)(&css)
		if err != nil {
			t.Errorf("expected no error for valid CSS, got: %v", err)
		}
	})

	t.Run("invalid - @import rule", func(t *testing.T) {
		t.Parallel()

		css := `@import "https://evil.example/a.css";`

		if err := SafeCSS(1024)(&css); err == nil {
			t.Fatal("expected validation error for @import")
		}
	})

	t.Run("invalid - @charset rule", func(t *testing.T) {
		t.Parallel()

		css := `@charset "UTF-8";`

		if err := SafeCSS(1024)(&css); err == nil {
			t.Fatal("expected validation error for @charset")
		}
	})

	t.Run("invalid - @namespace rule", func(t *testing.T) {
		t.Parallel()

		css := `@namespace svg url(http://www.w3.org/2000/svg);`

		if err := SafeCSS(1024)(&css); err == nil {
			t.Fatal("expected validation error for @namespace")
		}
	})

	t.Run("invalid - src() function", func(t *testing.T) {
		t.Parallel()

		css := `body { background: src("x"); }`

		if err := SafeCSS(1024)(&css); err == nil {
			t.Fatal("expected validation error for src()")
		}
	})

	t.Run("invalid - escape-obfuscated @import", func(t *testing.T) {
		t.Parallel()

		css := `@\69mport "https://evil.example/a.css";`

		if err := SafeCSS(1024)(&css); err == nil {
			t.Fatal("expected validation error for escaped @import")
		}
	})

	t.Run("invalid - comment-obfuscated @import", func(t *testing.T) {
		t.Parallel()

		css := `@imp/**/ort "https://evil.example/a.css";`

		if err := SafeCSS(1024)(&css); err == nil {
			t.Fatal("expected validation error for comment-obfuscated @import")
		}
	})

	t.Run("invalid - url() external fetch", func(t *testing.T) {
		t.Parallel()

		css := `body { background-image: url("https://evil.example/pixel.png"); }`

		if err := SafeCSS(1024)(&css); err == nil {
			t.Fatal("expected validation error for url()")
		}
	})

	t.Run("invalid - escape-obfuscated url()", func(t *testing.T) {
		t.Parallel()

		css := `body { background: u\72l(https://evil.example/leak); }`

		if err := SafeCSS(1024)(&css); err == nil {
			t.Fatal("expected validation error for escaped url()")
		}
	})

	t.Run("invalid - image-set() and expression()", func(t *testing.T) {
		t.Parallel()

		for _, css := range []string{
			`body { background: image-set("a.png" 1x); }`,
			`body { width: expression(alert(1)); }`,
			`body { behavior: something; }`,
			`body { -moz-binding: something; }`,
		} {
			if err := SafeCSS(1024)(&css); err == nil {
				t.Errorf("expected validation error for %q", css)
			}
		}
	})

	t.Run("invalid - HTML style breakout", func(t *testing.T) {
		t.Parallel()

		for _, css := range []string{
			`body { color: red; }</style><script>alert(1)</script>`,
			`body { content: "</style>"; }`,
			`<!-- comment -->`,
		} {
			if err := SafeCSS(1024)(&css); err == nil {
				t.Errorf("expected validation error for %q", css)
			}
		}
	})

	t.Run("invalid - unclosed comment or string", func(t *testing.T) {
		t.Parallel()

		for _, css := range []string{
			`body { color: red; } /* unclosed`,
			`body { content: "unclosed; }`,
		} {
			if err := SafeCSS(1024)(&css); err == nil {
				t.Errorf("expected validation error for %q", css)
			}
		}
	})
}
