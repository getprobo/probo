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

-- Earlier heartbeats could store the same serial on more than one live
-- device. Keep the oldest row and clear the serial on the rest so the
-- unique index below can be created. Search titles and body vectors
-- include the serial, so rewrite those rows from the cleared values.
WITH ranked AS (
    SELECT
        id,
        ROW_NUMBER() OVER (
            PARTITION BY organization_id, serial_number
            ORDER BY created_at ASC, id ASC
        ) AS rank
    FROM
        devices
    WHERE
        serial_number IS NOT NULL
        AND serial_number <> ''
        AND state <> 'REVOKED'
        AND deleted_at IS NULL
),
cleared AS (
    UPDATE
        devices
    SET
        serial_number = NULL,
        updated_at = CURRENT_TIMESTAMP
    WHERE
        id IN (SELECT id FROM ranked WHERE rank > 1)
    RETURNING
        id,
        hostname,
        hardware_uuid,
        os_version,
        agent_version,
        platform,
        labels
)
UPDATE
    search_resources AS sr
SET
    title = COALESCE(
        NULLIF(BTRIM(cleared.hostname), ''),
        NULLIF(BTRIM(cleared.hardware_uuid), ''),
        cleared.id
    ),
    body_vector = to_tsvector(
        'simple',
        translate(
            COALESCE(cleared.hostname, '') || ' ' ||
            COALESCE(cleared.hardware_uuid, '') || ' ' ||
            COALESCE(cleared.os_version, '') || ' ' ||
            COALESCE(cleared.agent_version, '') || ' ' ||
            COALESCE(cleared.platform::text, '') || ' ' ||
            COALESCE(cleared.labels::text, '') || ' ' ||
            cleared.id,
            '-+',
            '  '
        )
    )
FROM
    cleared
WHERE
    sr.resource_id = cleared.id;

-- One live inventory row per serial. An Apple Business Manager sync and a
-- later probo-agent enrollment must resolve to the same device.
CREATE UNIQUE INDEX devices_org_serial_number_idx
    ON devices (organization_id, serial_number)
    WHERE serial_number IS NOT NULL
      AND serial_number != ''
      AND state != 'REVOKED'
      AND deleted_at IS NULL;

CREATE TYPE mdm_command_kind AS ENUM (
    'LOCK',
    'ERASE'
);

CREATE TYPE mdm_command_state AS ENUM (
    'AWAITING_EMAIL',
    'QUEUED',
    'ACKNOWLEDGED',
    'FAILED',
    'EXPIRED'
);

CREATE TABLE mdm_connections (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL,
    organization_id TEXT NOT NULL UNIQUE REFERENCES organizations(id) ON UPDATE CASCADE ON DELETE CASCADE,
    apns_topic TEXT,
    encrypted_apns_certificate BYTEA,
    encrypted_apns_private_key BYTEA,
    encrypted_dep_server_token BYTEA,
    encrypted_enrollment_secret BYTEA,
    encrypted_nanomdm_api_secret BYTEA,
    encrypted_identity_ca BYTEA,
    dep_cursor TEXT,
    dep_profile_uuid TEXT,
    dep_org_magic TEXT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL,
    CONSTRAINT mdm_connections_apns_pair_check CHECK (
        (encrypted_apns_certificate IS NULL AND encrypted_apns_private_key IS NULL)
        OR (encrypted_apns_certificate IS NOT NULL AND encrypted_apns_private_key IS NOT NULL)
    )
);

-- One APNs topic identifies one organization's push certificate. A repeated
-- topic would otherwise make push decrypt an arbitrary tenant's key.
CREATE UNIQUE INDEX mdm_connections_apns_topic_idx
    ON mdm_connections (apns_topic)
    WHERE apns_topic IS NOT NULL;

CREATE TABLE mdm_commands (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL,
    organization_id TEXT NOT NULL REFERENCES organizations(id) ON UPDATE CASCADE ON DELETE CASCADE,
    device_id TEXT NOT NULL REFERENCES devices(id) ON UPDATE CASCADE ON DELETE CASCADE,
    kind mdm_command_kind NOT NULL,
    state mdm_command_state NOT NULL,
    command_uuid TEXT,
    message TEXT,
    encrypted_pin BYTEA,
    challenge_hash BYTEA,
    challenge_expires_at TIMESTAMP WITH TIME ZONE,
    challenge_attempts INTEGER NOT NULL DEFAULT 0,
    requested_by_identity_id TEXT NOT NULL REFERENCES identities(id),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL,
    CONSTRAINT mdm_commands_awaiting_email_check CHECK (
        state != 'AWAITING_EMAIL'
        OR (challenge_hash IS NOT NULL AND challenge_expires_at IS NOT NULL)
    ),
    CONSTRAINT mdm_commands_lock_pin_check CHECK (
        kind != 'LOCK'
        OR state NOT IN ('QUEUED', 'ACKNOWLEDGED')
        OR encrypted_pin IS NOT NULL
    )
);
