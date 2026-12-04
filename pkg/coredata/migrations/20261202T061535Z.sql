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

-- Existing agreements do not renew automatically. The DEFAULT stays:
-- probod deploys blue/green, and pods still running the previous release
-- insert agreements without this column until the rollout finishes. A
-- later migration drops it.
ALTER TABLE third_party_agreements ADD COLUMN auto_renew BOOLEAN NOT NULL DEFAULT FALSE;

ALTER TABLE third_party_agreements
    ADD COLUMN notice_period_days INTEGER
    CONSTRAINT third_party_agreements_notice_period_days_check
        CHECK (notice_period_days BETWEEN 0 AND 3650);

-- The last day to give notice before the agreement ends or renews.
ALTER TABLE third_party_agreements
    ADD COLUMN notice_deadline DATE GENERATED ALWAYS AS (valid_until - notice_period_days) STORED;
