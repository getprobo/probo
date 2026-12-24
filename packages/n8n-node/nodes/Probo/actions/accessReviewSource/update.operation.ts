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
import { NodeOperationError } from 'n8n-workflow';
import { proboApiRequest } from '../../GenericFunctions';

export const description: INodeProperties[] = [
	{
		displayName: 'Access Review Source ID',
		name: 'accessReviewSourceId',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['accessReviewSource'],
				operation: ['update'],
			},
		},
		default: '',
		description: 'The ID of the access review source to update',
		required: true,
	},
	{
		displayName: 'Name',
		name: 'name',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['accessReviewSource'],
				operation: ['update'],
			},
		},
		default: '',
		description: 'The new name of the access source. Leave empty to keep the current name.',
	},
	{
		displayName: 'Connector ID',
		name: 'connectorId',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['accessReviewSource'],
				operation: ['update'],
			},
		},
		default: '',
		description: 'The ID of the connector to link. Leave empty to keep the current connector.',
	},
	{
		displayName: 'Clear Connector',
		name: 'clearConnector',
		type: 'boolean',
		displayOptions: {
			show: {
				resource: ['accessReviewSource'],
				operation: ['update'],
			},
		},
		default: false,
		description: 'Whether to unlink the current connector from this source',
	},
	{
		displayName: 'CSV Data',
		name: 'csvData',
		type: 'string',
		typeOptions: {
			rows: 4,
		},
		displayOptions: {
			show: {
				resource: ['accessReviewSource'],
				operation: ['update'],
			},
		},
		default: '',
		description: 'CSV data for manual sources. Leave empty to keep the current data.',
	},
	{
		displayName: 'Clear CSV Data',
		name: 'clearCsvData',
		type: 'boolean',
		displayOptions: {
			show: {
				resource: ['accessReviewSource'],
				operation: ['update'],
			},
		},
		default: false,
		description: 'Whether to clear the stored CSV data from this source',
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const accessReviewSourceId = this.getNodeParameter('accessReviewSourceId', itemIndex) as string;
	const name = this.getNodeParameter('name', itemIndex, '') as string;
	const connectorId = this.getNodeParameter('connectorId', itemIndex, '') as string;
	const clearConnector = this.getNodeParameter('clearConnector', itemIndex, false) as boolean;
	const csvData = this.getNodeParameter('csvData', itemIndex, '') as string;
	const clearCsvData = this.getNodeParameter('clearCsvData', itemIndex, false) as boolean;

	if (clearConnector && connectorId !== '') {
		throw new NodeOperationError(
			this.getNode(),
			'Cannot set both Connector ID and Clear Connector',
			{ itemIndex },
		);
	}

	if (clearCsvData && csvData !== '') {
		throw new NodeOperationError(
			this.getNode(),
			'Cannot set both CSV Data and Clear CSV Data',
			{ itemIndex },
		);
	}

	const query = `
		mutation UpdateAccessReviewSource($input: UpdateAccessReviewSourceInput!) {
			updateAccessReviewSource(input: $input) {
				accessReviewSource {
					id
					name
					connectorId
					connectionStatus
					needsConfiguration
					selectedOrganization
					lastSuccessfulSyncAt
					nextSyncAt
					syncConsecutiveFailures
					createdAt
					updatedAt
				}
			}
		}
	`;

	const input: Record<string, string | null> = { accessReviewSourceId };
	if (name !== '') input.name = name;
	if (clearConnector) {
		input.connectorId = null;
	} else if (connectorId !== '') {
		input.connectorId = connectorId;
	}
	if (clearCsvData) {
		input.csvData = null;
	} else if (csvData !== '') {
		input.csvData = csvData;
	}

	const responseData = await proboApiRequest.call(this, query, { input });

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
