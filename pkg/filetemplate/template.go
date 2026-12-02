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

package filetemplate

import (
	"bytes"
	_ "embed"
	"fmt"
	"html"
	"html/template"
	"strings"
)

const (
	// FTR: Same mark as the cookie banner branding.
	proboLogo = `<svg xmlns="http://www.w3.org/2000/svg" fill="none" height="14" viewBox="0 0 90 24" aria-hidden="true"><g clip-path="url(#pc)"><rect width="24" height="24" x=".85" fill="currentColor" rx="5.14"/><path stroke="#fff" stroke-width="3.53" d="M20.57 6.17c2.96 4.47-6.43 13.97-20.32 5.66"/><path stroke="url(#pg)" stroke-width="3.53" d="M20.57 6.17c2.96 4.47-6.43 13.97-20.32 5.66"/><path fill="#fff" d="M19.07 7.1a1.77 1.77 0 0 0 3-1.86l-1.5.93-1.5.94ZM8.82 25.18l1.71-.41c-2.3-9.67.01-14.66 2.54-16.83A6.25 6.25 0 0 1 17 6.33c1.22-.01 1.87.44 2.08.78l1.5-.94 1.5-.93c-1.1-1.74-3.16-2.46-5.13-2.44-2.03.03-4.26.81-6.17 2.45-3.9 3.35-6.16 9.92-3.67 20.33l1.72-.41Z"/></g><path fill="currentColor" d="M66.87 0v7.32a4.84 4.84 0 0 1 1.48-.74 5.63 5.63 0 0 1 1.76-.28c1.63 0 3 .55 4.1 1.68a5.5 5.5 0 0 1 1.67 4.06c0 1.6-.56 2.93-1.69 4.06a5.49 5.49 0 0 1-4.08 1.69 5.8 5.8 0 0 1-4.06-1.56 5.48 5.48 0 0 1-1.71-4.27V0h2.53Zm3.24 8.72a3.2 3.2 0 0 0-3.24 3.32 3.18 3.18 0 0 0 3.24 3.32 3.2 3.2 0 0 0 3.24-3.32c0-1.9-1.43-3.32-3.24-3.32ZM52.75 7.98a5.53 5.53 0 0 1 4.08-1.68c1.61 0 2.93.55 4.06 1.68a5.51 5.51 0 0 1 1.69 4.06c0 1.58-.55 2.95-1.69 4.09a5.59 5.59 0 0 1-4.06 1.66 5.64 5.64 0 0 1-4.08-1.66 5.53 5.53 0 0 1-1.69-4.09c0-1.6.56-2.92 1.7-4.06Zm.84 4.06c0 .98.32 1.77.93 2.4.63.6 1.4.92 2.31.92.92 0 1.7-.31 2.3-.92.63-.64.94-1.42.94-2.4 0-.97-.31-1.76-.94-2.37a3.03 3.03 0 0 0-2.3-.95 3.22 3.22 0 0 0-3.24 3.32ZM79.32 7.98A5.53 5.53 0 0 1 83.4 6.3c1.6 0 2.93.55 4.06 1.68a5.51 5.51 0 0 1 1.69 4.06c0 1.58-.56 2.95-1.7 4.09a5.59 5.59 0 0 1-4.05 1.66 5.64 5.64 0 0 1-4.08-1.66 5.53 5.53 0 0 1-1.69-4.09c0-1.6.55-2.92 1.69-4.06Zm.84 4.06c0 .98.32 1.77.92 2.4.64.6 1.4.92 2.32.92.92 0 1.69-.31 2.3-.92.63-.64.94-1.42.94-2.4 0-.97-.31-1.76-.95-2.37a3.03 3.03 0 0 0-2.29-.95 3.22 3.22 0 0 0-3.24 3.32ZM34.24 16.76V24h-2.53V12.12c0-1.82.58-3.24 1.71-4.27a5.87 5.87 0 0 1 4.06-1.55c1.56 0 2.98.55 4.08 1.68a5.51 5.51 0 0 1 1.7 4.06 5.66 5.66 0 0 1-5.77 5.75 5.43 5.43 0 0 1-2.88-.77l-.36-.26Zm3.24-8.04a3.2 3.2 0 0 0-3.24 3.32c0 1.9 1.42 3.32 3.24 3.32a3.2 3.2 0 0 0 3.24-3.32 3.2 3.2 0 0 0-3.24-3.32ZM47.4 17.65h-2.5v-6.7c0-3.23 1.82-4.52 4.27-4.52h.6v2.42h-.47c-1.26 0-1.9.71-1.9 2.1v6.7Z"/><defs><linearGradient id="pg" x1="18.77" x2="1.2" y1="13.56" y2="13.56" gradientUnits="userSpaceOnUse"><stop stop-color="#101E1C" stop-opacity="0"/><stop offset="1" stop-color="#fff"/></linearGradient><clipPath id="pc"><rect width="24" height="24" x=".85" fill="#fff" rx="5.14"/></clipPath></defs></svg>`

	// FTR: The print frame defaults to a zero font size and ignores page CSS, so
	// all styles are inline.
	footerTemplate = `<div style="width:100%; margin:0; padding:8px 16mm 0; box-sizing:border-box; border-top:1px solid #dce1d6; display:grid; grid-template-columns:1fr auto 1fr; align-items:center; font-size:8pt; line-height:1.2; letter-spacing:0.04em; text-transform:uppercase; font-family:Menlo, Consolas, 'Liberation Mono', Monaco, monospace; color:#687360;">` +
		`<div style="display:flex; align-items:center;">` + proboLogo + `</div>` +
		`<div><span style="display:inline-block; padding:2px 6px; background-color:#e5484d; color:#fff; -webkit-print-color-adjust:exact; print-color-adjust:exact;">%s</span></div>` +
		`<div style="text-align:right;"><span class="pageNumber"></span> / <span class="totalPages"></span></div>` +
		`</div>`
)

