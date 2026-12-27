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

ALTER TYPE notification_email_delivery RENAME TO notification_delivery;

ALTER TABLE notifications
    ADD COLUMN slack_count INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN last_slacked_at TIMESTAMP WITH TIME ZONE;

ALTER TABLE notifications
    ALTER COLUMN slack_count DROP DEFAULT;

ALTER TABLE notification_preferences
    ADD COLUMN slack_delivery notification_delivery NOT NULL DEFAULT 'WEEKLY';

ALTER TABLE notification_preferences
    ALTER COLUMN slack_delivery DROP DEFAULT;

CREATE TABLE notification_slack_weekly_sends (
    tenant_id TEXT NOT NULL,
    organization_id TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    recipient_profile_id TEXT NOT NULL REFERENCES iam_membership_profiles(id) ON DELETE CASCADE,
    week_start DATE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    PRIMARY KEY (recipient_profile_id, week_start)
);
