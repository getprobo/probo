// Copyright (c) 2026 Probo Inc <hello@probo.com>.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package coredata

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/gid"
)

const slackProbotProvider = "slack"

type NotificationSlackPreviousState struct {
	ID            gid.GID    `db:"id"`
	LastSlackedAt *time.Time `db:"last_slacked_at"`
}

func (g *NotificationEmailGroup) LoadNextSlackEachDue(
	ctx context.Context,
	conn pg.Querier,
	now time.Time,
	skip NotificationEmailSkip,
) error {
	skipOrganizationIDs, skipRecipientProfileIDs, skipTypes := skip.values()
	q := `
SELECT
    organization_id,
    recipient_profile_id,
    type,
    created_at
FROM
    notifications
WHERE
    status = @pending
    AND slack_count = 0
    AND COALESCE(
        (
            SELECT
                notification_preferences.slack_delivery
            FROM
                notification_preferences
            WHERE
                notification_preferences.recipient_profile_id = notifications.recipient_profile_id
                AND notification_preferences.notification_type = notifications.type
        ),
        @weekly::notification_delivery
    ) = @each::notification_delivery
    AND EXISTS (
        SELECT
            1
        FROM
            iam_membership_profiles
        JOIN slackbot_installations
            ON slackbot_installations.organization_id = notifications.organization_id
            AND slackbot_installations.status = @installation_active
        JOIN probot_identity_bindings
            ON probot_identity_bindings.identity_id = iam_membership_profiles.identity_id
            AND probot_identity_bindings.provider = @slack_provider
            AND probot_identity_bindings.external_tenant_id = slackbot_installations.team_id
        WHERE
            iam_membership_profiles.id = notifications.recipient_profile_id
            AND iam_membership_profiles.state = @recipient_state
            AND (
                iam_membership_profiles.contract_end_date IS NULL
                OR iam_membership_profiles.contract_end_date >= @now::date
            )
    )
    AND NOT EXISTS (
        SELECT
            1
        FROM
            unnest(
                @skip_organization_ids::text[],
                @skip_recipient_profile_ids::text[],
                @skip_types::text[]
            ) AS skipped(organization_id, recipient_profile_id, notification_type)
        WHERE
            notifications.organization_id = skipped.organization_id
            AND notifications.recipient_profile_id = skipped.recipient_profile_id
            AND notifications.type::text = skipped.notification_type
    )
ORDER BY
    created_at
LIMIT 1
`

	rows, err := conn.Query(
		ctx,
		q,
		pgx.StrictNamedArgs{
			"pending":                    NotificationStatusPending,
			"each":                       NotificationDeliveryEach,
			"weekly":                     NotificationDeliveryWeekly,
			"installation_active":        SlackbotInstallationStatusActive,
			"slack_provider":             slackProbotProvider,
			"recipient_state":            ProfileStateActive,
			"now":                        now,
			"skip_organization_ids":      skipOrganizationIDs,
			"skip_recipient_profile_ids": skipRecipientProfileIDs,
			"skip_types":                 skipTypes,
		},
	)
	if err != nil {
		return fmt.Errorf("cannot query next each notification slack: %w", err)
	}

	group, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[NotificationEmailGroup])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect next each notification slack: %w", err)
	}

	*g = group

	return nil
}

