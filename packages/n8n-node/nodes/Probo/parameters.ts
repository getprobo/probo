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

import type { IBinaryData, IExecuteFunctions } from 'n8n-workflow';
import { NodeOperationError } from 'n8n-workflow';

const MIN_GRAPHQL_INT = -(2 ** 31);
const MAX_GRAPHQL_INT = 2 ** 31 - 1;

export function requiredIdList(
	this: IExecuteFunctions,
	name: string,
	displayName: string,
	itemIndex: number,
): string[] {
	const raw: unknown = this.getNodeParameter(name, itemIndex);
	const items = Array.isArray(raw) ? raw : [raw];
	const ids: string[] = [];

	for (const item of items) {
		if (item === null || item === undefined) {
			continue;
		}
		if (typeof item !== 'string' && typeof item !== 'number') {
			throw new NodeOperationError(
				this.getNode(),
				`${displayName} must be a comma-separated string or an array of IDs`,
				{ itemIndex },
			);
		}
		for (const part of String(item).split(',')) {
			const trimmed = part.trim();
			if (trimmed !== '') {
				ids.push(trimmed);
			}
		}
	}

	if (ids.length === 0) {
		throw new NodeOperationError(this.getNode(), `${displayName} must contain at least one ID`, { itemIndex });
	}

	return ids;
}

export function optionalInteger(
	this: IExecuteFunctions,
	name: string,
	displayName: string,
	itemIndex: number,
): number | undefined {
	// An expression can yield a number even though the field is a string.
	const raw = String(this.getNodeParameter(name, itemIndex, '') ?? '').trim();
	if (raw === '') {
		return undefined;
	}

	const value = Number(raw);
	if (!/^[+-]?\d+$/.test(raw) || value < MIN_GRAPHQL_INT || value > MAX_GRAPHQL_INT) {
		throw new NodeOperationError(this.getNode(), `${displayName} must be a whole number`, { itemIndex });
	}

	return value;
}

// The API rejects uploads whose file name has no extension.
export function uploadFileName(
	this: IExecuteFunctions,
	binaryData: IBinaryData,
	fallbackName: string,
	itemIndex: number,
): string {
	const fileName = binaryData.fileName || fallbackName;
	if (/\.[^./\\]+$/.test(fileName)) {
		return fileName;
	}

	if (!binaryData.fileExtension) {
		throw new NodeOperationError(
			this.getNode(),
			'The input file needs a file name with an extension, such as report.pdf',
			{ itemIndex },
		);
	}

	return `${fileName}.${binaryData.fileExtension}`;
}
