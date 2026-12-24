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
import { proboApiRequest } from '../../GenericFunctions';
import { optionalInteger } from '../../parameters';

export const description: INodeProperties[] = [
	{
		displayName: 'Compliance Portal Reference ID',
		name: 'compliancePortalReferenceId',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['updateReference'],
			},
		},
		default: '',
		description: 'The ID of the compliance portal reference to update',
		required: true,
	},
	{
		displayName: 'Name',
		name: 'name',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['updateReference'],
			},
		},
		default: '',
		description: 'The name of the reference',
	},
	{
		displayName: 'Description',
		name: 'description',
		type: 'string',
		typeOptions: {
			rows: 4,
		},
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['updateReference'],
			},
		},
		default: '',
		description: 'The description of the reference. Leave empty to keep the current description.',
	},
	{
		displayName: 'Clear Description',
		name: 'clearDescription',
		type: 'boolean',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['updateReference'],
			},
		},
		default: false,
		description: 'Whether to remove the current description',
	},
	{
		displayName: 'Website URL',
		name: 'websiteUrl',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['updateReference'],
			},
		},
		default: '',
		description: 'The website URL of the reference',
	},
	{
		displayName: 'Rank',
		name: 'rank',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['updateReference'],
			},
		},
		default: '',
		description: 'The rank of the reference for ordering',
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const compliancePortalReferenceId = this.getNodeParameter('compliancePortalReferenceId', itemIndex) as string;
	const name = this.getNodeParameter('name', itemIndex, '') as string;
	const description = this.getNodeParameter('description', itemIndex, '') as string;
	const clearDescription = this.getNodeParameter('clearDescription', itemIndex, false) as boolean;
	const websiteUrl = this.getNodeParameter('websiteUrl', itemIndex, '') as string;
	const rank = optionalInteger.call(this, 'rank', 'Rank', itemIndex);

	if (clearDescription && description) {
		throw new NodeOperationError(
			this.getNode(),
			'Cannot set both Description and Clear Description',
			{ itemIndex },
		);
	}

	const query = `
		mutation UpdateCompliancePortalReference($input: UpdateCompliancePortalReferenceInput!) {
			updateCompliancePortalReference(input: $input) {
				compliancePortalReference {
					id
					name
					description
					websiteUrl
					rank
					createdAt
					updatedAt
				}
			}
		}
	`;

	const input: Record<string, unknown> = { id: compliancePortalReferenceId };
	if (name) input.name = name;
	if (clearDescription) input.description = null;
	else if (description) input.description = description;
	if (websiteUrl) input.websiteUrl = websiteUrl;
	if (rank !== undefined) input.rank = rank;

	const responseData = await proboApiRequest.call(this, query, { input });

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
