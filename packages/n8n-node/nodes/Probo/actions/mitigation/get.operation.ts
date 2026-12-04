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
		displayName: 'Mitigation ID',
		name: 'mitigationId',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['mitigation'],
				operation: ['get'],
			},
		},
		default: '',
		description: 'The ID of the mitigation',
		required: true,
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const mitigationId = this.getNodeParameter('mitigationId', itemIndex) as string;

	const query = `
		query GetMitigation($mitigationId: ID!) {
			node(id: $mitigationId) {
				... on Mitigation {
					id
					treatment
					category
					inherentLikelihood
					inherentImpact
					inherentRiskScore
					residualLikelihood
					residualImpact
					residualRiskScore
					netLikelihood
					netImpact
					netRiskScore
					risk {
						id
						name
					}
					riskAnalysis {
						id
						name
					}
					owner {
						id
						fullName
						emailAddress
					}
					internalControls(first: 0) {
						totalCount
					}
					implementedInternalControls: internalControls(first: 0, filter: { state: IMPLEMENTED }) {
						totalCount
					}
					inProgressInternalControls: internalControls(first: 0, filter: { state: IN_PROGRESS }) {
						totalCount
					}
					notImplementedInternalControls: internalControls(first: 0, filter: { state: NOT_IMPLEMENTED }) {
						totalCount
					}
					createdAt
					updatedAt
				}
			}
		}
	`;

	const responseData = await proboApiRequest.call(this, query, { mitigationId });

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
