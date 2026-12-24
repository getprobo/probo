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
import { documentVersionLocator, organizationLocator, documentLocator } from '../../locators';
import { proboApiRequest } from '../../GenericFunctions';

const PDF_DATA_URL_PREFIX = 'data:application/pdf;base64,';

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['document'],
		operation: ['exportVersionPdf'],
		required: false,
		description: 'Organization to search in. Leave this empty when entering an ID.',
	}),
	documentLocator({
		resource: ['document'],
		operation: ['exportVersionPdf'],
		required: false,
		description: 'Document to search versions in. Leave this empty when entering a version ID.',
	}),
	documentVersionLocator({
		resource: ['document'],
		operation: ['exportVersionPdf'],
		description: 'The ID of the document version to export',
	}),
	{
		displayName: 'With Watermark',
		name: 'withWatermark',
		type: 'boolean',
		displayOptions: {
			show: {
				resource: ['document'],
				operation: ['exportVersionPdf'],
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
				operation: ['exportVersionPdf'],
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
				operation: ['exportVersionPdf'],
			},
		},
		default: false,
		description: 'Whether to include the signature page in the exported PDF',
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const documentVersionId = this.getNodeParameter('documentVersionId', itemIndex, '', { extractValue: true }) as string;
	const withWatermark = this.getNodeParameter('withWatermark', itemIndex, false) as boolean;
	const watermarkText = this.getNodeParameter('watermarkText', itemIndex, '') as string;
	const withSignatures = this.getNodeParameter('withSignatures', itemIndex, false) as boolean;

	const input: Record<string, unknown> = {
		documentVersionId,
		withWatermark,
		withSignatures,
	};
	if (withWatermark && watermarkText.trim() !== '') {
		input.watermarkText = watermarkText.trim();
	}

	const query = `
		mutation ExportDocumentVersionPDF($input: ExportDocumentVersionPDFInput!) {
			exportDocumentVersionPDF(input: $input) {
				data
			}
		}
	`;

	const responseData = await proboApiRequest.call(this, query, { input });
	const { exportDocumentVersionPDF } = (
		responseData as { data: { exportDocumentVersionPDF: { data: string } } }
	).data;
	const pdfBase64 = exportDocumentVersionPDF.data.startsWith(PDF_DATA_URL_PREFIX)
		? exportDocumentVersionPDF.data.slice(PDF_DATA_URL_PREFIX.length)
		: exportDocumentVersionPDF.data;

	const fileName = `${documentVersionId}.pdf`;
	const binary = await this.helpers.prepareBinaryData(
		Buffer.from(pdfBase64, 'base64'),
		fileName,
		'application/pdf',
	);

	return {
		json: { documentVersionId, fileName },
		binary: { data: binary },
		pairedItem: { item: itemIndex },
	};
}
