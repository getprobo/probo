// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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
import { organizationLocator, internalControlLocator, personLocator } from '../../locators';
import { proboApiRequest } from '../../GenericFunctions';
import { richTextFormatField, richTextFormatInput, type RichTextFormat } from '../../richTextFormat';

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['task'],
		operation: ['create'],
	}),
	internalControlLocator({
		resource: ['task'],
		operation: ['create'],
		required: false,
		description: 'The ID of the internal control this task belongs to',
	}),
	{
		displayName: 'Name',
		name: 'name',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['task'],
				operation: ['create'],
			},
		},
		default: '',
		description: 'The name of the task',
		required: true,
	},
	{
		displayName: 'Content',
		name: 'content',
		type: 'string',
		typeOptions: {
			rows: 6,
		},
		displayOptions: {
			show: {
				resource: ['task'],
				operation: ['create'],
			},
		},
		default: '',
		description: 'The content of the task in the Content Format. As ProseMirror JSON, an image node sets fileId from an attachment upload and a file node sets fileId, fileName, mimeType, and size.',
	},
	richTextFormatField({
		name: 'contentFormat',
		displayName: 'Content Format',
		default: 'PROSEMIRROR_JSON',
		resource: ['task'],
		operation: ['create'],
	}),
	{
		displayName: 'State',
		name: 'state',
		type: 'options',
		displayOptions: {
			show: {
				resource: ['task'],
				operation: ['create'],
			},
		},
		options: [
			{
				name: 'Backlog',
				value: 'BACKLOG',
			},
			{
				name: 'Canceled',
				value: 'CANCELED',
			},
			{
				name: 'Done',
				value: 'DONE',
			},
			{
				name: 'Duplicate',
				value: 'DUPLICATE',
			},
			{
				name: 'In Progress',
				value: 'IN_PROGRESS',
			},
			{
				name: 'Todo',
				value: 'TODO',
			},
		],
		default: 'TODO',
		description: 'The state of the task',
	},
	{
		displayName: 'Priority',
		name: 'priority',
		type: 'options',
		displayOptions: {
			show: {
				resource: ['task'],
				operation: ['create'],
			},
		},
		options: [
			{
				name: 'Urgent',
				value: 'URGENT',
			},
			{
				name: 'High',
				value: 'HIGH',
			},
			{
				name: 'Medium',
				value: 'MEDIUM',
			},
			{
				name: 'Low',
				value: 'LOW',
			},
		],
		default: 'MEDIUM',
		description: 'The priority of the task',
	},
	{
		displayName: 'Time Estimate',
		name: 'timeEstimate',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['task'],
				operation: ['create'],
			},
		},
		default: '',
		description: 'The time estimate for the task',
	},
	personLocator({
		name: 'assignedToId',
		displayName: 'Assignee',
		resource: ['task'],
		operation: ['create'],
		required: false,
	}),
	{
		displayName: 'Deadline',
		name: 'deadline',
		type: 'dateTime',
		displayOptions: {
			show: {
				resource: ['task'],
				operation: ['create'],
			},
		},
		default: '',
		description: 'The deadline for the task',
	},
	{
		displayName: 'Recurrence Interval',
		name: 'recurrenceInterval',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['task'],
				operation: ['create'],
			},
		},
		default: '',
		description: 'ISO-8601 duration for how often the task repeats, e.g. P7D, P1M or P1Y. Requires a deadline. The next task is created when that deadline passes.',
	},
	{
		displayName: 'Linear Team ID',
		name: 'linearTeamId',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['task'],
				operation: ['create'],
			},
		},
		default: '',
		description: 'Linear team to publish the task to. Leave empty to use the organization\'s default Linear team. Enter "none" to create the task with no Linear team. If the Linear publish attempt fails after the task is created, the task is still returned and the GraphQL error explains why.',
	},
	{
		displayName: 'Linear Project ID',
		name: 'linearProjectId',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['task'],
				operation: ['create'],
			},
		},
		default: '',
		description: 'Linear project of the Linear team to create the issue in. Leave empty to use the organization\'s default Linear project when the team is the default team. Enter "none" to create the issue with no project.',
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const organizationId = this.getNodeParameter('organizationId', itemIndex, '', { extractValue: true }) as string;
	const internalControlId = this.getNodeParameter('internalControlId', itemIndex, '', { extractValue: true }) as string;
	const name = this.getNodeParameter('name', itemIndex) as string;
	const content = this.getNodeParameter('content', itemIndex, '') as string;
	const contentFormat = this.getNodeParameter('contentFormat', itemIndex, 'PROSEMIRROR_JSON') as RichTextFormat;
	const state = this.getNodeParameter('state', itemIndex, '') as string;
	const priority = this.getNodeParameter('priority', itemIndex, '') as string;
	const timeEstimate = this.getNodeParameter('timeEstimate', itemIndex, '') as string;
	const assignedToId = this.getNodeParameter('assignedToId', itemIndex, '', { extractValue: true }) as string;
	const deadline = this.getNodeParameter('deadline', itemIndex, '') as string;
	const recurrenceInterval = this.getNodeParameter('recurrenceInterval', itemIndex, '') as string;
	const linearTeamId = this.getNodeParameter('linearTeamId', itemIndex, '') as string;
	const linearProjectId = this.getNodeParameter('linearProjectId', itemIndex, '') as string;

	const query = `
		mutation CreateTask($input: CreateTaskInput!) {
			createTask(input: $input) {
				taskEdge {
					node {
						id
						name
						content
						state
						priority
						timeEstimate
						deadline
						recurrenceInterval
						createdAt
						updatedAt
					}
				}
			}
		}
	`;

	const variables = {
		input: {
			organizationId,
			name,
			...(internalControlId && { internalControlId }),
			...(content && { content, ...richTextFormatInput('contentFormat', contentFormat) }),
			...(state && { state }),
			...(priority && { priority }),
			...(timeEstimate && { timeEstimate }),
			...(assignedToId && { assignedToId }),
			...(deadline && { deadline }),
			...(recurrenceInterval && { recurrenceInterval }),
			...(linearTeamId === 'none'
				? { linearTeamId: null }
				: linearTeamId
					? { linearTeamId }
					: {}),
			...(linearProjectId === 'none'
				? { linearProjectId: null }
				: linearProjectId
					? { linearProjectId }
					: {}),
		},
	};

	const responseData = await proboApiRequest.call(this, query, variables, {
		keepPartialResult: true,
	});

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
