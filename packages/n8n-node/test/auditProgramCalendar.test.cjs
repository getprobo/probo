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

const assert = require('node:assert/strict');
const { test } = require('node:test');
const { getExecuteFunction, resources } = require('../dist/nodes/Probo/actions');

const auditProgramId = 'program-1';
const itemIndex = 2;

async function run(operation, data) {
	const requests = [];
	const context = {
		getNodeParameter(name, index) {
			assert.equal(name, 'auditProgramId');
			assert.equal(index, itemIndex);
			return auditProgramId;
		},
		getCredentials: async () => ({ server: 'https://probo.example' }),
		helpers: {
			async httpRequestWithAuthentication(_, { body }) {
				requests.push(body);
				return { data };
			},
			async prepareBinaryData(buffer, fileName, mimeType) {
				return { data: buffer.toString('base64'), fileName, mimeType };
			},
		},
	};

	const execute = getExecuteFunction('auditProgram', operation);
	const result = await execute.call(context, itemIndex);
	assert.equal(requests.length, 1);
	const [request] = requests;
	assert.deepEqual(request.variables, { input: { auditProgramId } });
	assert.deepEqual(result.pairedItem, { item: itemIndex });
	return { request, result };
}

test('both calendar actions expose a required audit program ID', () => {
	const { description } = resources.auditProgram;
	const { options } = description.find((field) => field.name === 'operation');
	for (const operation of ['exportCalendar', 'createCalendarFeed']) {
		assert.ok(options.some((option) => option.value === operation));
		assert.ok(description.some((field) =>
			field.name === 'auditProgramId' && field.required &&
			field.displayOptions.show.resource.includes('auditProgram') &&
			field.displayOptions.show.operation.includes(operation),
		));
	}
});

test('exportCalendar downloads the calendar without requesting subscription URLs', async () => {
	const data = Buffer.from('BEGIN:VCALENDAR\r\nEND:VCALENDAR\r\n').toString('base64');
	const filename = 'audit.ics';
	const { request, result } = await run('exportCalendar', {
		exportAuditProgramCalendar: { data: `data:text/calendar;base64,${data}`, filename },
	});

	assert.equal(request.operationName, 'ExportAuditProgramCalendar');
	assert.match(request.query, /exportAuditProgramCalendar\(input: \$input\)\s*{\s*data\s+filename\s*}/);
	assert.deepEqual(result.json, { auditProgramId, filename });
	assert.deepEqual(result.binary.data, { data, fileName: filename, mimeType: 'text/calendar' });
});

test('createCalendarFeed returns the subscription URLs without downloading a file', async () => {
	const feed = {
		feedUrl: 'https://probo.example/api/calendar/v1/audit-programs/program-1/calendar.ics?token=example',
		webcalUrl: 'webcal://probo.example/api/calendar/v1/audit-programs/program-1/calendar.ics?token=example',
	};
	const { request, result } = await run('createCalendarFeed', { createAuditProgramCalendarFeed: feed });

	assert.equal(request.operationName, 'CreateAuditProgramCalendarFeed');
	assert.match(request.query, /createAuditProgramCalendarFeed\(input: \$input\)\s*{\s*feedUrl\s+webcalUrl\s*}/);
	assert.deepEqual(result.json, feed);
	assert.equal(result.binary, undefined);
});
