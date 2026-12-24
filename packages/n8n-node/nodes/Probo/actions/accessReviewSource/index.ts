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
import * as configureOp from './configure.operation';
import * as createOp from './create.operation';
import * as deleteOp from './delete.operation';
import * as getAllOp from './getAll.operation';
import * as setupAwsOp from './setupAws.operation';
import * as setupAzureOp from './setupAzure.operation';
import * as setupGcpOp from './setupGcp.operation';
import * as syncOp from './sync.operation';
import * as updateOp from './update.operation';

export const description: INodeProperties[] = [
	{
		displayName: 'Operation',
		name: 'operation',
		type: 'options',
		noDataExpression: true,
		displayOptions: {
			show: {
				resource: ['accessReviewSource'],
			},
		},
		options: [
			{
				name: 'Configure',
				value: 'configure',
				description: 'Select the provider organization for an access review source',
				action: 'Configure an access review source',
			},
			{
				name: 'Create',
				value: 'create',
				description:
					'Connect the provider first, then create an access source from that connector. A CSV source is the path with no provider.',
				action: 'Create an access source',
			},
			{
				name: 'Delete',
				value: 'delete',
				description: 'Delete an access review source',
				action: 'Delete an access review source',
			},
			{
				name: 'Get Many',
				value: 'getAll',
				description: 'Get many access review sources',
				action: 'Get many access review sources',
			},
			{
				name: 'Setup AWS',
				value: 'setupAws',
				description: 'Get AWS access source setup values',
				action: 'Get AWS access source setup',
			},
			{
				name: 'Setup Azure',
				value: 'setupAzure',
				description: 'Get Azure access source setup values',
				action: 'Get azure access source setup',
			},
			{
				name: 'Setup GCP',
				value: 'setupGcp',
				description: 'Get GCP access source setup values',
				action: 'Get GCP access source setup',
			},
			{
				name: 'Sync',
				value: 'sync',
				description: 'Enqueue an inventory sync for an access review source',
				action: 'Sync access inventory',
			},
			{
				name: 'Update',
				value: 'update',
				description: 'Update an access review source',
				action: 'Update an access review source',
			},
		],
		default: 'getAll',
	},
	...configureOp.description,
	...createOp.description,
	...deleteOp.description,
	...getAllOp.description,
	...setupAwsOp.description,
	...setupAzureOp.description,
	...setupGcpOp.description,
	...syncOp.description,
	...updateOp.description,
];

export {
	configureOp as configure,
	createOp as create,
	deleteOp as delete,
	getAllOp as getAll,
	setupAwsOp as setupAws,
	setupAzureOp as setupAzure,
	setupGcpOp as setupGcp,
	syncOp as sync,
	updateOp as update,
};
