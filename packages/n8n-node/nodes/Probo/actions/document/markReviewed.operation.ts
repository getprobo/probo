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

import type { INodeProperties, IExecuteFunctions, INodeExecutionData, IDataObject } from 'n8n-workflow';
import { organizationLocator, documentLocator } from '../../locators';
import { proboApiRequest } from '../../GenericFunctions';
import { reviewDateInput } from '../../output';

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['document'],
		operation: ['markReviewed'],
		required: false,
		description: 'Organization to search documents in. Leave this empty when entering a document ID.',
	}),
	documentLocator({
		resource: ['document'],
		operation: ['markReviewed'],
		description: 'The document whose published version was reviewed',
	}),
	{
		displayName: 'Outcome',
		name: 'outcome',
		type: 'options',
		displayOptions: {
			show: {
				resource: ['document'],
				operation: ['markReviewed'],
			},
		},
		options: [
			{
				name: 'Changes Needed',
				value: 'CHANGES_NEEDED',
				description: 'The document needs a new version',
			},
			{
				name: 'No Changes',
				value: 'NO_CHANGES',
				description: 'The published version is still accurate',
			},
		],
		default: 'NO_CHANGES',
		description: 'The result of the review. Publishing a version records an Updated review by itself.',
		required: true,
	},
	{
		displayName: 'Additional Fields',
		name: 'additionalFields',
		type: 'collection',
		placeholder: 'Add Field',
		default: {},
		displayOptions: {
			show: {
				resource: ['document'],
				operation: ['markReviewed'],
			},
		},
		options: [
			{
				displayName: 'Comment',
				name: 'comment',
				type: 'string',
				typeOptions: {
					rows: 4,
				},
				default: '',
				description: 'A note about the review',
			},
			{
				displayName: 'Next Review Date',
				name: 'nextReviewDate',
				type: 'dateTime',
				default: '',
				description: 'The date the next review is due. Without it, a No Changes review of a document with a review frequency moves the date one period after today, and the date otherwise stays as it is.',
			},
		],
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const documentId = this.getNodeParameter('documentId', itemIndex, '', { extractValue: true }) as string;
	const outcome = this.getNodeParameter('outcome', itemIndex) as string;
	const additionalFields = this.getNodeParameter('additionalFields', itemIndex, {}) as {
		comment?: string;
		nextReviewDate?: string;
	};

	const query = `
		mutation MarkDocumentReviewed($input: MarkDocumentReviewedInput!) {
			markDocumentReviewed(input: $input) {
				documentReviewEdge {
					node {
						id
						outcome
						comment
						reviewedAt
						nextReviewDate
						reviewer {
							id
							fullName
							emailAddress
						}
						documentVersion {
							id
							major
							minor
						}
						createdAt
						updatedAt
					}
				}
				document {
					id
					reviewFrequency
					nextReviewDate
					reviewOwner {
						id
						fullName
						emailAddress
					}
					updatedAt
				}
			}
		}
	`;

	const input: IDataObject = { documentId, outcome };
	if (additionalFields.comment) {
		input.comment = additionalFields.comment;
	}
	if (additionalFields.nextReviewDate) {
		input.nextReviewDate = reviewDateInput(String(additionalFields.nextReviewDate), 'Next Review Date');
	}

	const responseData = await proboApiRequest.call(this, query, { input });

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
