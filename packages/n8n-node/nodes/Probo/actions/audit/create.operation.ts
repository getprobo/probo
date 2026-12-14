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
import { organizationLocator } from '../../locators';
import { proboApiRequest, toPeriod } from '../../GenericFunctions';

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['audit'],
		operation: ['create'],
	}),
	{
		displayName: 'Framework IDs',
		name: 'frameworkIds',
		type: 'string',
		typeOptions: {
			multipleValues: true,
		},
		displayOptions: {
			show: {
				resource: ['audit'],
				operation: ['create'],
			},
		},
		default: [],
		description: 'The IDs of the frameworks this audit covers',
		required: true,
	},
	{
		displayName: 'Additional Fields',
		name: 'additionalFields',
		type: 'collection',
		placeholder: 'Add Field',
		default: {},
		displayOptions: {
			show: {
				resource: ['audit'],
				operation: ['create'],
			},
		},
		options: [
			{
				displayName: 'Audit End Date',
				name: 'auditEndDate',
				type: 'dateTime',
				default: '',
				description: 'The end date of the audit',
			},
			{
				displayName: 'Audit Firm',
				name: 'firm',
				type: 'string',
				default: '',
			},
			{
				displayName: 'Audit Program ID',
				name: 'auditProgramId',
				type: 'string',
				default: '',
				description: 'The audit program to link. The audit must cover the program framework.',
			},
			{
				displayName: 'Audit Program Role',
				name: 'auditProgramRole',
				type: 'string',
				default: '',
				placeholder: 'Surveillance 1',
				description: 'The role of the audit in its program cycle. Requires an audit program.',
			},
			{
				displayName: 'Audit Start Date',
				name: 'auditStartDate',
				type: 'dateTime',
				default: '',
				description: 'The start date of the audit',
			},
			{
				displayName: 'Name',
				name: 'name',
				type: 'string',
				default: '',
				description: 'The name of the audit',
			},
			{
				displayName: 'State',
				name: 'state',
				type: 'options',
				options: [
					{
						name: 'Audit Booked',
						value: 'AUDIT_BOOKED',
					},
					{
						name: 'Completed',
						value: 'COMPLETED',
					},
					{
						name: 'In Progress',
						value: 'IN_PROGRESS',
					},
					{
						name: 'Not Started',
						value: 'NOT_STARTED',
					},
					{
						name: 'Outdated',
						value: 'OUTDATED',
					},
					{
						name: 'Rejected',
						value: 'REJECTED',
					},
					{
						name: 'To Book',
						value: 'TO_BOOK',
					},
				],
				default: 'NOT_STARTED',
				description: 'The state of the audit',
			},
			{
				displayName: 'Valid From',
				name: 'validFrom',
				type: 'dateTime',
				default: '',
				description: 'The start date of the audit validity period',
			},
			{
				displayName: 'Valid Until',
				name: 'validUntil',
				type: 'dateTime',
				default: '',
				description: 'The end date of the audit validity period',
			},
		],
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const organizationId = this.getNodeParameter('organizationId', itemIndex, '', { extractValue: true }) as string;
	const frameworkIds = frameworkIDsForCreate(this, itemIndex);
	const additionalFields = this.getNodeParameter('additionalFields', itemIndex, {}) as {
		name?: string;
		firm?: string;
		state?: string;
		validFrom?: string;
		validUntil?: string;
		auditStartDate?: string;
		auditEndDate?: string;
		auditProgramId?: string;
		auditProgramRole?: string;
	};

	const query = `
		mutation CreateAudit($input: CreateAuditInput!) {
			createAudit(input: $input) {
				auditEdge {
					node {
						id
						name
						firm
						state
						validity {
							start
							end
						}
						auditDates {
							start
							end
						}
						auditProgram {
							id
							name
						}
						auditProgramRole
						reportFiles {
							id
							fileName
							downloadUrl
						}
						createdAt
						updatedAt
					}
				}
			}
		}
	`;

	const input: Record<string, unknown> = {
		organizationId,
		frameworkIds,
	};
	if (additionalFields.name) input.name = additionalFields.name;
	if (additionalFields.firm) input.firm = additionalFields.firm;
	if (additionalFields.state) input.state = additionalFields.state;
	if (additionalFields.auditProgramId) input.auditProgramId = additionalFields.auditProgramId;
	if (additionalFields.auditProgramRole) input.auditProgramRole = additionalFields.auditProgramRole;
	const validity = toPeriod(additionalFields.validFrom, additionalFields.validUntil);
	if (validity) input.validity = validity;
	const auditDates = toPeriod(additionalFields.auditStartDate, additionalFields.auditEndDate);
	if (auditDates) input.auditDates = auditDates;

	const responseData = await proboApiRequest.call(this, query, { input });

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}

// Saved workflows keep the pre-rename scalar `frameworkId`. The node is still
// version 1, so read that value when the current list is empty.
function frameworkIDsForCreate(
	executeFunctions: IExecuteFunctions,
	itemIndex: number,
): string[] {
	const current = executeFunctions.getNodeParameter('frameworkIds', itemIndex, []) as string[] | string;
	const frameworkIds = (Array.isArray(current) ? current : [current]).filter(id => id !== '');
	if (frameworkIds.length > 0) {
		return frameworkIds;
	}

	const legacyFrameworkId = executeFunctions.getNodeParameter('frameworkId', itemIndex, '') as string;
	if (legacyFrameworkId === '') {
		return [];
	}

	return [legacyFrameworkId];
}
