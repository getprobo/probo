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

import type { INodeProperties, IExecuteFunctions, INodeExecutionData } from 'n8n-workflow';
import { NodeOperationError } from 'n8n-workflow';
import { organizationLocator, documentLocator } from '../../locators';
import { proboApiRequest } from '../../GenericFunctions';

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['document'],
		operation: ['restoreHistory'],
		required: false,
		description: 'Organization to search documents in. Leave this empty when entering a document ID.',
	}),
	documentLocator({
		resource: ['document'],
		operation: ['restoreHistory'],
		description: 'The ID of the document to restore',
	}),
	{
		displayName: 'Revision Heads',
		name: 'heads',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['document'],
				operation: ['restoreHistory'],
			},
		},
		default: '',
		description: 'Comma-separated list of revision head hashes to restore from document history',
		required: true,
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const documentId = this.getNodeParameter('documentId', itemIndex, '', { extractValue: true }) as string;
	const headsRaw = this.getNodeParameter('heads', itemIndex) as string;
	const heads = headsRaw.split(',').map((head) => head.trim());
	if (heads.some((head) => head === '')) {
		throw new NodeOperationError(
			this.getNode(),
			'Revision Heads must be a comma-separated list without empty values',
			{ itemIndex },
		);
	}

	const query = `
		mutation RestoreDocumentHistory($input: RestoreDocumentHistoryInput!) {
			restoreDocumentHistory(input: $input) {
				document {
					id
					title
					status
					currentPublishedMajor
					currentPublishedMinor
					effectiveDate
					archivedAt
					createdAt
					updatedAt
				}
			}
		}
	`;

	const responseData = await proboApiRequest.call(this, query, {
		input: { documentId, heads },
	});

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
