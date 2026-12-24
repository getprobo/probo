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

import {
	NodeApiError,
	NodeConnectionTypes,
	NodeOperationError,
	type IExecuteFunctions,
	type INodeExecutionData,
	type INodeType,
	type INodeTypeDescription,
} from 'n8n-workflow';
import {
	getAllResourceOperations,
	getAllResourceFields,
	getExecuteFunction,
} from './actions';
import { getAccessReviewSources } from './actions/accessReview/loadAccessReviewSourceOptions';
import {
	getAPIKeyConnectorProviders,
	getClientCredentialsConnectorProviders,
} from './actions/connector/loadConnectorProviderOptions';
import {
	searchAccessReviewCampaigns,
	searchAssets,
	searchAudits,
	searchCompliancePortals,
	searchControls,
	searchCookieBanners,
	searchDocumentVersions,
	searchDocuments,
	searchFrameworks,
	searchInternalControls,
	searchOrganizations,
	searchPeople,
	searchRisks,
	searchTasks,
	searchThirdParties,
} from './locators';

function nodeErrorForItem(
	this: IExecuteFunctions,
	error: unknown,
	itemIndex: number,
): NodeApiError | NodeOperationError {
	if (error instanceof NodeApiError || error instanceof NodeOperationError) {
		error.context.itemIndex = itemIndex;
		return error;
	}

	const cause = error instanceof Error ? error : new Error(String(error));
	return new NodeOperationError(this.getNode(), cause, {
		itemIndex,
		level: 'error',
	});
}