func (g *NotificationEmailGroup) LoadNextSlackRemindersDue(
	ctx context.Context,
	conn pg.Querier,
	now time.Time,
	debounceBefore time.Time,
	reminderInterval time.Duration,
	skip NotificationEmailSkip,
) error {
	skipOrganizationIDs, skipRecipientProfileIDs, skipTypes := skip.values()
	q := `
SELECT
    organization_id,
    recipient_profile_id,
    type,
    created_at
FROM
    notifications
WHERE
    status = @pending
    AND slack_count < @max_notifications
    AND (
        (
            slack_count = 0
            AND created_at < @debounce_before
        )
        OR (
            slack_count > 0
            AND EXTRACT(ISODOW FROM @now AT TIME ZONE 'UTC') BETWEEN 1 AND 5
            AND @now > (
                last_slacked_at
                    + make_interval(secs => @reminder_interval_seconds * slack_count)
                    + CASE EXTRACT(ISODOW FROM (last_slacked_at + make_interval(secs => @reminder_interval_seconds * slack_count)) AT TIME ZONE 'UTC')
                        WHEN 6 THEN INTERVAL '2 days'
                        WHEN 7 THEN INTERVAL '1 day'
                        ELSE INTERVAL '0'
                    END
            )
        )
    )
    AND COALESCE(
        (
            SELECT
                notification_preferences.slack_delivery
            FROM
                notification_preferences
            WHERE
                notification_preferences.recipient_profile_id = notifications.recipient_profile_id
                AND notification_preferences.notification_type = notifications.type
        ),
        @weekly::notification_delivery
    ) = @reminders::notification_delivery
    AND EXISTS (
        SELECT
            1
        FROM
            iam_membership_profiles
        JOIN slackbot_installations
            ON slackbot_installations.organization_id = notifications.organization_id
            AND slackbot_installations.status = @installation_active
        JOIN probot_identity_bindings
            ON probot_identity_bindings.identity_id = iam_membership_profiles.identity_id
            AND probot_identity_bindings.provider = @slack_provider
            AND probot_identity_bindings.external_tenant_id = slackbot_installations.team_id
        WHERE
            iam_membership_profiles.id = notifications.recipient_profile_id
            AND iam_membership_profiles.state = @recipient_state
            AND (
                iam_membership_profiles.contract_end_date IS NULL
                OR iam_membership_profiles.contract_end_date >= @now::date
            )
    )
    AND NOT EXISTS (
        SELECT
            1
        FROM
            unnest(
                @skip_organization_ids::text[],
                @skip_recipient_profile_ids::text[],
                @skip_types::text[]
            ) AS skipped(organization_id, recipient_profile_id, notification_type)
        WHERE
            notifications.organization_id = skipped.organization_id
            AND notifications.recipient_profile_id = skipped.recipient_profile_id
            AND notifications.type::text = skipped.notification_type
    )
ORDER BY
    created_at
LIMIT 1
`

	rows, err := conn.Query(
		ctx,
		q,
		pgx.StrictNamedArgs{
			"pending":                    NotificationStatusPending,
			"max_notifications":          NotificationMaxCount,
			"debounce_before":            debounceBefore,
			"now":                        now,
			"reminder_interval_seconds":  reminderInterval.Seconds(),
			"reminders":                  NotificationDeliveryReminders,
			"weekly":                     NotificationDeliveryWeekly,
			"installation_active":        SlackbotInstallationStatusActive,
			"slack_provider":             slackProbotProvider,
			"recipient_state":            ProfileStateActive,
			"skip_organization_ids":      skipOrganizationIDs,
			"skip_recipient_profile_ids": skipRecipientProfileIDs,
			"skip_types":                 skipTypes,
		},
	)
	if err != nil {
		return fmt.Errorf("cannot query next reminders notification slack: %w", err)
	}

	group, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[NotificationEmailGroup])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect next reminders notification slack: %w", err)
	}

	*g = group

	return nil
}

func (ns *Notifications) UpdateDueSlackEach(
	ctx context.Context,
	conn pg.Tx,
	group NotificationEmailGroup,
	now time.Time,
) error {
	q := `
UPDATE
    notifications
SET
    slack_count = slack_count + 1,
    last_slacked_at = @now,
    updated_at = @now
WHERE
    organization_id = @organization_id
    AND recipient_profile_id = @recipient_profile_id
    AND type = @notification_type
    AND status = @pending
    AND slack_count = 0
    AND COALESCE(
        (
            SELECT
                notification_preferences.slack_delivery
            FROM
                notification_preferences
            WHERE
                notification_preferences.recipient_profile_id = notifications.recipient_profile_id
                AND notification_preferences.notification_type = notifications.type
        ),
        @weekly::notification_delivery
    ) = @each::notification_delivery
RETURNING
    id,
    organization_id,
    recipient_profile_id,
    type,
    subject_id,
    attributes,
    status,
    read_at,
    email_count,
    last_emailed_at,
    slack_count,
    last_slacked_at,
    created_at,
    updated_at
`

	rows, err := conn.Query(
		ctx,
		q,
		pgx.StrictNamedArgs{
			"organization_id":      group.OrganizationID,
			"recipient_profile_id": group.RecipientProfileID,
			"notification_type":    group.Type,
			"pending":              NotificationStatusPending,
			"now":                  now,
			"each":                 NotificationDeliveryEach,
			"weekly":               NotificationDeliveryWeekly,
		},
	)
	if err != nil {
		return fmt.Errorf("cannot update due each notification slack: %w", err)
	}

	claimed, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Notification])
	if err != nil {
		return fmt.Errorf("cannot collect due each notification slack: %w", err)
	}

	*ns = claimed

	return nil
}

