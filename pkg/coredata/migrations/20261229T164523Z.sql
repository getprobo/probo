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

-- Only certificates.encrypted_ssl_private_key is authoritative. Keep the
-- cache table available to older replicas during the rolling upgrade.
DELETE FROM cached_certificates;

-- An empty table disables backfill. Operators insert only the logical key
-- ID; one matching replica at a time leases the shared cursor.
CREATE TABLE encryption_migration (
    singleton BOOLEAN GENERATED ALWAYS AS (TRUE) STORED PRIMARY KEY,
    target TEXT COLLATE "C" NOT NULL CHECK (target ~ '^[A-Za-z0-9_.-]{1,64}$'),
    lease_id UUID,
    source_index INTEGER,
    last_id TEXT,
    last_sub TEXT,
    available_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    last_pass_at TIMESTAMPTZ
);
