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

-- The account a discovered row was found in. A typed row leaves it null.
-- Not a foreign key: deleting the account leaves the asset, including this id.
-- Backfill uses the sync that created the row, which is that account.

ALTER TABLE assets
    ADD COLUMN connector_account_id TEXT;

UPDATE assets AS asset
SET connector_account_id = discovered.connector_account_id
FROM (
    SELECT DISTINCT ON (event.asset_id)
        event.asset_id,
        sync.connector_account_id
    FROM asset_change_events AS event
    JOIN asset_syncs AS sync ON sync.id = event.asset_sync_id
    WHERE event.change_type = 'CREATED'
        AND event.asset_sync_id IS NOT NULL
    ORDER BY event.asset_id, event.observed_at ASC
) AS discovered
WHERE asset.id = discovered.asset_id
    AND asset.connector_account_id IS NULL;
