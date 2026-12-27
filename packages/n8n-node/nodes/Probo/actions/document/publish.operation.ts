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
import { organizationLocator, documentLocator } from '../../locators';
import { proboApiRequest } from '../../GenericFunctions';

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['document'],
		operation: ['publish'],
		required: false,
		description: 'Organization to search documents in. Leave this empty when entering a document ID.',
	}),
	documentLocator({
		resource: ['document'],
		operation: ['publish'],
	}),
	{
		displayName: 'Minor',
		name: 'minor',
		type: 'boolean',
		displayOptions: {
			show: {
				resource: ['document'],
				operation: ['publish'],
			},
		},
		default: false,
		description: 'Whether to publish as a minor version instead of a new major version',
	},
	{
		displayName: 'Approver IDs',
		name: 'approverIds',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['document'],
				operation: ['publish'],
			},
		},
		default: '',
		description: "Comma-separated list of approver profile IDs. Provide IDs to request approval for a minor or a major version, and they become the document's default approvers. Leave empty to publish directly: a major version then clears the default approvers, while a minor version keeps them.",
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
				operation: ['publish'],
			},
		},
		default: '',
		description: 'The changelog for this version',
		required: true,
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const documentId = this.getNodeParameter('documentId', itemIndex, '', { extractValue: true }) as string;
	const minor = this.getNodeParameter('minor', itemIndex, false) as boolean;
	const approverIdsRaw = this.getNodeParameter('approverIds', itemIndex, '') as string;
	const changelog = this.getNodeParameter('changelog', itemIndex) as string;

	const query = `
		mutation PublishDocument($input: PublishDocumentInput!) {
			publishDocument(input: $input) {
				document {
					id
					status
					currentPublishedMajor
					currentPublishedMinor
					effectiveDate
					createdAt
					updatedAt
				}
				documentVersion {
					id
					title
					major
					minor
					status
					content {
						prosemirror
					}
					changelog
					classification
					documentType
					effectiveDate
					publishedAt
					createdAt
					updatedAt
				}
				approvalQuorum {
					id
					status
					createdAt
					updatedAt
				}
			}
		}
	`;

	const input: Record<string, unknown> = { documentId, minor, changelog };
	const approverIds = approverIdsRaw
		.split(',')
		.map(id => id.trim())
		.filter(Boolean);
	// A major publish must set approverIds explicitly: an empty list publishes
	// directly without approval. A minor publish without approvers leaves it unset.
	if (!minor || approverIds.length > 0) {
		input.approverIds = approverIds;
	}

	const responseData = await proboApiRequest.call(this, query, { input });

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
