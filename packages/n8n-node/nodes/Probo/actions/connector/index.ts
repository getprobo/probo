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

import type { INodeProperties } from 'n8n-workflow';
import * as createApiKeyOp from './createApiKey.operation';
import * as createAwsOp from './createAws.operation';
import * as createAzureOp from './createAzure.operation';
import * as createClientCredentialsOp from './createClientCredentials.operation';
import * as createGcpOp from './createGcp.operation';
import * as createOrgOp from './createOrg.operation';
import * as configureOrganizationOp from './configureOrganization.operation';
import * as deleteOp from './delete.operation';
import * as disableAccountOp from './disableAccount.operation';
import * as discoverOp from './discover.operation';
import * as enableOp from './enable.operation';
import * as getOp from './get.operation';
import * as getAllOp from './getAll.operation';
import * as updateOp from './update.operation';
import * as updateApiKeyOp from './updateApiKey.operation';

export const description: INodeProperties[] = [
	{
		displayName: 'Operation',
		name: 'operation',
		type: 'options',
		noDataExpression: true,
		displayOptions: {
			show: {
				resource: ['connector'],
			},
		},
		options: [
			{
				name: 'Configure Organization',
				value: 'configureOrganization',
				description: 'Select the provider organization for a connector',
				action: 'Configure a connector organization',
			},
			{
				name: 'Create API Key',
				value: 'createApiKey',
				description: 'Create an API-key connector that needs no extra setting',
				action: 'Create an API key connector',
			},
			{
				name: 'Create AWS Workload Identity Federation',
				value: 'createAwsWorkloadIdentity',
				description: 'Create an AWS workload-identity connector',
				action: 'Create an AWS workload identity connector',
			},
			{
				name: 'Create Azure Workload Identity Federation',
				value: 'createAzureWorkloadIdentity',
				description: 'Create an Azure workload-identity connector',
				action: 'Create an azure workload identity connector',
			},
			{
				name: 'Create Client Credentials',
				value: 'createClientCredentials',
				description: 'Create a client-credentials connector that needs no extra setting',
				action: 'Create a client credentials connector',
			},
			{
				name: 'Create GCP Workload Identity Federation',
				value: 'createGcpWorkloadIdentity',
				description: 'Create a GCP workload-identity connector',
				action: 'Create a GCP workload identity connector',
			},
			{
				name: 'Create Organization Connector (Deprecated)',
				value: 'createOrg',
				description: 'Create an organization-scoped workload-identity connector',
				action: 'Create an organization connector',
			},
			{
				name: 'Delete',
				value: 'delete',
				description: 'Delete a connector',
				action: 'Delete a connector',
			},
			{
				name: 'Disable Account',
				value: 'disableAccount',
				description: 'Disable a connector account',
				action: 'Disable a connector account',
			},
			{
				name: 'Discover Accounts',
				value: 'discover',
				description: 'Discover accounts under a connector',
				action: 'Discover connector accounts',
			},
			{
				name: 'Enable Accounts',
				value: 'enable',
				description: 'Enable discovered connector accounts',
				action: 'Enable connector accounts',
			},
			{
				name: 'Get',
				value: 'get',
				description: 'Get a connector',
				action: 'Get a connector',
			},
			{
				name: 'Get Many',
				value: 'getAll',
				description: 'Get many connectors',
				action: 'Get many connectors',
			},
			{
				name: 'Update',
				value: 'update',
				description: 'Rename a connector',
				action: 'Rename a connector',
			},
			{
				name: 'Update API Key',
				value: 'updateApiKey',
				description: 'Replace the API key stored on a connector',
				action: 'Replace a connector API key',
			},
		],
		default: 'getAll',
	},
	...createApiKeyOp.description,
	...createClientCredentialsOp.description,
	...createAwsOp.description,
	...createGcpOp.description,
	...createAzureOp.description,
	...createOrgOp.description,
	...configureOrganizationOp.description,
	...deleteOp.description,
	...disableAccountOp.description,
	...discoverOp.description,
	...enableOp.description,
	...getOp.description,
	...getAllOp.description,
	...updateOp.description,
	...updateApiKeyOp.description,
];

export {
	createApiKeyOp as createApiKey,
	createClientCredentialsOp as createClientCredentials,
	createAwsOp as createAwsWorkloadIdentity,
	createGcpOp as createGcpWorkloadIdentity,
	createAzureOp as createAzureWorkloadIdentity,
	createOrgOp as createOrg,
	configureOrganizationOp as configureOrganization,
	deleteOp as delete,
	disableAccountOp as disableAccount,
	discoverOp as discover,
	enableOp as enable,
	getOp as get,
	getAllOp as getAll,
	updateOp as update,
	updateApiKeyOp as updateApiKey,
};
