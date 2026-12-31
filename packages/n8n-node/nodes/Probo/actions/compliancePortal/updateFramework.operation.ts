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
import { optionalInteger } from '../../parameters';

export const description: INodeProperties[] = [
	{
		displayName: 'Compliance Framework ID',
		name: 'complianceFrameworkId',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['updateFramework'],
			},
		},
		default: '',
		description: 'The ID of the compliance framework to update',
		required: true,
	},
	{
		displayName: 'Status',
		name: 'status',
		type: 'options',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['updateFramework'],
			},
		},
		options: [
			{ name: '(Unchanged)', value: '' },
			{ name: 'Compliant', value: 'COMPLIANT' },
			{ name: 'In Progress', value: 'IN_PROGRESS' },
		],
		default: '',
		description: 'The compliance status of the framework on the portal',
	},
	{
		displayName: 'Rank',
		name: 'rank',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['updateFramework'],
			},
		},
		default: '',
		description: 'The rank of the compliance framework for ordering',
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const complianceFrameworkId = this.getNodeParameter('complianceFrameworkId', itemIndex) as string;
	const status = this.getNodeParameter('status', itemIndex, '') as string;
	const rank = optionalInteger.call(this, 'rank', 'Rank', itemIndex);

	const query = `
		mutation UpdateComplianceFramework($input: UpdateComplianceFrameworkInput!) {
			updateComplianceFramework(input: $input) {
				complianceFramework {
					id
					rank
					status
					visibility
					framework {
						id
						name
					}
					createdAt
					updatedAt
				}
			}
		}
	`;

	const input: Record<string, unknown> = { id: complianceFrameworkId };
	if (status) input.status = status;
	if (rank !== undefined) input.rank = rank;

	const responseData = await proboApiRequest.call(this, query, { input });

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
