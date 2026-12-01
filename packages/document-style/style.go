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

// Package documentstyle embeds the rich text assets shared by the web editors
// and the PDF renderer. Files under assets/ come from `npm run build` in this
// package.
package documentstyle

import (
	"embed"
	"encoding/json"
	"fmt"
)

type (
	// Geometry is the printed page shared with the document editor.
	Geometry struct {
		PageWidthMm  float64 `json:"pageWidthMm"`
		PageHeightMm float64 `json:"pageHeightMm"`
		MarginMm     float64 `json:"marginMm"`
	}
)

var (
	// ContentCSS styles rich text content under the .prb-richtext class.
	//go:embed src/content.css
	ContentCSS string

	// PrintCSS adds the page breaking rules for printed documents.
	//go:embed src/print.css
	PrintCSS string

	//go:embed assets
	assetsFS embed.FS

	// FontsCSS declares the document fonts with their files inlined.
	FontsCSS = readAsset("fonts.css")

	// MermaidJS is the Mermaid browser build, which defines window.mermaid.
	MermaidJS = readAsset("mermaid.min.js")

	// PaginateJS is the page break algorithm, as a module script.
	//go:embed src/paginate.js
	PaginateJS string

	// MermaidConfigJS exports the Mermaid configuration, as a module script.
	//go:embed src/mermaidConfig.js
	MermaidConfigJS string

	//go:embed src/geometry.json
	geometryJSON []byte

	// PageGeometry is the A4 page and margins of a printed document.
	PageGeometry = mustParseGeometry(geometryJSON)
)

// readAsset returns a built asset, or "" when the package was not built: the
// CLI and Go-only CI jobs compile it without running npm.
func readAsset(name string) string {
	data, err := assetsFS.ReadFile("assets/" + name)
	if err != nil {
		return ""
	}

	return string(data)
}

func mustParseGeometry(data []byte) Geometry {
	var geometry Geometry
	if err := json.Unmarshal(data, &geometry); err != nil {
		panic(fmt.Errorf("cannot parse document geometry: %w", err))
	}

	return geometry
}
