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

import type { IExecuteFunctions, INodeExecutionData, INodeProperties } from 'n8n-workflow';
import { proboApiRequest } from '../../GenericFunctions';
import { taskLocator, organizationLocator } from '../../locators';

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['task'],
		operation: ['publishToLinear'],
		required: false,
		description: 'Organization to search in. Leave this empty when entering an ID.',
	}),
	taskLocator({
		resource: ['task'],
		operation: ['publishToLinear'],
	}),
	{
		displayName: 'Team ID',
		name: 'teamId',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['task'],
				operation: ['publishToLinear'],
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
				operation: ['publishToLinear'],
			},
		},
		default: '',
		description: 'Linear project of the team to create the issue in. Leave empty to use the organization\'s default Linear project when the team is the default team. Enter "none" to create the issue with no project.',
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const taskId = this.getNodeParameter('taskId', itemIndex, '', { extractValue: true }) as string;
	const teamId = this.getNodeParameter('teamId', itemIndex) as string;
	const projectId = this.getNodeParameter('projectId', itemIndex, '') as string;

	const query = `
		mutation PublishTaskToLinear($input: PublishTaskToLinearInput!) {
			publishTaskToLinear(input: $input) {
				task {
					id
					externalLink {
						identifier
						url
					}
				}
			}
		}
	`;

	const responseData = await proboApiRequest.call(this, query, {
		input: {
			taskId,
			teamId,
			...(projectId === 'none'
				? { projectId: null }
				: projectId
					? { projectId }
					: {}),
		},
	});

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
