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
import { proboApiRequest } from '../../GenericFunctions';

function splitList(value: string): string[] {
	return value
		.split(',')
		.map(item => item.trim())
		.filter(item => item.length > 0);
}

export const description: INodeProperties[] = [
	{
		displayName: 'Resource ID',
		name: 'resourceId',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['tag'],
				operation: ['apply'],
			},
		},
		default: '',
		description: 'ID of the resource whose tags change',
		required: true,
	},
	{
		displayName: 'Organization ID',
		name: 'organizationId',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['tag'],
				operation: ['apply'],
			},
		},
		default: '',
		description: 'Organization that owns tags created by this call',
		required: true,
	},
	{
		displayName: 'Attach Tag IDs',
		name: 'attachTagIds',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['tag'],
				operation: ['apply'],
			},
		},
		default: '',
		description: 'Tag IDs to attach. Separate IDs with commas. A tag that is already attached is left in place.',
	},
	{
		displayName: 'Detach Tag IDs',
		name: 'detachTagIds',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['tag'],
				operation: ['apply'],
			},
		},
		default: '',
		description: 'Tag IDs to detach. Separate IDs with commas.',
	},
	{
		displayName: 'Create Names',
		name: 'createNames',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['tag'],
				operation: ['apply'],
			},
		},
		default: '',
		description: 'Tag names to create, or reuse when the name already exists, and attach. Separate names with commas.',
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const resourceId = this.getNodeParameter('resourceId', itemIndex) as string;
	const organizationId = this.getNodeParameter('organizationId', itemIndex) as string;
	const attachTagIds = splitList(this.getNodeParameter('attachTagIds', itemIndex) as string);
	const detachTagIds = splitList(this.getNodeParameter('detachTagIds', itemIndex) as string);
	const createNames = splitList(this.getNodeParameter('createNames', itemIndex) as string);

	const query = `
		mutation ApplyTagChanges($input: ApplyTagChangesInput!) {
			applyTagChanges(input: $input) {
				attachedTags {
					id
					name
					color
				}
				detachedTags {
					id
					name
				}
				createdTags {
					id
					name
					color
				}
			}
		}
	`;

	const responseData = await proboApiRequest.call(this, query, {
		input: {
			resourceId,
			organizationId,
			attachTagIds,
			detachTagIds,
			createNames,
		},
	});

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
