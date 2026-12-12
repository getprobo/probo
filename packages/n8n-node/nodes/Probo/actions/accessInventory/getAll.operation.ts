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
import { organizationLocator } from '../../locators';
import { proboApiRequestAllItems, executionItems } from '../../GenericFunctions';

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['accessInventory'],
		operation: ['getAll'],
	}),
	{
		displayName: 'Access Review Source ID',
		name: 'accessReviewSourceId',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['accessInventory'],
				operation: ['getAll'],
			},
		},
		default: '',
		description: 'Filter grants by access review source ID',
	},
	{
		displayName: 'Principal ID',
		name: 'principalId',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['accessInventory'],
				operation: ['getAll'],
			},
		},
		default: '',
		description: 'Filter grants by access inventory principal ID',
	},
	{
		displayName: 'Resource ID',
		name: 'resourceId',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['accessInventory'],
				operation: ['getAll'],
			},
		},
		default: '',
		description: 'Filter grants by access inventory resource ID',
	},
	{
		displayName: 'Presence',
		name: 'presence',
		type: 'options',
		displayOptions: {
			show: {
				resource: ['accessInventory'],
				operation: ['getAll'],
			},
		},
		options: [
			{ name: 'Any', value: '' },
			{ name: 'Present', value: 'PRESENT' },
			{ name: 'Disappeared', value: 'DISAPPEARED' },
		],
		default: '',
		description: 'Filter grants by presence',
	},
	{
		displayName: 'Include Disappeared',
		name: 'includeDisappeared',
		type: 'boolean',
		displayOptions: {
			show: {
				resource: ['accessInventory'],
				operation: ['getAll'],
			},
		},
		default: false,
		description: 'Whether to include grants past the hide-after-X threshold',
	},
	{
		displayName: 'Return All',
		name: 'returnAll',
		type: 'boolean',
		displayOptions: {
			show: {
				resource: ['accessInventory'],
				operation: ['getAll'],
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
				resource: ['accessInventory'],
				operation: ['getAll'],
				returnAll: [false],
			},
		},
		typeOptions: {
			minValue: 1,
		},
		default: 50,
		description: 'Max number of results to return',
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData[]> {
	const organizationId = this.getNodeParameter('organizationId', itemIndex, '', { extractValue: true }) as string;
	const accessReviewSourceId = this.getNodeParameter('accessReviewSourceId', itemIndex, '') as string;
	const principalId = this.getNodeParameter('principalId', itemIndex, '') as string;
	const resourceId = this.getNodeParameter('resourceId', itemIndex, '') as string;
	const presence = this.getNodeParameter('presence', itemIndex, '') as string;
	const includeDisappeared = this.getNodeParameter('includeDisappeared', itemIndex) as boolean;
	const returnAll = this.getNodeParameter('returnAll', itemIndex) as boolean;
	const limit = this.getNodeParameter('limit', itemIndex, 50) as number;

	const filter: IDataObject = {};
	if (accessReviewSourceId) {
		filter.accessReviewSourceId = accessReviewSourceId;
	}
	if (principalId) {
		filter.principalId = principalId;
	}
	if (resourceId) {
		filter.resourceId = resourceId;
	}
	if (presence) {
		filter.presence = presence;
	}
	if (includeDisappeared) {
		filter.includeDisappeared = true;
	}

	const query = `
		query GetAccessInventoryGrants(
			$organizationId: ID!,
			$first: Int,
			$after: CursorKey,
			$filter: AccessInventoryGrantFilter
		) {
			node(id: $organizationId) {
				... on Organization {
					accessInventoryGrants(first: $first, after: $after, filter: $filter) {
						edges {
							node {
								id
								principalKey
								resourceKey
								entitlementKey
								entitlementDisplayName
								presence
								consecutiveMissingSyncs
								firstSeenAt
								lastSeenAt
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

	const grants = await proboApiRequestAllItems.call(
		this,
		query,
		{
			organizationId,
			filter: Object.keys(filter).length > 0 ? filter : undefined,
		},
		(response) => {
			const data = response?.data as IDataObject | undefined;
			const node = data?.node as IDataObject | undefined;
			return node?.accessInventoryGrants as IDataObject | undefined;
		},
		returnAll,
		limit,
	);

	return executionItems(grants, itemIndex);
}
