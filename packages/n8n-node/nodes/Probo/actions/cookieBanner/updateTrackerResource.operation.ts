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
		displayName: 'Tracker Resource ID',
		name: 'trackerResourceId',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['cookieBanner'],
				operation: ['updateTrackerResource'],
			},
		},
		default: '',
		description: 'The ID of the tracker resource to update',
		required: true,
	},
	{
		displayName: 'Display Name',
		name: 'displayName',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['cookieBanner'],
				operation: ['updateTrackerResource'],
			},
		},
		default: '',
		description: 'The display name of the tracker resource',
	},
	{
		displayName: 'Description',
		name: 'description',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['cookieBanner'],
				operation: ['updateTrackerResource'],
			},
		},
		default: '',
		description: 'The description of the tracker resource',
	},
	{
		displayName: 'Excluded',
		name: 'excluded',
		type: 'options',
		displayOptions: {
			show: {
				resource: ['cookieBanner'],
				operation: ['updateTrackerResource'],
			},
		},
		options: [
			{
				name: '(Unchanged)',
				value: '',
			},
			{
				name: 'False',
				value: 'false',
			},
			{
				name: 'True',
				value: 'true',
			},
		],
		default: '',
		description: 'Whether the tracker resource is excluded from the banner',
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const trackerResourceId = this.getNodeParameter('trackerResourceId', itemIndex) as string;
	const displayName = this.getNodeParameter('displayName', itemIndex, '') as string;
	const resourceDescription = this.getNodeParameter('description', itemIndex, '') as string;
	const excluded = this.getNodeParameter('excluded', itemIndex, '') as string;

	const query = `
		mutation UpdateTrackerResource($input: UpdateTrackerResourceInput!) {
			updateTrackerResource(input: $input) {
				trackerResource {
					id
					type
					origin
					path
					displayName
					description
					excluded
					createdAt
					updatedAt
				}
				cookieBanner {
					id
					name
				}
			}
		}
	`;

	const input: Record<string, unknown> = { trackerResourceId };
	if (displayName) input.displayName = displayName;
	if (resourceDescription) input.description = resourceDescription;
	if (excluded) input.excluded = excluded === 'true';

	const responseData = await proboApiRequest.call(this, query, { input });

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
