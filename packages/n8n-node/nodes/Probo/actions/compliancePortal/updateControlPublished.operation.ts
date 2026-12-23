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

import type { INodeProperties, IExecuteFunctions, INodeExecutionData } from 'n8n-workflow';
import { proboApiRequest } from '../../GenericFunctions';
import { compliancePortalLocator, controlLocator, organizationLocator } from '../../locators';

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['compliancePortal'],
		operation: ['updateControlPublished'],
		required: false,
		description: 'Organization to search in. Leave this empty when entering an ID.',
	}),
	compliancePortalLocator({
		resource: ['compliancePortal'],
		operation: ['updateControlPublished'],
	}),
	controlLocator({
		resource: ['compliancePortal'],
		operation: ['updateControlPublished'],
	}),
	{
		displayName: 'Published',
		name: 'published',
		type: 'boolean',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['updateControlPublished'],
			},
		},
		default: true,
		description: 'Whether to publish the framework control; use Delete Control to remove it',
	},
	{
		displayName: 'Additional Fields',
		name: 'additionalFields',
		type: 'collection',
		placeholder: 'Add Field',
		default: {},
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['updateControlPublished'],
			},
		},
		options: [
			{
				displayName: 'Public Description',
				name: 'publicDescription',
				type: 'string',
				default: '',
				description: 'Text for visitors to this portal. Omit to keep the current description or leave blank to clear it.',
			},
		],
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const compliancePortalId = this.getNodeParameter('compliancePortalId', itemIndex, '', { extractValue: true }) as string;
	const controlId = this.getNodeParameter('controlId', itemIndex, '', { extractValue: true }) as string;
	const published = this.getNodeParameter('published', itemIndex) as boolean;

	const { publicDescription } = this.getNodeParameter('additionalFields', itemIndex, {}) as { publicDescription?: string };

	const query = `
		mutation UpdateCompliancePortalControlPublished($input: UpdateCompliancePortalControlPublishedInput!) {
			updateCompliancePortalControlPublished(input: $input) {
				catalogControl {
					publicDescription
					id
					control {
						id
						name
						sectionTitle
						createdAt
						updatedAt
					}
				}
			}
		}
	`;

	const responseData = await proboApiRequest.call(this, query, {
		input: { compliancePortalId, controlId, published, publicDescription },
	});

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
