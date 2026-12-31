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
		displayName: 'Cookie Category ID',
		name: 'cookieCategoryId',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['cookieBanner'],
				operation: ['createTrackerResource'],
			},
		},
		default: '',
		description: 'The ID of the cookie category',
		required: true,
	},
	{
		displayName: 'Resource Type',
		name: 'type',
		type: 'options',
		displayOptions: {
			show: {
				resource: ['cookieBanner'],
				operation: ['createTrackerResource'],
			},
		},
		options: [
			{
				name: 'Beacon',
				value: 'BEACON',
			},
			{
				name: 'Fetch',
				value: 'FETCH',
			},
			{
				name: 'Font',
				value: 'FONT',
			},
			{
				name: 'Iframe',
				value: 'IFRAME',
			},
			{
				name: 'Image',
				value: 'IMAGE',
			},
			{
				name: 'Media',
				value: 'MEDIA',
			},
			{
				name: 'Script',
				value: 'SCRIPT',
			},
			{
				name: 'Service Worker',
				value: 'SERVICE_WORKER',
			},
			{
				name: 'Stylesheet',
				value: 'STYLESHEET',
			},
		],
		default: 'SCRIPT',
		description: 'The type of the tracker resource',
		required: true,
	},
	{
		displayName: 'Origin',
		name: 'origin',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['cookieBanner'],
				operation: ['createTrackerResource'],
			},
		},
		default: '',
		description: 'The origin URL of the tracker resource (e.g. "https://cdn.example.com")',
		required: true,
	},
	{
		displayName: 'Path',
		name: 'path',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['cookieBanner'],
				operation: ['createTrackerResource'],
			},
		},
		default: '',
		description: 'The URL path of the tracker resource (e.g. "/script.js")',
		required: true,
	},
	{
		displayName: 'Display Name',
		name: 'displayName',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['cookieBanner'],
				operation: ['createTrackerResource'],
			},
		},
		default: '',
		description: 'The display name of the tracker resource',
		required: true,
	},
	{
		displayName: 'Description',
		name: 'description',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['cookieBanner'],
				operation: ['createTrackerResource'],
			},
		},
		default: '',
		description: 'The description of the tracker resource',
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const cookieCategoryId = this.getNodeParameter('cookieCategoryId', itemIndex) as string;
	const resourceType = this.getNodeParameter('type', itemIndex) as string;
	const origin = this.getNodeParameter('origin', itemIndex) as string;
	const path = this.getNodeParameter('path', itemIndex) as string;
	const displayName = this.getNodeParameter('displayName', itemIndex) as string;
	const resourceDescription = this.getNodeParameter('description', itemIndex, '') as string;

	const query = `
		mutation CreateTrackerResource($input: CreateTrackerResourceInput!) {
			createTrackerResource(input: $input) {
				trackerResourceEdge {
					node {
						id
						type
						origin
						path
						displayName
						description
						excluded
						createdAt
						updatedAt
					}
				}
				cookieBanner {
					id
					name
				}
			}
		}
	`;

	const input: Record<string, unknown> = {
		cookieCategoryId,
		type: resourceType,
		origin,
		path,
		displayName,
	};
	if (resourceDescription) input.description = resourceDescription;

	const responseData = await proboApiRequest.call(this, query, { input });

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
