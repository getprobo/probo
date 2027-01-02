// Copyright (c) 2027 Probo Inc <hello@probo.com>.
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

import type { INodePropertyOptions } from 'n8n-workflow';

export const RIGHTS_REQUEST_TYPE_OPTIONS: INodePropertyOptions[] = [
	{ name: 'Access', value: 'ACCESS' },
	{ name: 'Complaint', value: 'COMPLAINT' },
	{ name: 'Deletion', value: 'DELETION' },
	{ name: 'Objection', value: 'OBJECTION' },
	{ name: 'Portability', value: 'PORTABILITY' },
	{ name: 'Rectification', value: 'RECTIFICATION' },
];

export const RIGHTS_REQUEST_STATE_OPTIONS: INodePropertyOptions[] = [
	{ name: 'To Do', value: 'TODO' },
	{ name: 'In Progress', value: 'IN_PROGRESS' },
	{ name: 'Done', value: 'DONE' },
	{ name: 'Rejected', value: 'REJECTED' },
];
