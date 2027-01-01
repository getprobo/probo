-- Copyright (c) 2026 Probo Inc <hello@probo.com>.
--
-- Permission is hereby granted, free of charge, to any person obtaining a copy
-- of this software and associated documentation files (the "Software"), to deal
-- in the Software without restriction, including without limitation the rights
-- to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
-- copies of the Software, and to permit persons to whom the Software is
-- furnished to do so, subject to the following conditions:
--
-- The above copyright notice and this permission notice shall be included in
-- all copies or substantial portions of the Software.
--
-- THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
-- IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
-- FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
-- AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
-- LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
-- OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
-- SOFTWARE.

-- What an audited action changed. The audit log entry says who was allowed to
-- do what; each row here is one resource that action wrote. Rows are inserted
-- in the transaction of the write and never updated. id is a GID like every
-- other history table, but is never exposed: a change is read through its
-- entry.
--
-- The primary key leads with audit_log_entry_id so that reading the changes of
-- an entry, and removing them with it, does not scan the table.

CREATE TYPE audit_log_change_type AS ENUM (
    'CREATED',
    'UPDATED',
    'DELETED'
);

CREATE TABLE audit_log_changes (
    id TEXT NOT NULL,
    tenant_id TEXT NOT NULL,
    audit_log_entry_id TEXT NOT NULL REFERENCES audit_log_entries(id)
        ON UPDATE CASCADE ON DELETE CASCADE,
    change_type audit_log_change_type NOT NULL,
    resource_type TEXT NOT NULL,
    resource_id TEXT NOT NULL,
    before JSONB,
    after JSONB,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    PRIMARY KEY (audit_log_entry_id, id)
);
