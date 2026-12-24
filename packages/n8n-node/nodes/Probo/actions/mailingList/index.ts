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
import * as createSubscriberOp from './createSubscriber.operation';
import * as createUpdateOp from './createUpdate.operation';
import * as deleteSubscriberOp from './deleteSubscriber.operation';
import * as deleteUpdateOp from './deleteUpdate.operation';
import * as getOp from './get.operation';
import * as sendUpdateOp from './sendUpdate.operation';
import * as updateOp from './update.operation';
import * as updateUpdateOp from './updateUpdate.operation';

export const description: INodeProperties[] = [
	{
		displayName: 'Operation',
		name: 'operation',
		type: 'options',
		noDataExpression: true,
		displayOptions: {
			show: {
				resource: ['mailingList'],
			},
		},
		options: [
			{
				name: 'Create Subscriber',
				value: 'createSubscriber',
				description: 'Add a subscriber to a mailing list',
				action: 'Create a mailing list subscriber',
			},
			{
				name: 'Create Update',
				value: 'createUpdate',
				description: 'Create a draft mailing list update',
				action: 'Create a mailing list update',
			},
			{
				name: 'Delete Subscriber',
				value: 'deleteSubscriber',
				description: 'Delete a mailing list subscriber',
				action: 'Delete a mailing list subscriber',
			},
			{
				name: 'Delete Update',
				value: 'deleteUpdate',
				description: 'Delete a mailing list update',
				action: 'Delete a mailing list update',
			},
			{
				name: 'Get',
				value: 'get',
				description: 'Get the mailing list for a compliance portal',
				action: 'Get a mailing list',
			},
			{
				name: 'Send Update',
				value: 'sendUpdate',
				description: 'Queue a draft mailing list update for sending',
				action: 'Send a mailing list update',
			},
			{
				name: 'Update',
				value: 'update',
				description: 'Update mailing list settings',
				action: 'Update a mailing list',
			},
			{
				name: 'Update Update',
				value: 'updateUpdate',
				description: 'Update a draft mailing list update',
				action: 'Update a mailing list update',
			},
		],
		default: 'get',
	},
	...createSubscriberOp.description,
	...createUpdateOp.description,
	...deleteSubscriberOp.description,
	...deleteUpdateOp.description,
	...getOp.description,
	...sendUpdateOp.description,
	...updateOp.description,
	...updateUpdateOp.description,
];

export {
	createSubscriberOp as createSubscriber,
	createUpdateOp as createUpdate,
	deleteSubscriberOp as deleteSubscriber,
	deleteUpdateOp as deleteUpdate,
	getOp as get,
	sendUpdateOp as sendUpdate,
	updateOp as update,
	updateUpdateOp as updateUpdate,
};
