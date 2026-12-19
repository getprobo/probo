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
import { compliancePortalLocator, organizationLocator } from '../../locators';

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['compliancePortal'],
		operation: ['update'],
		required: false,
		description: 'Organization to search in. Leave this empty when entering an ID.',
	}),
	compliancePortalLocator({
		resource: ['compliancePortal'],
		operation: ['update'],
	}),
	{
		displayName: 'Active',
		name: 'active',
		type: 'boolean',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['update'],
			},
		},
		default: false,
		description: 'Whether the compliance portal is active',
	},
	{
		displayName: 'Search Engine Indexing',
		name: 'searchEngineIndexing',
		type: 'options',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['update'],
			},
		},
		options: [
			{
				name: '(Unchanged)',
				value: '',
			},
			{
				name: 'Indexable',
				value: 'INDEXABLE',
			},
			{
				name: 'Not Indexable',
				value: 'NOT_INDEXABLE',
			},
		],
		default: '',
		description: 'Whether search engines should index the compliance portal',
	},
	{
		displayName: 'Rights Requests Enabled',
		name: 'rightsRequestsEnabled',
		type: 'options',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['update'],
			},
		},
		options: [
			{
				name: '(Unchanged)',
				value: '',
			},
			{
				name: 'Enabled',
				value: 'true',
			},
			{
				name: 'Disabled',
				value: 'false',
			},
		],
		default: '',
		description: 'Whether visitors can submit rights requests on the compliance portal',
	},
	{
		displayName: 'Entity Name',
		name: 'entityName',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['update'],
			},
		},
		default: '',
		description: 'The entity name shown on the public compliance page',
	},
	{
		displayName: 'Description',
		name: 'description',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['update'],
			},
		},
		default: '',
		description: 'The description shown on the compliance page',
	},
	{
		displayName: 'Website URL',
		name: 'websiteUrl',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['update'],
			},
		},
		default: '',
		description: 'The website URL shown on the compliance page',
	},
	{
		displayName: 'Email',
		name: 'email',
		type: 'string',
		placeholder: 'name@example.com',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['update'],
			},
		},
		default: '',
		description: 'The contact email shown on the compliance page',
	},
	{
		displayName: 'Headquarter Address',
		name: 'headquarterAddress',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['update'],
			},
		},
		default: '',
		description: 'The headquarter address shown on the compliance page',
	},
	{
		displayName: 'Neutral Palette',
		name: 'neutralPalette',
		type: 'options',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['update'],
			},
		},
		options: [
			{ name: '(Unchanged)', value: '' },
			{ name: 'Sand (Default)', value: 'SAND' },
			{ name: 'Slate', value: 'SLATE' },
			{ name: 'Gray', value: 'GRAY' },
			{ name: 'Zinc', value: 'ZINC' },
		],
		default: '',
		description: 'Neutral surface palette for the compliance page',
	},
	{
		displayName: 'Accent Color',
		name: 'accentColor',
		type: 'string',
		placeholder: '#2563eb',
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['update'],
			},
		},
		default: '',
		description: 'Brand accent hex color (#RRGGBB) for the compliance page',
	},
	{
		displayName: 'Custom CSS',
		name: 'customCss',
		type: 'string',
		typeOptions: {
			rows: 6,
		},
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['update'],
			},
		},
		default: '',
		description: 'Custom CSS applied to the public compliance page',
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const compliancePortalId = this.getNodeParameter('compliancePortalId', itemIndex, '', { extractValue: true }) as string;
	const active = this.getNodeParameter('active', itemIndex) as boolean | undefined;
	const searchEngineIndexing = this.getNodeParameter('searchEngineIndexing', itemIndex, '') as string;
	const rightsRequestsEnabled = this.getNodeParameter('rightsRequestsEnabled', itemIndex, '') as string;
	const description = this.getNodeParameter('description', itemIndex, '') as string;
	const websiteUrl = this.getNodeParameter('websiteUrl', itemIndex, '') as string;
	const email = this.getNodeParameter('email', itemIndex, '') as string;
	const headquarterAddress = this.getNodeParameter('headquarterAddress', itemIndex, '') as string;
	const neutralPalette = this.getNodeParameter('neutralPalette', itemIndex, '') as string;
	const accentColor = this.getNodeParameter('accentColor', itemIndex, '') as string;
	const customCss = this.getNodeParameter('customCss', itemIndex, '') as string;
	const entityName = this.getNodeParameter('entityName', itemIndex, '') as string;

	const query = `
		mutation UpdateCompliancePortal($input: UpdateCompliancePortalInput!) {
			updateCompliancePortal(input: $input) {
				compliancePortal {
					id
					active
					searchEngineIndexing
					capabilities { rightsRequests }
					theme {
						neutralPalette
						accentColor
						darkAccentColor
						primaryButtonStyle
						headerStyle
						activeNavAccent
						accentFocusRing
						radius
					}
					entityName
					description
					websiteUrl
					email
					headquarterAddress
					customCss
					createdAt
					updatedAt
				}
			}
		}
	`;

	const input: Record<string, unknown> = {
		compliancePortalId,
		entityName,
		description,
		websiteUrl,
		email,
		headquarterAddress,
	};
	if (active !== undefined) input.active = active;
	if (customCss) input.customCss = customCss;
	const theme: Record<string, unknown> = {};
	if (neutralPalette) theme.neutralPalette = neutralPalette;
	if (accentColor) theme.accentColor = accentColor;
	if (Object.keys(theme).length > 0) input.theme = theme;
	if (searchEngineIndexing) input.searchEngineIndexing = searchEngineIndexing;
	if (rightsRequestsEnabled === 'true') input.capabilities = { rightsRequests: true };
	if (rightsRequestsEnabled === 'false') input.capabilities = { rightsRequests: false };

	const responseData = await proboApiRequest.call(this, query, { input });

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
