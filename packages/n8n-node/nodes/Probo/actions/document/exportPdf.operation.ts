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

import type { INodeProperties, IExecuteFunctions, INodeExecutionData } from 'n8n-workflow';
import { organizationLocator, documentLocator } from '../../locators';
import { proboApiRequest } from '../../GenericFunctions';

const PDF_DATA_URL_PREFIX = 'data:application/pdf;base64,';

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['document'],
		operation: ['exportPdf'],
		required: false,
		description: 'Organization to search documents in. Leave this empty when entering a document ID.',
	}),
	documentLocator({
		resource: ['document'],
		operation: ['exportPdf'],
		description: 'The ID of the document to export',
	}),
	{
		displayName: 'With Watermark',
		name: 'withWatermark',
		type: 'boolean',
		displayOptions: {
			show: {
				resource: ['document'],
				operation: ['exportPdf'],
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
				operation: ['exportPdf'],
				withWatermark: [true],
			},
		},
		default: '',
		description: 'The watermark text, at most 64 bytes. Leave empty to use your email address.',
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const documentId = this.getNodeParameter('documentId', itemIndex, '', { extractValue: true }) as string;
	const withWatermark = this.getNodeParameter('withWatermark', itemIndex, false) as boolean;
	const watermarkText = this.getNodeParameter('watermarkText', itemIndex, '') as string;

	const input: Record<string, unknown> = {
		documentId,
		withWatermark,
	};
	if (withWatermark && watermarkText.trim() !== '') {
		input.watermarkText = watermarkText.trim();
	}

	const query = `
		mutation ExportDocumentPDF($input: ExportDocumentPDFInput!) {
			exportDocumentPDF(input: $input) {
				data
			}
		}
	`;

	const responseData = await proboApiRequest.call(this, query, { input });
	const { exportDocumentPDF } = (responseData as { data: { exportDocumentPDF: { data: string } } }).data;
	const pdfBase64 = exportDocumentPDF.data.slice(PDF_DATA_URL_PREFIX.length);

	const fileName = `${documentId}.pdf`;
	const binary = await this.helpers.prepareBinaryData(
		Buffer.from(pdfBase64, 'base64'),
		fileName,
		'application/pdf',
	);

	return {
		json: { documentId, fileName },
		binary: { data: binary },
		pairedItem: { item: itemIndex },
	};
}
