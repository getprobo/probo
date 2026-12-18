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

-- Agreements / Sign feature schema

-- ─────────────────────────────────────────────
-- 1. electronic_signatures additions
-- ─────────────────────────────────────────────

CREATE TYPE electronic_signature_flow AS ENUM ('ESIGN');

ALTER TABLE electronic_signatures
  ADD COLUMN flow electronic_signature_flow NOT NULL DEFAULT 'ESIGN';

ALTER TABLE electronic_signatures
  ALTER COLUMN flow DROP DEFAULT;

-- Scope the unique constraint to ESIGN rows.
ALTER TABLE electronic_signatures
  DROP CONSTRAINT IF EXISTS electronic_signatures_organization_id_signer_email_document_type_file_id_key;

CREATE UNIQUE INDEX uq_esig_esign_per_signer_doc
  ON electronic_signatures (organization_id, signer_email, document_type, file_id)
  WHERE flow = 'ESIGN';

-- ─────────────────────────────────────────────
-- 2. document_versions additions
-- ─────────────────────────────────────────────

ALTER TABLE document_versions
  ADD COLUMN content_sha256  TEXT,
  ADD COLUMN presentable_at  TIMESTAMPTZ;

-- ─────────────────────────────────────────────
-- 3. agreements
-- ─────────────────────────────────────────────

CREATE TYPE agreement_state AS ENUM ('DRAFT', 'ACTIVE', 'ARCHIVED');
CREATE TYPE agreement_kind AS ENUM (
  'TERMS_OF_SERVICE',
  'ACCEPTABLE_USE_POLICY',
  'OTHER'
);
CREATE TYPE agreement_reacceptance_policy AS ENUM (
  'ON_MAJOR',
  'ON_ANY',
  'NEVER'
);

CREATE TABLE agreements (
  id               TEXT PRIMARY KEY,
  tenant_id        TEXT NOT NULL,
  organization_id  TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
  document_id      TEXT NOT NULL REFERENCES documents(id) ON DELETE RESTRICT,
  name             TEXT NOT NULL,

  publishable_key  TEXT NOT NULL UNIQUE,

  state            agreement_state                NOT NULL DEFAULT 'DRAFT',
  kind             agreement_kind                 NOT NULL DEFAULT 'OTHER',
  reacceptance_policy agreement_reacceptance_policy NOT NULL DEFAULT 'ON_MAJOR',

  allowed_origins  TEXT[],

  created_at       TIMESTAMPTZ NOT NULL,
  updated_at       TIMESTAMPTZ NOT NULL
);

ALTER TABLE agreements
  ALTER COLUMN state DROP DEFAULT,
  ALTER COLUMN kind  DROP DEFAULT,
  ALTER COLUMN reacceptance_policy DROP DEFAULT;

-- ─────────────────────────────────────────────
-- 4. organization_signing_secrets
-- ─────────────────────────────────────────────

CREATE TABLE organization_signing_secrets (
  id               TEXT PRIMARY KEY,
  tenant_id        TEXT NOT NULL,
  organization_id  TEXT NOT NULL UNIQUE REFERENCES organizations(id) ON DELETE CASCADE,

  hashed_secret_key TEXT NOT NULL,

  created_at       TIMESTAMPTZ NOT NULL,
  updated_at       TIMESTAMPTZ NOT NULL
);

-- ─────────────────────────────────────────────
-- 5. agreement_subjects
-- ─────────────────────────────────────────────

CREATE TABLE agreement_subjects (
  id                   TEXT PRIMARY KEY,
  tenant_id            TEXT NOT NULL,
  organization_id      TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,

  external_user_id     TEXT NOT NULL,
  email                CITEXT NOT NULL,
  full_name            TEXT,
  external_account_id  TEXT,

  created_at           TIMESTAMPTZ NOT NULL,
  updated_at           TIMESTAMPTZ NOT NULL,

  UNIQUE (organization_id, external_user_id)
);

CREATE INDEX idx_agreement_subjects_email
  ON agreement_subjects (organization_id, email);

CREATE INDEX idx_agreement_subjects_account
  ON agreement_subjects (organization_id, external_account_id)
  WHERE external_account_id IS NOT NULL;

-- ─────────────────────────────────────────────
-- 6. agreement_acceptances
-- ─────────────────────────────────────────────

CREATE TABLE agreement_acceptances (
  id                      TEXT PRIMARY KEY,
  tenant_id               TEXT NOT NULL,
  organization_id         TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,

  agreement_id            TEXT NOT NULL REFERENCES agreements(id)
                            ON DELETE RESTRICT,
  document_version_id     TEXT NOT NULL REFERENCES document_versions(id)
                            ON DELETE RESTRICT,
  subject_id              TEXT NOT NULL REFERENCES agreement_subjects(id)
                            ON DELETE RESTRICT,

  accepted_email          CITEXT NOT NULL,
  accepted_full_name      TEXT,
  accepted_account_id     TEXT,

  consent_text            TEXT NOT NULL,
  content_sha256          TEXT NOT NULL,
  ip_address              TEXT NOT NULL,
  user_agent              TEXT NOT NULL,
  sdk_version             TEXT,
  country_code            TEXT,

  idempotency_key         TEXT,
  UNIQUE (organization_id, agreement_id, idempotency_key),

  revoked_at              TIMESTAMPTZ,
  revocation_reason       TEXT,

  seal                    TEXT,
  seal_version            INT NOT NULL DEFAULT 2,
  tsa_token               BYTEA,
  sealed_at               TIMESTAMPTZ,

  seal_attempt_count      INT NOT NULL DEFAULT 0,
  seal_max_attempts       INT NOT NULL DEFAULT 10,
  seal_last_attempted_at  TIMESTAMPTZ,
  seal_last_error         TEXT,
  seal_processing_started_at TIMESTAMPTZ,

  accepted_at             TIMESTAMPTZ NOT NULL,
  created_at              TIMESTAMPTZ NOT NULL,
  updated_at              TIMESTAMPTZ NOT NULL
);

ALTER TABLE agreement_acceptances
  ALTER COLUMN seal_version DROP DEFAULT,
  ALTER COLUMN seal_attempt_count DROP DEFAULT,
  ALTER COLUMN seal_max_attempts  DROP DEFAULT;

CREATE INDEX idx_agreement_acceptances_subject_agreement
  ON agreement_acceptances (organization_id, agreement_id, subject_id, accepted_at DESC)
  WHERE revoked_at IS NULL;

CREATE INDEX idx_agreement_acceptances_pending_seal
  ON agreement_acceptances (created_at ASC)
  WHERE seal IS NULL AND revoked_at IS NULL;

-- ─────────────────────────────────────────────
-- 7. sign_request_logs
-- ─────────────────────────────────────────────

CREATE TABLE sign_request_logs (
  id               TEXT PRIMARY KEY,
  tenant_id        TEXT NOT NULL,
  organization_id  TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
  agreement_id     TEXT REFERENCES agreements(id) ON DELETE CASCADE,

  request_path     TEXT NOT NULL,
  method           TEXT NOT NULL,
  status_code      INT  NOT NULL,
  error_code       TEXT NOT NULL,
  request_id       TEXT NOT NULL,
  occurred_at      TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_sign_request_logs_agreement_time
  ON sign_request_logs (agreement_id, occurred_at DESC)
  WHERE agreement_id IS NOT NULL;
