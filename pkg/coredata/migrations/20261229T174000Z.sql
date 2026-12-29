CREATE TABLE mcp_file_uploads (
    token TEXT PRIMARY KEY,
    identity_id TEXT NOT NULL,
    organization_id TEXT NOT NULL,
    file_id TEXT NOT NULL,
    file_name TEXT NOT NULL,
    mime_type TEXT NOT NULL,
    expected_size BIGINT NOT NULL,
    expected_digest_algorithm TEXT,
    expected_digest_value TEXT,
    staging_key TEXT NOT NULL,
    status TEXT NOT NULL,
    completed_file_id TEXT,
    completed_file_name TEXT,
    completed_mime_type TEXT,
    completed_file_size BIGINT,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL
);

CREATE INDEX idx_mcp_file_uploads_expires_at ON mcp_file_uploads (expires_at);
