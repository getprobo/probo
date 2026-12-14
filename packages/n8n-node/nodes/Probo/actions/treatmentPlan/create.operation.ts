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
import { organizationLocator, personLocator } from '../../locators';
import { treatmentPlanNodeFields } from './fields';

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['treatmentPlan'],
		operation: ['create'],
	}),
	{
		displayName: 'Title',
		name: 'title',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['treatmentPlan'],
				operation: ['create'],
			},
		},
		default: '',
		description: 'The title of the treatment plan',
		required: true,
	},
	{
		displayName: 'Additional Fields',
		name: 'additionalFields',
		type: 'collection',
		placeholder: 'Add Field',
		default: {},
		displayOptions: {
			show: {
				resource: ['treatmentPlan'],
				operation: ['create'],
			},
		},
		options: [
			{
				displayName: 'Description',
				name: 'description',
				type: 'string',
				typeOptions: {
					rows: 4,
				},
				default: '',
				description: 'The description of the treatment plan',
			},
			{
				displayName: 'Due Date',
				name: 'dueDate',
				type: 'dateTime',
				default: '',
				description: 'When the treatment plan is due',
			},
			{
				displayName: 'Finding ID',
				name: 'findingId',
				type: 'string',
				default: '',
				description: 'The ID of a finding to link the plan to',
			},
			personLocator({
				displayName: 'Owner',
				required: false,
			}),
		],
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const organizationId = this.getNodeParameter('organizationId', itemIndex, '', {
		extractValue: true,
	}) as string;
	const title = this.getNodeParameter('title', itemIndex) as string;
	const additionalFields = this.getNodeParameter('additionalFields', itemIndex, {}) as {
		description?: string;
		dueDate?: string;
		findingId?: string;
	};
	const ownerId = this.getNodeParameter('additionalFields.ownerId', itemIndex, '', {
		extractValue: true,
	}) as string;

	const query = `
		mutation CreateTreatmentPlan($input: CreateTreatmentPlanInput!) {
			createTreatmentPlan(input: $input) {
				treatmentPlanEdge {
					node {
						${treatmentPlanNodeFields}
					}
				}
			}
		}
	`;

	const input: Record<string, unknown> = { organizationId, title };
	if (additionalFields.findingId) input.findingId = additionalFields.findingId;
	if (additionalFields.description) input.description = additionalFields.description;
	if (additionalFields.dueDate) input.dueDate = additionalFields.dueDate;
	if (ownerId) input.ownerId = ownerId;

	const responseData = await proboApiRequest.call(this, query, { input });

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
