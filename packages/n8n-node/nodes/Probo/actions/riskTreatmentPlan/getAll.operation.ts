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
import { organizationLocator, riskLocator } from '../../locators';
import { proboApiRequestAllItems, executionItems } from '../../GenericFunctions';

const riskTreatmentPlanNodeFields = `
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
		category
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
	createdAt
	updatedAt
`;

function riskTreatmentPlansQuery(parentType: 'Organization' | 'Risk' | 'RiskAnalysis'): string {
	const asOfArg = parentType === 'RiskAnalysis' ? ', $asOf: Datetime' : '';
	const asOfField = parentType === 'RiskAnalysis' ? ', asOf: $asOf' : '';

	return `
		query GetRiskTreatmentPlans($id: ID!, $first: Int, $after: CursorKey, $orderBy: RiskTreatmentPlanOrder, $filter: RiskTreatmentPlanFilter${asOfArg}) {
			node(id: $id) {
				... on ${parentType} {
					riskTreatmentPlans(first: $first, after: $after, orderBy: $orderBy, filter: $filter${asOfField}) {
						edges {
							node {
								${riskTreatmentPlanNodeFields}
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
}

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['riskTreatmentPlan'],
		operation: ['getAll'],
		description: 'The ID of the organization. Ignored when Risk ID or Risk Analysis ID is set.',
	}),
	riskLocator({
		resource: ['riskTreatmentPlan'],
		operation: ['getAll'],
		required: false,
		description: 'List risk treatment plans for this risk. Cannot be set together with Risk Analysis ID.',
	}),
	{
		displayName: 'Risk Analysis ID',
		name: 'riskAnalysisId',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['riskTreatmentPlan'],
				operation: ['getAll'],
			},
		},
		default: '',
		description: 'List risk treatment plans for this risk analysis. Cannot be set together with Risk ID.',
	},
	{
		displayName: 'Return All',
		name: 'returnAll',
		type: 'boolean',
		displayOptions: {
			show: {
				resource: ['riskTreatmentPlan'],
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
				resource: ['riskTreatmentPlan'],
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
		displayName: 'Order By',
		name: 'orderBy',
		type: 'options',
		displayOptions: {
			show: {
				resource: ['riskTreatmentPlan'],
				operation: ['getAll'],
			},
		},
		options: [
			{ name: 'Category', value: 'CATEGORY' },
			{ name: 'Created At', value: 'CREATED_AT' },
			{ name: 'Inherent Risk Score', value: 'INHERENT_RISK_SCORE' },
			{ name: 'None', value: '' },
			{ name: 'Residual Risk Score', value: 'RESIDUAL_RISK_SCORE' },
			{ name: 'Treatment', value: 'TREATMENT' },
		],
		default: '',
		description: 'Field to order risk treatment plans by',
	},
	{
		displayName: 'Order Direction',
		name: 'orderDirection',
		type: 'options',
		displayOptions: {
			show: {
				resource: ['riskTreatmentPlan'],
				operation: ['getAll'],
			},
		},
		options: [
			{ name: 'Ascending', value: 'ASC' },
			{ name: 'Descending', value: 'DESC' },
		],
		default: 'DESC',
		description: 'Sort direction. Used when Order By is set.',
	},
	{
		displayName: 'Score Type',
		name: 'scoreType',
		type: 'options',
		displayOptions: {
			show: {
				resource: ['riskTreatmentPlan'],
				operation: ['getAll'],
			},
		},
		options: [
			{ name: 'Inherent', value: 'INHERENT' },
			{ name: 'Net', value: 'NET' },
			{ name: 'None', value: '' },
			{ name: 'Residual', value: 'RESIDUAL' },
		],
		default: '',
		description: 'Filter by matrix score type. Requires Likelihood and Impact.',
	},
	{
		displayName: 'Likelihood',
		name: 'likelihood',
		type: 'number',
		displayOptions: {
			show: {
				resource: ['riskTreatmentPlan'],
				operation: ['getAll'],
			},
		},
		default: 0,
		description: 'Filter by likelihood. Requires Score Type and Impact.',
	},
	{
		displayName: 'Impact',
		name: 'impact',
		type: 'number',
		displayOptions: {
			show: {
				resource: ['riskTreatmentPlan'],
				operation: ['getAll'],
			},
		},
		default: 0,
		description: 'Filter by impact. Requires Score Type and Likelihood.',
	},
	{
		displayName: 'As Of',
		name: 'asOf',
		type: 'dateTime',
		displayOptions: {
			show: {
				resource: ['riskTreatmentPlan'],
				operation: ['getAll'],
			},
		},
		default: '',
		description:
			'Reconstruct plans as of this instant. Only valid with Risk Analysis ID. Leave empty to use live tables.',
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData[]> {
	const organizationId = this.getNodeParameter('organizationId', itemIndex, '', { extractValue: true }) as string;
	const riskId = this.getNodeParameter('riskId', itemIndex, '', { extractValue: true }) as string;
	const riskAnalysisId = this.getNodeParameter('riskAnalysisId', itemIndex, '') as string;
	const returnAll = this.getNodeParameter('returnAll', itemIndex) as boolean;
	const limit = this.getNodeParameter('limit', itemIndex, 50) as number;
	const orderBy = this.getNodeParameter('orderBy', itemIndex, '') as string;
	const orderDirection = this.getNodeParameter('orderDirection', itemIndex, 'DESC') as string;
	const scoreType = this.getNodeParameter('scoreType', itemIndex, '') as string;
	const likelihood = this.getNodeParameter('likelihood', itemIndex, 0) as number;
	const impact = this.getNodeParameter('impact', itemIndex, 0) as number;
	const asOf = this.getNodeParameter('asOf', itemIndex, '') as string;

	if (riskId !== '' && riskAnalysisId !== '') {
		throw new Error('Risk ID and Risk Analysis ID cannot be set together');
	}

	if (asOf !== '' && riskAnalysisId === '') {
		throw new Error('As Of can only be set together with Risk Analysis ID');
	}

	const hasCell = scoreType !== '' || likelihood > 0 || impact > 0;
	if (hasCell && (scoreType === '' || likelihood <= 0 || impact <= 0)) {
		throw new Error('Score Type, Likelihood, and Impact must be set together');
	}

	let parentType: 'Organization' | 'Risk' | 'RiskAnalysis' = 'Organization';
	let id = organizationId;
	if (riskId !== '') {
		parentType = 'Risk';
		id = riskId;
	} else if (riskAnalysisId !== '') {
		parentType = 'RiskAnalysis';
		id = riskAnalysisId;
	}

	const variables: IDataObject = { id };
	if (orderBy !== '') {
		variables.orderBy = { field: orderBy, direction: orderDirection };
	}
	if (hasCell) {
		variables.filter = { scoreType, likelihood, impact };
	}
	if (asOf !== '') {
		variables.asOf = asOf;
	}

	const riskTreatmentPlans = await proboApiRequestAllItems.call(
		this,
		riskTreatmentPlansQuery(parentType),
		variables,
		(response) => {
			const data = response?.data as IDataObject | undefined;
			const node = data?.node as IDataObject | undefined;
			return node?.riskTreatmentPlans as IDataObject | undefined;
		},
		returnAll,
		limit,
	);

	return executionItems(riskTreatmentPlans, itemIndex);
}
