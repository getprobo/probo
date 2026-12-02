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
import { NodeOperationError } from 'n8n-workflow';
import { proboApiRequest } from '../../GenericFunctions';

export const description: INodeProperties[] = [
	{
		displayName: 'Evidence ID',
		name: 'evidenceId',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['evidence'],
				operation: ['update'],
			},
		},
		default: '',
		description: 'The ID of the evidence to update',
		required: true,
	},
	{
		displayName: 'Update Fields',
		name: 'updateFields',
		type: 'collection',
		placeholder: 'Add Field',
		default: {},
		displayOptions: {
			show: {
				resource: ['evidence'],
				operation: ['update'],
			},
		},
		options: [
			{
				displayName: 'Period End',
				name: 'periodEnd',
				type: 'dateTime',
				default: '',
				description: 'End of the period the evidence covers. Leave empty to clear it.',
			},
			{
				displayName: 'Period Start',
				name: 'periodStart',
				type: 'dateTime',
				default: '',
				description: 'Start of the period the evidence covers. Leave empty to clear it.',
			},
			{
				displayName: 'Valid Until',
				name: 'validUntil',
				type: 'dateTime',
				default: '',
				description: 'Date the evidence stops counting for its internal control. Leave empty to remove the end date.',
			},
		],
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const evidenceId = this.getNodeParameter('evidenceId', itemIndex) as string;
	const updateFields = this.getNodeParameter('updateFields', itemIndex, {}) as {
		periodStart?: string;
		periodEnd?: string;
		validUntil?: string;
	};

	// The date picker sends a datetime without an offset, which the API rejects.
	// Read it as UTC, as the console stores calendar days, so every worker sends
	// the same day whatever its timezone. Values with an offset keep it.
	const toDatetime = (field: string, value: string): string | null => {
		if (value === '') {
			return null;
		}

		const hasOffset = /(?:Z|[+-]\d{2}:?\d{2})$/i.test(value);
		const date = new Date(hasOffset ? value : `${value.includes('T') ? value : `${value}T00:00:00`}Z`);
		if (Number.isNaN(date.getTime())) {
			throw new NodeOperationError(this.getNode(), `${field} is not a valid date`, { itemIndex });
		}

		return date.toISOString();
	};

	const input: Record<string, unknown> = { id: evidenceId };
	const period: Record<string, string | null> = {};
	if (updateFields.periodStart !== undefined) {
		period.start = toDatetime('Period Start', updateFields.periodStart);
	}
	if (updateFields.periodEnd !== undefined) {
		period.end = toDatetime('Period End', updateFields.periodEnd);
	}
	if (Object.keys(period).length > 0) {
		input.period = period;
	}
	if (updateFields.validUntil !== undefined) {
		input.validUntil = toDatetime('Valid Until', updateFields.validUntil);
	}

	if (Object.keys(input).length === 1) {
		throw new NodeOperationError(this.getNode(), 'At least one field must be provided to update', {
			itemIndex,
		});
	}

	const query = `
		mutation UpdateEvidence($input: UpdateEvidenceInput!) {
			updateEvidence(input: $input) {
				evidence {
					id
					state
					type
					description
					period {
						start
						end
					}
					validUntil
					createdAt
					updatedAt
				}
			}
		}
	`;

	const responseData = await proboApiRequest.call(this, query, { input });

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
