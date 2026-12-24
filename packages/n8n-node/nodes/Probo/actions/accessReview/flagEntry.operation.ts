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

export const description: INodeProperties[] = [
	{
		displayName: 'Access Review Entry ID',
		name: 'accessReviewEntryId',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['accessReview'],
				operation: ['flagEntry'],
			},
		},
		default: '',
		description: 'The ID of the access review entry to flag',
		required: true,
	},
	{
		displayName: 'Flags',
		name: 'flags',
		type: 'multiOptions',
		displayOptions: {
			show: {
				resource: ['accessReview'],
				operation: ['flagEntry'],
			},
		},
		options: [
			{ name: 'Contractor Expired', value: 'CONTRACTOR_EXPIRED' },
			{ name: 'Dormant', value: 'DORMANT' },
			{ name: 'Excessive', value: 'EXCESSIVE' },
			{ name: 'Inactive', value: 'INACTIVE' },
			{ name: 'New', value: 'NEW' },
			{ name: 'No Business Justification', value: 'NO_BUSINESS_JUSTIFICATION' },
			{ name: 'None', value: 'NONE' },
			{ name: 'Orphaned', value: 'ORPHANED' },
			{ name: 'Out of Department', value: 'OUT_OF_DEPARTMENT' },
			{ name: 'Privileged Access', value: 'PRIVILEGED_ACCESS' },
			{ name: 'Role Creep', value: 'ROLE_CREEP' },
			{ name: 'Role Mismatch', value: 'ROLE_MISMATCH' },
			{ name: 'Shared Account', value: 'SHARED_ACCOUNT' },
			{ name: 'SOD Conflict', value: 'SOD_CONFLICT' },
			{ name: 'Terminated User', value: 'TERMINATED_USER' },
		],
		default: [],
		description: 'Flags to set on the access review entry. Leave empty to clear all flags.',
	},
	{
		displayName: 'Flag Reasons',
		name: 'flagReasons',
		type: 'string',
		typeOptions: {
			rows: 4,
		},
		displayOptions: {
			show: {
				resource: ['accessReview'],
				operation: ['flagEntry'],
			},
		},
		default: '',
		description: 'Reasons explaining the flags, one per line',
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const accessReviewEntryId = this.getNodeParameter('accessReviewEntryId', itemIndex) as string;
	const flags = this.getNodeParameter('flags', itemIndex, []) as string[];
	const flagReasonsRaw = this.getNodeParameter('flagReasons', itemIndex, '') as string | string[];

	const flagReasons = Array.isArray(flagReasonsRaw)
		? flagReasonsRaw.map((reason) => String(reason).trim()).filter(Boolean)
		: flagReasonsRaw
			.split(/\r?\n/)
			.map((reason) => reason.trim())
			.filter(Boolean);

	const query = `
		mutation FlagAccessReviewEntry($input: FlagAccessReviewEntryInput!) {
			flagAccessReviewEntry(input: $input) {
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

	const input: Record<string, unknown> = { accessReviewEntryId, flags };
	if (flagReasons.length > 0) {
		input.flagReasons = flagReasons;
	}

	const responseData = await proboApiRequest.call(this, query, { input });

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
