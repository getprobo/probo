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

export const description: INodeProperties[] = [
	{
		displayName: 'Update ID',
		name: 'updateId',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['mailingList'],
				operation: ['updateUpdate'],
			},
		},
		default: '',
		description: 'The ID of the mailing list update to update',
		required: true,
	},
	{
		displayName: 'Title',
		name: 'title',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['mailingList'],
				operation: ['updateUpdate'],
			},
		},
		default: '',
		description: 'The title of the mailing list update',
	},
	{
		displayName: 'Body',
		name: 'body',
		type: 'string',
		typeOptions: {
			rows: 6,
		},
		displayOptions: {
			show: {
				resource: ['mailingList'],
				operation: ['updateUpdate'],
			},
		},
		default: '',
		description: 'The body content of the mailing list update',
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const updateId = this.getNodeParameter('updateId', itemIndex) as string;
	const title = this.getNodeParameter('title', itemIndex, '') as string;
	const body = this.getNodeParameter('body', itemIndex, '') as string;

	const query = `
		mutation UpdateMailingListUpdate($input: UpdateMailingListUpdateInput!) {
			updateMailingListUpdate(input: $input) {
				mailingListUpdate {
					id
					title
					body
					status
					createdAt
					updatedAt
				}
			}
		}
	`;

	const input: Record<string, string> = { id: updateId };
	if (title) input.title = title;
	if (body) input.body = body;

	const responseData = await proboApiRequest.call(this, query, { input });

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