export class Probo implements INodeType {
	description: INodeTypeDescription = {
		displayName: 'Probo',
		name: 'probo',
		icon: { light: 'file:../../icons/probo-light.svg', dark: 'file:../../icons/probo.svg' },
		group: ['input'],
		version: 1,
		subtitle: '={{$parameter["resource"]}} / {{$parameter["operation"]}}',
		description: 'Consume data from the Probo API',
		defaults: {
			name: 'Probo',
		},
		usableAsTool: true,
		inputs: [NodeConnectionTypes.Main],
		outputs: [NodeConnectionTypes.Main],
		credentials: [
			{
				name: 'proboApi',
				required: true,
				displayOptions: {
					show: {
						authentication: ['apiKey'],
					},
				},
			},
		],
		properties: [
			{
				displayName: 'Authentication',
				name: 'authentication',
				type: 'options',
				options: [
					{
						name: 'Access Token',
						value: 'apiKey',
					},
				],
				default: 'apiKey',
			},
			{
				displayName: 'Resource',
				name: 'resource',
				type: 'options',
				noDataExpression: true,
				options: [
					{
						name: 'Access Inventory',
						value: 'accessInventory',
						description:
							'Browse live access inventory grants, principals, resources, and change events',
					},
					{
						name: 'Access Review',
						value: 'accessReview',
						description: 'Manage access review campaigns',
					},
					{
						name: 'Access Review Source',
						value: 'accessReviewSource',
						description: 'Manage access review sources',
					},
					{
						name: 'AI System',
						value: 'aiSystem',
						description: 'Manage AI systems',
					},
					{
						name: 'Asset',
						value: 'asset',
						description: 'Manage assets',
					},
					{
						name: 'Asset Change Event',
						value: 'assetChangeEvent',
						description: 'List asset change events',
					},
					{
						name: 'Attachment',
						value: 'attachment',
						description: 'Upload a file for rich text',
					},
					{
						name: 'Audit',
						value: 'audit',
						description: 'Manage audits',
					},
					{
						name: 'Audit Log',
						value: 'auditLog',
						description: 'View audit log entries',
					},
					{
						name: 'Audit Program',
						value: 'auditProgram',
						description: 'Manage audit programs (certificate cycles)',
					},
					{
						name: 'Business Function',
						value: 'businessFunction',
						description: 'Manage business functions',
					},
					{
						name: 'Compliance Portal',
						value: 'compliancePortal',
						description: 'Manage compliance portal',
					},
					{
						name: 'Connector',
						value: 'connector',
						description: 'Manage connectors and connector accounts',
					},
					{
						name: 'Connector Health Event',
						value: 'connectorHealthEvent',
						description: 'Read background connector health probe results',
					},
					{
						name: 'Control',
						value: 'control',
						description: 'Manage controls',
					},
					{
						name: 'Cookie Banner',
						value: 'cookieBanner',
						description: 'Manage cookie banners',
					},
					{
						name: 'Cookie Category',
						value: 'cookieCategory',
						description: 'Manage cookie categories',
					},
					{
						name: 'Cookie Consent Record',
						value: 'cookieConsentRecord',
						description: 'View cookie consent records',
					},
					{
						name: 'Data',
						value: 'datum',
						description: 'Manage data',
					},
					{
						name: 'Device',
						value: 'device',
						description: 'Manage ITAM devices',
					},
					{
						name: 'Document',
						value: 'document',
						description: 'Manage documents, versions, and signatures',
					},
					{
						name: 'Document Comment',
						value: 'documentComment',
						description: 'Comment on a live document',
					},
					{
						name: 'Document Suggestion',
						value: 'documentSuggestion',
						description: 'Suggest and review document redlines',
					},
					{
						name: 'DPIA',
						value: 'dpia',
						description: 'Manage data protection impact assessments',
					},
					{
						name: 'Employee Portal',
						value: 'employeePortal',
						description: 'Manage employee portals',
					},
					{
						name: 'Evidence',
						value: 'evidence',
						description: 'Manage evidences',
					},
					{
						name: 'Execute',
						value: 'execute',
						description: 'Execute a GraphQL query or mutation',
					},
					{
						name: 'Finding',
						value: 'finding',
						description: 'Manage findings',
					},
					{
						name: 'Framework',
						value: 'framework',
						description: 'Manage frameworks',
					},
					{
						name: 'Internal Control',
						value: 'internalControl',
						description: 'Manage internal controls',
					},
					{
						name: 'Mailing List',
						value: 'mailingList',
						description: 'Manage mailing lists',
					},
					{
						name: 'Mitigation',
						value: 'mitigation',
						description: 'Manage mitigations',
					},
					{
						name: 'Obligation',
						value: 'obligation',
						description: 'Manage obligations',
					},
					{
						name: 'Organization',
						value: 'organization',
						description: 'Manage organizations',
					},
					{
						name: 'Organization Context',
						value: 'organizationContext',
						description: 'Manage organization context',
					},
					{
						name: 'Processing Activity',
						value: 'processingActivity',
						description: 'Manage processing activities',
					},
					{
						name: 'Resource Alias',
						value: 'resourceAlias',
						description: 'Manage resource aliases',
					},
					{
						name: 'Rights Request',
						value: 'rightsRequest',
						description: 'Manage rights requests',
					},
					{
						name: 'Risk',
						value: 'risk',
						description: 'Manage risks',
					},
					{
						name: 'Risk Analysis',
						value: 'riskAnalysis',
						description: 'Manage risk analyses',
					},
					{
						name: 'Statement of Applicability',
						value: 'statementOfApplicability',
						description: 'Manage statements of applicability',
					},
					{
						name: 'Tag',
						value: 'tag',
						description: 'Manage tags',
					},
					{
						name: 'Task',
						value: 'task',
						description: 'Manage tasks',
					},
					{
						name: 'Task Activity',
						value: 'taskActivity',
						description: 'List task activities',
					},
					{
						name: 'Task Comment',
						value: 'taskComment',
						description: 'Manage task comments',
					},
					{
						name: 'Third Party',
						value: 'thirdParty',
						description: 'Manage third parties',
					},
					{
						name: 'TIA',
						value: 'tia',
						description: 'Manage transfer impact assessments',
					},
					{
						name: 'Tracker Pattern',
						value: 'trackerPattern',
						description: 'Manage tracker patterns',
					},
					{
						name: 'Treatment Plan',
						value: 'treatmentPlan',
						description: 'Manage treatment plans linked to findings and tasks',
					},
					{
						name: 'User',
						value: 'user',
						description: 'Manage organization users (profiles)',
					},
					{
						name: 'Webhook',
						value: 'webhook',
						description: 'Manage webhook subscriptions',
					},
				],
				default: 'execute',
			},
			...getAllResourceOperations(),
			...getAllResourceFields(),
		],
	};

	async execute(this: IExecuteFunctions): Promise<INodeExecutionData[][]> {
		const items = this.getInputData();
		const returnData: INodeExecutionData[] = [];

		for (let i = 0; i < items.length; i++) {
			try {
				const resource = this.getNodeParameter('resource', i) as string;
				const operation = this.getNodeParameter('operation', i, 'execute') as string;

				const executeFunction = getExecuteFunction(resource, operation);
				const result = await executeFunction.call(this, i);
				if (Array.isArray(result)) {
					returnData.push(...result);
				} else {
					returnData.push(result);
				}
			} catch (error) {
				const nodeError = nodeErrorForItem.call(this, error, i);
				if (this.continueOnFail()) {
					returnData.push({
						json: { error: nodeError.message },
						error: nodeError,
						pairedItem: { item: i },
					});
					continue;
				}
				throw nodeError;
			}
		}

		return [returnData];
	}

	methods = {
		loadOptions: {
			getAccessReviewSources,
			getAPIKeyConnectorProviders,
			getClientCredentialsConnectorProviders,
		},
		listSearch: {
			searchAccessReviewCampaigns,
			searchAssets,
			searchAudits,
			searchCompliancePortals,
			searchControls,
			searchCookieBanners,
			searchDocumentVersions,
			searchDocuments,
			searchFrameworks,
			searchInternalControls,
			searchOrganizations,
			searchPeople,
			searchRisks,
			searchTasks,
			searchThirdParties,
		},
	};
}
