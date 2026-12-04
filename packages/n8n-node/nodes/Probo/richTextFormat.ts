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

import type { INodeProperties } from 'n8n-workflow';
import { fromPlainText } from './fromPlainText';

export type RichTextFormat = 'MARKDOWN' | 'PLAIN_TEXT' | 'PROSEMIRROR_JSON';

interface RichTextFormatFieldOptions {
	name: string;
	displayName: string;
	default: RichTextFormat;
	resource?: string[];
	operation?: string[];
}

/**
 * Format option for a rich text field. Leave resource and operation unset
 * inside a collection.
 */
export function richTextFormatField(options: RichTextFormatFieldOptions): INodeProperties {
	const defaultFormat = options.default;
	const property: INodeProperties = {
		displayName: options.displayName,
		name: options.name,
		type: 'options',
		options: [
			{ name: 'Markdown', value: 'MARKDOWN' },
			{ name: 'Plain Text', value: 'PLAIN_TEXT', description: 'Each line becomes a paragraph' },
			{ name: 'ProseMirror JSON', value: 'PROSEMIRROR_JSON' },
		],
		default: defaultFormat,
		description: 'Format of the text. Probo converts Markdown and plain text to rich text.',
	};

	if (!options.resource || !options.operation) {
		return property;
	}

	return {
		...property,
		displayOptions: {
			show: {
				resource: options.resource,
				operation: options.operation,
			},
		},
	};
}

/**
 * GraphQL input for a rich text format. ProseMirror JSON is the API default,
 * so it is left out and older servers keep accepting the input.
 */
export function richTextFormatInput(name: string, format: RichTextFormat): Record<string, RichTextFormat> {
	return format === 'PROSEMIRROR_JSON' ? {} : { [name]: format };
}

/**
 * Comment content input. Plain text is wrapped on the client as before, so
 * comment operations keep working on older servers.
 */
export function commentContentInput(content: string, format: RichTextFormat): Record<string, string> {
	if (format === 'PLAIN_TEXT') {
		return { content: fromPlainText(content) };
	}

	return { content, ...richTextFormatInput('contentFormat', format) };
}
