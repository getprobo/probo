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
import { organizationLocator } from '../../locators';
import { proboApiRequestAllItems, executionItems } from '../../GenericFunctions';

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['task'],
		operation: ['listLinearIssues'],
	}),
	{
		displayName: 'Team ID',
		name: 'teamId',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['task'],
				operation: ['listLinearIssues'],
			},
		},
		default: '',
		description: 'The Linear team ID',
		required: true,
	},
	{
		displayName: 'Project ID',
		name: 'projectId',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['task'],
				operation: ['listLinearIssues'],
			},
		},
		default: '',
		description: 'Only list issues of this Linear project. Leave empty to list the issues of the whole team.',
	},
	{
		displayName: 'Query',
		name: 'query',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['task'],
				operation: ['listLinearIssues'],
			},
		},
		default: '',
		description: 'Search issues in the team',
	},
	{
		displayName: 'Return All',
		name: 'returnAll',
		type: 'boolean',
		displayOptions: {
			show: {
				resource: ['task'],
				operation: ['listLinearIssues'],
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
				resource: ['task'],
				operation: ['listLinearIssues'],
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
	const teamId = this.getNodeParameter('teamId', itemIndex) as string;
	const projectId = this.getNodeParameter('projectId', itemIndex) as string;
	const search = this.getNodeParameter('query', itemIndex) as string;
	const returnAll = this.getNodeParameter('returnAll', itemIndex) as boolean;
	const limit = this.getNodeParameter('limit', itemIndex, 50) as number;

	const query = `
		query ListLinearIssues($id: ID!, $teamId: String!, $projectId: String, $first: Int!, $after: String, $query: String) {
			node(id: $id) {
				... on Organization {
					linearIssues(teamId: $teamId, projectId: $projectId, first: $first, after: $after, query: $query) {
						edges {
							node {
								id
								identifier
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

	const linearIssues = await proboApiRequestAllItems.call(
		this,
		query,
		{ id: organizationId, teamId, projectId: projectId || null, query: search || null },
		(response) => {
			const data = response?.data as IDataObject | undefined;
			const node = data?.node as IDataObject | undefined;
			return node?.linearIssues as IDataObject | undefined;
		},
		returnAll,
		limit,
	);

	return executionItems(linearIssues, itemIndex);
}
