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

import {
	NodeOperationError,
	type INodeProperties,
	type IExecuteFunctions,
	type INodeExecutionData,
} from 'n8n-workflow';
import { proboApiRequest } from '../../GenericFunctions';
import { isDecisionNoteMissing, recordableDecisions } from './decision';

export const description: INodeProperties[] = [
	{
		displayName: 'Decisions',
		name: 'decisions',
		type: 'string',
		typeOptions: {
			rows: 4,
		},
		displayOptions: {
			show: {
				resource: ['accessReview'],
				operation: ['recordDecisions'],
			},
		},
		default: '[]',
		description:
			'JSON array of decision objects, each with accessReviewEntryId, decision (APPROVED, REVOKE, DEFER, or ESCALATE), and decisionNote (required unless the decision is APPROVED)',
		required: true,
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const decisionsParam = this.getNodeParameter('decisions', itemIndex);
	let decisions: unknown;
	if (typeof decisionsParam === 'string') {
		try {
			decisions = JSON.parse(decisionsParam);
		} catch {
			throw new NodeOperationError(this.getNode(), 'Invalid JSON in Decisions', { itemIndex });
		}
	} else {
		decisions = decisionsParam;
	}

	if (!Array.isArray(decisions)) {
		throw new NodeOperationError(this.getNode(), 'Decisions must be a JSON array', { itemIndex });
	}

	decisions.forEach((entry: unknown, index) => {
		const fail = (message: string) =>
			new NodeOperationError(this.getNode(), `Decision ${index + 1}: ${message}`, { itemIndex });

		if (typeof entry !== 'object' || entry === null || Array.isArray(entry)) {
			throw fail('must be a JSON object');
		}

		const { accessReviewEntryId, decision, decisionNote } = entry as Record<string, unknown>;
		if (typeof accessReviewEntryId !== 'string' || accessReviewEntryId.trim() === '') {
			throw fail('accessReviewEntryId is required');
		}
		if (typeof decision !== 'string' || !recordableDecisions.includes(decision)) {
			throw fail(`decision must be one of ${recordableDecisions.join(', ')}`);
		}
		if (decisionNote !== undefined && decisionNote !== null && typeof decisionNote !== 'string') {
			throw fail('decisionNote must be a string');
		}
		if (isDecisionNoteMissing(decision, decisionNote)) {
			throw fail('decisionNote is required unless the decision is APPROVED');
		}
	});

	const query = `
		mutation RecordAccessReviewEntryDecisions($input: RecordAccessReviewEntryDecisionsInput!) {
			recordAccessReviewEntryDecisions(input: $input) {
				accessReviewEntries {
					id
					email
					fullName
					roles
					jobTitle
					isAdmin
					active
					mfaStatus
					authMethod
					accountType
					lastLogin
					accountCreatedAt
					externalId
					flags
					flagReasons
					decision
					decisionNote
					decidedBy
					decidedAt
					createdAt
					updatedAt
				}
			}
		}
	`;

	const responseData = await proboApiRequest.call(this, query, {
		input: { decisions },
	});

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
