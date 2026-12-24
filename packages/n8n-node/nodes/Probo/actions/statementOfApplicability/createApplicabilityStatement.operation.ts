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
import { controlLocator, organizationLocator } from '../../locators';

export const description: INodeProperties[] = [
	{
		displayName: 'Statement of Applicability ID',
		name: 'statementOfApplicabilityId',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['statementOfApplicability'],
				operation: ['createApplicabilityStatement'],
			},
		},
		default: '',
		description: 'The ID of the statement of applicability',
		required: true,
	},
	organizationLocator({
		resource: ['statementOfApplicability'],
		operation: ['createApplicabilityStatement'],
		required: false,
		description: 'Organization to search controls in. Leave this empty when entering a control ID.',
	}),
	controlLocator({
		resource: ['statementOfApplicability'],
		operation: ['createApplicabilityStatement'],
	}),
	{
		displayName: 'Applicable',
		name: 'applicability',
		type: 'boolean',
		displayOptions: {
			show: {
				resource: ['statementOfApplicability'],
				operation: ['createApplicabilityStatement'],
			},
		},
		default: true,
		description: 'Whether the control is applicable',
		required: true,
	},
	{
		displayName: 'Justification',
		name: 'justification',
		type: 'string',
		typeOptions: {
			rows: 4,
		},
		displayOptions: {
			show: {
				resource: ['statementOfApplicability'],
				operation: ['createApplicabilityStatement'],
			},
		},
		default: '',
		description: 'Why the control is or is not applicable',
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const statementOfApplicabilityId = this.getNodeParameter('statementOfApplicabilityId', itemIndex) as string;
	const controlId = this.getNodeParameter('controlId', itemIndex, '', { extractValue: true }) as string;
	const applicability = this.getNodeParameter('applicability', itemIndex) as boolean;
	const justification = this.getNodeParameter('justification', itemIndex, '') as string;

	const query = `
		mutation CreateApplicabilityStatement($input: CreateApplicabilityStatementInput!) {
			createApplicabilityStatement(input: $input) {
				applicabilityStatementEdge {
					node {
						id
						applicability
						justification
						statementOfApplicability {
							id
							name
						}
						control {
							id
							sectionTitle
							name
						}
						createdAt
						updatedAt
					}
				}
			}
		}
	`;

	const input: Record<string, unknown> = { statementOfApplicabilityId, controlId, applicability };
	if (justification) input.justification = justification;

	const responseData = await proboApiRequest.call(this, query, { input });

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
