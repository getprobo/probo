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
import { optionalInteger } from '../../parameters';

export const description: INodeProperties[] = [
	{
		displayName: 'Compliance Custom Link ID',
		name: 'complianceCustomLinkId',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['updateCustomLink'],
			},
		},
		default: '',
		description: 'The ID of the compliance custom link to update',
		required: true,
	},
	{
		displayName: 'Name',
		name: 'name',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['updateCustomLink'],
			},
		},
		default: '',
		description: 'The name of the custom link',
		required: true,
	},
	{
		displayName: 'URL',
		name: 'url',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['updateCustomLink'],
			},
		},
		default: '',
		description: 'The custom link URL',
		required: true,
	},
	{
		displayName: 'Rank',
		name: 'rank',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['updateCustomLink'],
			},
		},
		default: '',
		description: 'The rank of the custom link for ordering',
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const complianceCustomLinkId = this.getNodeParameter('complianceCustomLinkId', itemIndex) as string;
	const name = this.getNodeParameter('name', itemIndex) as string;
	const url = this.getNodeParameter('url', itemIndex) as string;
	const rank = optionalInteger.call(this, 'rank', 'Rank', itemIndex);

	const query = `
		mutation UpdateComplianceCustomLink($input: UpdateComplianceCustomLinkInput!) {
			updateComplianceCustomLink(input: $input) {
				complianceCustomLink {
					id
					name
					url
					rank
					createdAt
					updatedAt
				}
			}
		}
	`;

	const input: Record<string, unknown> = { id: complianceCustomLinkId, name, url };
	if (rank !== undefined) input.rank = rank;

	const responseData = await proboApiRequest.call(this, query, { input });

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
