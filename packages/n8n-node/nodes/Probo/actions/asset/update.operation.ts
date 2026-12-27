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
import { assetLocator, organizationLocator, personLocator } from '../../locators';

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['asset'],
		operation: ['update'],
		required: false,
		description: 'Organization to search in. Leave this empty when entering an ID.',
	}),
	assetLocator({
		name: 'id',
		resource: ['asset'],
		operation: ['update'],
		description: 'The asset to update. Search the list, or enter an ID.',
	}),
	{
		displayName: 'Name',
		name: 'name',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['asset'],
				operation: ['update'],
			},
		},
		default: '',
		description: 'The name of the asset',
	},
	{
		displayName: 'Amount',
		name: 'amount',
		type: 'number',
		displayOptions: {
			show: {
				resource: ['asset'],
				operation: ['update'],
			},
		},
		default: 0,
		description: 'The amount of the asset',
	},
	{
		displayName: 'Clear Owner',
		name: 'clearOwner',
		type: 'boolean',
		displayOptions: {
			show: {
				resource: ['asset'],
				operation: ['update'],
			},
		},
		default: false,
		description: 'Whether to clear the asset owner instead of assigning one',
	},
	personLocator({
		displayName: 'Owner',
		required: false,
		displayOptions: {
			show: {
				resource: ['asset'],
				operation: ['update'],
				clearOwner: [false],
			},
		},
	}),
	{
		displayName: 'Asset Type',
		name: 'assetType',
		type: 'options',
		displayOptions: {
			show: {
				resource: ['asset'],
				operation: ['update'],
			},
		},
		options: [
			{
				name: 'Physical',
				value: 'PHYSICAL',
			},
			{
				name: 'Virtual',
				value: 'VIRTUAL',
			},
		],
		default: 'PHYSICAL',
		description: 'The type of the asset',
	},
	{
		displayName: 'Data Types Stored',
		name: 'dataTypesStored',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['asset'],
				operation: ['update'],
			},
		},
		default: '',
		description: 'The types of data stored in the asset',
	},
	{
		displayName: 'Status',
		name: 'status',
		type: 'options',
		displayOptions: {
			show: {
				resource: ['asset'],
				operation: ['update'],
			},
		},
		options: [
			{
				name: '(Unchanged)',
				value: '',
			},
			{
				name: 'Active',
				value: 'ACTIVE',
			},
			{
				name: 'Deactivated',
				value: 'DEACTIVATED',
			},
		],
		default: '',
		description: 'ACTIVE puts the asset back in search. DEACTIVATED removes it. Unchanged keeps the current status.',
	},
	{
		displayName: 'ThirdParty IDs',
		name: 'thirdPartyIds',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['asset'],
				operation: ['update'],
			},
		},
		default: '',
		description: 'Comma-separated list of thirdParty IDs',
	},
	{
		displayName: 'Options',
		name: 'options',
		type: 'collection',
		placeholder: 'Add Option',
		default: {},
		displayOptions: {
			show: {
				resource: ['asset'],
				operation: ['update'],
			},
		},
		options: [
			{
				displayName: 'Include Owner',
				name: 'includeOwner',
				type: 'boolean',
				default: false,
				description: 'Whether to include owner details in the response',
			},
			{
				displayName: 'Include ThirdParties',
				name: 'includeThirdParties',
				type: 'boolean',
				default: false,
				description: 'Whether to include thirdParties in the response',
			},
		],
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const id = this.getNodeParameter('id', itemIndex, '', { extractValue: true }) as string;
	const name = this.getNodeParameter('name', itemIndex, '') as string;
	const amount = this.getNodeParameter('amount', itemIndex, 0) as number;
	const clearOwner = this.getNodeParameter('clearOwner', itemIndex, false) as boolean;
	const assetType = this.getNodeParameter('assetType', itemIndex, '') as string;
	const dataTypesStored = this.getNodeParameter('dataTypesStored', itemIndex, '') as string;
	const status = this.getNodeParameter('status', itemIndex, '') as string;
	const thirdPartyIdsStr = this.getNodeParameter('thirdPartyIds', itemIndex, '') as string;
	const options = this.getNodeParameter('options', itemIndex, {}) as {
		includeOwner?: boolean;
		includeThirdParties?: boolean;
	};

	const ownerFragment = options.includeOwner
		? `owner {
			id
			fullName
			emailAddress
		}`
		: '';

	const thirdPartiesFragment = options.includeThirdParties
		? `thirdParties(first: 100) {
			edges {
				node {
					id
					name
				}
			}
		}`
		: '';

	const query = `
		mutation UpdateAsset($input: UpdateAssetInput!) {
			updateAsset(input: $input) {
				asset {
					id
					name
					displayName
					amount
					assetType
					dataTypesStored
					status
					${ownerFragment}
					${thirdPartiesFragment}
					createdAt
					updatedAt
				}
			}
		}
	`;

	const input: Record<string, string | number | string[] | null> = { id };
	if (name) input.name = name;
	if (amount) input.amount = amount;
	if (clearOwner) {
		input.ownerId = null;
	} else {
		const ownerId = this.getNodeParameter('ownerId', itemIndex, '', { extractValue: true }) as string;
		if (ownerId) input.ownerId = ownerId;
	}
	if (assetType) input.assetType = assetType;
	if (dataTypesStored) input.dataTypesStored = dataTypesStored;
	if (status) input.status = status;
	if (thirdPartyIdsStr) {
		const thirdPartyIds = thirdPartyIdsStr.split(',').map((vid) => vid.trim()).filter(Boolean);
		if (thirdPartyIds.length > 0) input.thirdPartyIds = thirdPartyIds;
	}

	const responseData = await proboApiRequest.call(this, query, { input });

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