func (ns *Notifications) UpdateDueSlackReminders(
	ctx context.Context,
	conn pg.Tx,
	group NotificationEmailGroup,
	now time.Time,
	debounceBefore time.Time,
	reminderInterval time.Duration,
) error {
	q := `
UPDATE
    notifications
SET
    slack_count = slack_count + 1,
    last_slacked_at = @now,
    updated_at = @now
WHERE
    organization_id = @organization_id
    AND recipient_profile_id = @recipient_profile_id
    AND type = @notification_type
    AND status = @pending
    AND slack_count < @max_notifications
    AND (
        (
            slack_count = 0
            AND created_at < @debounce_before
        )
        OR (
            slack_count > 0
            AND EXTRACT(ISODOW FROM @now AT TIME ZONE 'UTC') BETWEEN 1 AND 5
            AND @now > (
                last_slacked_at
                    + make_interval(secs => @reminder_interval_seconds * slack_count)
                    + CASE EXTRACT(ISODOW FROM (last_slacked_at + make_interval(secs => @reminder_interval_seconds * slack_count)) AT TIME ZONE 'UTC')
                        WHEN 6 THEN INTERVAL '2 days'
                        WHEN 7 THEN INTERVAL '1 day'
                        ELSE INTERVAL '0'
                    END
            )
        )
    )
    AND COALESCE(
        (
            SELECT
                notification_preferences.slack_delivery
            FROM
                notification_preferences
            WHERE
                notification_preferences.recipient_profile_id = notifications.recipient_profile_id
                AND notification_preferences.notification_type = notifications.type
        ),
        @weekly::notification_delivery
    ) = @reminders::notification_delivery
RETURNING
    id,
    organization_id,
    recipient_profile_id,
    type,
    subject_id,
    attributes,
    status,
    read_at,
    email_count,
    last_emailed_at,
    slack_count,
    last_slacked_at,
    created_at,
    updated_at
`

	rows, err := conn.Query(
		ctx,
		q,
		pgx.StrictNamedArgs{
			"organization_id":           group.OrganizationID,
			"recipient_profile_id":      group.RecipientProfileID,
			"notification_type":         group.Type,
			"pending":                   NotificationStatusPending,
			"max_notifications":         NotificationMaxCount,
			"debounce_before":           debounceBefore,
			"now":                       now,
			"reminder_interval_seconds": reminderInterval.Seconds(),
			"reminders":                 NotificationDeliveryReminders,
			"weekly":                    NotificationDeliveryWeekly,
		},
	)
	if err != nil {
		return fmt.Errorf("cannot update due reminders notification slack: %w", err)
	}

	claimed, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Notification])
	if err != nil {
		return fmt.Errorf("cannot collect due reminders notification slack: %w", err)
	}

	*ns = claimed

	return nil
}

func (ns *Notifications) UpdateOpenSlackReminders(
	ctx context.Context,
	conn pg.Tx,
	group NotificationEmailGroup,
	now time.Time,
) error {
	q := `
UPDATE
    notifications
SET
    slack_count = slack_count + 1,
    last_slacked_at = @now,
    updated_at = @now
WHERE
    organization_id = @organization_id
    AND recipient_profile_id = @recipient_profile_id
    AND type = @notification_type
    AND status = @pending
    AND slack_count < @max_notifications
    AND last_slacked_at IS DISTINCT FROM @now
    AND COALESCE(
        (
            SELECT
                notification_preferences.slack_delivery
            FROM
                notification_preferences
            WHERE
                notification_preferences.recipient_profile_id = notifications.recipient_profile_id
                AND notification_preferences.notification_type = notifications.type
        ),
        @weekly::notification_delivery
    ) = @reminders::notification_delivery
RETURNING
    id,
    organization_id,
    recipient_profile_id,
    type,
    subject_id,
    attributes,
    status,
    read_at,
    email_count,
    last_emailed_at,
    slack_count,
    last_slacked_at,
    created_at,
    updated_at
`

	rows, err := conn.Query(
		ctx,
		q,
		pgx.StrictNamedArgs{
			"organization_id":      group.OrganizationID,
			"recipient_profile_id": group.RecipientProfileID,
			"notification_type":    group.Type,
			"pending":              NotificationStatusPending,
			"max_notifications":    NotificationMaxCount,
			"now":                  now,
			"reminders":            NotificationDeliveryReminders,
			"weekly":               NotificationDeliveryWeekly,
		},
	)
	if err != nil {
		return fmt.Errorf("cannot update open reminder slack notifications: %w", err)
	}

	advanced, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Notification])
	if err != nil {
		return fmt.Errorf("cannot collect open reminder slack notifications: %w", err)
	}

	*ns = advanced

	return nil
}

