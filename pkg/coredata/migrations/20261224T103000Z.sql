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

-- Record that a person has seen a discovered asset. Existing discovered
-- rows are marked acknowledged so a deploy does not dump the whole
-- register onto the Discovered page. New discoveries stay unmarked.

ALTER TABLE assets
    ADD COLUMN acknowledged_at TIMESTAMPTZ,
    ADD COLUMN acknowledged_by_profile_id TEXT
        REFERENCES iam_membership_profiles(id)
        ON UPDATE CASCADE
        ON DELETE SET NULL;

UPDATE assets
SET acknowledged_at = created_at
WHERE connector_id IS NOT NULL
    AND kind IS NOT NULL
    AND external_id IS NOT NULL
    AND acknowledged_at IS NULL;

CREATE INDEX assets_unacknowledged_discovered_idx
    ON assets (organization_id, created_at DESC)
    WHERE acknowledged_at IS NULL
        AND connector_id IS NOT NULL
        AND kind IS NOT NULL
        AND external_id IS NOT NULL;
