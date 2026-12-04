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
import { proboApiMultipartRequest, toPeriod } from '../../GenericFunctions';
import { organizationLocator, thirdPartyLocator } from '../../locators';

const agreementTypes = [
	{ name: 'Amendment', value: 'AMENDMENT' },
	{ name: 'Annex', value: 'ANNEX' },
	{ name: 'Business Associate Agreement', value: 'BUSINESS_ASSOCIATE' },
	{ name: 'Data Privacy Agreement', value: 'DATA_PRIVACY' },
	{ name: 'Master Service Agreement', value: 'MASTER_SERVICE' },
	{ name: 'Non-Disclosure Agreement', value: 'NON_DISCLOSURE' },
	{ name: 'Order Form', value: 'ORDER_FORM' },
	{ name: 'Other', value: 'OTHER' },
	{ name: 'Service Level Agreement', value: 'SERVICE_LEVEL' },
	{ name: 'Statement of Work', value: 'STATEMENT_OF_WORK' },
	{ name: 'Terms (CGV/CGU)', value: 'TERMS' },
];

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['thirdParty'],
		operation: ['uploadAgreement'],
		required: false,
		description: 'Organization to search in. Leave this empty when entering an ID.',
	}),
	thirdPartyLocator({
		resource: ['thirdParty'],
		operation: ['uploadAgreement'],
	}),
	{
		displayName: 'Title',
		name: 'title',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['thirdParty'],
				operation: ['uploadAgreement'],
			},
		},
		default: '',
		description: 'Title of the agreement. Leave empty to use the name of the selected type.',
	},
	{
		displayName: 'Type',
		name: 'agreementType',
		type: 'options',
		displayOptions: {
			show: {
				resource: ['thirdParty'],
				operation: ['uploadAgreement'],
			},
		},
		options: agreementTypes,
		default: 'OTHER',
		required: true,
		description: 'Kind of agreement',
	},
	{
		displayName: 'Input Data Field Name',
		name: 'binaryPropertyName',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['thirdParty'],
				operation: ['uploadAgreement'],
			},
		},
		default: 'data',
		required: true,
		description: 'The name of the input field containing the PDF file',
	},
	{
		displayName: 'Valid From',
		name: 'validFrom',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['thirdParty'],
				operation: ['uploadAgreement'],
			},
		},
		default: '',
		description: 'Start of the validity period (ISO 8601). Leave empty for no start date.',
	},
	{
		displayName: 'Valid Until',
		name: 'validUntil',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['thirdParty'],
				operation: ['uploadAgreement'],
			},
		},
		default: '',
		description: 'End of the validity period (ISO 8601). Leave empty for no end date.',
	},
	{
		displayName: 'Additional Fields',
		name: 'additionalFields',
		type: 'collection',
		placeholder: 'Add Field',
		default: {},
		displayOptions: {
			show: {
				resource: ['thirdParty'],
				operation: ['uploadAgreement'],
			},
		},
		options: [
			{
				displayName: 'Auto-Renew',
				name: 'autoRenew',
				type: 'boolean',
				default: false,
				description: 'Whether the agreement renews at the end of its validity period unless notice is given',
			},
			{
				displayName: 'Notice Period (Days)',
				name: 'noticePeriodDays',
				type: 'string',
				default: '',
				description: 'Days of notice needed before the end of the validity period, from 0 to 3650. Leave empty for no notice period.',
			},
		],
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const thirdPartyId = this.getNodeParameter('thirdPartyId', itemIndex, '', { extractValue: true }) as string;
	const agreementType = this.getNodeParameter('agreementType', itemIndex) as string;
	const title =
		(this.getNodeParameter('title', itemIndex, '') as string) ||
		(agreementTypes.find((type) => type.value === agreementType)?.name ?? agreementType);
	const binaryPropertyName = this.getNodeParameter('binaryPropertyName', itemIndex) as string;
	const validFrom = this.getNodeParameter('validFrom', itemIndex, '') as string;
	const validUntil = this.getNodeParameter('validUntil', itemIndex, '') as string;
	const additionalFields = this.getNodeParameter('additionalFields', itemIndex, {}) as {
		autoRenew?: boolean;
		noticePeriodDays?: string;
	};

	const binaryData = this.helpers.assertBinaryData(itemIndex, binaryPropertyName);
	const fileBuffer = await this.helpers.getBinaryDataBuffer(itemIndex, binaryPropertyName);
	const fileName = binaryData.fileName || 'agreement.pdf';
	const mimeType = binaryData.mimeType || 'application/pdf';

	if (mimeType !== 'application/pdf' && !fileName.toLowerCase().endsWith('.pdf')) {
		throw new NodeOperationError(this.getNode(), 'Third party agreements accept PDF files only');
	}

	const query = `
		mutation UploadThirdPartyAgreement($input: UploadThirdPartyAgreementInput!) {
			uploadThirdPartyAgreement(input: $input) {
				thirdPartyAgreementEdge {
					node {
						id
						title
						type
						validity {
							start
							end
						}
						autoRenew
						noticePeriodDays
						noticeDeadline
						file {
							fileName
							downloadUrl
						}
						createdAt
						updatedAt
					}
				}
			}
		}
	`;

	const input: Record<string, unknown> = {
		thirdPartyId,
		title,
		type: agreementType,
		file: null,
	};
	const validity = toPeriod(validFrom, validUntil);
	if (validity) {
		input.validity = validity;
	}
	if (additionalFields.autoRenew !== undefined) {
		input.autoRenew = additionalFields.autoRenew;
	}
	const noticePeriodDays = additionalFields.noticePeriodDays?.trim() ?? '';
	if (noticePeriodDays !== '') {
		if (!/^\d+$/.test(noticePeriodDays) || Number(noticePeriodDays) > 3650) {
			throw new NodeOperationError(this.getNode(), 'Notice Period (Days) must be a whole number of days from 0 to 3650');
		}
		input.noticePeriodDays = Number(noticePeriodDays);
	}

	const responseData = await proboApiMultipartRequest.call(
		this,
		query,
		{ input },
		'variables.input.file',
		fileBuffer,
		fileName,
		mimeType === 'application/pdf' ? mimeType : 'application/pdf',
	);

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
