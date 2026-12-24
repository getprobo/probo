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
import { proboApiMultipartRequest, proboApiRequest } from '../../GenericFunctions';
import { compliancePortalLocator, organizationLocator } from '../../locators';
import { uploadFileName } from '../../parameters';

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['compliancePortal'],
		operation: ['updateBrand'],
		required: false,
		description: 'Organization to search in. Leave this empty when entering an ID.',
	}),
	compliancePortalLocator({
		resource: ['compliancePortal'],
		operation: ['updateBrand'],
	}),
	{
		displayName: 'Logo Input Data Field Name',
		name: 'logoBinaryPropertyName',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['updateBrand'],
			},
		},
		default: '',
		description:
			'The name of the input field containing the light-mode logo file. Leave empty to keep unchanged. Only one logo file can be uploaded per request.',
	},
	{
		displayName: 'Dark Logo Input Data Field Name',
		name: 'darkLogoBinaryPropertyName',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['updateBrand'],
			},
		},
		default: '',
		description:
			'The name of the input field containing the dark-mode logo file. Leave empty to keep unchanged. Only one logo file can be uploaded per request.',
	},
	{
		displayName: 'Clear Logo',
		name: 'clearLogo',
		type: 'boolean',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['updateBrand'],
			},
		},
		default: false,
		description: 'Whether to remove the light-mode logo',
	},
	{
		displayName: 'Clear Dark Logo',
		name: 'clearDarkLogo',
		type: 'boolean',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['updateBrand'],
			},
		},
		default: false,
		description: 'Whether to remove the dark-mode logo',
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const compliancePortalId = this.getNodeParameter('compliancePortalId', itemIndex, '', { extractValue: true }) as string;
	const logoBinaryPropertyName = (
		this.getNodeParameter('logoBinaryPropertyName', itemIndex, '') as string
	).trim();
	const darkLogoBinaryPropertyName = (
		this.getNodeParameter('darkLogoBinaryPropertyName', itemIndex, '') as string
	).trim();
	const clearLogo = this.getNodeParameter('clearLogo', itemIndex, false) as boolean;
	const clearDarkLogo = this.getNodeParameter('clearDarkLogo', itemIndex, false) as boolean;

	if (logoBinaryPropertyName && darkLogoBinaryPropertyName) {
		throw new NodeOperationError(
			this.getNode(),
			'Only one logo file can be uploaded per request. Run separate requests to update both light and dark logos.',
			{ itemIndex },
		);
	}

	if (logoBinaryPropertyName && clearLogo) {
		throw new NodeOperationError(
			this.getNode(),
			'Cannot upload and clear the light-mode logo in the same request',
			{ itemIndex },
		);
	}

	if (darkLogoBinaryPropertyName && clearDarkLogo) {
		throw new NodeOperationError(
			this.getNode(),
			'Cannot upload and clear the dark-mode logo in the same request',
			{ itemIndex },
		);
	}

	if (!logoBinaryPropertyName && !darkLogoBinaryPropertyName && !clearLogo && !clearDarkLogo) {
		throw new NodeOperationError(
			this.getNode(),
			'Provide a logo input field or select a logo to clear',
			{ itemIndex },
		);
	}

	const query = `
		mutation UpdateCompliancePortalBrand($input: UpdateCompliancePortalBrandInput!) {
			updateCompliancePortalBrand(input: $input) {
				compliancePortal {
					id
					logo {
						id
						fileName
						downloadUrl
					}
					darkLogo {
						id
						fileName
						downloadUrl
					}
					updatedAt
				}
			}
		}
	`;

	const input: Record<string, unknown> = { compliancePortalId };

	if (logoBinaryPropertyName) {
		const binaryData = this.helpers.assertBinaryData(itemIndex, logoBinaryPropertyName);
		const fileBuffer = await this.helpers.getBinaryDataBuffer(itemIndex, logoBinaryPropertyName);
		const fileName = uploadFileName.call(this, binaryData, 'logo', itemIndex);
		const mimeType = binaryData.mimeType || 'application/octet-stream';

		input.logoFile = null;
		if (clearDarkLogo) {
			input.darkLogoFile = null;
		}

		const responseData = await proboApiMultipartRequest.call(
			this,
			query,
			{ input },
			'variables.input.logoFile',
			fileBuffer,
			fileName,
			mimeType,
		);

		return {
			json: responseData,
			pairedItem: { item: itemIndex },
		};
	}

	if (darkLogoBinaryPropertyName) {
		const binaryData = this.helpers.assertBinaryData(itemIndex, darkLogoBinaryPropertyName);
		const fileBuffer = await this.helpers.getBinaryDataBuffer(
			itemIndex,
			darkLogoBinaryPropertyName,
		);
		const fileName = uploadFileName.call(this, binaryData, 'dark-logo', itemIndex);
		const mimeType = binaryData.mimeType || 'application/octet-stream';

		input.darkLogoFile = null;
		if (clearLogo) {
			input.logoFile = null;
		}

		const responseData = await proboApiMultipartRequest.call(
			this,
			query,
			{ input },
			'variables.input.darkLogoFile',
			fileBuffer,
			fileName,
			mimeType,
		);

		return {
			json: responseData,
			pairedItem: { item: itemIndex },
		};
	}

	if (clearLogo) {
		input.logoFile = null;
	}
	if (clearDarkLogo) {
		input.darkLogoFile = null;
	}

	const responseData = await proboApiRequest.call(this, query, { input });

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
