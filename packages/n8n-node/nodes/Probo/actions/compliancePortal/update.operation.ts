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
		displayName: 'Appearance',
		name: 'appearance',
		type: 'collection',
		placeholder: 'Add Appearance Option',
		default: {},
		displayOptions: {
			show: {
				resource: ['compliancePortal'],
				operation: ['update'],
			},
		},
		options: [
			{
				displayName: 'Accent Color',
				name: 'accentColor',
				type: 'string',
				placeholder: '#2563eb',
				default: '',
				description: 'Brand accent hex color (#RRGGBB). Empty string clears the value.',
			},
			{
				displayName: 'Accent Focus Ring',
				name: 'accentFocusRing',
				type: 'boolean',
				default: false,
				description: 'Whether to use brand accent color for keyboard focus rings',
			},
			{
				displayName: 'Active Nav Accent',
				name: 'activeNavAccent',
				type: 'boolean',
				default: false,
				description: 'Whether to highlight the active navigation item with the accent color',
			},
			{
				displayName: 'Corner Radius',
				name: 'radius',
				type: 'options',
				options: [
					{ name: 'Default', value: 'DEFAULT' },
					{ name: 'None (Sharp)', value: 'NONE' },
					{ name: 'Small (Compact)', value: 'SMALL' },
					{ name: 'Large (Rounded)', value: 'LARGE' },
				],
				default: 'DEFAULT',
				description: 'Corner radius scale for buttons and cards',
			},
			{
				displayName: 'Custom CSS',
				name: 'customCss',
				type: 'string',
				typeOptions: {
					rows: 6,
				},
				default: '',
				description: 'Custom CSS applied to the public compliance page. Empty string clears the value.',
			},
			{
				displayName: 'Dark Accent Color',
				name: 'darkAccentColor',
				type: 'string',
				placeholder: '#609ffa',
				default: '',
				description: 'Dark mode accent hex color (#RRGGBB). Empty string clears the value.',
			},
			{
				displayName: 'Dark Background Color',
				name: 'darkBackgroundColor',
				type: 'string',
				placeholder: '#091323',
				default: '',
				description: 'Dark mode page background hex color (#RRGGBB). Empty string clears the value.',
			},
			{
				displayName: 'Dark Surface Color',
				name: 'darkSurfaceColor',
				type: 'string',
				placeholder: '#101c30',
				default: '',
				description: 'Dark mode card and header surface hex color (#RRGGBB). Empty string clears the value.',
			},
			{
				displayName: 'Dark Text Color',
				name: 'darkTextColor',
				type: 'string',
				placeholder: '#f1f6ff',
				default: '',
				description: 'Dark mode primary text hex color (#RRGGBB). Empty string clears the value.',
			},
			{
				displayName: 'Header Style',
				name: 'headerStyle',
				type: 'options',
				options: [
					{ name: 'Default', value: 'DEFAULT' },
					{ name: 'Bordered', value: 'BORDERED' },
					{ name: 'Elevated', value: 'ELEVATED' },
				],
				default: 'DEFAULT',
				description: 'Header divider treatment',
			},
			{
				displayName: 'Light Background Color',
				name: 'lightBackgroundColor',
				type: 'string',
				placeholder: '#f6f8fc',
				default: '',
				description: 'Light mode page background hex color (#RRGGBB). Empty string clears the value.',
			},
			{
				displayName: 'Light Surface Color',
				name: 'lightSurfaceColor',
				type: 'string',
				placeholder: '#ffffff',
				default: '',
				description: 'Light mode card and header surface hex color (#RRGGBB). Empty string clears the value.',
			},
			{
				displayName: 'Light Text Color',
				name: 'lightTextColor',
				type: 'string',
				placeholder: '#101a2b',
				default: '',
				description: 'Light mode primary text hex color (#RRGGBB). Empty string clears the value.',
			},
			{
				displayName: 'Neutral Palette',
				name: 'neutralPalette',
				type: 'options',
				options: [
					{ name: 'Sand (Default)', value: 'SAND' },
					{ name: 'Slate', value: 'SLATE' },
					{ name: 'Gray', value: 'GRAY' },
					{ name: 'Zinc', value: 'ZINC' },
				],
				default: 'SAND',
				description: 'Neutral surface palette for the compliance page',
			},
			{
				displayName: 'Primary Button Style',
				name: 'primaryButtonStyle',
				type: 'options',
				options: [
					{ name: 'Neutral (Default)', value: 'DEFAULT' },
					{ name: 'Brand Accent', value: 'ACCENT' },
				],
				default: 'DEFAULT',
				description: 'Style for primary action buttons',
			},
		],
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
	const appearance = this.getNodeParameter('appearance', itemIndex, {}) as Record<string, unknown>;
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
						lightBackgroundColor
						lightSurfaceColor
						lightTextColor
						darkBackgroundColor
						darkSurfaceColor
						darkTextColor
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

	const input: Record<string, unknown> = { compliancePortalId };
	if (entityName) input.entityName = entityName;
	if (description) input.description = description;
	if (websiteUrl) input.websiteUrl = websiteUrl;
	if (email) input.email = email;
	if (headquarterAddress) input.headquarterAddress = headquarterAddress;
	if (active !== undefined) input.active = active;
	if ('customCss' in appearance) {
		const css = String(appearance.customCss ?? '');
		input.customCss = css.trim().length > 0 ? css : null;
	}
	const theme: Record<string, unknown> = {};
	const clearableColorFields = [
		'accentColor',
		'darkAccentColor',
		'lightBackgroundColor',
		'lightSurfaceColor',
		'lightTextColor',
		'darkBackgroundColor',
		'darkSurfaceColor',
		'darkTextColor',
	] as const;
	for (const field of clearableColorFields) {
		if (field in appearance) {
			const val = String(appearance[field] ?? '').trim();
			theme[field] = val.length > 0 ? val : null;
		}
	}
	for (const field of ['neutralPalette', 'primaryButtonStyle', 'headerStyle', 'radius'] as const) {
		if (field in appearance && appearance[field]) {
			theme[field] = appearance[field];
		}
	}
	for (const field of ['activeNavAccent', 'accentFocusRing'] as const) {
		if (field in appearance && typeof appearance[field] === 'boolean') {
			theme[field] = appearance[field];
		}
	}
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
