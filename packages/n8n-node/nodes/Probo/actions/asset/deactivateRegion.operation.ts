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

import type { IExecuteFunctions, INodeExecutionData, INodeProperties } from 'n8n-workflow';
import { proboApiRequest } from '../../GenericFunctions';
import { organizationLocator } from '../../locators';

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['asset'],
		operation: ['deactivateRegion'],
		required: true,
	}),
	{
		displayName: 'Connector Account ID',
		name: 'connectorAccountId',
		type: 'string',
		required: true,
		default: '',
		description: 'Account whose discovered assets in this region change status',
		displayOptions: {
			show: {
				resource: ['asset'],
				operation: ['deactivateRegion'],
			},
		},
	},
	{
		displayName: 'Region',
		name: 'region',
		type: 'string',
		required: true,
		default: '',
		description: 'Region code stored on the discovered assets',
		displayOptions: {
			show: {
				resource: ['asset'],
				operation: ['deactivateRegion'],
			},
		},
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const organizationId = this.getNodeParameter('organizationId', itemIndex, '', { extractValue: true }) as string;
	const connectorAccountId = this.getNodeParameter('connectorAccountId', itemIndex) as string;
	const region = this.getNodeParameter('region', itemIndex) as string;

	const query = `
		mutation DeactivateAssetRegion($input: SetAssetRegionStatusInput!) {
			deactivateAssetRegion(input: $input) {
				updatedCount
			}
		}
	`;

	const responseData = await proboApiRequest.call(this, query, {
		input: { organizationId, connectorAccountId, region },
	});

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
