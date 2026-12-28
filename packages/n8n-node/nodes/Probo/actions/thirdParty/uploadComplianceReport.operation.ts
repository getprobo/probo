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

import type { IExecuteFunctions, INodeExecutionData, INodeProperties } from 'n8n-workflow';
import { NodeOperationError } from 'n8n-workflow';
import { proboApiMultipartRequest } from '../../GenericFunctions';
import { organizationLocator, thirdPartyLocator } from '../../locators';
import { uploadFileName } from '../../parameters';

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['thirdParty'],
		operation: ['uploadComplianceReport'],
		required: false,
		description: 'Organization to search in. Leave this empty when entering an ID.',
	}),
	thirdPartyLocator({
		resource: ['thirdParty'],
		operation: ['uploadComplianceReport'],
	}),
	{
		displayName: 'Report Name',
		name: 'reportName',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['thirdParty'],
				operation: ['uploadComplianceReport'],
			},
		},
		default: '',
		required: true,
		description: 'The name of the compliance report',
	},
	{
		displayName: 'Report Date',
		name: 'reportDate',
		type: 'dateTime',
		displayOptions: {
			show: {
				resource: ['thirdParty'],
				operation: ['uploadComplianceReport'],
			},
		},
		default: '',
		required: true,
		description: 'The date of the compliance report',
	},
	{
		displayName: 'Input Data Field Name',
		name: 'binaryPropertyName',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['thirdParty'],
				operation: ['uploadComplianceReport'],
			},
		},
		default: 'data',
		required: true,
		description: 'The name of the input field containing the compliance report file',
	},
	{
		displayName: 'Valid Until',
		name: 'validUntil',
		type: 'dateTime',
		displayOptions: {
			show: {
				resource: ['thirdParty'],
				operation: ['uploadComplianceReport'],
			},
		},
		default: '',
		description: 'The expiration date of the compliance report. Leave empty for no expiration date.',
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const thirdPartyId = this.getNodeParameter('thirdPartyId', itemIndex, '', { extractValue: true }) as string;
	const reportName = this.getNodeParameter('reportName', itemIndex) as string;
	const reportDateRaw = this.getNodeParameter('reportDate', itemIndex) as string;
	const binaryPropertyName = this.getNodeParameter('binaryPropertyName', itemIndex) as string;
	const validUntilRaw = this.getNodeParameter('validUntil', itemIndex, '') as string;

	const reportDate = new Date(reportDateRaw);
	if (Number.isNaN(reportDate.getTime())) {
		throw new NodeOperationError(this.getNode(), 'Invalid Report Date', { itemIndex });
	}

	const input: Record<string, unknown> = {
		thirdPartyId,
		reportName,
		reportDate: reportDate.toISOString(),
		file: null,
	};

	if (validUntilRaw) {
		const validUntil = new Date(validUntilRaw);
		if (Number.isNaN(validUntil.getTime())) {
			throw new NodeOperationError(this.getNode(), 'Invalid Valid Until date', { itemIndex });
		}
		input.validUntil = validUntil.toISOString();
	}

	const binaryData = this.helpers.assertBinaryData(itemIndex, binaryPropertyName);
	const fileBuffer = await this.helpers.getBinaryDataBuffer(itemIndex, binaryPropertyName);
	const fileName = uploadFileName.call(this, binaryData, 'compliance-report', itemIndex);
	const mimeType = binaryData.mimeType || 'application/octet-stream';

	const query = `
		mutation UploadThirdPartyComplianceReport($input: UploadThirdPartyComplianceReportInput!) {
			uploadThirdPartyComplianceReport(input: $input) {
				thirdPartyComplianceReportEdge {
					node {
						id
						reportDate
						validUntil
						reportName
						file {
							id
							fileName
							mimeType
							size
							downloadUrl
						}
						createdAt
						updatedAt
					}
				}
			}
		}
	`;

	const responseData = await proboApiMultipartRequest.call(
		this,
		query,
		{ input },
		'variables.input.file',
		fileBuffer,
		fileName,
		mimeType,
	);

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
