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
		displayName: 'Treatment Plan ID',
		name: 'treatmentPlanId',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['treatmentPlan'],
				operation: ['updateTaskMapping'],
			},
		},
		default: '',
		description: 'The ID of the treatment plan',
		required: true,
	},
	{
		displayName: 'Task ID',
		name: 'taskId',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['treatmentPlan'],
				operation: ['updateTaskMapping'],
			},
		},
		default: '',
		description: 'The ID of the task',
		required: true,
	},
	{
		displayName: 'Type',
		name: 'type',
		type: 'options',
		options: [
			{
				name: 'Corrective Action',
				value: 'CORRECTIVE_ACTION',
			},
			{
				name: 'Effectiveness Check',
				value: 'EFFECTIVENESS_CHECK',
			},
		],
		displayOptions: {
			show: {
				resource: ['treatmentPlan'],
				operation: ['updateTaskMapping'],
			},
		},
		default: 'CORRECTIVE_ACTION',
		description: 'The type of the treatment plan task link',
		required: true,
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const treatmentPlanId = this.getNodeParameter('treatmentPlanId', itemIndex) as string;
	const taskId = this.getNodeParameter('taskId', itemIndex) as string;
	const taskType = this.getNodeParameter('type', itemIndex) as string;

	const query = `
		mutation UpdateTreatmentPlanTaskMapping($input: UpdateTreatmentPlanTaskMappingInput!) {
			updateTreatmentPlanTaskMapping(input: $input) {
				treatmentPlan {
					id
				}
				taskEdge {
					type
					node {
						id
					}
				}
			}
		}
	`;

	const responseData = await proboApiRequest.call(this, query, {
		input: { treatmentPlanId, taskId, type: taskType },
	});

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
