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
import { NodeOperationError } from 'n8n-workflow';
import { proboApiRequest } from '../../GenericFunctions';

export const description: INodeProperties[] = [
	{
		displayName: 'Applicability Statement ID',
		name: 'applicabilityStatementId',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['statementOfApplicability'],
				operation: ['updateApplicabilityStatement'],
			},
		},
		default: '',
		description: 'The ID of the applicability statement to update',
		required: true,
	},
	{
		displayName: 'Applicable',
		name: 'applicability',
		type: 'options',
		displayOptions: {
			show: {
				resource: ['statementOfApplicability'],
				operation: ['updateApplicabilityStatement'],
			},
		},
		options: [
			{ name: '(Select)', value: '' },
			{ name: 'False', value: 'false' },
			{ name: 'True', value: 'true' },
		],
		default: '',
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
				operation: ['updateApplicabilityStatement'],
			},
		},
		default: '',
		description: 'Why the control is or is not applicable. Leave empty to remove the current justification.',
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const applicabilityStatementId = this.getNodeParameter('applicabilityStatementId', itemIndex) as string;
	const applicabilityRaw: unknown = this.getNodeParameter('applicability', itemIndex);
	let applicability: boolean;
	if (typeof applicabilityRaw === 'boolean') {
		applicability = applicabilityRaw;
	} else if (applicabilityRaw === 'true' || applicabilityRaw === 'false') {
		applicability = applicabilityRaw === 'true';
	} else {
		throw new NodeOperationError(this.getNode(), 'Applicable must be set to True or False', { itemIndex });
	}
	const justification = this.getNodeParameter('justification', itemIndex, '') as string;

	const query = `
		mutation UpdateApplicabilityStatement($input: UpdateApplicabilityStatementInput!) {
			updateApplicabilityStatement(input: $input) {
				applicabilityStatement {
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
	`;

	const input: Record<string, unknown> = { applicabilityStatementId, applicability };
	if (justification) input.justification = justification;

	const responseData = await proboApiRequest.call(this, query, { input });

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
