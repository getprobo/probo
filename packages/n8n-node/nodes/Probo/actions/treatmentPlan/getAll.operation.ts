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
import { NodeOperationError } from 'n8n-workflow';
import { proboApiRequestAllItems, executionItems } from '../../GenericFunctions';
import { organizationLocator } from '../../locators';
import { treatmentPlanNodeFields } from './fields';

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['treatmentPlan'],
		operation: ['getAll'],
	}),
	{
		displayName: 'Return All',
		name: 'returnAll',
		type: 'boolean',
		displayOptions: {
			show: {
				resource: ['treatmentPlan'],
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
				resource: ['treatmentPlan'],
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
	{
		displayName: 'Filters',
		name: 'filters',
		type: 'collection',
		placeholder: 'Add Filter',
		default: {},
		displayOptions: {
			show: {
				resource: ['treatmentPlan'],
				operation: ['getAll'],
			},
		},
		options: [
			{
				displayName: 'Finding ID',
				name: 'findingId',
				type: 'string',
				default: '',
				description: 'Only return treatment plans linked to this finding',
			},
			{
				displayName: 'Task ID',
				name: 'taskId',
				type: 'string',
				default: '',
				description: 'Only return treatment plans linked to this task',
			},
		],
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData[]> {
	const organizationId = this.getNodeParameter('organizationId', itemIndex, '', {
		extractValue: true,
	}) as string;
	const returnAll = this.getNodeParameter('returnAll', itemIndex) as boolean;
	const limit = this.getNodeParameter('limit', itemIndex, 50) as number;
	const filters = this.getNodeParameter('filters', itemIndex, {}) as {
		findingId?: string;
		taskId?: string;
	};

	if (filters.findingId && filters.taskId) {
		throw new NodeOperationError(
			this.getNode(),
			'Use only one of Finding ID and Task ID',
		);
	}

	let parentId = organizationId;
	let parentType = 'Organization';
	if (filters.findingId) {
		parentId = filters.findingId;
		parentType = 'Finding';
	} else if (filters.taskId) {
		parentId = filters.taskId;
		parentType = 'Task';
	}

	const query = `
		query GetTreatmentPlans($id: ID!, $first: Int, $after: CursorKey) {
			node(id: $id) {
				__typename
				... on ${parentType} {
					treatmentPlans(first: $first, after: $after) {
						edges {
							node {
								${treatmentPlanNodeFields}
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

	const plans = await proboApiRequestAllItems.call(
		this,
		query,
		{ id: parentId },
		(response) => {
			const data = response?.data as IDataObject | undefined;
			const node = data?.node as IDataObject | undefined;
			if (!node || node.__typename !== parentType) {
				throw new NodeOperationError(this.getNode(), `${parentType} ${parentId} not found`);
			}
			return node.treatmentPlans as IDataObject | undefined;
		},
		returnAll,
		limit,
	);

	return executionItems(plans, itemIndex);
}
