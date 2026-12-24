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
import { proboApiRequest } from '../../GenericFunctions';
import { requiredIdList } from '../../parameters';

export const description: INodeProperties[] = [
	{
		displayName: 'Document IDs',
		name: 'documentIds',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['document'],
				operation: ['bulkExport'],
			},
		},
		default: '',
		description: 'Comma-separated list of document IDs to export',
		required: true,
	},
	{
		displayName: 'With Watermark',
		name: 'withWatermark',
		type: 'boolean',
		displayOptions: {
			show: {
				resource: ['document'],
				operation: ['bulkExport'],
			},
		},
		default: false,
		description: 'Whether to stamp every page with a watermark',
	},
	{
		displayName: 'Watermark Text',
		name: 'watermarkText',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['document'],
				operation: ['bulkExport'],
				withWatermark: [true],
			},
		},
		default: '',
		description: 'The watermark text, at most 64 bytes. Leave empty to use your email address.',
	},
	{
		displayName: 'With Signatures',
		name: 'withSignatures',
		type: 'boolean',
		displayOptions: {
			show: {
				resource: ['document'],
				operation: ['bulkExport'],
			},
		},
		default: false,
		description: 'Whether to include the signature page in the exported PDFs',
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const withWatermark = this.getNodeParameter('withWatermark', itemIndex, false) as boolean;
	const watermarkText = this.getNodeParameter('watermarkText', itemIndex, '') as string;
	const withSignatures = this.getNodeParameter('withSignatures', itemIndex, false) as boolean;

	const documentIds = requiredIdList.call(this, 'documentIds', 'Document IDs', itemIndex);

	const input: Record<string, unknown> = {
		documentIds,
		withWatermark,
		withSignatures,
	};
	if (withWatermark && watermarkText.trim() !== '') {
		input.watermarkText = watermarkText.trim();
	}

	const query = `
		mutation BulkExportDocuments($input: BulkExportDocumentsInput!) {
			bulkExportDocuments(input: $input) {
				exportJobId
			}
		}
	`;

	const responseData = await proboApiRequest.call(this, query, { input });

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
