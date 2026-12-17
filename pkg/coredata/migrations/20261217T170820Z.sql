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

-- Old probod authenticates before opening its device-ID-only write transaction.
-- During blue/green deployment a replacement must therefore get a fresh ID.
-- After draining ALL old servers, workers and in-flight requests, cut over once:
--   BEGIN;
--   ALTER TABLE organizations ALTER COLUMN agent_device_reuse_enabled SET DEFAULT TRUE;
--   UPDATE organizations SET agent_device_reuse_enabled = TRUE;
--   COMMIT;
-- Do not put device-ID-only writers back into service after enabling reuse.
-- Remove the flag, bridge triggers/functions and legacy columns in a later release.
ALTER TABLE organizations ADD COLUMN agent_device_reuse_enabled BOOLEAN NOT NULL DEFAULT FALSE;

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

-- The previous collector treats every keyless pending/revoked device as an
-- abandoned invitation. Protect durable inventory in the legacy projection
-- with a unique non-credential (prefix + 32-byte text GID, never a SHA-256).
-- The enrollment itself remains keyless.
UPDATE devices SET api_key_hash = convert_to('inventory:' || id, 'UTF8')
WHERE NOT is_agent_invitation AND api_key_hash IS NULL
    AND NOT EXISTS (SELECT 1 FROM device_enrollment_tokens WHERE device_id = devices.id);

-- Old INSERTs omit is_agent_invitation; new INSERTs always supply it and
-- create their own enrollment explicitly. Never import our own mirror writes.
CREATE FUNCTION import_legacy_device_agent() RETURNS trigger AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        IF NEW.is_agent_invitation IS NULL THEN
            UPDATE devices SET is_agent_invitation = NEW.state = 'PENDING' AND NEW.hardware_uuid IS NULL
            WHERE id = NEW.id;
            INSERT INTO agent_enrollments (
                id, tenant_id, organization_id, device_id, state, api_key_hash,
                reported_hardware_uuid, agent_version, enrolled_at, last_seen_at,
                revoked_at, created_at, updated_at
            ) VALUES (
                generate_gid(parse_tenant_id(NEW.tenant_id), 157), NEW.tenant_id, NEW.organization_id,
                NEW.id, NEW.state, NEW.api_key_hash, NEW.hardware_uuid, NEW.agent_version,
                NEW.enrolled_at, NEW.last_seen_at, NEW.revoked_at, NEW.created_at, NEW.updated_at
            );
        ELSIF NOT NEW.is_agent_invitation AND NEW.api_key_hash IS NULL THEN
            UPDATE devices SET api_key_hash = convert_to('inventory:' || NEW.id, 'UTF8') WHERE id = NEW.id;
        END IF;
        RETURN NULL;
    END IF;

    -- A device-ID-only write cannot identify a replacement installation.
    IF EXISTS (SELECT 1 FROM agent_enrollments WHERE device_id = NEW.id AND invitation_device_id IS NOT NULL) THEN
        RAISE EXCEPTION 'legacy agent write after device reuse';
    END IF;

    UPDATE agent_enrollments
    SET state = NEW.state,
        api_key_hash = NULLIF(NEW.api_key_hash, convert_to('inventory:' || NEW.id, 'UTF8')),
        reported_hardware_uuid = NEW.hardware_uuid,
        agent_version = NEW.agent_version, enrolled_at = NEW.enrolled_at,
        last_seen_at = NEW.last_seen_at, revoked_at = NEW.revoked_at, updated_at = NEW.updated_at
    WHERE device_id = NEW.id AND revoked_at IS NULL;

    IF NEW.state = 'ACTIVE' AND NEW.is_agent_invitation THEN
        UPDATE devices SET is_agent_invitation = FALSE WHERE id = NEW.id;
    END IF;
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER import_legacy_device_agent
AFTER INSERT OR UPDATE OF state, api_key_hash, agent_version, enrolled_at, last_seen_at, revoked_at ON devices
FOR EACH ROW WHEN (pg_trigger_depth() = 0) EXECUTE FUNCTION import_legacy_device_agent();

