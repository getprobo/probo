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
import * as getOp from './get.operation';
import * as getAllOp from './getAll.operation';
import * as getChangeEventOp from './getChangeEvent.operation';
import * as listChangeEventsOp from './listChangeEvents.operation';
import * as listGrantChangeEventsOp from './listGrantChangeEvents.operation';
import * as listPrincipalsOp from './listPrincipals.operation';
import * as listResourcesOp from './listResources.operation';
import * as getSettingsOp from './getSettings.operation';
import * as updateSettingsOp from './updateSettings.operation';
import * as listProviderSyncConfigsOp from './listProviderSyncConfigs.operation';
import * as updateProviderSyncConfigOp from './updateProviderSyncConfig.operation';

export const description: INodeProperties[] = [
	{
		displayName: 'Operation',
		name: 'operation',
		type: 'options',
		noDataExpression: true,
		displayOptions: {
			show: {
				resource: ['accessInventory'],
			},
		},
		options: [
			{
				name: 'Get',
				value: 'get',
				description: 'Get an access inventory grant',
				action: 'Get an access inventory grant',
			},
			{
				name: 'Get Many',
				value: 'getAll',
				description: 'Get many access inventory grants',
				action: 'Get many access inventory grants',
			},
			{
				name: 'Get Change Event',
				value: 'getChangeEvent',
				description: 'Get one access inventory change event',
				action: 'Get an access inventory change event',
			},
			{
				name: 'Get Settings',
				value: 'getSettings',
				description: 'Get live inventory hide-after settings',
				action: 'Get live inventory settings',
			},
			{
				name: 'List Change Events',
				value: 'listChangeEvents',
				description: 'List the always-on access inventory diff feed',
				action: 'List access inventory change events',
			},
			{
				name: 'List Grant Change Events',
				value: 'listGrantChangeEvents',
				description: 'List the changelog for one access inventory grant',
				action: 'List grant change events',
			},
			{
				name: 'List Principals',
				value: 'listPrincipals',
				description: 'List access inventory principals',
				action: 'List access inventory principals',
			},
			{
				name: 'List Provider Sync Configs',
				value: 'listProviderSyncConfigs',
				description: 'List provider sync cadence overrides',
				action: 'List provider sync configs',
			},
			{
				name: 'List Resources',
				value: 'listResources',
				description: 'List access inventory resources',
				action: 'List access inventory resources',
			},
			{
				name: 'Update Provider Sync Config',
				value: 'updateProviderSyncConfig',
				description: 'Set a provider sync cadence override',
				action: 'Update provider sync config',
			},
			{
				name: 'Update Settings',
				value: 'updateSettings',
				description: 'Set live inventory hide-after-X',
				action: 'Update live inventory settings',
			},
		],
		default: 'getAll',
	},
	...getOp.description,
	...getAllOp.description,
	...getChangeEventOp.description,
	...listChangeEventsOp.description,
	...listGrantChangeEventsOp.description,
	...listPrincipalsOp.description,
	...listResourcesOp.description,
	...getSettingsOp.description,
	...updateSettingsOp.description,
	...listProviderSyncConfigsOp.description,
	...updateProviderSyncConfigOp.description,
];

export {
	getOp as get,
	getAllOp as getAll,
	getChangeEventOp as getChangeEvent,
	listChangeEventsOp as listChangeEvents,
	listGrantChangeEventsOp as listGrantChangeEvents,
	listPrincipalsOp as listPrincipals,
	listResourcesOp as listResources,
	getSettingsOp as getSettings,
	updateSettingsOp as updateSettings,
	listProviderSyncConfigsOp as listProviderSyncConfigs,
	updateProviderSyncConfigOp as updateProviderSyncConfig,
};