func LoadPendingSlackStatesForUpdate(
	ctx context.Context,
	conn pg.Tx,
	group NotificationEmailGroup,
) ([]NotificationSlackPreviousState, error) {
	q := `
SELECT
    id,
    last_slacked_at
FROM
    notifications
WHERE
    organization_id = @organization_id
    AND recipient_profile_id = @recipient_profile_id
    AND type = @notification_type
    AND status = @pending
FOR UPDATE
`

	rows, err := conn.Query(
		ctx,
		q,
		pgx.StrictNamedArgs{
			"organization_id":      group.OrganizationID,
			"recipient_profile_id": group.RecipientProfileID,
			"notification_type":    group.Type,
			"pending":              NotificationStatusPending,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot query pending notification slack states: %w", err)
	}

	states, err := pgx.CollectRows(rows, pgx.RowToStructByName[NotificationSlackPreviousState])
	if err != nil {
		return nil, fmt.Errorf("cannot collect pending notification slack states: %w", err)
	}

	return states, nil
}

func RevertSlackClaims(
	ctx context.Context,
	conn pg.Tx,
	ids []gid.GID,
	previousLastSlackedAt []*time.Time,
	claimedAt time.Time,
	now time.Time,
) error {
	if len(ids) == 0 {
		return nil
	}

	rawIDs := make([]string, len(ids))
	for i, id := range ids {
		rawIDs[i] = id.String()
	}

	q := `
UPDATE
    notifications
SET
    slack_count = GREATEST(notifications.slack_count - 1, 0),
    last_slacked_at = prev.last_slacked_at,
    updated_at = @now
FROM
    unnest(@ids::text[], @previous_last_slacked_at::timestamptz[]) AS prev(id, last_slacked_at)
WHERE
    notifications.id = prev.id
    AND notifications.last_slacked_at = @claimed_at
`

	_, err := conn.Exec(
		ctx,
		q,
		pgx.StrictNamedArgs{
			"ids":                      rawIDs,
			"previous_last_slacked_at": previousLastSlackedAt,
			"claimed_at":               claimedAt,
			"now":                      now,
		},
	)
	if err != nil {
		return fmt.Errorf("cannot revert slack notification claims: %w", err)
	}

	return nil
}

// ClaimNextWeeklySlackNotificationRecipient records this week for one
// membership profile that has an active Slackbot installation + Slack Probot
// binding and at least one pending notification with weekly Slack delivery
// (including the default WEEKLY setting).
func ClaimNextWeeklySlackNotificationRecipient(
	ctx context.Context,
	conn pg.Tx,
	weekStart time.Time,
	now time.Time,
) (WeeklyNotificationRecipient, error) {
	q := `
INSERT INTO notification_slack_weekly_sends (
	tenant_id,
	organization_id,
	recipient_profile_id,
	week_start,
	created_at
)
SELECT
	iam_membership_profiles.tenant_id,
	iam_membership_profiles.organization_id,
	iam_membership_profiles.id,
	@week_start::date,
	@claimed_at
FROM
	iam_membership_profiles
JOIN slackbot_installations
	ON slackbot_installations.organization_id = iam_membership_profiles.organization_id
	AND slackbot_installations.status = @installation_active
JOIN probot_identity_bindings
	ON probot_identity_bindings.identity_id = iam_membership_profiles.identity_id
	AND probot_identity_bindings.provider = @slack_provider
	AND probot_identity_bindings.external_tenant_id = slackbot_installations.team_id
WHERE
	iam_membership_profiles.state = @recipient_state
	AND (
		iam_membership_profiles.contract_end_date IS NULL
		OR iam_membership_profiles.contract_end_date >= @today::date
	)
	AND EXISTS (
		SELECT 1
		FROM notifications
		WHERE notifications.organization_id = iam_membership_profiles.organization_id
			AND notifications.recipient_profile_id = iam_membership_profiles.id
			AND notifications.status = @pending
			AND COALESCE(
				(
					SELECT notification_preferences.slack_delivery
					FROM notification_preferences
					WHERE notification_preferences.recipient_profile_id = notifications.recipient_profile_id
						AND notification_preferences.notification_type = notifications.type
				),
				@weekly::notification_delivery
			) = @weekly::notification_delivery
	)
	AND NOT EXISTS (
		SELECT 1
		FROM notification_slack_weekly_sends existing
		WHERE existing.recipient_profile_id = iam_membership_profiles.id
			AND existing.week_start = @week_start::date
	)
ORDER BY
	iam_membership_profiles.id
LIMIT 1
ON CONFLICT (recipient_profile_id, week_start) DO NOTHING
RETURNING
	organization_id,
	recipient_profile_id
`

	args := pgx.StrictNamedArgs{
		"week_start":          weekStart,
		"claimed_at":          now,
		"today":               now,
		"weekly":              NotificationDeliveryWeekly,
		"pending":             NotificationStatusPending,
		"installation_active": SlackbotInstallationStatusActive,
		"slack_provider":      slackProbotProvider,
		"recipient_state":     ProfileStateActive,
	}

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return WeeklyNotificationRecipient{}, fmt.Errorf("cannot claim weekly slack notification recipient: %w", err)
	}

	recipient, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[WeeklyNotificationRecipient])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return WeeklyNotificationRecipient{}, ErrResourceNotFound
		}

		return WeeklyNotificationRecipient{}, fmt.Errorf("cannot collect weekly slack notification recipient: %w", err)
	}

	return recipient, nil
}
