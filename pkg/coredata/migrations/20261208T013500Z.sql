-- Make the idempotency_key unique constraint non-deferrable so ON CONFLICT
-- can use it as an arbiter. DEFERRABLE constraints are not supported by
-- PostgreSQL's ON CONFLICT clause.

ALTER TABLE clickwrap_acceptances
  DROP CONSTRAINT IF EXISTS "clickwrap_acceptances_organization_id_signing_config_id_ide_key";

ALTER TABLE clickwrap_acceptances
  ADD CONSTRAINT clickwrap_acceptances_org_cfg_idempotency_key
    UNIQUE (organization_id, signing_config_id, idempotency_key);
