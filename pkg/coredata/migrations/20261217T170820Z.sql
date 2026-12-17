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

ALTER TABLE devices
    ADD COLUMN is_agent_invitation BOOLEAN,
    ADD UNIQUE (id, tenant_id, organization_id);

CREATE TABLE agent_enrollments (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL,
    organization_id TEXT NOT NULL,
    device_id TEXT NOT NULL,
    -- The employee portal polls the invitation ID even after its placeholder is collected.
    invitation_device_id TEXT UNIQUE,
    state device_state NOT NULL,
    api_key_hash BYTEA UNIQUE,
    reported_hardware_uuid TEXT,
    agent_version TEXT,
    enrolled_at TIMESTAMPTZ,
    last_seen_at TIMESTAMPTZ,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    UNIQUE (device_id, id),
    FOREIGN KEY (device_id, tenant_id, organization_id)
        REFERENCES devices (id, tenant_id, organization_id) ON UPDATE CASCADE ON DELETE CASCADE,
    CHECK ((state = 'REVOKED') = (revoked_at IS NOT NULL)),
    CHECK (state != 'ACTIVE' OR (
        api_key_hash IS NOT NULL AND reported_hardware_uuid IS NOT NULL
        AND agent_version IS NOT NULL AND enrolled_at IS NOT NULL AND last_seen_at IS NOT NULL
    ))
);

CREATE UNIQUE INDEX agent_enrollments_current_device_idx
    ON agent_enrollments (device_id) WHERE revoked_at IS NULL;

-- A hardware UUID can have several historical devices, but only one live agent.
CREATE UNIQUE INDEX agent_enrollments_active_hardware_idx
    ON agent_enrollments (organization_id, reported_hardware_uuid) WHERE state = 'ACTIVE';

INSERT INTO agent_enrollments (
    id, tenant_id, organization_id, device_id, state, api_key_hash, reported_hardware_uuid,
    agent_version, enrolled_at, last_seen_at, revoked_at, created_at, updated_at
)
SELECT
    generate_gid(parse_tenant_id(tenant_id), 157), tenant_id, organization_id, id,
    state, api_key_hash, hardware_uuid, agent_version, enrolled_at, last_seen_at,
    revoked_at, created_at, updated_at
FROM devices;

ALTER TABLE device_postures ADD COLUMN agent_enrollment_id TEXT;
UPDATE device_postures p SET agent_enrollment_id = a.id
FROM agent_enrollments a WHERE p.device_id = a.device_id;
ALTER TABLE device_postures
    ALTER COLUMN agent_enrollment_id SET NOT NULL,
    ADD FOREIGN KEY (device_id, agent_enrollment_id)
        REFERENCES agent_enrollments (device_id, id) ON DELETE CASCADE;

ALTER TABLE device_enrollment_tokens ADD COLUMN agent_enrollment_id TEXT;
UPDATE device_enrollment_tokens t SET agent_enrollment_id = a.id
FROM agent_enrollments a WHERE t.device_id = a.device_id;
ALTER TABLE device_enrollment_tokens
    ALTER COLUMN agent_enrollment_id SET NOT NULL,
    ADD FOREIGN KEY (device_id, agent_enrollment_id)
        REFERENCES agent_enrollments (device_id, id) ON DELETE CASCADE;

UPDATE devices
SET is_agent_invitation = enrolled_at IS NULL AND hardware_uuid IS NULL
    AND serial_number IS NULL AND hostname IS NULL AND platform IS NULL AND os_version IS NULL;

ALTER TABLE devices
    ALTER COLUMN is_agent_invitation SET NOT NULL,
    DROP COLUMN state,
    DROP COLUMN api_key_hash,
    DROP COLUMN agent_version,
    DROP COLUMN enrolled_at,
    DROP COLUMN last_seen_at,
    DROP COLUMN revoked_at;

-- Re-enrollment must consider every non-deleted match, including revoked devices.
CREATE INDEX devices_org_hardware_uuid_idx ON devices (organization_id, hardware_uuid)
    WHERE hardware_uuid IS NOT NULL AND deleted_at IS NULL;

-- Preserve the device API's filter, sort and pagination semantics without copying agent state.
CREATE VIEW devices_with_agent AS
SELECT d.id, d.tenant_id, d.organization_id, d.is_agent_invitation,
    d.hardware_uuid, d.serial_number, d.hostname, d.platform, d.os_version,
    d.owner_profile_id, d.labels, d.deleted_at, d.created_at,
    GREATEST(d.updated_at, a.updated_at) AS updated_at,
    a.id AS agent_enrollment_id, COALESCE(a.state, 'PENDING') AS state,
    a.agent_version, a.enrolled_at, a.last_seen_at, a.revoked_at
FROM devices d
LEFT JOIN LATERAL (
    SELECT id, state, agent_version, enrolled_at, last_seen_at, revoked_at, updated_at
    FROM agent_enrollments
    WHERE device_id = d.id
    ORDER BY revoked_at DESC NULLS FIRST, created_at DESC, id DESC
    LIMIT 1
) a ON TRUE;
