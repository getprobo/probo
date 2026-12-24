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

import type { INodeProperties } from 'n8n-workflow';
import * as createOp from './create.operation';
import * as getOp from './get.operation';
import * as getAllOp from './getAll.operation';
import * as updateOp from './update.operation';
import * as deleteOp from './delete.operation';
import * as exportPdfOp from './exportPdf.operation';
import * as archiveOp from './archive.operation';
import * as unarchiveOp from './unarchive.operation';
import * as getVersionOp from './getVersion.operation';
import * as getLatestPublishedVersionIdOp from './getLatestPublishedVersionId.operation';
import * as getHistoryOp from './getHistory.operation';
import * as publishOp from './publish.operation';
import * as voidApprovalOp from './voidApproval.operation';
import * as getSignatureOp from './getSignature.operation';
import * as getAllSignaturesOp from './getAllSignatures.operation';
import * as requestSignatureOp from './requestSignature.operation';
import * as cancelSignatureOp from './cancelSignature.operation';
import * as getApprovalQuorumOp from './getApprovalQuorum.operation';
import * as getAllApprovalQuorumsOp from './getAllApprovalQuorums.operation';
import * as getApprovalDecisionOp from './getApprovalDecision.operation';
import * as getAllApprovalDecisionsOp from './getAllApprovalDecisions.operation';
import * as getPendingApprovalsOp from './getPendingApprovals.operation';
import * as getPendingSignaturesOp from './getPendingSignatures.operation';
import * as approveVersionOp from './approveVersion.operation';
import * as rejectVersionOp from './rejectVersion.operation';
import * as signOp from './sign.operation';
import * as restoreHistoryOp from './restoreHistory.operation';
import * as bulkArchiveOp from './bulkArchive.operation';
import * as bulkUnarchiveOp from './bulkUnarchive.operation';
import * as bulkDeleteOp from './bulkDelete.operation';
import * as bulkPublishOp from './bulkPublish.operation';
import * as bulkRequestSignaturesOp from './bulkRequestSignatures.operation';
import * as exportVersionPdfOp from './exportVersionPdf.operation';
import * as exportEmployeeVersionPdfOp from './exportEmployeeVersionPdf.operation';
import * as bulkExportOp from './bulkExport.operation';

