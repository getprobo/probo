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
import { proboApiRequest } from '../../GenericFunctions';
import { richTextFormatField, richTextFormatInput, type RichTextFormat } from '../../richTextFormat';
import { internalControlLocator, personLocator, taskLocator, organizationLocator } from '../../locators';

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['task'],
		operation: ['update'],
		required: false,
		description: 'Organization to search in. Leave this empty when entering an ID.',
	}),
	taskLocator({
		resource: ['task'],
		operation: ['update'],
	}),
	{
		displayName: 'Name',
		name: 'name',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['task'],
				operation: ['update'],
			},
		},
		default: '',
		description: 'The name of the task',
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
				operation: ['update'],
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
		operation: ['update'],
	}),
	{
		displayName: 'State',
		name: 'state',
		type: 'options',
		displayOptions: {
			show: {
				resource: ['task'],
				operation: ['update'],
			},
		},
		options: [
			{
				name: '(Unchanged)',
				value: '',
			},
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
		default: '',
		description: 'The state of the task',
	},
	{
		displayName: 'Priority',
		name: 'priority',
		type: 'options',
		displayOptions: {
			show: {
				resource: ['task'],
				operation: ['update'],
			},
		},
		options: [
			{
				name: '(Unchanged)',
				value: '',
			},
			{
				name: 'High',
				value: 'HIGH',
			},
			{
				name: 'Low',
				value: 'LOW',
			},
			{
				name: 'Medium',
				value: 'MEDIUM',
			},
			{
				name: 'Urgent',
				value: 'URGENT',
			},
		],
		default: '',
		description: 'The priority of the task',
	},
	{
		displayName: 'Rank',
		name: 'rank',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['task'],
				operation: ['update'],
			},
		},
		default: '',
		description: 'The rank of the task for ordering',
	},
	{
		displayName: 'Time Estimate',
		name: 'timeEstimate',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['task'],
				operation: ['update'],
			},
		},
		default: '',
		description: 'The time estimate for the task',
	},
	{
		displayName: 'Deadline',
		name: 'deadline',
		type: 'dateTime',
		displayOptions: {
			show: {
				resource: ['task'],
				operation: ['update'],
			},
		},
		default: '',
		description: 'The deadline for the task',
	},
	personLocator({
		name: 'assignedToId',
		displayName: 'Assignee',
		resource: ['task'],
		operation: ['update'],
		required: false,
	}),
	internalControlLocator({
		resource: ['task'],
		operation: ['update'],
		required: false,
		description: 'The ID of the internal control this task belongs to',
	}),
	{
		displayName: 'Recurrence Interval',
		name: 'recurrenceInterval',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['task'],
				operation: ['update'],
			},
		},
		default: '',
		description: 'ISO-8601 duration for how often the task repeats, e.g. P7D, P1M or P1Y. Requires a deadline. The next task is created when that deadline passes. Leave empty and enable Clear Recurrence to remove it.',
	},
	{
		displayName: 'Clear Recurrence',
		name: 'clearRecurrenceInterval',
		type: 'boolean',
		displayOptions: {
			show: {
				resource: ['task'],
				operation: ['update'],
			},
		},
		default: false,
		description: 'Whether to remove the recurrence interval from the task',
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const taskId = this.getNodeParameter('taskId', itemIndex, '', { extractValue: true }) as string;
	const name = this.getNodeParameter('name', itemIndex, '') as string;
	const content = this.getNodeParameter('content', itemIndex, '') as string;
	const contentFormat = this.getNodeParameter('contentFormat', itemIndex, 'PROSEMIRROR_JSON') as RichTextFormat;
	const state = this.getNodeParameter('state', itemIndex, '') as string;
	const priority = this.getNodeParameter('priority', itemIndex, '') as string;
	const rank = this.getNodeParameter('rank', itemIndex, '') as string;
	const timeEstimate = this.getNodeParameter('timeEstimate', itemIndex, '') as string;
	const deadline = this.getNodeParameter('deadline', itemIndex, '') as string;
	const assignedToId = this.getNodeParameter('assignedToId', itemIndex, '', { extractValue: true }) as string;
	const internalControlId = this.getNodeParameter('internalControlId', itemIndex, '', { extractValue: true }) as string;
	const recurrenceInterval = this.getNodeParameter('recurrenceInterval', itemIndex, '') as string;
	const clearRecurrenceInterval = this.getNodeParameter('clearRecurrenceInterval', itemIndex, false) as boolean;

	const query = `
		mutation UpdateTask($input: UpdateTaskInput!) {
			updateTask(input: $input) {
				task {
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
	`;

	const input: Record<string, string | null> = { taskId };
	if (name) input.name = name;
	if (content) {
		input.content = content;
		Object.assign(input, richTextFormatInput('contentFormat', contentFormat));
	}
	if (state) input.state = state;
	if (priority) input.priority = priority;
	if (rank) input.rank = rank;
	if (timeEstimate) input.timeEstimate = timeEstimate;
	if (deadline) input.deadline = deadline;
	if (assignedToId) input.assignedToId = assignedToId;
	if (internalControlId) input.internalControlId = internalControlId;
	if (clearRecurrenceInterval) {
		input.recurrenceInterval = null;
	} else if (recurrenceInterval) {
		input.recurrenceInterval = recurrenceInterval;
	}

	const responseData = await proboApiRequest.call(this, query, { input });

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
