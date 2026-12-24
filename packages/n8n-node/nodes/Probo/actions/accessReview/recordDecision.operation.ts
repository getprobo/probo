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
import { NodeOperationError } from 'n8n-workflow';
import { proboApiRequest } from '../../GenericFunctions';
import { isDecisionNoteMissing } from './decision';

export const description: INodeProperties[] = [
	{
		displayName: 'Access Review Entry ID',
		name: 'accessReviewEntryId',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['accessReview'],
				operation: ['recordDecision'],
			},
		},
		default: '',
		description: 'The ID of the access review entry',
		required: true,
	},
	{
		displayName: 'Decision',
		name: 'decision',
		type: 'options',
		displayOptions: {
			show: {
				resource: ['accessReview'],
				operation: ['recordDecision'],
			},
		},
		options: [
			{ name: 'Approved', value: 'APPROVED' },
			{ name: 'Defer', value: 'DEFER' },
			{ name: 'Escalate', value: 'ESCALATE' },
			{ name: 'Revoke', value: 'REVOKE' },
		],
		default: 'APPROVED',
		description: 'The review decision to record for the access review entry',
		required: true,
	},
	{
		displayName: 'Decision Note',
		name: 'decisionNote',
		type: 'string',
		typeOptions: {
			rows: 4,
		},
		displayOptions: {
			show: {
				resource: ['accessReview'],
				operation: ['recordDecision'],
			},
		},
		default: '',
		description: 'Note explaining the review decision. Required unless the decision is Approved.',
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const accessReviewEntryId = this.getNodeParameter('accessReviewEntryId', itemIndex) as string;
	const decision = this.getNodeParameter('decision', itemIndex) as string;
	const decisionNote = this.getNodeParameter('decisionNote', itemIndex, '') as string;

	if (isDecisionNoteMissing(decision, decisionNote)) {
		throw new NodeOperationError(
			this.getNode(),
			'Decision Note is required unless the decision is Approved',
			{ itemIndex },
		);
	}

	const query = `
		mutation RecordAccessReviewEntryDecision($input: RecordAccessReviewEntryDecisionInput!) {
			recordAccessReviewEntryDecision(input: $input) {
				accessReviewEntry {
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

	const input: Record<string, string> = { accessReviewEntryId, decision };
	if (decisionNote) {
		input.decisionNote = decisionNote;
	}

	const responseData = await proboApiRequest.call(this, query, { input });

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
