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

// Package printhtml renders the nodes whose editor markup differs from their
// plain HTML, for printed documents. The markup copies the document editor's
// node views (packages/ui/src/RichEditor), so @probo/document-style lays both
// out the same way. Other HTML consumers keep the plain renderers.
package printhtml

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"go.probo.inc/probo/pkg/prosemirror"
	"go.probo.inc/probo/pkg/prosemirror/html"
	"go.probo.inc/probo/pkg/richtext/attachment"
)

// Matches cellMinWidth of the Tiptap table extension.
const cellMinWidth = 25

// Phosphor's bold paperclip, the icon of the editor's file node view.
const paperclipIcon = `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" fill="currentColor" viewBox="0 0 256 256" aria-hidden="true"><path d="M212.48,136.49l-82.06,82a60,60,0,0,1-84.85-84.88l98.16-97.89a40,40,0,0,1,56.56,56.59l-.17.16-95.8,92.22a12,12,0,1,1-16.64-17.3l95.71-92.12a16,16,0,0,0-22.7-22.56L62.53,150.57a36,36,0,0,0,50.93,50.91l82.06-82a12,12,0,0,1,17,17Z"/></svg>`

type (
	imageRenderer     struct{}
	fileRenderer      struct{}
	codeBlockRenderer struct{}
	tableRenderer     struct{}
	tableCellRenderer struct{ tag string }
	taskItemRenderer  struct{}
)

var plainCodeBlock = html.CodeBlock()

// Nodes returns the print renderers. They replace the plain renderers of the
// same node types.
func Nodes() []html.NodeRenderer {
	return []html.NodeRenderer{
		imageRenderer{},
		fileRenderer{},
		codeBlockRenderer{},
		tableRenderer{},
		tableCellRenderer{tag: "td"},
		tableCellRenderer{tag: "th"},
		taskItemRenderer{},
	}
}

func (imageRenderer) Node() prosemirror.NodeType { return prosemirror.NodeImage }

func (imageRenderer) Render(w *html.Writer, n prosemirror.Node) error {
	attrs, err := n.ImageAttrs()
	if err != nil {
		return fmt.Errorf("cannot render image node: %w", err)
	}

	w.WriteString(`<div class="rich-image-slot"><div><div class="rich-image-frame"`)

	if attrs.Width != nil {
		w.WriteAttr("style", "width: "+strconv.Itoa(*attrs.Width)+"%")
	}

	w.WriteString(`><img`)

	if attrs.Width != nil {
		w.WriteAttr("class", "rich-image rich-image-sized")
	} else {
		// The editor sizes an unsized image to its natural width.
		w.WriteAttr("class", "rich-image")
		w.WriteAttr("style", "width: auto")
	}

	w.WriteAttr("src", attachment.ImageSrc(attrs))

	if attrs.Alt != nil {
		w.WriteAttr("alt", *attrs.Alt)
	}

	if attrs.Title != nil {
		w.WriteAttr("title", *attrs.Title)
	}

	w.WriteString(`></div></div></div>`)

	return nil
}

func (fileRenderer) Node() prosemirror.NodeType { return prosemirror.NodeFile }

func (fileRenderer) Render(w *html.Writer, n prosemirror.Node) error {
	attrs, err := n.FileAttrs()
	if err != nil {
		return fmt.Errorf("cannot render file node: %w", err)
	}

	w.WriteString(`<div><a class="rich-file"`)
	w.WriteAttr("href", attachment.Path(attrs.FileID))
	w.WriteString(`>`)
	w.WriteString(paperclipIcon)
	w.WriteString(`<span class="rich-file-name">`)
	w.WriteEscaped(attrs.FileName)
	w.WriteString(`</span>`)

	if attrs.Size > 0 {
		w.WriteString(`<span class="rich-file-size">`)
		w.WriteEscaped(FileSize(attrs.Size))
		w.WriteString(`</span>`)
	}

	w.WriteString(`</a></div>`)

	return nil
}

// FileSize formats a byte count like fileSize in @probo/i18n, in English.
func FileSize(size int64) string {
	if size <= 0 {
		return "0 B"
	}

	units := []string{"B", "KB", "MB", "GB", "TB"}
	index := min(int(math.Floor(math.Log(float64(size))/math.Log(1024))), len(units)-1)
	value := math.Round(float64(size)/math.Pow(1024, float64(index))*100) / 100

	return strconv.FormatFloat(value, 'f', -1, 64) + " " + units[index]
}

func (codeBlockRenderer) Node() prosemirror.NodeType { return prosemirror.NodeCodeBlock }

