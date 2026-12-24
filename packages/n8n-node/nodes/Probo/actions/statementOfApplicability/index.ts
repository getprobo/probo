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
import * as createOp from './create.operation';
import * as createApplicabilityStatementOp from './createApplicabilityStatement.operation';
import * as getOp from './get.operation';
import * as getAllOp from './getAll.operation';
import * as updateOp from './update.operation';
import * as updateApplicabilityStatementOp from './updateApplicabilityStatement.operation';
import * as deleteOp from './delete.operation';
import * as deleteApplicabilityStatementOp from './deleteApplicabilityStatement.operation';
import * as publishOp from './publish.operation';

export const description: INodeProperties[] = [
	{
		displayName: 'Operation',
		name: 'operation',
		type: 'options',
		noDataExpression: true,
		displayOptions: {
			show: {
				resource: ['statementOfApplicability'],
			},
		},
		options: [
			{
				name: 'Create',
				value: 'create',
				description: 'Create a new statement of applicability',
				action: 'Create a statement of applicability',
			},
			{
				name: 'Create Applicability Statement',
				value: 'createApplicabilityStatement',
				description: 'Add a control to a statement of applicability',
				action: 'Create an applicability statement',
			},
			{
				name: 'Delete',
				value: 'delete',
				description: 'Delete a statement of applicability',
				action: 'Delete a statement of applicability',
			},
			{
				name: 'Delete Applicability Statement',
				value: 'deleteApplicabilityStatement',
				description: 'Remove a control from a statement of applicability',
				action: 'Delete an applicability statement',
			},
			{
				name: 'Get',
				value: 'get',
				description: 'Get a statement of applicability',
				action: 'Get a statement of applicability',
			},
			{
				name: 'Get Many',
				value: 'getAll',
				description: 'Get many statements of applicability',
				action: 'Get many statements of applicability',
			},
			{
				name: 'Publish',
				value: 'publish',
				description: 'Publish a statement of applicability as a document version',
				action: 'Publish a statement of applicability',
			},
			{
				name: 'Update',
				value: 'update',
				description: 'Update an existing statement of applicability',
				action: 'Update a statement of applicability',
			},
			{
				name: 'Update Applicability Statement',
				value: 'updateApplicabilityStatement',
				description: 'Update the applicability and justification of a control',
				action: 'Update an applicability statement',
			},
		],
		default: 'create',
	},
	...createOp.description,
	...createApplicabilityStatementOp.description,
	...getOp.description,
	...getAllOp.description,
	...updateOp.description,
	...updateApplicabilityStatementOp.description,
	...deleteOp.description,
	...deleteApplicabilityStatementOp.description,
	...publishOp.description,
];

export {
	createOp as create,
	createApplicabilityStatementOp as createApplicabilityStatement,
	getOp as get,
	getAllOp as getAll,
	updateOp as update,
	updateApplicabilityStatementOp as updateApplicabilityStatement,
	deleteOp as delete,
	deleteApplicabilityStatementOp as deleteApplicabilityStatement,
	publishOp as publish,
};
