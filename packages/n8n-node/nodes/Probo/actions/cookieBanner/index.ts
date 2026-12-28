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
import * as getOp from './get.operation';
import * as getAllOp from './getAll.operation';
import * as updateOp from './update.operation';
import * as deleteOp from './delete.operation';
import * as activateOp from './activate.operation';
import * as deactivateOp from './deactivate.operation';
import * as publishOp from './publish.operation';
import * as regeneratePolicyOp from './regeneratePolicy.operation';
import * as translateOp from './translate.operation';
import * as getGVLCatalogOp from './getGVLCatalog.operation';
import * as listGVLCatalogOp from './listGVLCatalog.operation';
import * as listGVLVendorsOp from './listGVLVendors.operation';
import * as addGVLVendorOp from './addGVLVendor.operation';
import * as removeGVLVendorOp from './removeGVLVendor.operation';
import * as getScanOp from './getScan.operation';
import * as getScansOp from './getScans.operation';
import * as getScanResourcesOp from './getScanResources.operation';
import * as getScanTrackersOp from './getScanTrackers.operation';
import * as requestScanOp from './requestScan.operation';
import * as createTrackerResourceOp from './createTrackerResource.operation';
import * as updateTrackerResourceOp from './updateTrackerResource.operation';
import * as deleteTrackerResourceOp from './deleteTrackerResource.operation';
import * as moveTrackerResourceOp from './moveTrackerResource.operation';

export const description: INodeProperties[] = [
	{
		displayName: 'Operation',
		name: 'operation',
		type: 'options',
		noDataExpression: true,
		displayOptions: {
			show: {
				resource: ['cookieBanner'],
			},
		},
		options: [
			{
				name: 'Activate',
				value: 'activate',
				description: 'Activate a cookie banner',
				action: 'Activate a cookie banner',
			},
			{
				name: 'Add GVL Vendor',
				value: 'addGVLVendor',
				description: 'Add an IAB GVL vendor to a cookie banner',
				action: 'Add a GVL vendor',
			},
			{
				name: 'Create',
				value: 'create',
				description: 'Create a new cookie banner',
				action: 'Create a cookie banner',
			},
			{
				name: 'Create Tracker Resource',
				value: 'createTrackerResource',
				description: 'Create a new tracker resource',
				action: 'Create a tracker resource',
			},
			{
				name: 'Deactivate',
				value: 'deactivate',
				description: 'Deactivate a cookie banner',
				action: 'Deactivate a cookie banner',
			},
			{
				name: 'Delete',
				value: 'delete',
				description: 'Delete a cookie banner',
				action: 'Delete a cookie banner',
			},
			{
				name: 'Delete Tracker Resource',
				value: 'deleteTrackerResource',
				description: 'Delete a tracker resource',
				action: 'Delete a tracker resource',
			},
			{
				name: 'Get',
				value: 'get',
				description: 'Get a cookie banner',
				action: 'Get a cookie banner',
			},
			{
				name: 'Get GVL Catalog',
				value: 'getGVLCatalog',
				description: 'Get the current IAB GVL catalog versions',
				action: 'Get GVL catalog versions',
			},
			{
				name: 'Get Many',
				value: 'getAll',
				description: 'Get many cookie banners',
				action: 'Get many cookie banners',
			},
			{
				name: 'Get Scan',
				value: 'getScan',
				description: 'Get a cookie banner scan',
				action: 'Get a cookie banner scan',
			},
			{
				name: 'Get Scan Resources',
				value: 'getScanResources',
				description: 'Get resources stamped on a cookie banner scan',
				action: 'Get cookie banner scan resources',
			},
			{
				name: 'Get Scan Trackers',
				value: 'getScanTrackers',
				description: 'Get detections stamped on a cookie banner scan',
				action: 'Get cookie banner scan trackers',
			},
			{
				name: 'Get Scans',
				value: 'getScans',
				description: 'Get scans for a cookie banner',
				action: 'Get cookie banner scans',
			},
			{
				name: 'List GVL Catalog',
				value: 'listGVLCatalog',
				description: 'List IAB GVL vendors from the global catalog',
				action: 'List GVL catalog vendors',
			},
			{
				name: 'List GVL Vendors',
				value: 'listGVLVendors',
				description: 'List IAB GVL vendors selected on a cookie banner',
				action: 'List cookie banner GVL vendors',
			},
			{
				name: 'Move Tracker Resource',
				value: 'moveTrackerResource',
				description: 'Move a tracker resource to a different category',
				action: 'Move a tracker resource',
			},
			{
				name: 'Publish',
				value: 'publish',
				description: 'Publish a new cookie banner version',
				action: 'Publish a cookie banner version',
			},
			{
				name: 'Regenerate Policy',
				value: 'regeneratePolicy',
				description: 'Re-arm tracker policy generation for a published cookie banner',
				action: 'Regenerate a cookie banner tracker policy',
			},
			{
				name: 'Remove GVL Vendor',
				value: 'removeGVLVendor',
				description: 'Remove an IAB GVL vendor from a cookie banner',
				action: 'Remove a GVL vendor',
			},
			{
				name: 'Request Scan',
				value: 'requestScan',
				description: 'Queue a scan for a cookie banner',
				action: 'Request a cookie banner scan',
			},
			{
				name: 'Translate',
				value: 'translate',
				description: 'Upsert a cookie banner translation',
				action: 'Translate a cookie banner',
			},
			{
				name: 'Update',
				value: 'update',
				description: 'Update an existing cookie banner',
				action: 'Update a cookie banner',
			},
			{
				name: 'Update Tracker Resource',
				value: 'updateTrackerResource',
				description: 'Update an existing tracker resource',
				action: 'Update a tracker resource',
			},
		],
		default: 'create',
	},
	...createOp.description,
	...getOp.description,
	...getAllOp.description,
	...updateOp.description,
	...deleteOp.description,
	...activateOp.description,
	...deactivateOp.description,
	...publishOp.description,
	...regeneratePolicyOp.description,
	...translateOp.description,
	...getGVLCatalogOp.description,
	...listGVLCatalogOp.description,
	...listGVLVendorsOp.description,
	...addGVLVendorOp.description,
	...removeGVLVendorOp.description,
	...getScanOp.description,
	...getScansOp.description,
	...getScanResourcesOp.description,
	...getScanTrackersOp.description,
	...requestScanOp.description,
	...createTrackerResourceOp.description,
	...updateTrackerResourceOp.description,
	...deleteTrackerResourceOp.description,
	...moveTrackerResourceOp.description,
];

export {
	createOp as create,
	getOp as get,
	getAllOp as getAll,
	updateOp as update,
	deleteOp as delete,
	activateOp as activate,
	deactivateOp as deactivate,
	publishOp as publish,
	regeneratePolicyOp as regeneratePolicy,
	translateOp as translate,
	getGVLCatalogOp as getGVLCatalog,
	listGVLCatalogOp as listGVLCatalog,
	listGVLVendorsOp as listGVLVendors,
	addGVLVendorOp as addGVLVendor,
	removeGVLVendorOp as removeGVLVendor,
	getScanOp as getScan,
	getScansOp as getScans,
	getScanResourcesOp as getScanResources,
	getScanTrackersOp as getScanTrackers,
	requestScanOp as requestScan,
	createTrackerResourceOp as createTrackerResource,
	updateTrackerResourceOp as updateTrackerResource,
	deleteTrackerResourceOp as deleteTrackerResource,
	moveTrackerResourceOp as moveTrackerResource,
};