// Render draws a Mermaid diagram like the editor's preview: the template's
// script replaces the source in .mermaid with the diagram.
func (codeBlockRenderer) Render(w *html.Writer, n prosemirror.Node) error {
	attrs, err := n.CodeBlockAttrs()
	if err != nil {
		return fmt.Errorf("cannot render code block node: %w", err)
	}

	if attrs.Language == nil || *attrs.Language != "mermaid" {
		return plainCodeBlock.Render(w, n)
	}

	w.WriteString(`<div class="mermaid-block"><div class="mermaid-preview mermaid">`)

	if err := w.RenderChildren(n.Content); err != nil {
		return err
	}

	w.WriteString(`</div></div>`)

	return nil
}

func (tableRenderer) Node() prosemirror.NodeType { return prosemirror.NodeTable }

// Render sizes the table from its first row, like the Tiptap table view.
func (tableRenderer) Render(w *html.Writer, n prosemirror.Node) error {
	widths, err := columnWidths(n)
	if err != nil {
		return err
	}

	total := 0
	fixed := true

	var cols strings.Builder

	for _, width := range widths {
		if width == 0 {
			fixed = false
			total += cellMinWidth
			cols.WriteString(`<col style="min-width: ` + strconv.Itoa(cellMinWidth) + `px">`)

			continue
		}

		total += width
		cols.WriteString(`<col style="width: ` + strconv.Itoa(max(width, cellMinWidth)) + `px">`)
	}

	w.WriteString(`<div class="tableWrapper"><table`)

	if fixed && len(widths) > 0 {
		w.WriteAttr("style", "width: "+strconv.Itoa(total)+"px")
	} else {
		w.WriteAttr("style", "min-width: "+strconv.Itoa(total)+"px")
	}

	w.WriteString(`><colgroup>`)
	w.WriteString(cols.String())
	w.WriteString(`</colgroup><tbody>`)

	if err := w.RenderChildren(n.Content); err != nil {
		return err
	}

	w.WriteString(`</tbody></table></div>`)

	return nil
}

// columnWidths lists the width of each column of the first row, 0 when the
// column has none.
func columnWidths(table prosemirror.Node) ([]int, error) {
	if len(table.Content) == 0 {
		return nil, nil
	}

	var widths []int

	for _, cell := range table.Content[0].Content {
		attrs, err := cell.TableCellAttrs()
		if err != nil {
			return nil, fmt.Errorf("cannot render table node: %w", err)
		}

		for i := range max(attrs.Colspan, 1) {
			width := 0
			if i < len(attrs.Colwidth) {
				width = attrs.Colwidth[i]
			}

			widths = append(widths, width)
		}
	}

	return widths, nil
}

func (r tableCellRenderer) Node() prosemirror.NodeType {
	if r.tag == "th" {
		return prosemirror.NodeTableHeader
	}

	return prosemirror.NodeTableCell
}

// Render leaves widths to the table's colgroup, like the Tiptap table view.
func (r tableCellRenderer) Render(w *html.Writer, n prosemirror.Node) error {
	attrs, err := n.TableCellAttrs()
	if err != nil {
		return fmt.Errorf("cannot render %s node: %w", r.tag, err)
	}

	w.WriteString("<" + r.tag)

	if attrs.Colspan > 1 {
		w.WriteAttr("colspan", strconv.Itoa(attrs.Colspan))
	}

	if attrs.Rowspan > 1 {
		w.WriteAttr("rowspan", strconv.Itoa(attrs.Rowspan))
	}

	w.WriteString(">")

	if err := w.RenderChildren(n.Content); err != nil {
		return err
	}

	w.WriteString("</" + r.tag + ">")

	return nil
}

func (taskItemRenderer) Node() prosemirror.NodeType { return prosemirror.NodeTaskItem }

// Render copies the markup of the Tiptap task item: a checkbox in a label,
// then the content in a div.
func (taskItemRenderer) Render(w *html.Writer, n prosemirror.Node) error {
	attrs, err := n.TaskItemAttrs()
	if err != nil {
		return fmt.Errorf("cannot render task item node: %w", err)
	}

	w.WriteString(`<li data-type="taskItem"`)
	w.WriteAttr("data-checked", strconv.FormatBool(attrs.Checked))
	w.WriteString(`><label><input type="checkbox" disabled`)

	if attrs.Checked {
		w.WriteString(` checked`)
	}

	w.WriteString(`><span></span></label><div>`)

	if err := w.RenderChildren(n.Content); err != nil {
		return err
	}

	w.WriteString(`</div></li>`)

	return nil
}
