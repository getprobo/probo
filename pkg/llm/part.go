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

package llm

import "encoding/json"

type (
	Part interface {
		part()
	}

	TextPart struct {
		Text string `json:"text"`
	}

	ImagePart struct {
		URL string `json:"url"`
	}

	FilePart struct {
		Data     string `json:"data"`      // base64-encoded content
		MimeType string `json:"mime_type"` // e.g. "application/pdf", "text/csv", "image/png"
		Filename string `json:"filename"`
	}

	// ThinkingPart is one block of reasoning. A provider may need each
	// block sent back unchanged and in its place.
	ThinkingPart struct {
		Text      string
		Signature string // provider-specific opaque state for multi-turn continuity
		Provider  string // provider that produced Signature; empty for legacy Anthropic parts
		// Redacted marks reasoning the provider encrypted: Signature holds
		// it and Text is empty.
		Redacted bool
	}

	// ToolCallPart marks where the tool call with ID sat among an
	// assistant's parts. The call itself stays in Message.ToolCalls; a
	// call without a marker comes after all parts.
	ToolCallPart struct {
		ID string
	}

	// OpaquePart is a block of an assistant message that this package
	// does not model, such as a provider's server tool call and its
	// result. Provider gets Raw back unchanged and in its place; other
	// providers leave it out.
	OpaquePart struct {
		Provider string
		Raw      json.RawMessage
	}
)

func (TextPart) part()     {}
func (ImagePart) part()    {}
func (FilePart) part()     {}
func (ThinkingPart) part() {}
func (ToolCallPart) part() {}
func (OpaquePart) part()   {}
