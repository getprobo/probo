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
import { requiredIdList } from '../../parameters';

export const description: INodeProperties[] = [
	{
		displayName: 'Document IDs',
		name: 'documentIds',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['document'],
				operation: ['bulkPublish'],
			},
		},
		default: '',
		description: 'Comma-separated list of document IDs to publish',
		required: true,
	},
	{
		displayName: 'Minor',
		name: 'minor',
		type: 'boolean',
		displayOptions: {
			show: {
				resource: ['document'],
				operation: ['bulkPublish'],
			},
		},
		default: false,
		description: 'Whether to publish as a minor version instead of a new major version',
	},
	{
		displayName: 'Changelog',
		name: 'changelog',
		type: 'string',
		typeOptions: {
			rows: 4,
		},
		displayOptions: {
			show: {
				resource: ['document'],
				operation: ['bulkPublish'],
			},
		},
		default: '',
		description: 'The changelog for the published versions',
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
				resource: ['document'],
				operation: ['bulkPublish'],
			},
		},
		options: [
			{
				displayName: 'Request Approval',
				name: 'requestApproval',
				type: 'boolean',
				default: true,
				description:
					'Whether each document requests approval from its default approvers first. Documents without default approvers publish directly. Defaults to true for a major version and false for a minor version.',
			},
		],
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const minor = this.getNodeParameter('minor', itemIndex, false) as boolean;
	const changelog = this.getNodeParameter('changelog', itemIndex) as string;
	const additionalFields = this.getNodeParameter('additionalFields', itemIndex, {}) as {
		requestApproval?: boolean;
	};

	const documentIds = requiredIdList.call(this, 'documentIds', 'Document IDs', itemIndex);

	const input: Record<string, unknown> = {
		documentIds,
		minor,
		changelog,
	};
	if (additionalFields.requestApproval !== undefined) {
		input.requestApproval = additionalFields.requestApproval;
	}

	const query = `
		mutation BulkPublishDocuments($input: BulkPublishDocumentsInput!) {
			bulkPublishDocuments(input: $input) {
				documents {
					id
					status
					currentPublishedMajor
					currentPublishedMinor
					effectiveDate
					createdAt
					updatedAt
				}
				documentVersions {
					id
					title
					major
					minor
					status
					changelog
					classification
					documentType
					effectiveDate
					publishedAt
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
