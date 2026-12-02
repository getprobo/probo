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
import { richTextFormatField, richTextFormatInput, type RichTextFormat } from '../../richTextFormat';

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['document'],
		operation: ['update'],
		required: false,
		description: 'Organization to search documents in. Leave this empty when entering a document ID.',
	}),
	documentLocator({
		resource: ['document'],
		operation: ['update'],
		description: 'The ID of the document to update',
	}),
	{
		displayName: 'Update Fields',
		name: 'updateFields',
		type: 'collection',
		placeholder: 'Add Field',
		default: {},
		displayOptions: {
			show: {
				resource: ['document'],
				operation: ['update'],
			},
		},
		options: [
			{
				displayName: 'Classification',
				name: 'classification',
				type: 'options',
				options: [
					{ name: 'Confidential', value: 'CONFIDENTIAL' },
					{ name: 'Internal', value: 'INTERNAL' },
					{ name: 'Public', value: 'PUBLIC' },
					{ name: 'Secret', value: 'SECRET' },
				],
				default: 'INTERNAL',
				description: 'The classification of the document. Updating it edits the current draft version, creating one from the latest published version if none exists.',
			},
			{
				displayName: 'Content',
				name: 'content',
				type: 'string',
				typeOptions: {
					rows: 6,
				},
				default: '',
				description: 'The body of the document in the Content Format. As ProseMirror JSON, an image node sets fileId from an attachment upload and a file node sets fileId, fileName, mimeType, and size. Updating it edits the current draft version, creating one from the latest published version if none exists.',
			},
			richTextFormatField({
				name: 'contentFormat',
				displayName: 'Content Format',
				default: 'PROSEMIRROR_JSON',
			}),
			{
				displayName: 'Default Approver IDs',
				name: 'defaultApproverIds',
				type: 'string',
				default: '',
				description: 'Comma-separated list of default approver profile IDs',
			},
			{
				displayName: 'Document Type',
				name: 'documentType',
				type: 'options',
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
				description: 'The type of the document. Updating it edits the current draft version, creating one from the latest published version if none exists.',
			},
			{
				displayName: 'Title',
				name: 'title',
				type: 'string',
				default: '',
				description: 'The title of the document. Updating it edits the current draft version, creating one from the latest published version if none exists.',
			},
		],
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const documentId = this.getNodeParameter('documentId', itemIndex, '', { extractValue: true }) as string;
	const updateFields = this.getNodeParameter('updateFields', itemIndex, {}) as {
		title?: string;
		content?: string;
		contentFormat?: RichTextFormat;
		classification?: string;
		documentType?: string;
		defaultApproverIds?: string;
	};

	const query = `
		mutation UpdateDocument($input: UpdateDocumentInput!) {
			updateDocument(input: $input) {
				document {
					id
					status
					currentPublishedMajor
					currentPublishedMinor
					archivedAt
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
					publishedAt
					createdAt
					updatedAt
				}
			}
		}
	`;

	const input: Record<string, unknown> = { id: documentId };
	if (updateFields.title !== undefined && updateFields.title !== '') input.title = updateFields.title;
	if (updateFields.content !== undefined && updateFields.content !== '') {
		input.content = updateFields.content;
		Object.assign(input, richTextFormatInput('contentFormat', updateFields.contentFormat ?? 'PROSEMIRROR_JSON'));
	}
	if (updateFields.classification !== undefined) input.classification = updateFields.classification;
	if (updateFields.documentType !== undefined) input.documentType = updateFields.documentType;
	if (updateFields.defaultApproverIds !== undefined && updateFields.defaultApproverIds !== '') {
		input.defaultApproverIds = updateFields.defaultApproverIds.split(',').map(id => id.trim()).filter(Boolean);
	}

	const responseData = await proboApiRequest.call(this, query, { input });

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
