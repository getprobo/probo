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

-- One row per scheduled check of a connector's credential. The status
-- mirrors the console's connectionStatus values, plus RUNNING while the
-- probe is in flight. failure_reason is a fixed category: the provider's
-- own error text stays in the logs, as it does for connectionStatus.

CREATE TYPE connector_health_check_status AS ENUM (
    'RUNNING',
    'CONNECTED',
    'DISCONNECTED',
    'NOT_AUTHORIZED',
    'RECONNECT_REQUIRED'
);

CREATE TYPE connector_health_check_failure_reason AS ENUM (
    'CREDENTIAL_INVALID',
    'PERMISSION_MISSING',
    'RATE_LIMITED',
    'PROVIDER_UNAVAILABLE',
    'UNEXPECTED_RESPONSE',
    'CHECK_FAILED'
);

CREATE TABLE connector_health_checks (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL,
    organization_id TEXT NOT NULL REFERENCES organizations(id)
        ON UPDATE CASCADE ON DELETE CASCADE,
    connector_id TEXT NOT NULL REFERENCES connectors(id)
        ON UPDATE CASCADE ON DELETE CASCADE,
    status connector_health_check_status NOT NULL,
    failure_reason connector_health_check_failure_reason,
    started_at TIMESTAMP WITH TIME ZONE NOT NULL,
    completed_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL
);

-- The worker claim asks, for every connector, whether a check started
-- within the interval, and the health summary reads the latest checks of
-- one connector. Both look up a connector's checks by start time.
CREATE INDEX connector_health_checks_connector_started_at_idx
    ON connector_health_checks (connector_id, started_at);

-- The worker's stale sweep runs on every poll and reads only checks still
-- running, which are a handful of rows in a table that grows with every
-- check.
CREATE INDEX connector_health_checks_running_started_at_idx
    ON connector_health_checks (started_at)
    WHERE status = 'RUNNING';
