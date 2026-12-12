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
import { proboApiRequest, proboApiRequestAllItems } from '../../GenericFunctions';
import { treatmentPlanNodeFields } from './fields';

export const description: INodeProperties[] = [
	{
		displayName: 'Treatment Plan ID',
		name: 'treatmentPlanId',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['treatmentPlan'],
				operation: ['get'],
			},
		},
		default: '',
		description: 'The ID of the treatment plan',
		required: true,
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const treatmentPlanId = this.getNodeParameter('treatmentPlanId', itemIndex) as string;

	const query = `
		query GetTreatmentPlan($id: ID!) {
			node(id: $id) {
				__typename
				... on TreatmentPlan {
					${treatmentPlanNodeFields}
				}
			}
		}
	`;

	const responseData = await proboApiRequest.call(this, query, { id: treatmentPlanId });
	const data = responseData?.data as IDataObject | undefined;
	const node = data?.node as IDataObject | undefined;
	if (!node || node.__typename !== 'TreatmentPlan') {
		throw new NodeOperationError(this.getNode(), `Treatment plan ${treatmentPlanId} not found`);
	}

	const findingsQuery = `
		query GetTreatmentPlanFindings($id: ID!, $first: Int, $after: CursorKey) {
			node(id: $id) {
				__typename
				... on TreatmentPlan {
					findings(first: $first, after: $after) {
						edges {
							node {
								id
								referenceId
								title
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

	const findings = await proboApiRequestAllItems.call(
		this,
		findingsQuery,
		{ id: treatmentPlanId },
		(response) => {
			const responseNode = (response?.data as IDataObject | undefined)?.node as IDataObject | undefined;
			return responseNode?.findings as IDataObject | undefined;
		},
	);

	const tasksQuery = `
		query GetTreatmentPlanTasks($id: ID!, $first: Int, $after: CursorKey) {
			node(id: $id) {
				__typename
				... on TreatmentPlan {
					tasks(first: $first, after: $after) {
						edges {
							node {
								id
								name
								state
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

	const tasks = await proboApiRequestAllItems.call(
		this,
		tasksQuery,
		{ id: treatmentPlanId },
		(response) => {
			const responseNode = (response?.data as IDataObject | undefined)?.node as IDataObject | undefined;
			return responseNode?.tasks as IDataObject | undefined;
		},
	);

	node.findings = { edges: findings.map((finding) => ({ node: finding })) };
	node.tasks = { edges: tasks.map((task) => ({ node: task })) };

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
