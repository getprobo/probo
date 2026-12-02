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

import type { IDataObject, IExecuteFunctions, INodeExecutionData, INodeProperties } from 'n8n-workflow';
import { executionItems, proboApiRequestAllItems } from '../../GenericFunctions';
import { organizationLocator, thirdPartyLocator } from '../../locators';

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['thirdParty'],
		operation: ['getAllAgreements'],
		required: false,
		description: 'Organization to search in. Leave this empty when entering an ID.',
	}),
	thirdPartyLocator({
		resource: ['thirdParty'],
		operation: ['getAllAgreements'],
	}),
	{
		displayName: 'Return All',
		name: 'returnAll',
		type: 'boolean',
		displayOptions: {
			show: {
				resource: ['thirdParty'],
				operation: ['getAllAgreements'],
			},
		},
		default: false,
		description: 'Whether to return all results or only up to a given limit',
	},
	{
		displayName: 'Limit',
		name: 'limit',
		type: 'number',
		displayOptions: {
			show: {
				resource: ['thirdParty'],
				operation: ['getAllAgreements'],
				returnAll: [false],
			},
		},
		typeOptions: {
			minValue: 1,
		},
		default: 50,
		description: 'Max number of results to return',
	},
	{
		displayName: 'Order By',
		name: 'orderBy',
		type: 'options',
		displayOptions: {
			show: {
				resource: ['thirdParty'],
				operation: ['getAllAgreements'],
			},
		},
		options: [
			{ name: 'Created At', value: 'CREATED_AT' },
			{ name: 'None', value: '' },
			{ name: 'Notice Deadline', value: 'NOTICE_DEADLINE' },
			{ name: 'Valid Until', value: 'VALID_UNTIL' },
		],
		default: '',
		description: 'Field to order agreements by',
	},
	{
		displayName: 'Order Direction',
		name: 'orderDirection',
		type: 'options',
		displayOptions: {
			show: {
				resource: ['thirdParty'],
				operation: ['getAllAgreements'],
			},
		},
		options: [
			{ name: 'Ascending', value: 'ASC' },
			{ name: 'Descending', value: 'DESC' },
		],
		default: 'DESC',
		description: 'Sort direction. Used when Order By is set.',
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData[]> {
	const thirdPartyId = this.getNodeParameter('thirdPartyId', itemIndex, '', { extractValue: true }) as string;
	const returnAll = this.getNodeParameter('returnAll', itemIndex) as boolean;
	const limit = this.getNodeParameter('limit', itemIndex, 50) as number;
	const orderBy = this.getNodeParameter('orderBy', itemIndex, '') as string;
	const orderDirection = this.getNodeParameter('orderDirection', itemIndex, 'DESC') as string;

	const query = `
		query GetThirdPartyAgreements($thirdPartyId: ID!, $first: Int, $after: CursorKey, $orderBy: ThirdPartyAgreementOrder) {
			node(id: $thirdPartyId) {
				... on ThirdParty {
					agreements(first: $first, after: $after, orderBy: $orderBy) {
						edges {
							node {
								id
								title
								type
								validity {
									start
									end
								}
								autoRenew
								noticePeriodDays
								noticeDeadline
								file {
									fileName
									downloadUrl
								}
								createdAt
								updatedAt
							}
						}
						pageInfo {
							hasNextPage
							endCursor
						}
					}
				}
			}
		}
	`;

	const variables: IDataObject = { thirdPartyId };
	if (orderBy) {
		variables.orderBy = { field: orderBy, direction: orderDirection };
	}

	const agreements = await proboApiRequestAllItems.call(
		this,
		query,
		variables,
		(response) => {
			const data = response?.data as IDataObject | undefined;
			const node = data?.node as IDataObject | undefined;
			return node?.agreements as IDataObject | undefined;
		},
		returnAll,
		limit,
	);

	return executionItems(agreements, itemIndex);
}
