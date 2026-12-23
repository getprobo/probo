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

package collaboration

import (
	"go.probo.inc/probo/pkg/automerge"
)

// The functions below expose the helpers cmd/link-document-versions needs to
// rebuild a document history outside this package.

// SpansAtHeads returns the body spans of document at heads.
func SpansAtHeads(document *automerge.Document, heads []automerge.Hash) ([]automerge.Span, error) {
	return spansAtHeads(document, heads)
}

// WriteContent writes ProseMirror JSON content into the body of document,
// creating the body when createBody is set.
func WriteContent(document *automerge.Document, contentJSON string, createBody bool) error {
	return writeSpans(document, contentJSON, createBody)
}

// MaterializeAcceptedAtHeads renders the content of document at heads the
// way a version is taken: suggestions that are still open are left out.
func MaterializeAcceptedAtHeads(document *automerge.Document, heads []automerge.Hash) (string, error) {
	return materializeAcceptedAtHeads(document, heads)
}

// TextCursor returns the stored form of a cursor at index in text.
func TextCursor(text *automerge.Text, index uint32) ([]byte, error) {
	return textCursor(text, index)
}

// EncodeHeads returns heads in the form collaboration_heads stores them.
func EncodeHeads(heads []automerge.Hash) []byte {
	return encodeHeads(heads)
}

// DecodeHeads reads heads stored in collaboration_heads.
func DecodeHeads(encoded []byte) ([]automerge.Hash, error) {
	return decodeHeads(encoded)
}
