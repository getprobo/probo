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

CREATE TABLE treatment_plans (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL,
    organization_id TEXT NOT NULL REFERENCES organizations(id)
        ON UPDATE CASCADE ON DELETE CASCADE,
    title TEXT NOT NULL,
    description TEXT,
    owner_profile_id TEXT REFERENCES iam_membership_profiles(id)
        ON UPDATE CASCADE ON DELETE RESTRICT,
    due_date DATE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL
);

CREATE TABLE treatment_plans_findings (
    treatment_plan_id TEXT NOT NULL REFERENCES treatment_plans(id)
        ON UPDATE CASCADE ON DELETE CASCADE,
    finding_id TEXT NOT NULL REFERENCES findings(id)
        ON UPDATE CASCADE ON DELETE CASCADE,
    tenant_id TEXT NOT NULL,
    organization_id TEXT NOT NULL REFERENCES organizations(id)
        ON UPDATE CASCADE ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    PRIMARY KEY (treatment_plan_id, finding_id)
);

CREATE TABLE treatment_plans_tasks (
    treatment_plan_id TEXT NOT NULL REFERENCES treatment_plans(id)
        ON UPDATE CASCADE ON DELETE CASCADE,
    task_id TEXT NOT NULL REFERENCES tasks(id)
        ON UPDATE CASCADE ON DELETE CASCADE,
    tenant_id TEXT NOT NULL,
    organization_id TEXT NOT NULL REFERENCES organizations(id)
        ON UPDATE CASCADE ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    PRIMARY KEY (treatment_plan_id, task_id)
);

-- Tasks now reach a finding through treatment plans. Each finding with
-- direct task links gets one plan, linked to that finding and to the
-- tasks that were linked to it. Owner and due date come from the finding.
CREATE TEMPORARY TABLE migrated_treatment_plans AS
SELECT
    generate_gid(decode_base64_unpadded(f.tenant_id), 153) AS id,
    f.id AS finding_id,
    f.tenant_id,
    f.organization_id,
    f.owner_id,
    f.due_date
FROM
    findings f
WHERE
    EXISTS (
        SELECT
            1
        FROM
            findings_tasks ft
        WHERE
            ft.finding_id = f.id
    );

INSERT INTO treatment_plans (
    id,
    tenant_id,
    organization_id,
    title,
    owner_profile_id,
    due_date,
    created_at,
    updated_at
)
SELECT
    mtp.id,
    mtp.tenant_id,
    mtp.organization_id,
    'Treatment plan',
    mtp.owner_id,
    mtp.due_date,
    now(),
    now()
FROM
    migrated_treatment_plans mtp;

INSERT INTO treatment_plans_findings (
    treatment_plan_id,
    finding_id,
    tenant_id,
    organization_id,
    created_at
)
SELECT
    mtp.id,
    mtp.finding_id,
    mtp.tenant_id,
    mtp.organization_id,
    now()
FROM
    migrated_treatment_plans mtp;

INSERT INTO treatment_plans_tasks (
    treatment_plan_id,
    task_id,
    tenant_id,
    organization_id,
    created_at
)
SELECT
    mtp.id,
    ft.task_id,
    mtp.tenant_id,
    mtp.organization_id,
    now()
FROM
    migrated_treatment_plans mtp
INNER JOIN
    findings_tasks ft ON ft.finding_id = mtp.finding_id;

DROP TABLE migrated_treatment_plans;

-- findings_tasks is kept as the historical record of the former finding-task links.