-- Keep old readers (including authentication) in the same transaction as
-- enrollment writes. A transfer must release the invitation's unique hash first.
CREATE FUNCTION mirror_agent_to_legacy_device() RETURNS trigger AS $$
BEGIN
    IF TG_OP = 'UPDATE' AND OLD.device_id <> NEW.device_id THEN
        UPDATE devices SET state = 'REVOKED', revoked_at = NEW.updated_at, api_key_hash = NULL
        WHERE id = OLD.device_id;
    END IF;

    UPDATE devices
    SET state = NEW.state,
        api_key_hash = CASE WHEN NOT is_agent_invitation AND NEW.api_key_hash IS NULL
            THEN convert_to('inventory:' || id, 'UTF8') ELSE NEW.api_key_hash END,
        agent_version = NEW.agent_version, enrolled_at = NEW.enrolled_at,
        last_seen_at = NEW.last_seen_at, revoked_at = NEW.revoked_at,
        updated_at = GREATEST(updated_at, NEW.updated_at)
    WHERE id = NEW.device_id
        AND (state, api_key_hash, agent_version, enrolled_at, last_seen_at, revoked_at)
            IS DISTINCT FROM (NEW.state, NEW.api_key_hash, NEW.agent_version, NEW.enrolled_at, NEW.last_seen_at, NEW.revoked_at);
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER mirror_agent_to_legacy_device
AFTER INSERT OR UPDATE ON agent_enrollments
FOR EACH ROW EXECUTE FUNCTION mirror_agent_to_legacy_device();

-- A legacy token or posture must refer to exactly the current installation.
-- A late write for a revoked or reused ID fails the NOT NULL constraint.
CREATE FUNCTION bind_legacy_agent_enrollment() RETURNS trigger AS $$
BEGIN
    IF NEW.agent_enrollment_id IS NULL THEN
        SELECT id INTO NEW.agent_enrollment_id FROM agent_enrollments
        WHERE device_id = NEW.device_id AND tenant_id = NEW.tenant_id
            AND invitation_device_id IS NULL AND state = TG_ARGV[0]::device_state;
    END IF;

    -- While a token exists the old collector already excludes this device,
    -- and old exchange requires a NULL hash. Expiration restores the marker.
    IF TG_ARGV[0] = 'PENDING' THEN
        UPDATE devices SET api_key_hash = NULL
        WHERE id = NEW.device_id AND api_key_hash = convert_to('inventory:' || id, 'UTF8');
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER bind_legacy_agent_token BEFORE INSERT ON device_enrollment_tokens
FOR EACH ROW EXECUTE FUNCTION bind_legacy_agent_enrollment('PENDING');
CREATE TRIGGER bind_legacy_agent_posture BEFORE INSERT ON device_postures
FOR EACH ROW WHEN (NEW.agent_enrollment_id IS NULL) EXECUTE FUNCTION bind_legacy_agent_enrollment('ACTIVE');

-- Either generation of the collector may delete an unused token. A successful
-- exchange has already installed the key by the time it deletes the token.
CREATE FUNCTION expire_unused_agent_invitation() RETURNS trigger AS $$
BEGIN
    UPDATE agent_enrollments
    SET state = 'REVOKED', revoked_at = now(), updated_at = now()
    WHERE id = OLD.agent_enrollment_id AND state = 'PENDING' AND api_key_hash IS NULL
        AND NOT EXISTS (SELECT 1 FROM device_enrollment_tokens WHERE agent_enrollment_id = OLD.agent_enrollment_id);
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER expire_unused_agent_invitation AFTER DELETE ON device_enrollment_tokens
FOR EACH ROW WHEN (pg_trigger_depth() = 0) EXECUTE FUNCTION expire_unused_agent_invitation();

-- New reads always use the enrollment, never the temporary mirror.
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
