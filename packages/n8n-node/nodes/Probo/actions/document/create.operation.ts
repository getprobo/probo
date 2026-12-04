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

import { NodeOperationError, type INodeProperties, type IExecuteFunctions, type INodeExecutionData } from 'n8n-workflow';
import { organizationLocator } from '../../locators';
import { proboApiRequest } from '../../GenericFunctions';
import { richTextFormatField, richTextFormatInput, type RichTextFormat } from '../../richTextFormat';

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['document'],
		operation: ['create'],
	}),
	{
		displayName: 'Title',
		name: 'title',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['document'],
				operation: ['create'],
			},
		},
		default: '',
		description: 'The title of the document',
		required: true,
	},
	{
		displayName: 'Document Type',
		name: 'documentType',
		type: 'options',
		displayOptions: {
			show: {
				resource: ['document'],
				operation: ['create'],
			},
		},
		options: [
			{ name: 'Governance', value: 'GOVERNANCE' },
			{ name: 'Other', value: 'OTHER' },
			{ name: 'Plan', value: 'PLAN' },
			{ name: 'Policy', value: 'POLICY' },
			{ name: 'Procedure', value: 'PROCEDURE' },
			{ name: 'Record', value: 'RECORD' },
			{ name: 'Register', value: 'REGISTER' },
			{ name: 'Report', value: 'REPORT' },
			{ name: 'Template', value: 'TEMPLATE' },
		],
		default: 'POLICY',
		description: 'The type of the document',
		required: true,
	},
	{
		displayName: 'Classification',
		name: 'classification',
		type: 'options',
		displayOptions: {
			show: {
				resource: ['document'],
				operation: ['create'],
			},
		},
		options: [
			{ name: 'Confidential', value: 'CONFIDENTIAL' },
			{ name: 'Internal', value: 'INTERNAL' },
			{ name: 'Public', value: 'PUBLIC' },
			{ name: 'Secret', value: 'SECRET' },
		],
		default: 'INTERNAL',
		description: 'The classification of the document',
		required: true,
	},
	{
		displayName: 'Content',
		name: 'content',
		type: 'string',
		typeOptions: {
			rows: 6,
		},
		displayOptions: {
			show: {
				resource: ['document'],
				operation: ['create'],
			},
		},
		default: '',
		description: 'The content of the document in the Content Format. As ProseMirror JSON, an image node sets fileId from an attachment upload and a file node sets fileId, fileName, mimeType, and size.',
	},
	richTextFormatField({
		name: 'contentFormat',
		displayName: 'Content Format',
		default: 'PROSEMIRROR_JSON',
		resource: ['document'],
		operation: ['create'],
	}),
	{
		displayName: 'Additional Fields',
		name: 'additionalFields',
		type: 'collection',
		placeholder: 'Add Field',
		default: {},
		displayOptions: {
			show: {
				resource: ['document'],
				operation: ['create'],
			},
		},
		options: [
			{
				displayName: 'Default Approver IDs',
				name: 'defaultApproverIds',
				type: 'string',
				default: '',
				description: 'Comma-separated list of default approver profile IDs',
			},
			{
				displayName: 'Starting Version',
				name: 'startingVersion',
				type: 'string',
				default: '',
				placeholder: '3.2',
				description: 'Version number the first publish takes, as major.minor, for a document that already has a version history. Without it the first version is 1.0, or 0.1 for a minor publish.',
			},
		],
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const organizationId = this.getNodeParameter('organizationId', itemIndex, '', { extractValue: true }) as string;
	const title = this.getNodeParameter('title', itemIndex) as string;
	const documentType = this.getNodeParameter('documentType', itemIndex) as string;
	const classification = this.getNodeParameter('classification', itemIndex) as string;
	const content = this.getNodeParameter('content', itemIndex, '') as string;
	const contentFormat = this.getNodeParameter('contentFormat', itemIndex, 'PROSEMIRROR_JSON') as RichTextFormat;
	const additionalFields = this.getNodeParameter('additionalFields', itemIndex, {}) as {
		defaultApproverIds?: string;
		startingVersion?: string;
	};

	const query = `
		mutation CreateDocument($input: CreateDocumentInput!) {
			createDocument(input: $input) {
				documentEdge {
					node {
						id
						status
						currentPublishedMajor
						currentPublishedMinor
						archivedAt
						createdAt
						updatedAt
					}
				}
				documentVersionEdge {
					node {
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
						publishedAt
						createdAt
						updatedAt
					}
				}
			}
		}
	`;

	const input: Record<string, unknown> = {
		organizationId,
		title,
		documentType,
		classification,
	};
	if (content) {
		input.content = content;
		Object.assign(input, richTextFormatInput('contentFormat', contentFormat));
	}
	if (additionalFields.defaultApproverIds) {
		input.defaultApproverIds = additionalFields.defaultApproverIds.split(',').map(id => id.trim()).filter(Boolean);
	}
	if (additionalFields.startingVersion) {
		const match = /^(\d+)\.(\d+)$/.exec(additionalFields.startingVersion.trim());
		if (!match) {
			throw new NodeOperationError(this.getNode(), 'Starting Version must be major.minor, for example 3.2', { itemIndex });
		}
		input.startingMajor = Number(match[1]);
		input.startingMinor = Number(match[2]);
	}

	const responseData = await proboApiRequest.call(this, query, { input });

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
