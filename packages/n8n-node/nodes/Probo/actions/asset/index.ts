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

import type { INodeProperties } from 'n8n-workflow';
import * as createOp from './create.operation';
import * as updateOp from './update.operation';
import * as acknowledgeOp from './acknowledge.operation';
import * as acknowledgeAllOp from './acknowledgeAll.operation';
import * as deleteOp from './delete.operation';
import * as deactivateRegionOp from './deactivateRegion.operation';
import * as restoreRegionOp from './restoreRegion.operation';
import * as removeOp from './remove.operation';
import * as getOp from './get.operation';
import * as getAllOp from './getAll.operation';
import * as publishOp from './publish.operation';
import * as refreshInventoryOp from './refreshInventory.operation';

export const description: INodeProperties[] = [
	{
		displayName: 'Operation',
		name: 'operation',
		type: 'options',
		noDataExpression: true,
		displayOptions: {
			show: {
				resource: ['asset'],
			},
		},
		options: [
			{
				name: 'Acknowledge',
				value: 'acknowledge',
				description: 'Record that a person has seen a discovered asset',
				action: 'Acknowledge an asset',
			},
			{
				name: 'Acknowledge All',
				value: 'acknowledgeAll',
				description: 'Acknowledge every active discovered asset that still has no mark',
				action: 'Acknowledge discovered assets',
			},
			{
				name: 'Create',
				value: 'create',
				description: 'Create a new asset',
				action: 'Create an asset',
			},
			{
				name: 'Deactivate Region',
				value: 'deactivateRegion',
				description: 'Deactivate every discovered asset in one region of one account',
				action: 'Deactivate a region',
			},
			{
				name: 'Delete',
				value: 'delete',
				description: 'Deactivate an asset. The row stays and can be restored.',
				action: 'Deactivate an asset',
			},
			{
				name: 'Get',
				value: 'get',
				description: 'Get an asset',
				action: 'Get an asset',
			},
			{
				name: 'Get Many',
				value: 'getAll',
				description: 'Get many assets',
				action: 'Get many assets',
			},
			{
				name: 'Publish',
				value: 'publish',
				description: 'Publish the asset list as a document',
				action: 'Publish the asset list',
			},
			{
				name: 'Refresh Inventory',
				value: 'refreshInventory',
				description: 'Trigger an asset inventory refresh for an organization',
				action: 'Refresh asset inventory',
			},
			{
				name: 'Remove',
				value: 'remove',
				description: 'Permanently remove a manually created asset',
				action: 'Remove an asset',
			},
			{
				name: 'Restore Region',
				value: 'restoreRegion',
				description: 'Restore every discovered asset in one region of one account',
				action: 'Restore a region',
			},
			{
				name: 'Update',
				value: 'update',
				description: 'Update an existing asset',
				action: 'Update an asset',
			},
		],
		default: 'create',
	},
	...createOp.description,
	...acknowledgeOp.description,
	...acknowledgeAllOp.description,
	...updateOp.description,
	...deleteOp.description,
	...deactivateRegionOp.description,
	...restoreRegionOp.description,
	...removeOp.description,
	...getOp.description,
	...getAllOp.description,
	...publishOp.description,
	...refreshInventoryOp.description,
];

export {
	createOp as create,
	acknowledgeOp as acknowledge,
	acknowledgeAllOp as acknowledgeAll,
	updateOp as update,
	deleteOp as delete,
	deactivateRegionOp as deactivateRegion,
	restoreRegionOp as restoreRegion,
	removeOp as remove,
	getOp as get,
	getAllOp as getAll,
	publishOp as publish,
	refreshInventoryOp as refreshInventory,
};
