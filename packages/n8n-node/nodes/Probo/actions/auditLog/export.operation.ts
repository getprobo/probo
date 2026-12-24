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

import {
	NodeOperationError,
	type INodeProperties,
	type IExecuteFunctions,
	type INodeExecutionData,
} from 'n8n-workflow';
import { organizationLocator } from '../../locators';
import { proboApiRequest } from '../../GenericFunctions';

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['auditLog'],
		operation: ['export'],
	}),
	{
		displayName: 'From Time',
		name: 'fromTime',
		type: 'dateTime',
		displayOptions: {
			show: {
				resource: ['auditLog'],
				operation: ['export'],
			},
		},
		default: '',
		description: 'Start of the export time range in ISO 8601 format',
		required: true,
	},
	{
		displayName: 'To Time',
		name: 'toTime',
		type: 'dateTime',
		displayOptions: {
			show: {
				resource: ['auditLog'],
				operation: ['export'],
			},
		},
		default: '',
		description: 'End of the export time range in ISO 8601 format',
		required: true,
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const organizationId = this.getNodeParameter('organizationId', itemIndex, '', {
		extractValue: true,
	}) as string;
	const fromTimeRaw = this.getNodeParameter('fromTime', itemIndex) as string;
	const toTimeRaw = this.getNodeParameter('toTime', itemIndex) as string;

	const fromDate = new Date(fromTimeRaw);
	if (Number.isNaN(fromDate.getTime())) {
		throw new NodeOperationError(this.getNode(), 'Invalid From Time', { itemIndex });
	}
	const toDate = new Date(toTimeRaw);
	if (Number.isNaN(toDate.getTime())) {
		throw new NodeOperationError(this.getNode(), 'Invalid To Time', { itemIndex });
	}

	const query = `
		mutation RequestAuditLogExport($input: RequestAuditLogExportInput!) {
			requestAuditLogExport(input: $input) {
				exportJobId
			}
		}
	`;

	const responseData = await proboApiRequest.call(this, query, {
		input: {
			organizationId,
			fromTime: fromDate.toISOString(),
			toTime: toDate.toISOString(),
		},
	});

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
