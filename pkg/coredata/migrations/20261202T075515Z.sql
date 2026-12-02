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

ALTER TABLE evidences
    ADD COLUMN period_start TIMESTAMP WITH TIME ZONE,
    ADD COLUMN period_end TIMESTAMP WITH TIME ZONE,
    ADD COLUMN valid_until TIMESTAMP WITH TIME ZONE;

-- Evidence already added to a control with an evidence cadence stays valid
-- for one cadence after it was added, as new evidence does. The cadence in
-- effect when the evidence was added is not recorded, so this uses the
-- control's current cadence; the date can be edited afterwards.
UPDATE evidences e
SET valid_until = e.created_at + ic.evidence_cadence
FROM internal_controls ic
WHERE ic.id = e.internal_control_id
    AND ic.evidence_cadence IS NOT NULL
    AND ic.evidence_cadence > INTERVAL '0'
    AND e.state = 'FULFILLED';
