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
import { accessReviewCampaignLocator, organizationLocator } from '../../locators';

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['accessReview'],
		operation: ['removeSource'],
		required: false,
		description: 'Organization to search in. Leave this empty when entering an ID.',
	}),
	accessReviewCampaignLocator({
		resource: ['accessReview'],
		operation: ['removeSource'],
	}),
	{
		displayName: 'Access Review Source Name or ID',
		name: 'accessReviewSourceId',
		type: 'options',
		typeOptions: {
			loadOptionsMethod: 'getAccessReviewSources',
			loadOptionsDependsOn: ['organizationId', 'accessReviewCampaignId'],
		},
		displayOptions: {
			show: {
				resource: ['accessReview'],
				operation: ['removeSource'],
			},
		},
		default: '',
		description:
			'The access review source to remove from the campaign. Choose from the list, or specify an ID using an <a href="https://docs.n8n.io/code/expressions/">expression</a>.',
		required: true,
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const accessReviewCampaignId = this.getNodeParameter('accessReviewCampaignId', itemIndex, '', {
		extractValue: true,
	}) as string;
	const accessReviewSourceId = this.getNodeParameter('accessReviewSourceId', itemIndex) as string;

	const query = `
		mutation RemoveAccessReviewCampaignSource($input: RemoveAccessReviewCampaignSourceInput!) {
			removeAccessReviewCampaignSource(input: $input) {
				accessReviewCampaign {
					id
					name
					description
					status
					startedAt
					completedAt
					createdAt
					updatedAt
				}
			}
		}
	`;

	const responseData = await proboApiRequest.call(this, query, {
		input: { accessReviewCampaignId, accessReviewSourceId },
	});

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
