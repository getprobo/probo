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

import type { IExecuteFunctions, INodeExecutionData, INodeProperties } from 'n8n-workflow';
import { proboApiRequest } from '../../GenericFunctions';

export const description: INodeProperties[] = [
	{
		displayName: 'Compliance Portal File ID',
		name: 'compliancePortalFileId',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['updateFile'],
			},
		},
		default: '',
		description: 'The ID of the compliance portal file to update',
		required: true,
	},
	{
		displayName: 'Name',
		name: 'name',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['updateFile'],
			},
		},
		default: '',
		description: 'The name of the compliance portal file',
	},
	{
		displayName: 'Category',
		name: 'category',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['updateFile'],
			},
		},
		default: '',
		description: 'The category of the compliance portal file',
	},
	{
		displayName: 'Compliance Portal Visibility',
		name: 'compliancePortalVisibility',
		type: 'options',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['updateFile'],
			},
		},
		options: [
			{ name: '(Unchanged)', value: '' },
			{ name: 'Public', value: 'PUBLIC' },
			{ name: 'Restricted', value: 'RESTRICTED' },
		],
		default: '',
		description: 'The visibility of the file on the compliance portal',
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const compliancePortalFileId = this.getNodeParameter('compliancePortalFileId', itemIndex) as string;
	const name = this.getNodeParameter('name', itemIndex, '') as string;
	const category = this.getNodeParameter('category', itemIndex, '') as string;
	const compliancePortalVisibility = this.getNodeParameter('compliancePortalVisibility', itemIndex, '') as string;

	const query = `
		mutation UpdateCompliancePortalFile($input: UpdateCompliancePortalFileInput!) {
			updateCompliancePortalFile(input: $input) {
				compliancePortalFile {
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
	`;

	const input: Record<string, unknown> = { id: compliancePortalFileId };
	if (name) input.name = name;
	if (category) input.category = category;
	if (compliancePortalVisibility) input.compliancePortalVisibility = compliancePortalVisibility;

	const responseData = await proboApiRequest.call(this, query, { input });

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
