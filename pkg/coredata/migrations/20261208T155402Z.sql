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

-- A health probe is one background check of a connector credential.
-- connector_health_probes is the run: the worker inserts it as RUNNING and
-- later marks it SUCCEEDED or FAILED. connector_health_events is the
-- append-only verdict. A probe does not change columns on connectors, so the
-- event stores the verdict itself rather than a before/after field diff.
-- probe_id is not a foreign key: deleting a run must not change the event.
-- This migration does not backfill events for connectors that already exist.

CREATE TYPE connector_health_probe_status AS ENUM (
    'RUNNING',
    'SUCCEEDED',
    'FAILED'
);

CREATE TYPE connector_health_status AS ENUM (
    'CONNECTED',
    'DISCONNECTED',
    'NOT_AUTHORIZED',
    'RECONNECT_REQUIRED'
);

CREATE TABLE connector_health_probes (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL,
    organization_id TEXT NOT NULL REFERENCES organizations(id)
        ON UPDATE CASCADE ON DELETE CASCADE,
    connector_id TEXT NOT NULL REFERENCES connectors(id)
        ON UPDATE CASCADE ON DELETE CASCADE,
    status connector_health_probe_status NOT NULL,
    error TEXT,
    attempt_number INTEGER NOT NULL,
    started_at TIMESTAMP WITH TIME ZONE NOT NULL,
    completed_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL
);

-- The claim finds the latest run per connector with no organization filter.
-- The connector lookup index leads with organization_id, so it does not
-- serve that scan.
CREATE INDEX connector_health_probes_connector_id_created_at_idx
    ON connector_health_probes (connector_id, created_at);

CREATE TABLE connector_health_events (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL,
    organization_id TEXT NOT NULL REFERENCES organizations(id)
        ON UPDATE CASCADE ON DELETE CASCADE,
    connector_id TEXT NOT NULL REFERENCES connectors(id)
        ON UPDATE CASCADE ON DELETE CASCADE,
    observed_at TIMESTAMP WITH TIME ZONE NOT NULL,
    probe_id TEXT NOT NULL,
    status connector_health_status NOT NULL,
    failure_code TEXT
);

-- History is read per connector, newest observed_at first. Deleting a
-- connector cascades through connector_id, and no other index leads with
-- that column.
CREATE INDEX connector_health_events_connector_id_observed_at_idx
    ON connector_health_events (connector_id, observed_at);