var (
	//go:embed template.html
	shellSource string

	funcs = template.FuncMap{
		"meta":       func(label, value string) Meta { return Meta{Label: label, Value: value} },
		"titleBlock": func(title, subtitle string) TitleBlock { return TitleBlock{Title: title, Subtitle: subtitle} },
		"heading":    func(mark, title string) Heading { return Heading{Mark: mark, Title: title} },
		"callout":    func(kicker, body string) Callout { return Callout{Kicker: kicker, Body: body} },
	}
)

type (
	// Layout is the page chrome shared by every generated file.
	Layout struct {
		Title            string
		OrganizationName string
		LogoSrc          template.URL
		Classification   string
	}

	// Meta is one label and value in the metadata grid.
	Meta struct {
		Label string
		Value string
	}

	// TitleBlock is the large title and its optional subtitle.
	TitleBlock struct {
		Title    string
		Subtitle string
	}

	// Heading is a marked section heading.
	Heading struct {
		Mark  string
		Title string
	}

	// Callout is a highlighted note.
	Callout struct {
		Kicker string
		Body   string
	}
)

// Parse builds a template from the shared shell and a body that defines "body".
func Parse(name, body string) (*template.Template, error) {
	parsed, err := template.New(name).Funcs(funcs).Parse(shellSource)
	if err != nil {
		return nil, fmt.Errorf("cannot parse file template: %w", err)
	}

	if _, err := parsed.Parse(body); err != nil {
		return nil, fmt.Errorf("cannot parse file template body: %w", err)
	}

	return parsed, nil
}

// MustParse is Parse that panics when the templates cannot be parsed.
func MustParse(name, body string) *template.Template {
	parsed, err := Parse(name, body)
	if err != nil {
		panic(err)
	}

	return parsed
}

// Render executes a template built by Parse.
func Render(parsed *template.Template, data any) ([]byte, error) {
	var buf bytes.Buffer
	if err := parsed.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("cannot execute file template: %w", err)
	}

	return buf.Bytes(), nil
}

// Footer returns the Chrome print footer. classification is escaped.
func Footer(classification string) string {
	return strings.Replace(footerTemplate, "%s", html.EscapeString(classification), 1)
}
