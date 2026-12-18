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

-- Rename DocumentSigningConfig / clickwrap entities to Agreement.

ALTER TYPE document_signing_config_state RENAME TO agreement_state;
ALTER TYPE document_signing_config_mode RENAME TO agreement_mode;
ALTER TYPE document_signing_config_kind RENAME TO agreement_kind;
ALTER TYPE document_signing_reacceptance_policy RENAME TO agreement_reacceptance_policy;

ALTER TABLE document_signing_configs RENAME TO agreements;

ALTER TABLE clickwrap_subjects RENAME TO agreement_subjects;

ALTER TABLE clickwrap_acceptances RENAME TO agreement_acceptances;
ALTER TABLE agreement_acceptances RENAME COLUMN signing_config_id TO agreement_id;

ALTER TABLE agreement_acceptances
  RENAME CONSTRAINT clickwrap_acceptances_org_cfg_idempotency_key
  TO agreement_acceptances_org_agreement_idempotency_key;

ALTER TABLE agreement_acceptances
  RENAME CONSTRAINT clickwrap_acceptances_signing_config_id_fkey
  TO agreement_acceptances_agreement_id_fkey;

ALTER TABLE agreement_acceptances
  RENAME CONSTRAINT clickwrap_acceptances_subject_id_fkey
  TO agreement_acceptances_subject_id_fkey;

ALTER TABLE data_plane_request_log RENAME COLUMN signing_config_id TO agreement_id;

ALTER TABLE data_plane_request_log RENAME TO sign_request_logs;

ALTER TABLE sign_request_logs
  RENAME CONSTRAINT data_plane_request_log_signing_config_id_fkey
  TO sign_request_logs_agreement_id_fkey;

-- Indexes were dropped in 20261212T012611Z; recreate under Agreement names.
CREATE INDEX idx_agreement_acceptances_subject_agreement
  ON agreement_acceptances (organization_id, agreement_id, subject_id, accepted_at DESC)
  WHERE revoked_at IS NULL;

CREATE INDEX idx_agreement_acceptances_pending_seal
  ON agreement_acceptances (created_at ASC)
  WHERE seal IS NULL AND revoked_at IS NULL;

CREATE INDEX idx_sign_request_logs_agreement_time
  ON sign_request_logs (agreement_id, occurred_at DESC)
  WHERE agreement_id IS NOT NULL;

CREATE INDEX idx_agreement_subjects_email
  ON agreement_subjects (organization_id, email);

CREATE INDEX idx_agreement_subjects_account
  ON agreement_subjects (organization_id, external_account_id)
  WHERE external_account_id IS NOT NULL;

-- Drop TEST/LIVE mode: Sign is live-only with no mode concept.
ALTER TABLE agreements DROP COLUMN mode;
ALTER TABLE agreement_acceptances DROP COLUMN mode;
ALTER TABLE organization_signing_secrets DROP COLUMN mode;
DROP TYPE agreement_mode;
