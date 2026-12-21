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

ALTER TABLE access_review_campaign_sources
    DROP COLUMN csv_data;

ALTER TABLE access_review_entries
    DROP COLUMN identity_id;

ALTER TABLE access_review_sources
    DROP COLUMN name_synced_at,
    DROP COLUMN name_sync_attempts,
    DROP COLUMN name_sync_next_attempt_at;

ALTER TABLE audits
    DROP COLUMN report_file_id;

ALTER TABLE cp_accesses
    DROP COLUMN email,
    DROP COLUMN name;

ALTER TABLE document_versions
    DROP COLUMN search_vector;

ALTER TABLE evidences
    DROP COLUMN object_key,
    DROP COLUMN mime_type,
    DROP COLUMN size,
    DROP COLUMN filename;

ALTER TABLE iam_scim_events
    DROP COLUMN membership_id;

ALTER TABLE organizations
    DROP COLUMN scim_avatar_sync_enabled;

ALTER TABLE tasks
    DROP COLUMN version;

ALTER TABLE third_parties
    DROP COLUMN version,
    DROP COLUMN business_owner_profile_id,
    DROP COLUMN security_owner_profile_id,
    DROP COLUMN first_level;

ALTER TABLE third_party_compliance_reports
    DROP COLUMN file_key,
    DROP COLUMN file_size;
