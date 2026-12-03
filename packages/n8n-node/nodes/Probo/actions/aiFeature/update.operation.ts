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

import type { IExecuteFunctions, INodeExecutionData, INodeProperties } from 'n8n-workflow';
import { organizationLocator } from '../../locators';
import { proboApiRequest } from '../../GenericFunctions';

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['aiFeature'],
		operation: ['update'],
	}),
	{
		displayName: 'Feature',
		name: 'feature',
		type: 'options',
		displayOptions: {
			show: {
				resource: ['aiFeature'],
				operation: ['update'],
			},
		},
		options: [
			{
				name: 'Evidence Description',
				value: 'EVIDENCE_DESCRIPTION',
			},
			{
				name: 'Third-Party Vetting',
				value: 'THIRD_PARTY_VETTING',
			},
		],
		default: 'EVIDENCE_DESCRIPTION',
		description: 'The AI feature to turn on or off',
		required: true,
	},
	{
		displayName: 'Enabled',
		name: 'enabled',
		type: 'boolean',
		displayOptions: {
			show: {
				resource: ['aiFeature'],
				operation: ['update'],
			},
		},
		default: true,
		description: 'Whether the organization lets the feature send its data to the model provider',
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const organizationId = this.getNodeParameter('organizationId', itemIndex, '', { extractValue: true }) as string;
	const feature = this.getNodeParameter('feature', itemIndex) as string;
	const enabled = this.getNodeParameter('enabled', itemIndex) as boolean;

	const query = `
		mutation UpdateAiFeatureSetting($input: UpdateAiFeatureSettingInput!) {
			updateAiFeatureSetting(input: $input) {
				aiFeatureSetting {
					feature
					availableOnServer
					model
					configurable
					enabled
					updatedAt
					updatedBy {
						fullName
					}
				}
			}
		}
	`;

	const responseData = await proboApiRequest.call(this, query, {
		input: { organizationId, feature, enabled },
	});

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
