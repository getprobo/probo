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
import { organizationLocator } from '../../locators';
import { proboApiRequest } from '../../GenericFunctions';
import { parseRiskAnalysisMatrixSize, riskAnalysisMatrixSizeOptions } from './matrixSize';
import { resolveCreateScoreLevels, scoreLevelsProperty, scoreLevelsSelection } from './scoreLevels';

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['riskAnalysis'],
		operation: ['create'],
	}),
	{
		displayName: 'Name',
		name: 'name',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['riskAnalysis'],
				operation: ['create'],
			},
		},
		default: '',
		description: 'The name of the risk analysis',
		required: true,
	},
	{
		displayName: 'Matrix Size',
		name: 'matrixSize',
		type: 'options',
		noDataExpression: true,
		displayOptions: {
			show: {
				resource: ['riskAnalysis'],
				operation: ['create'],
			},
		},
		options: [...riskAnalysisMatrixSizeOptions],
		default: '5x5',
		description: 'Likelihood/impact matrix size (3×3, 4×4, or 5×5)',
		required: true,
	},
	scoreLevelsProperty('3x3', 3, 3),
	scoreLevelsProperty('4x4', 4, 4),
	scoreLevelsProperty('5x5', 5, 5),
	{
		displayName: 'Additional Fields',
		name: 'additionalFields',
		type: 'collection',
		placeholder: 'Add Field',
		default: {},
		displayOptions: {
			show: {
				resource: ['riskAnalysis'],
				operation: ['create'],
			},
		},
		options: [
			{
				displayName: 'Description',
				name: 'description',
				type: 'string',
				typeOptions: {
					rows: 6,
				},
				default: '',
				description: 'The description of the risk analysis as a ProseMirror document JSON string. An image node sets fileId from an attachment upload. A file node sets fileId, fileName, mimeType, and size',
			},
			{
				displayName: 'Period Start',
				name: 'periodStart',
				type: 'dateTime',
				default: '',
				description: 'Start of the analysis period',
			},
			{
				displayName: 'Period End',
				name: 'periodEnd',
				type: 'dateTime',
				default: '',
				description: 'End of the analysis period',
			},
			{
				displayName: 'Scenario Required',
				name: 'scenarioRequired',
				type: 'boolean',
				default: true,
				description: 'Whether a risk must be linked to a scenario of this analysis before it gets a treatment plan. Defaults to true when omitted.',
			},
		],
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const organizationId = this.getNodeParameter('organizationId', itemIndex, '', { extractValue: true }) as string;
	const name = this.getNodeParameter('name', itemIndex) as string;
	const matrixSize = this.getNodeParameter('matrixSize', itemIndex) as string;
	const scoreLevels = this.getNodeParameter('scoreLevels', itemIndex) as unknown;
	const matrix = parseRiskAnalysisMatrixSize(matrixSize);
	const additionalFields = this.getNodeParameter('additionalFields', itemIndex, {}) as {
		description?: string;
		periodStart?: string;
		periodEnd?: string;
		scenarioRequired?: boolean;
	};

	const query = `
		mutation CreateRiskAnalysis($input: CreateRiskAnalysisInput!) {
			createRiskAnalysis(input: $input) {
				riskAnalysisEdge {
					node {
						id
						name
						description
						period {
							start
							end
						}
						matrixSize {
							rows
							cols
						}
						${scoreLevelsSelection}
						scenarioRequired
						createdAt
						updatedAt
					}
				}
			}
		}
	`;

	const input: Record<string, unknown> = {
		organizationId,
		name,
		matrixSize: matrix,
		scoreLevels: resolveCreateScoreLevels(scoreLevels, matrix.rows, matrix.cols),
	};
	if (additionalFields.description) input.description = additionalFields.description;
	if (additionalFields.periodStart || additionalFields.periodEnd) {
		input.period = {
			...(additionalFields.periodStart ? { start: additionalFields.periodStart } : {}),
			...(additionalFields.periodEnd ? { end: additionalFields.periodEnd } : {}),
		};
	}
	if (additionalFields.scenarioRequired !== undefined) {
		input.scenarioRequired = additionalFields.scenarioRequired;
	}

	const responseData = await proboApiRequest.call(this, query, { input });

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
