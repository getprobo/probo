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

-- A file upload tracks bytes a client sends separately from the request that
-- asked for them. It becomes a files row only once the upload completes, so
-- files keeps holding finished files only.
--
-- file_key stays null until the bytes are stored, and file_id until the upload
-- completes. request_fingerprint lets the caller reject a completion whose
-- request differs from the one that created the upload.

CREATE TYPE file_upload_status AS ENUM (
    'PENDING',
    'RECEIVED',
    'COMPLETED'
);

CREATE TABLE file_uploads (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL,
    organization_id TEXT NOT NULL REFERENCES organizations(id)
        ON UPDATE CASCADE ON DELETE CASCADE,
    identity_id TEXT NOT NULL REFERENCES identities(id)
        ON UPDATE CASCADE ON DELETE CASCADE,
    hashed_token BYTEA NOT NULL,
    request_fingerprint BYTEA NOT NULL,
    status file_upload_status NOT NULL,
    file_name TEXT NOT NULL,
    mime_type TEXT NOT NULL,
    file_size BIGINT NOT NULL,
    sha256_digest BYTEA,
    bucket_name TEXT NOT NULL,
    file_key UUID,
    file_id TEXT REFERENCES files(id)
        ON UPDATE CASCADE ON DELETE CASCADE,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL,
    CONSTRAINT file_uploads_hashed_token_key UNIQUE (hashed_token)
);

-- Child-side indexes for the cascading foreign keys above, and for the
-- garbage collector's expiry scan.
CREATE INDEX idx_file_uploads_organization_id ON file_uploads (organization_id);
CREATE INDEX idx_file_uploads_identity_id ON file_uploads (identity_id);
CREATE INDEX idx_file_uploads_file_id ON file_uploads (file_id);
CREATE INDEX idx_file_uploads_expires_at ON file_uploads (expires_at);
