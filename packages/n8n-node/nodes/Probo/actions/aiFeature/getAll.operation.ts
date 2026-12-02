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

import type { IDataObject, IExecuteFunctions, INodeExecutionData, INodeProperties } from 'n8n-workflow';
import { organizationLocator } from '../../locators';
import { executionItems, proboApiRequest } from '../../GenericFunctions';

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['aiFeature'],
		operation: ['getAll'],
	}),
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData[]> {
	const organizationId = this.getNodeParameter('organizationId', itemIndex, '', { extractValue: true }) as string;

	const query = `
		query GetAiFeatureSettings($organizationId: ID!) {
			node(id: $organizationId) {
				... on Organization {
					aiFeatureSettings {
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
		}
	`;

	const responseData = await proboApiRequest.call(this, query, { organizationId });
	const data = responseData.data as IDataObject | undefined;
	const node = data?.node as IDataObject | undefined;
	const settings = Array.isArray(node?.aiFeatureSettings) ? (node.aiFeatureSettings as IDataObject[]) : [];

	return executionItems(settings, itemIndex);
}
