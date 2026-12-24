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
import * as addDocumentOp from './addDocument.operation';
import * as deleteDocumentOp from './deleteDocument.operation';
import * as getOp from './get.operation';
import * as getAllOp from './getAll.operation';
import * as listDocumentsOp from './listDocuments.operation';
import * as updateOp from './update.operation';
import * as updateBrandOp from './updateBrand.operation';

export const description: INodeProperties[] = [
	{
		displayName: 'Operation',
		name: 'operation',
		type: 'options',
		noDataExpression: true,
		displayOptions: {
			show: {
				resource: ['employeePortal'],
			},
		},
		options: [
			{
				name: 'Add Document',
				value: 'addDocument',
				description: 'Share a published document with an employee portal',
				action: 'Share a published document with an employee portal',
			},
			{
				name: 'Delete Document',
				value: 'deleteDocument',
				description: 'Stop sharing a document with an employee portal',
				action: 'Stop sharing a document with an employee portal',
			},
			{
				name: 'Get',
				value: 'get',
				description: 'Get employee portal settings',
				action: 'Get employee portal settings',
			},

			{
				name: 'Get Many',
				value: 'getAll',
				description: 'Get many employee portals',
				action: 'Get many employee portals',
			},
			{
				name: 'List Documents',
				value: 'listDocuments',
				description: 'List documents shared with an employee portal',
				action: 'List documents shared with an employee portal',
			},
			{
				name: 'Update',
				value: 'update',
				description: 'Update employee portal settings',
				action: 'Update employee portal settings',
			},
			{
				name: 'Update Brand',
				value: 'updateBrand',
				description: 'Update logos on an employee portal',
				action: 'Update an employee portal brand',
			},
		],
		default: 'get',
	},
	...getOp.description,
	...getAllOp.description,
	...updateOp.description,
	...updateBrandOp.description,
	...listDocumentsOp.description,
	...addDocumentOp.description,
	...deleteDocumentOp.description,
];

export {
	getOp as get,
	getAllOp as getAll,
	updateOp as update,
	updateBrandOp as updateBrand,
	listDocumentsOp as listDocuments,
	addDocumentOp as addDocument,
	deleteDocumentOp as deleteDocument,
};
