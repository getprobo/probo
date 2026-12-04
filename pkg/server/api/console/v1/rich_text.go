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

package console_v1

import (
	"context"

	"go.probo.inc/probo/pkg/richtext"
	"go.probo.inc/probo/pkg/server/gqlx"
	"go.probo.inc/probo/pkg/validator"
)

// richTextContent converts rich text sent in format into the ProseMirror JSON
// the services validate and store. A nil format means ProseMirror JSON.
func richTextContent(
	ctx context.Context,
	field string,
	content string,
	format *richtext.Format,
) (string, error) {
	if format == nil {
		return content, nil
	}

	converted, err := richtext.ToProseMirrorJSON(content, *format)
	if err != nil {
		return "", gqlx.InvalidField(ctx, field, string(validator.ErrorCodeInvalidFormat), err.Error())
	}

	return converted, nil
}

func optionalRichTextContent(
	ctx context.Context,
	field string,
	content *string,
	format *richtext.Format,
) (*string, error) {
	if content == nil {
		return nil, nil
	}

	converted, err := richTextContent(ctx, field, *content, format)
	if err != nil {
		return nil, err
	}

	return &converted, nil
}

// omittableRichTextContent converts an unwrapped omittable field: nil when the
// field was not sent, a nil inner pointer when it was sent as null.
func omittableRichTextContent(
	ctx context.Context,
	field string,
	content **string,
	format *richtext.Format,
) (**string, error) {
	if content == nil {
		return nil, nil
	}

	converted, err := optionalRichTextContent(ctx, field, *content, format)
	if err != nil {
		return nil, err
	}

	return &converted, nil
}
