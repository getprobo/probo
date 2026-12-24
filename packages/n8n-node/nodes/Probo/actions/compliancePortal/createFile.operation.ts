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
import { proboApiMultipartRequest } from '../../GenericFunctions';
import { compliancePortalLocator, organizationLocator } from '../../locators';
import { uploadFileName } from '../../parameters';

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['compliancePortal'],
		operation: ['createFile'],
		required: false,
		description: 'Organization to search in. Leave this empty when entering an ID.',
	}),
	compliancePortalLocator({
		resource: ['compliancePortal'],
		operation: ['createFile'],
	}),
	{
		displayName: 'Name',
		name: 'name',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['createFile'],
			},
		},
		default: '',
		description: 'The name of the compliance portal file',
		required: true,
	},
	{
		displayName: 'Category',
		name: 'category',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['createFile'],
			},
		},
		default: '',
		description: 'The category of the compliance portal file',
		required: true,
	},
	{
		displayName: 'Compliance Portal Visibility',
		name: 'compliancePortalVisibility',
		type: 'options',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['createFile'],
			},
		},
		options: [
			{ name: 'Public', value: 'PUBLIC' },
			{ name: 'Restricted', value: 'RESTRICTED' },
		],
		default: 'RESTRICTED',
		description: 'The visibility of the file on the compliance portal',
		required: true,
	},
	{
		displayName: 'Input Data Field Name',
		name: 'binaryPropertyName',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['createFile'],
			},
		},
		default: 'data',
		description: 'The name of the input field containing the binary file data to upload',
		required: true,
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const compliancePortalId = this.getNodeParameter('compliancePortalId', itemIndex, '', { extractValue: true }) as string;
	const name = this.getNodeParameter('name', itemIndex) as string;
	const category = this.getNodeParameter('category', itemIndex) as string;
	const compliancePortalVisibility = this.getNodeParameter('compliancePortalVisibility', itemIndex) as string;
	const binaryPropertyName = this.getNodeParameter('binaryPropertyName', itemIndex) as string;

	const binaryData = this.helpers.assertBinaryData(itemIndex, binaryPropertyName);
	const fileBuffer = await this.helpers.getBinaryDataBuffer(itemIndex, binaryPropertyName);
	const fileName = uploadFileName.call(this, binaryData, 'file', itemIndex);
	const mimeType = binaryData.mimeType || 'application/octet-stream';

	const query = `
		mutation CreateCompliancePortalFile($input: CreateCompliancePortalFileInput!) {
			createCompliancePortalFile(input: $input) {
				compliancePortalFileEdge {
					node {
						id
						name
						category
						compliancePortalVisibility
						file {
							id
							fileName
							mimeType
							size
							downloadUrl
						}
						createdAt
						updatedAt
					}
				}
			}
		}
	`;

	const variables = {
		input: {
			compliancePortalId,
			name,
			category,
			compliancePortalVisibility,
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
