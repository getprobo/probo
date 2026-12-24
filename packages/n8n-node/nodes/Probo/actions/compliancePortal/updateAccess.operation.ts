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

export const description: INodeProperties[] = [
	{
		displayName: 'Access ID',
		name: 'id',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['updateAccess'],
			},
		},
		default: '',
		description: 'The ID of the compliance portal access to update',
		required: true,
	},
	{
		displayName: 'State',
		name: 'state',
		type: 'options',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['updateAccess'],
			},
		},
		options: [
			{ name: '(Unchanged)', value: '' },
			{ name: 'Active', value: 'ACTIVE' },
			{ name: 'Deactivated', value: 'DEACTIVATED' },
		],
		default: '',
		description: 'The state of the compliance portal access',
	},
	{
		displayName: 'Documents',
		name: 'documents',
		type: 'json',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['updateAccess'],
			},
		},
		default: '',
		description:
			'JSON array of {ID, status} objects where status is REQUESTED, GRANTED, REJECTED, or REVOKED. Leave empty to keep current document accesses.',
	},
	{
		displayName: 'Reports',
		name: 'reports',
		type: 'json',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['updateAccess'],
			},
		},
		default: '',
		description:
			'JSON array of {ID, status} objects where status is REQUESTED, GRANTED, REJECTED, or REVOKED. Leave empty to keep current report accesses.',
	},
	{
		displayName: 'Compliance Portal Files',
		name: 'compliancePortalFiles',
		type: 'json',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['updateAccess'],
			},
		},
		default: '',
		description:
			'JSON array of {ID, status} objects where status is REQUESTED, GRANTED, REJECTED, or REVOKED. Leave empty to keep current file accesses.',
	},
];

function parseAccessList(
	this: IExecuteFunctions,
	itemIndex: number,
	value: unknown,
	fieldName: string,
): unknown[] | undefined {
	if (value === undefined || value === null) {
		return undefined;
	}

	let parsed: unknown = value;
	if (typeof value === 'string') {
		if (value.trim() === '') {
			return undefined;
		}
		try {
			parsed = JSON.parse(value) as unknown;
		} catch {
			throw new NodeOperationError(this.getNode(), `Invalid JSON in ${fieldName}`, { itemIndex });
		}
	}

	if (!Array.isArray(parsed)) {
		throw new NodeOperationError(this.getNode(), `${fieldName} must be a JSON array`, { itemIndex });
	}

	if (parsed.length === 0) {
		return undefined;
	}

	return parsed;
}

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const id = this.getNodeParameter('id', itemIndex) as string;
	const state = this.getNodeParameter('state', itemIndex, '') as string;
	const documents = parseAccessList.call(
		this,
		itemIndex,
		this.getNodeParameter('documents', itemIndex, ''),
		'Documents',
	);
	const reports = parseAccessList.call(
		this,
		itemIndex,
		this.getNodeParameter('reports', itemIndex, ''),
		'Reports',
	);
	const compliancePortalFiles = parseAccessList.call(
		this,
		itemIndex,
		this.getNodeParameter('compliancePortalFiles', itemIndex, ''),
		'Compliance Portal Files',
	);

	const query = `
		mutation UpdateCompliancePortalAccess($input: UpdateCompliancePortalAccessInput!) {
			updateCompliancePortalAccess(input: $input) {
				compliancePortalAccess {
					id
					state
					authenticatedAt
					createdAt
					updatedAt
					identity {
						fullName
						email
					}
				}
				documents {
					id
				}
				audits {
					id
				}
				compliancePortalFiles {
					id
					name
				}
			}
		}
	`;

	const input: Record<string, unknown> = { id };
	if (state) input.state = state;
	if (documents) input.documents = documents;
	if (reports) input.reports = reports;
	if (compliancePortalFiles) input.compliancePortalFiles = compliancePortalFiles;

	const responseData = await proboApiRequest.call(this, query, { input });

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
