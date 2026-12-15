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

-- 20260921T155710Z minted these ids with entity type 134 (TaskSyncJob)
-- instead of 136. Change events are append-only and keep the recorded id.

UPDATE access_review_campaign_sources
SET connector_account_id = gid_to_string(set_byte(decode_base64_unpadded(connector_account_id), 9, 136))
WHERE connector_account_id IS NOT NULL
    AND extract_entity_type(decode_base64_unpadded(connector_account_id)) = 134;

UPDATE assets
SET connector_account_id = gid_to_string(set_byte(decode_base64_unpadded(connector_account_id), 9, 136))
WHERE connector_account_id IS NOT NULL
    AND extract_entity_type(decode_base64_unpadded(connector_account_id)) = 134;

UPDATE connector_accounts
SET id = gid_to_string(set_byte(decode_base64_unpadded(id), 9, 136))
WHERE extract_entity_type(decode_base64_unpadded(id)) = 134;
