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
import * as createCalendarFeedOp from './createCalendarFeed.operation';
import * as updateOp from './update.operation';
import * as deleteOp from './delete.operation';
import * as getOp from './get.operation';
import * as getAllOp from './getAll.operation';
import * as planNextAuditOp from './planNextAudit.operation';
import * as exportCalendarOp from './exportCalendar.operation';

export const description: INodeProperties[] = [
	{
		displayName: 'Operation',
		name: 'operation',
		type: 'options',
		noDataExpression: true,
		displayOptions: {
			show: {
				resource: ['auditProgram'],
			},
		},
		options: [
			{
				name: 'Create',
				value: 'create',
				description: 'Create a new audit program',
				action: 'Create an audit program',
			},
			{
				name: 'Create Calendar Feed',
				value: 'createCalendarFeed',
				description: 'Create private subscription URLs for an audit program calendar',
				action: 'Create an audit program calendar feed',
			},
			{
				name: 'Delete',
				value: 'delete',
				description: 'Delete an audit program',
				action: 'Delete an audit program',
			},
			{
				name: 'Export Calendar',
				value: 'exportCalendar',
				description: 'Export an audit program schedule as an iCalendar (.ics) file',
				action: 'Export an audit program calendar',
			},
			{
				name: 'Get',
				value: 'get',
				description: 'Get an audit program',
				action: 'Get an audit program',
			},
			{
				name: 'Get Many',
				value: 'getAll',
				description: 'Get many audit programs',
				action: 'Get many audit programs',
			},
			{
				name: 'Plan Next Audit',
				value: 'planNextAudit',
				description: 'Create the next audit of the program cycle',
				action: 'Plan the next audit of an audit program',
			},
			{
				name: 'Update',
				value: 'update',
				description: 'Update an existing audit program',
				action: 'Update an audit program',
			},
		],
		default: 'create',
	},
	...createOp.description,
	...createCalendarFeedOp.description,
	...updateOp.description,
	...deleteOp.description,
	...getOp.description,
	...getAllOp.description,
	...planNextAuditOp.description,
	...exportCalendarOp.description,
];

export {
	createOp as create,
	createCalendarFeedOp as createCalendarFeed,
	updateOp as update,
	deleteOp as delete,
	getOp as get,
	getAllOp as getAll,
	planNextAuditOp as planNextAudit,
	exportCalendarOp as exportCalendar,
};
