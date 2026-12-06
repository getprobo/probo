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
import { proboApiRequest, toPeriod } from '../../GenericFunctions';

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
	{
		displayName: 'Agreement ID',
		name: 'agreementId',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['thirdParty'],
				operation: ['updateAgreement'],
			},
		},
		default: '',
		required: true,
		description: 'The ID of the third party agreement to update',
	},
	{
		displayName: 'Title',
		name: 'title',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['thirdParty'],
				operation: ['updateAgreement'],
			},
		},
		default: '',
		description: 'Title of the agreement. Leave empty to keep the current title.',
	},
	{
		displayName: 'Type',
		name: 'agreementType',
		type: 'options',
		displayOptions: {
			show: {
				resource: ['thirdParty'],
				operation: ['updateAgreement'],
			},
		},
		options: [{ name: 'Keep Current', value: '' }, ...agreementTypes],
		default: '',
		description: 'Kind of agreement. Keep current to leave it unchanged.',
	},
	{
		displayName: 'Valid From',
		name: 'validFrom',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['thirdParty'],
				operation: ['updateAgreement'],
			},
		},
		default: '',
		description: 'Start of the validity period (ISO 8601). Leave empty to keep the current date.',
	},
	{
		displayName: 'Valid Until',
		name: 'validUntil',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['thirdParty'],
				operation: ['updateAgreement'],
			},
		},
		default: '',
		description: 'End of the validity period (ISO 8601). Leave empty to keep the current date.',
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
				operation: ['updateAgreement'],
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
				description: 'Days of notice needed before the end of the validity period, from 0 to 3650. Empty string clears the value.',
			},
		],
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const agreementId = this.getNodeParameter('agreementId', itemIndex) as string;
	const title = this.getNodeParameter('title', itemIndex, '') as string;
	const agreementType = this.getNodeParameter('agreementType', itemIndex, '') as string;
	const validFrom = this.getNodeParameter('validFrom', itemIndex, '') as string;
	const validUntil = this.getNodeParameter('validUntil', itemIndex, '') as string;
	const additionalFields = this.getNodeParameter('additionalFields', itemIndex, {}) as {
		autoRenew?: boolean;
		noticePeriodDays?: string;
	};

	const query = `
		mutation UpdateThirdPartyAgreement($input: UpdateThirdPartyAgreementInput!) {
			updateThirdPartyAgreement(input: $input) {
				thirdPartyAgreement {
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
				}
			}
		}
	`;

	const input: Record<string, unknown> = { id: agreementId };
	if (title) {
		input.title = title;
	}
	if (agreementType) {
		input.type = agreementType;
	}
	const validity = toPeriod(validFrom, validUntil);
	if (validity) {
		input.validity = validity;
	}
	if (additionalFields.autoRenew !== undefined) {
		input.autoRenew = additionalFields.autoRenew;
	}
	if (additionalFields.noticePeriodDays !== undefined) {
		const noticePeriodDays = additionalFields.noticePeriodDays.trim();
		if (noticePeriodDays === '') {
			input.noticePeriodDays = null;
		} else if (/^\d+$/.test(noticePeriodDays) && Number(noticePeriodDays) <= 3650) {
			input.noticePeriodDays = Number(noticePeriodDays);
		} else {
			throw new NodeOperationError(this.getNode(), 'Notice Period (Days) must be a whole number of days from 0 to 3650');
		}
	}

	const responseData = await proboApiRequest.call(this, query, { input });

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