export const description: INodeProperties[] = [
	{
		displayName: 'Operation',
		name: 'operation',
		type: 'options',
		noDataExpression: true,
		displayOptions: {
			show: {
				resource: ['document'],
			},
		},
		options: [
			{
				name: 'Approve Version',
				value: 'approveVersion',
				description: 'Approve a document version pending approval',
				action: 'Approve a document version',
			},
			{
				name: 'Archive',
				value: 'archive',
				description: 'Archive a document',
				action: 'Archive a document',
			},
			{
				name: 'Bulk Archive',
				value: 'bulkArchive',
				description: 'Archive multiple documents',
				action: 'Archive multiple documents',
			},
			{
				name: 'Bulk Delete',
				value: 'bulkDelete',
				description: 'Delete multiple documents',
				action: 'Delete multiple documents',
			},
			{
				name: 'Bulk Export',
				value: 'bulkExport',
				description: 'Request an asynchronous export of multiple documents as PDFs',
				action: 'Export multiple documents',
			},
			{
				name: 'Bulk Publish',
				value: 'bulkPublish',
				description: 'Publish multiple documents',
				action: 'Publish multiple documents',
			},
			{
				name: 'Bulk Request Signatures',
				value: 'bulkRequestSignatures',
				description: 'Request signatures for multiple documents',
				action: 'Request signatures for multiple documents',
			},
			{
				name: 'Bulk Unarchive',
				value: 'bulkUnarchive',
				description: 'Unarchive multiple documents',
				action: 'Unarchive multiple documents',
			},
			{
				name: 'Cancel Signature',
				value: 'cancelSignature',
				description: 'Cancel a signature request',
				action: 'Cancel a document signature request',
			},
			{
				name: 'Create',
				value: 'create',
				description: 'Create a new document',
				action: 'Create a document',
			},
			{
				name: 'Delete',
				value: 'delete',
				description: 'Delete a document',
				action: 'Delete a document',
			},
			{
				name: 'Export Employee Version PDF',
				value: 'exportEmployeeVersionPdf',
				description: 'Export an employee document version as a watermarked PDF',
				action: 'Export an employee document version as a PDF',
			},
			{
				name: 'Export PDF',
				value: 'exportPdf',
				description: 'Export a document as a PDF',
				action: 'Export a document as a PDF',
			},
			{
				name: 'Export Version PDF',
				value: 'exportVersionPdf',
				description: 'Export a document version as a PDF',
				action: 'Export a document version as a PDF',
			},
			{
				name: 'Get',
				value: 'get',
				description: 'Get a document',
				action: 'Get a document',
			},
			{
				name: 'Get Approval Decision',
				value: 'getApprovalDecision',
				description: 'Get an approval decision',
				action: 'Get an approval decision',
			},
			{
				name: 'Get Approval Quorum',
				value: 'getApprovalQuorum',
				description: 'Get an approval quorum',
				action: 'Get an approval quorum',
			},
			{
				name: 'Get History',
				value: 'getHistory',
				description: 'Get the history of a document, where a version is a tag on a revision',
				action: 'Get the history of a document',
			},
			{
				name: 'Get Latest Published Version ID',
				value: 'getLatestPublishedVersionId',
				description: 'Get the latest published document version ID',
				action: 'Get the latest published document version ID',
			},
			{
				name: 'Get Many',
				value: 'getAll',
				description: 'Get many documents',
				action: 'Get many documents',
			},
			{
				name: 'Get Many Approval Decisions',
				value: 'getAllApprovalDecisions',
				description: 'Get many approval decisions for an approval quorum',
				action: 'Get many approval decisions',
			},
			{
				name: 'Get Many Approval Quorums',
				value: 'getAllApprovalQuorums',
				description: 'Get many approval quorums for a document version',
				action: 'Get many approval quorums',
			},
			{
				name: 'Get Many Signatures',
				value: 'getAllSignatures',
				description: 'Get many signatures for a document version',
				action: 'Get many document version signatures',
			},
			{
				name: 'Get Pending Approvals',
				value: 'getPendingApprovals',
				description: 'Get approval decisions that are still waiting',
				action: 'Get pending document approvals',
			},
			{
				name: 'Get Pending Signatures',
				value: 'getPendingSignatures',
				description: 'Get signature requests that are still waiting',
				action: 'Get pending document signatures',
			},
			{
				name: 'Get Signature',
				value: 'getSignature',
				description: 'Get a document version signature',
				action: 'Get a document version signature',
			},
			{
				name: 'Get Version',
				value: 'getVersion',
				description: 'Get a document version',
				action: 'Get a document version',
			},
			{
				name: 'Publish',
				value: 'publish',
				description: 'Publish a draft document, request approval, or publish as minor',
				action: 'Publish a document',
			},
			{
				name: 'Reject Version',
				value: 'rejectVersion',
				description: 'Reject a document version pending approval',
				action: 'Reject a document version',
			},
			{
				name: 'Request Signature',
				value: 'requestSignature',
				description: 'Request a signature for a document version',
				action: 'Request a document version signature',
			},
			{
				name: 'Restore History',
				value: 'restoreHistory',
				description: 'Restore a document to a previous revision from its history',
				action: 'Restore document history',
			},
			{
				name: 'Sign',
				value: 'sign',
				description: 'Sign a published document version',
				action: 'Sign a document version',
			},
			{
				name: 'Unarchive',
				value: 'unarchive',
				description: 'Unarchive a document',
				action: 'Unarchive a document',
			},
			{
				name: 'Update',
				value: 'update',
				description: 'Update an existing document',
				action: 'Update a document',
			},
			{
				name: 'Void Approval',
				value: 'voidApproval',
				description: 'Void a pending approval request',
				action: 'Void a document version approval',
			},
		],
		default: 'create',
	},
	...createOp.description,
	...getOp.description,
	...getAllOp.description,
	...updateOp.description,
	...deleteOp.description,
	...exportPdfOp.description,
	...exportVersionPdfOp.description,
	...exportEmployeeVersionPdfOp.description,
	...bulkExportOp.description,
	...archiveOp.description,
	...unarchiveOp.description,
	...bulkArchiveOp.description,
	...bulkUnarchiveOp.description,
	...bulkDeleteOp.description,
	...getVersionOp.description,
	...getLatestPublishedVersionIdOp.description,
	...getHistoryOp.description,
	...restoreHistoryOp.description,
	...publishOp.description,
	...bulkPublishOp.description,
	...approveVersionOp.description,
	...rejectVersionOp.description,
	...voidApprovalOp.description,
	...getSignatureOp.description,
	...getAllSignaturesOp.description,
	...requestSignatureOp.description,
	...bulkRequestSignaturesOp.description,
	...cancelSignatureOp.description,
	...signOp.description,
	...getApprovalQuorumOp.description,
	...getAllApprovalQuorumsOp.description,
	...getApprovalDecisionOp.description,
	...getAllApprovalDecisionsOp.description,
	...getPendingApprovalsOp.description,
	...getPendingSignaturesOp.description,
];

export {
	createOp as create,
	getOp as get,
	getAllOp as getAll,
	updateOp as update,
	deleteOp as delete,
	exportPdfOp as exportPdf,
	exportVersionPdfOp as exportVersionPdf,
	exportEmployeeVersionPdfOp as exportEmployeeVersionPdf,
	bulkExportOp as bulkExport,
	archiveOp as archive,
	unarchiveOp as unarchive,
	bulkArchiveOp as bulkArchive,
	bulkUnarchiveOp as bulkUnarchive,
	bulkDeleteOp as bulkDelete,
	getVersionOp as getVersion,
	getLatestPublishedVersionIdOp as getLatestPublishedVersionId,
	getHistoryOp as getHistory,
	restoreHistoryOp as restoreHistory,
	publishOp as publish,
	bulkPublishOp as bulkPublish,
	approveVersionOp as approveVersion,
	rejectVersionOp as rejectVersion,
	voidApprovalOp as voidApproval,
	getSignatureOp as getSignature,
	getAllSignaturesOp as getAllSignatures,
	requestSignatureOp as requestSignature,
	bulkRequestSignaturesOp as bulkRequestSignatures,
	cancelSignatureOp as cancelSignature,
	signOp as sign,
	getApprovalQuorumOp as getApprovalQuorum,
	getAllApprovalQuorumsOp as getAllApprovalQuorums,
	getApprovalDecisionOp as getApprovalDecision,
	getAllApprovalDecisionsOp as getAllApprovalDecisions,
	getPendingApprovalsOp as getPendingApprovals,
	getPendingSignaturesOp as getPendingSignatures,
};
