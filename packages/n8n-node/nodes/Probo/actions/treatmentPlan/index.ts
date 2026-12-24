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

import type { INodeProperties } from 'n8n-workflow';
import * as createOp from './create.operation';
import * as deleteOp from './delete.operation';
import * as getOp from './get.operation';
import * as getAllOp from './getAll.operation';
import * as linkFindingOp from './linkFinding.operation';
import * as linkTaskOp from './linkTask.operation';
import * as publishOp from './publish.operation';
import * as unlinkFindingOp from './unlinkFinding.operation';
import * as unlinkTaskOp from './unlinkTask.operation';
import * as updateOp from './update.operation';
import * as updateTaskMappingOp from './updateTaskMapping.operation';

export const description: INodeProperties[] = [
	{
		displayName: 'Operation',
		name: 'operation',
		type: 'options',
		noDataExpression: true,
		displayOptions: {
			show: {
				resource: ['treatmentPlan'],
			},
		},
		options: [
			{
				name: 'Create',
				value: 'create',
				description: 'Create a treatment plan',
				action: 'Create a treatment plan',
			},
			{
				name: 'Delete',
				value: 'delete',
				description: 'Delete a treatment plan',
				action: 'Delete a treatment plan',
			},
			{
				name: 'Get',
				value: 'get',
				description: 'Get a treatment plan',
				action: 'Get a treatment plan',
			},
			{
				name: 'Get Many',
				value: 'getAll',
				description: 'Get many treatment plans',
				action: 'Get many treatment plans',
			},
			{
				name: 'Link Finding',
				value: 'linkFinding',
				description: 'Link a finding to a treatment plan',
				action: 'Link a finding to a treatment plan',
			},
			{
				name: 'Link Task',
				value: 'linkTask',
				description: 'Link a task to a treatment plan',
				action: 'Link a task to a treatment plan',
			},
			{
				name: 'Publish',
				value: 'publish',
				description: 'Publish a treatment plan as a document',
				action: 'Publish a treatment plan',
			},
			{
				name: 'Unlink Finding',
				value: 'unlinkFinding',
				description: 'Unlink a finding from a treatment plan',
				action: 'Unlink a finding from a treatment plan',
			},
			{
				name: 'Unlink Task',
				value: 'unlinkTask',
				description: 'Unlink a task from a treatment plan',
				action: 'Unlink a task from a treatment plan',
			},
			{
				name: 'Update',
				value: 'update',
				description: 'Update a treatment plan',
				action: 'Update a treatment plan',
			},
			{
				name: 'Update Task Mapping',
				value: 'updateTaskMapping',
				description: 'Update the type of a task linked to a treatment plan',
				action: 'Update a treatment plan task mapping',
			},
		],
		default: 'create',
	},
	...createOp.description,
	...deleteOp.description,
	...getOp.description,
	...getAllOp.description,
	...linkFindingOp.description,
	...linkTaskOp.description,
	...publishOp.description,
	...unlinkFindingOp.description,
	...unlinkTaskOp.description,
	...updateOp.description,
	...updateTaskMappingOp.description,
];

export {
	createOp as create,
	deleteOp as delete,
	getOp as get,
	getAllOp as getAll,
	linkFindingOp as linkFinding,
	linkTaskOp as linkTask,
	publishOp as publish,
	unlinkFindingOp as unlinkFinding,
	unlinkTaskOp as unlinkTask,
	updateOp as update,
	updateTaskMappingOp as updateTaskMapping,
};
