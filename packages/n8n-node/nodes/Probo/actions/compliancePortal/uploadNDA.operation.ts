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
import { proboApiMultipartRequest } from '../../GenericFunctions';
import { compliancePortalLocator, organizationLocator } from '../../locators';

const NDA_MAX_BYTES = 10 * 1024 * 1024;

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['compliancePortal'],
		operation: ['uploadNDA'],
		required: false,
		description: 'Organization to search in. Leave this empty when entering an ID.',
	}),
	compliancePortalLocator({
		resource: ['compliancePortal'],
		operation: ['uploadNDA'],
	}),
	{
		displayName: 'Input Data Field Name',
		name: 'binaryPropertyName',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['uploadNDA'],
			},
		},
		default: 'data',
		description: 'The name of the input field containing the NDA file to upload. Must be a PDF of at most 10 MB.',
		required: true,
	},
	{
		displayName: 'File Name',
		name: 'fileName',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['uploadNDA'],
			},
		},
		default: '',
		description: 'File name for the NDA, ending in .pdf. Leave empty to use the binary property file name.',
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const compliancePortalId = this.getNodeParameter('compliancePortalId', itemIndex, '', { extractValue: true }) as string;
	const binaryPropertyName = this.getNodeParameter('binaryPropertyName', itemIndex) as string;
	const fileNameParam = this.getNodeParameter('fileName', itemIndex, '') as string;

	const binaryData = this.helpers.assertBinaryData(itemIndex, binaryPropertyName);
	const fileBuffer = await this.helpers.getBinaryDataBuffer(itemIndex, binaryPropertyName);
	const fileName = fileNameParam || binaryData.fileName || 'nda.pdf';
	const mimeType = binaryData.mimeType || 'application/pdf';

	const mediaType = mimeType.split(';')[0].trim().toLowerCase();
	const isPdf =
		mediaType === 'application/pdf' ||
		(mediaType === 'application/octet-stream' && /\.pdf$/i.test(binaryData.fileName ?? ''));
	if (!isPdf) {
		throw new NodeOperationError(this.getNode(), 'The NDA must be a PDF file', { itemIndex });
	}
	// The API derives the stored file type from this name.
	if (!/\.pdf$/i.test(fileName)) {
		throw new NodeOperationError(this.getNode(), 'The NDA file name must end in .pdf', { itemIndex });
	}
	if (fileBuffer.length > NDA_MAX_BYTES) {
		throw new NodeOperationError(this.getNode(), 'The NDA must be at most 10 MB', { itemIndex });
	}

	const query = `
		mutation UploadCompliancePortalNDA($input: UploadCompliancePortalNDAInput!) {
			uploadCompliancePortalNDA(input: $input) {
				compliancePortal {
					id
					nda {
						id
						fileName
						mimeType
						size
						downloadUrl
					}
					updatedAt
				}
			}
		}
	`;

	const variables = {
		input: {
			compliancePortalId,
			fileName,
			file: null,
		},
	};

	const responseData = await proboApiMultipartRequest.call(
		this,
		query,
		variables,
		'variables.input.file',
		fileBuffer,
		fileName,
		mimeType,
	);

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
