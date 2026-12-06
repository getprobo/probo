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

-- A document can be reviewed on a schedule. review_frequency is the time
-- between reviews and next_review_date the date the next one is due; both
-- are optional. Every review, explicit or recorded by a publication, is a
-- row in document_reviews.

CREATE TYPE document_review_outcome AS ENUM (
    'NO_CHANGES',
    'UPDATED',
    'CHANGES_NEEDED'
);

ALTER TABLE documents
    ADD COLUMN review_frequency INTERVAL,
    ADD COLUMN review_owner_profile_id TEXT REFERENCES iam_membership_profiles(id)
        ON UPDATE CASCADE ON DELETE SET NULL,
    ADD COLUMN next_review_date DATE;

CREATE TABLE document_reviews (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL,
    organization_id TEXT NOT NULL REFERENCES organizations(id)
        ON UPDATE CASCADE ON DELETE CASCADE,
    document_id TEXT NOT NULL REFERENCES documents(id)
        ON UPDATE CASCADE ON DELETE CASCADE,
    document_version_id TEXT REFERENCES document_versions(id)
        ON UPDATE CASCADE ON DELETE SET NULL,
    reviewer_profile_id TEXT REFERENCES iam_membership_profiles(id)
        ON UPDATE CASCADE ON DELETE SET NULL,
    outcome document_review_outcome NOT NULL,
    comment TEXT,
    reviewed_at TIMESTAMP WITH TIME ZONE NOT NULL,
    next_review_date DATE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL
);
