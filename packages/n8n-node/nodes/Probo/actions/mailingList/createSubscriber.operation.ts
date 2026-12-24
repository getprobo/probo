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
		displayName: 'Mailing List ID',
		name: 'mailingListId',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['mailingList'],
				operation: ['createSubscriber'],
			},
		},
		default: '',
		description: 'The ID of the mailing list',
		required: true,
	},
	{
		displayName: 'Full Name',
		name: 'fullName',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['mailingList'],
				operation: ['createSubscriber'],
			},
		},
		default: '',
		description: 'The full name of the subscriber',
		required: true,
	},
	{
		displayName: 'Email',
		name: 'email',
		type: 'string',
		placeholder: 'name@example.com',
		displayOptions: {
			show: {
				resource: ['mailingList'],
				operation: ['createSubscriber'],
			},
		},
		default: '',
		description: 'The email address of the subscriber',
		required: true,
	},
	{
		displayName: 'Confirmed',
		name: 'confirmed',
		type: 'boolean',
		displayOptions: {
			show: {
				resource: ['mailingList'],
				operation: ['createSubscriber'],
			},
		},
		default: false,
		description: 'Whether the subscriber is already confirmed without sending a confirmation email',
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const mailingListId = this.getNodeParameter('mailingListId', itemIndex) as string;
	const fullName = this.getNodeParameter('fullName', itemIndex) as string;
	const email = this.getNodeParameter('email', itemIndex) as string;
	const confirmed = this.getNodeParameter('confirmed', itemIndex, false) as boolean;

	const query = `
		mutation CreateMailingListSubscriber($input: CreateMailingListSubscriberInput!) {
			createMailingListSubscriber(input: $input) {
				mailingListSubscriberEdge {
					node {
						id
						fullName
						email
						status
						createdAt
						updatedAt
					}
				}
			}
		}
	`;

	const input: Record<string, unknown> = {
		mailingListId,
		fullName,
		email,
		confirmed,
	};

	const responseData = await proboApiRequest.call(this, query, { input });

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
