// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"go.gearno.de/kit/pg"
	"go.gearno.de/x/ref"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/iam/policy"
	"go.probo.inc/probo/pkg/page"
)

var emptyJSONObject = json.RawMessage(`{}`)

var (
	_ Searchable = (*Device)(nil)
)

type (
	Device struct {
		ID             gid.GID         `db:"id"`
		TenantID       gid.TenantID    `db:"tenant_id"`
		OrganizationID gid.GID         `db:"organization_id"`
		State          DeviceState     `db:"state"`
		HardwareUUID   *string         `db:"hardware_uuid"`
		SerialNumber   *string         `db:"serial_number"`
		Hostname       *string         `db:"hostname"`
		Platform       *DevicePlatform `db:"platform"`
		OSVersion      *string         `db:"os_version"`
		AgentVersion   *string         `db:"agent_version"`
		APIKeyHash     []byte          `db:"api_key_hash"`
		OwnerID        *gid.GID        `db:"owner_profile_id"`
		Labels         json.RawMessage `db:"labels"`
		EnrolledAt     *time.Time      `db:"enrolled_at"`
		LastSeenAt     *time.Time      `db:"last_seen_at"`
		RevokedAt      *time.Time      `db:"revoked_at"`
		DeletedAt      *time.Time      `db:"deleted_at"`
		CreatedAt      time.Time       `db:"created_at"`
		UpdatedAt      time.Time       `db:"updated_at"`
	}

	Devices []*Device
)

func (d *Device) CursorKey(orderBy DeviceOrderField) page.CursorKey {
	switch orderBy {
	case DeviceOrderFieldCreatedAt:
		return page.NewCursorKey(d.ID, d.CreatedAt)
	case DeviceOrderFieldUpdatedAt:
		return page.NewCursorKey(d.ID, d.UpdatedAt)
	case DeviceOrderFieldHostname:
		hostname := ""
		if d.Hostname != nil {
			hostname = *d.Hostname
		}

		return page.NewCursorKey(d.ID, hostname)
	case DeviceOrderFieldLastSeenAt:
		lastSeen := time.Time{}
		if d.LastSeenAt != nil {
			lastSeen = *d.LastSeenAt
		}

		return page.NewCursorKey(d.ID, lastSeen)
	}

	panic(fmt.Sprintf("unsupported order by: %s", orderBy))
}

func (d Device) SearchTitle() string {
	for _, part := range []*string{d.Hostname, d.SerialNumber, d.HardwareUUID} {
		if part == nil || strings.TrimSpace(*part) == "" {
			continue
		}

		return *part
	}

	return ""
}

func (d Device) SearchText() []string {
	platform := ""
	if d.Platform != nil {
		platform = d.Platform.String()
	}

	return []string{
		ref.UnrefOrZero(d.Hostname),
		ref.UnrefOrZero(d.SerialNumber),
		ref.UnrefOrZero(d.HardwareUUID),
		ref.UnrefOrZero(d.OSVersion),
		ref.UnrefOrZero(d.AgentVersion),
		platform,
		string(d.Labels),
	}
}

func (d *Device) AuthorizationAttributes(
	ctx context.Context,
	conn pg.Querier,
	resourceIDs []gid.GID,
) (policy.AttributesByID, error) {
	q := `
SELECT
    id,
    organization_id,
    owner_profile_id
FROM
    devices
WHERE
    id = ANY(@resource_ids::text[])
    AND deleted_at IS NULL
`

	rows, err := conn.Query(ctx, q, pgx.StrictNamedArgs{"resource_ids": resourceIDs})
	if err != nil {
		return nil, fmt.Errorf("cannot query device authorization attributes: %w", err)
	}
	defer rows.Close()

	attrsByID := make(policy.AttributesByID, len(resourceIDs))
	ownerProfileByDeviceID := make(map[gid.GID]*gid.GID, len(resourceIDs))
	profileIDSet := make(map[gid.GID]struct{})

	for rows.Next() {
		var (
			id, organizationID gid.GID
			ownerProfileID     *gid.GID
		)
		if err := rows.Scan(&id, &organizationID, &ownerProfileID); err != nil {
			return nil, fmt.Errorf("cannot scan device authorization attributes: %w", err)
		}

		attrsByID[id] = policy.Attributes{
			"organization_id": organizationID.String(),
		}
		ownerProfileByDeviceID[id] = ownerProfileID

		if ownerProfileID != nil {
			profileIDSet[*ownerProfileID] = struct{}{}
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("cannot iterate device authorization attributes: %w", err)
	}

	if len(profileIDSet) > 0 {
		profileIDs := make([]gid.GID, 0, len(profileIDSet))
		for profileID := range profileIDSet {
			profileIDs = append(profileIDs, profileID)
		}

		var profile MembershipProfile

		profileAttrsByID, err := profile.AuthorizationAttributes(ctx, conn, profileIDs)
		if err != nil {
			return nil, fmt.Errorf("cannot load profile authorization attributes: %w", err)
		}

		identityByProfileID := make(map[gid.GID]string, len(profileAttrsByID))
		for profileID, profileAttrs := range profileAttrsByID {
			if identityID, ok := profileAttrs["identity_id"]; ok {
				identityByProfileID[profileID] = identityID
			}
		}

		for deviceID, ownerProfileID := range ownerProfileByDeviceID {
			if ownerProfileID == nil {
				continue
			}

			if ownerIdentityID, ok := identityByProfileID[*ownerProfileID]; ok {
				attrsByID[deviceID]["owner_id"] = ownerIdentityID
			}
		}
	}

	return attrsByID, nil
}

func (d *Device) LoadByID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	deviceID gid.GID,
) error {
	q := `
SELECT
	id,
	tenant_id,
	organization_id,
	state,
	hardware_uuid,
	serial_number,
	hostname,
	platform,
	os_version,
	agent_version,
	api_key_hash,
	owner_profile_id,
	labels,
	enrolled_at,
	last_seen_at,
	revoked_at,
	deleted_at,
	created_at,
	updated_at
FROM
	devices
WHERE
	%s
	AND id = @device_id
	AND deleted_at IS NULL
LIMIT 1;
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"device_id": deviceID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query device: %w", err)
	}

	device, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Device])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect device: %w", err)
	}

	*d = device

	return nil
}

func (ds *Devices) LoadByIDs(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	deviceIDs []gid.GID,
) error {
	if len(deviceIDs) == 0 {
		*ds = nil
		return nil
	}

	q := `
SELECT
	id,
	tenant_id,
	organization_id,
	state,
	hardware_uuid,
	serial_number,
	hostname,
	platform,
	os_version,
	agent_version,
	api_key_hash,
	owner_profile_id,
	labels,
	enrolled_at,
	last_seen_at,
	revoked_at,
	deleted_at,
	created_at,
	updated_at
FROM
	devices
WHERE
	%s
	AND id = ANY(@device_ids)
	AND deleted_at IS NULL
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"device_ids": deviceIDs}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query devices: %w", err)
	}

	items, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Device])
	if err != nil {
		return fmt.Errorf("cannot collect devices: %w", err)
	}

	*ds = items

	if len(items) != len(gid.NewSet(deviceIDs...)) {
		return ErrResourceNotFound
	}

	return nil
}

func (d *Device) LoadByIDForUpdate(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	deviceID gid.GID,
) error {
	q := `
SELECT
	id,
	tenant_id,
	organization_id,
	state,
	hardware_uuid,
	serial_number,
	hostname,
	platform,
	os_version,
	agent_version,
	api_key_hash,
	owner_profile_id,
	labels,
	enrolled_at,
	last_seen_at,
	revoked_at,
	deleted_at,
	created_at,
	updated_at
FROM
	devices
WHERE
	%s
	AND id = @device_id
	AND deleted_at IS NULL
LIMIT 1
FOR UPDATE;
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"device_id": deviceID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query device: %w", err)
	}

	device, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Device])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect device: %w", err)
	}

	*d = device

	return nil
}

// LoadByAPIKeyHash loads a non-revoked device by its API key hash without
// requiring a tenant scope (the device key itself is the credential).
func (d *Device) LoadByAPIKeyHash(
	ctx context.Context,
	conn pg.Querier,
	apiKeyHash []byte,
) error {
	q := `
SELECT
	id,
	tenant_id,
	organization_id,
	state,
	hardware_uuid,
	serial_number,
	hostname,
	platform,
	os_version,
	agent_version,
	api_key_hash,
	owner_profile_id,
	labels,
	enrolled_at,
	last_seen_at,
	revoked_at,
	deleted_at,
	created_at,
	updated_at
FROM
	devices
WHERE
	api_key_hash = @api_key_hash
	AND state != @revoked_state
	AND deleted_at IS NULL
LIMIT 1;
`

	args := pgx.StrictNamedArgs{
		"api_key_hash":  apiKeyHash,
		"revoked_state": DeviceStateRevoked,
	}

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query device by api key hash: %w", err)
	}

	device, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Device])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect device: %w", err)
	}

	*d = device

	return nil
}

func (d *Device) LoadByHardwareUUID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
	hardwareUUID string,
) error {
	q := `
SELECT
	id,
	tenant_id,
	organization_id,
	state,
	hardware_uuid,
	serial_number,
	hostname,
	platform,
	os_version,
	agent_version,
	api_key_hash,
	owner_profile_id,
	labels,
	enrolled_at,
	last_seen_at,
	revoked_at,
	deleted_at,
	created_at,
	updated_at
FROM
	devices
WHERE
	%s
	AND organization_id = @organization_id
	AND hardware_uuid = @hardware_uuid
	AND deleted_at IS NULL
LIMIT 1;
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"organization_id": organizationID,
		"hardware_uuid":   hardwareUUID,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query device by hardware uuid: %w", err)
	}

	device, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Device])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect device: %w", err)
	}

	*d = device

	return nil
}

func (d *Device) LoadByOrganizationAndSerial(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
	serialNumber string,
) error {
	q := fmt.Sprintf(`
SELECT
	id,
	tenant_id,
	organization_id,
	state,
	hardware_uuid,
	serial_number,
	hostname,
	platform,
	os_version,
	agent_version,
	api_key_hash,
	owner_profile_id,
	labels,
	enrolled_at,
	last_seen_at,
	revoked_at,
	deleted_at,
	created_at,
	updated_at
FROM
	devices
WHERE
	%s
	AND organization_id = @organization_id
	AND serial_number = @serial_number
	AND state != @revoked_state
	AND deleted_at IS NULL
LIMIT 1
`, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"organization_id": organizationID,
		"serial_number":   serialNumber,
		"revoked_state":   DeviceStateRevoked,
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query device by serial number: %w", err)
	}

	device, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Device])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect device by serial number: %w", err)
	}

	*d = device

	return nil
}

// ReleaseUnenrolledSerial frees a serial held by an Apple Business Manager
// placeholder so the probo-agent row can keep that serial. An enrolled device
// is left in place.
func ReleaseUnenrolledSerial(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	organizationID gid.GID,
	keepID gid.GID,
	serialNumber string,
) error {
	other := &Device{}

	err := other.LoadByOrganizationAndSerial(ctx, conn, scope, organizationID, serialNumber)
	if errors.Is(err, ErrResourceNotFound) {
		return nil
	}

	if err != nil {
		return err
	}

	if other.ID == keepID {
		return nil
	}

	if len(other.APIKeyHash) > 0 {
		return ErrSerialAlreadyEnrolled
	}

	now := time.Now()
	if err := MoveOpenCommands(ctx, conn, scope, other.ID, keepID, now); err != nil {
		return err
	}

	q := fmt.Sprintf(`
UPDATE devices
SET
    serial_number = NULL,
    state = @revoked_state,
    revoked_at = @now,
    deleted_at = @now,
    updated_at = @now
WHERE
    %s
    AND id = @device_id
    AND api_key_hash IS NULL
    AND state = @pending_state
    AND deleted_at IS NULL
`, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"device_id":     other.ID,
		"revoked_state": DeviceStateRevoked,
		"pending_state": DeviceStatePending,
		"now":           now,
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot release unenrolled device serial: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrSerialAlreadyEnrolled
	}

	if err := DeleteSearchResource(ctx, conn, other.ID); err != nil {
		return fmt.Errorf("cannot delete search resource: %w", err)
	}

	return nil
}

func (d Device) Insert(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	labels := d.Labels
	if len(labels) == 0 {
		labels = emptyJSONObject
	}

	q := `
INSERT INTO devices (
    id,
    tenant_id,
    organization_id,
    state,
    hardware_uuid,
    serial_number,
    hostname,
    platform,
    os_version,
    agent_version,
    api_key_hash,
    owner_profile_id,
    labels,
    enrolled_at,
    last_seen_at,
    revoked_at,
    created_at,
    updated_at
) VALUES (
    @device_id,
    @tenant_id,
    @organization_id,
    @state,
    @hardware_uuid,
    @serial_number,
    @hostname,
    @platform,
    @os_version,
    @agent_version,
    @api_key_hash,
    @owner_profile_id,
    @labels,
    @enrolled_at,
    @last_seen_at,
    @revoked_at,
    @created_at,
    @updated_at
)
`
	args := pgx.StrictNamedArgs{
		"device_id":        d.ID,
		"tenant_id":        scope.GetTenantID(),
		"organization_id":  d.OrganizationID,
		"state":            d.State,
		"hardware_uuid":    d.HardwareUUID,
		"serial_number":    d.SerialNumber,
		"hostname":         d.Hostname,
		"platform":         d.Platform,
		"os_version":       d.OSVersion,
		"agent_version":    d.AgentVersion,
		"api_key_hash":     d.APIKeyHash,
		"owner_profile_id": d.OwnerID,
		"labels":           labels,
		"enrolled_at":      d.EnrolledAt,
		"last_seen_at":     d.LastSeenAt,
		"revoked_at":       d.RevokedAt,
		"created_at":       d.CreatedAt,
		"updated_at":       d.UpdatedAt,
	}

	_, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot insert device: %w", err)
	}

	return nil
}

func (d *Device) SetAPIKeyHash(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	apiKeyHash []byte,
) error {
	now := time.Now()

	q := fmt.Sprintf(`
UPDATE devices
SET
    api_key_hash = @api_key_hash,
    updated_at = @updated_at
WHERE %s
    AND id = @device_id
    AND state = @pending_state
    AND api_key_hash IS NULL
    AND deleted_at IS NULL
`, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"device_id":     d.ID,
		"api_key_hash":  apiKeyHash,
		"updated_at":    now,
		"pending_state": DeviceStatePending,
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := conn.Exec(ctx, q, args)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23505" && pgErr.ConstraintName == "devices_api_key_hash_idx" {
			return ErrResourceAlreadyExists
		}

		return fmt.Errorf("cannot set device api key hash: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	d.APIKeyHash = apiKeyHash
	d.UpdatedAt = now

	return nil
}

// DiscardPending clears the API key, revokes, and soft-deletes a pending
// device in one update. An active or already deleted row is left unchanged.
// The hash is cleared because Revoke keeps it, and DeleteOrphans skips any
// device that still has one.
func (d *Device) DiscardPending(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	q := fmt.Sprintf(`
UPDATE devices
SET
    api_key_hash = NULL,
    state = @revoked_state,
    revoked_at = @now,
    deleted_at = @now,
    updated_at = @now
WHERE %s
    AND id = @device_id
    AND state = @pending_state
    AND deleted_at IS NULL
RETURNING
    id,
    tenant_id,
    organization_id,
    state,
    hardware_uuid,
    serial_number,
    hostname,
    platform,
    os_version,
    agent_version,
    api_key_hash,
    owner_profile_id,
    labels,
    enrolled_at,
    last_seen_at,
    revoked_at,
    deleted_at,
    created_at,
    updated_at
`, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"device_id":     d.ID,
		"revoked_state": DeviceStateRevoked,
		"pending_state": DeviceStatePending,
		"now":           time.Now(),
	}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot discard pending device: %w", err)
	}

	device, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Device])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceNotFound
		}

		return fmt.Errorf("cannot collect discarded device: %w", err)
	}

	*d = device

	return nil
}

func (d *Device) Activate(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	now := time.Now()

	q := fmt.Sprintf(`
UPDATE devices
SET
    hardware_uuid = @hardware_uuid,
    serial_number = @serial_number,
    hostname = @hostname,
    platform = @platform,
    os_version = @os_version,
    agent_version = @agent_version,
    state = @active_state,
    enrolled_at = @now,
    last_seen_at = @now,
    updated_at = @now
WHERE %s
    AND id = @device_id
    AND state = @pending_state
    AND deleted_at IS NULL
`, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"device_id":     d.ID,
		"hardware_uuid": d.HardwareUUID,
		"serial_number": d.SerialNumber,
		"hostname":      d.Hostname,
		"platform":      d.Platform,
		"os_version":    d.OSVersion,
		"agent_version": d.AgentVersion,
		"active_state":  DeviceStateActive,
		"pending_state": DeviceStatePending,
		"now":           now,
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := conn.Exec(ctx, q, args)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23505" {
			switch pgErr.ConstraintName {
			case "devices_org_hardware_uuid_idx":
				return ErrResourceAlreadyExists
			case "devices_org_serial_number_idx":
				return ErrSerialAlreadyEnrolled
			}
		}

		return fmt.Errorf("cannot activate device: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	d.State = DeviceStateActive
	d.EnrolledAt = &now
	d.LastSeenAt = &now
	d.UpdatedAt = now

	return nil
}

func (d *Device) UpdateHeartbeat(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	now := time.Now()

	q := fmt.Sprintf(`
UPDATE devices
SET
    serial_number = @serial_number,
    hostname = @hostname,
    os_version = @os_version,
    agent_version = @agent_version,
    last_seen_at = @last_seen_at,
    updated_at = @updated_at
WHERE %s
    AND id = @device_id
    AND state = @active_state
    AND deleted_at IS NULL
`, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"device_id":     d.ID,
		"serial_number": d.SerialNumber,
		"hostname":      d.Hostname,
		"os_version":    d.OSVersion,
		"agent_version": d.AgentVersion,
		"last_seen_at":  now,
		"updated_at":    now,
		"active_state":  DeviceStateActive,
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := conn.Exec(ctx, q, args)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23505" && pgErr.ConstraintName == "devices_org_serial_number_idx" {
			return ErrSerialAlreadyEnrolled
		}

		return fmt.Errorf("cannot update device heartbeat: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	d.LastSeenAt = &now
	d.UpdatedAt = now

	return nil
}

func (d *Device) Revoke(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	now := time.Now()

	q := fmt.Sprintf(`
UPDATE devices
SET
    state = @revoked_state,
    revoked_at = COALESCE(revoked_at, @now),
    updated_at = @now
WHERE %s
    AND id = @device_id
    AND deleted_at IS NULL
`, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"device_id":     d.ID,
		"revoked_state": DeviceStateRevoked,
		"now":           now,
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot revoke device: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	d.State = DeviceStateRevoked
	if d.RevokedAt == nil {
		d.RevokedAt = &now
	}

	d.UpdatedAt = now

	return nil
}

func (d *Device) AssignOwner(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	ownerProfileID *gid.GID,
) error {
	now := time.Now()

	q := fmt.Sprintf(`
UPDATE devices
SET
    owner_profile_id = @owner_profile_id,
    updated_at = @now
WHERE %s
    AND id = @device_id
    AND deleted_at IS NULL
`, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"device_id":        d.ID,
		"owner_profile_id": ownerProfileID,
		"now":              now,
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot assign device user: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	d.OwnerID = ownerProfileID
	d.UpdatedAt = now

	return nil
}

func (ds *Devices) LoadByOrganizationID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
	cursor *page.Cursor[DeviceOrderField],
	filter *DeviceFilter,
) error {
	q := `
SELECT
	id,
	tenant_id,
	organization_id,
	state,
	hardware_uuid,
	serial_number,
	hostname,
	platform,
	os_version,
	agent_version,
	api_key_hash,
	owner_profile_id,
	labels,
	enrolled_at,
	last_seen_at,
	revoked_at,
	deleted_at,
	created_at,
	updated_at
FROM
	devices
WHERE
	%s
	AND organization_id = @organization_id
	AND deleted_at IS NULL
	AND %s
	AND %s
`
	q = fmt.Sprintf(q, scope.SQLFragment(), filter.SQLFragment(), cursor.SQLFragment())

	args := pgx.StrictNamedArgs{"organization_id": organizationID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())
	maps.Copy(args, filter.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query devices: %w", err)
	}

	devices, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Device])
	if err != nil {
		return fmt.Errorf("cannot collect devices: %w", err)
	}

	*ds = devices

	return nil
}

func (ds *Devices) LoadByOrganizationIDAndOwnerID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
	ownerID gid.GID,
	cursor *page.Cursor[DeviceOrderField],
) error {
	q := `
SELECT
	id,
	tenant_id,
	organization_id,
	state,
	hardware_uuid,
	serial_number,
	hostname,
	platform,
	os_version,
	agent_version,
	api_key_hash,
	owner_profile_id,
	labels,
	enrolled_at,
	last_seen_at,
	revoked_at,
	deleted_at,
	created_at,
	updated_at
FROM
	devices
WHERE
	%s
	AND organization_id = @organization_id
	AND owner_profile_id = @owner_profile_id
	AND state = @active_state
	AND deleted_at IS NULL
	AND %s
`
	q = fmt.Sprintf(q, scope.SQLFragment(), cursor.SQLFragment())

	args := pgx.StrictNamedArgs{
		"organization_id":  organizationID,
		"owner_profile_id": ownerID,
		"active_state":     DeviceStateActive,
	}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, cursor.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot query devices by owner: %w", err)
	}

	devices, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Device])
	if err != nil {
		return fmt.Errorf("cannot collect devices by owner: %w", err)
	}

	*ds = devices

	return nil
}

func (ds *Devices) CountByOrganizationID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
	filter *DeviceFilter,
) (int, error) {
	q := fmt.Sprintf(`
SELECT COUNT(id) FROM devices
WHERE %s AND organization_id = @organization_id AND deleted_at IS NULL AND %s
`, scope.SQLFragment(), filter.SQLFragment())

	args := pgx.StrictNamedArgs{"organization_id": organizationID}
	maps.Copy(args, scope.SQLArguments())
	maps.Copy(args, filter.SQLArguments())

	var count int
	if err := conn.QueryRow(ctx, q, args).Scan(&count); err != nil {
		return 0, fmt.Errorf("cannot count devices: %w", err)
	}

	return count, nil
}

func (ds *Devices) LoadAgentVersionsByOrganizationID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
) ([]string, error) {
	q := fmt.Sprintf(`
SELECT DISTINCT
	agent_version
FROM
	devices
WHERE
	%s
	AND organization_id = @organization_id
	AND deleted_at IS NULL
	AND agent_version IS NOT NULL
ORDER BY
	agent_version ASC
`, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"organization_id": organizationID}
	maps.Copy(args, scope.SQLArguments())

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return nil, fmt.Errorf("cannot query device agent versions: %w", err)
	}

	versions, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("cannot collect device agent versions: %w", err)
	}

	return versions, nil
}

func (ds *Devices) CountByOrganizationIDAndOwnerID(
	ctx context.Context,
	conn pg.Querier,
	scope Scoper,
	organizationID gid.GID,
	ownerID gid.GID,
) (int, error) {
	q := `
SELECT
	COUNT(id)
FROM
	devices
WHERE
	%s
	AND organization_id = @organization_id
	AND owner_profile_id = @owner_profile_id
	AND state = @active_state
	AND deleted_at IS NULL
`
	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"organization_id":  organizationID,
		"owner_profile_id": ownerID,
		"active_state":     DeviceStateActive,
	}
	maps.Copy(args, scope.SQLArguments())

	var count int
	if err := conn.QueryRow(ctx, q, args).Scan(&count); err != nil {
		return 0, fmt.Errorf("cannot count devices by owner: %w", err)
	}

	return count, nil
}

func (d *Device) SoftDelete(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
) error {
	now := time.Now()

	q := fmt.Sprintf(`
UPDATE devices
SET
    deleted_at = @deleted_at,
    updated_at = @updated_at
WHERE %s
    AND id = @device_id
    AND deleted_at IS NULL
    AND state = @revoked_state
`, scope.SQLFragment())

	args := pgx.StrictNamedArgs{
		"device_id":     d.ID,
		"deleted_at":    now,
		"updated_at":    now,
		"revoked_state": DeviceStateRevoked,
	}
	maps.Copy(args, scope.SQLArguments())

	result, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot soft delete device: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrResourceNotFound
	}

	d.DeletedAt = &now
	d.UpdatedAt = now

	return nil
}

// DeleteOrphans hard-deletes PENDING and REVOKED devices that never received
// an API key, have no posture history, and have no non-expired enrollment
// token. Soft-deleted rows are included so user tombstones without history
// can be reclaimed; soft-deleted rows that retain posture history are kept.
func (d *Device) DeleteOrphans(
	ctx context.Context,
	conn pg.Tx,
	now time.Time,
) (int64, error) {
	doomed, err := loadOrphanDeviceIDs(ctx, conn, now)
	if err != nil {
		return 0, fmt.Errorf("cannot list orphan devices: %w", err)
	}

	if len(doomed) == 0 {
		return 0, nil
	}

	// Tag attach locks this same key before inserting an assignment.
	// Take it before the cleanup so that insert cannot land after the delete.
	sorted := slices.Clone(doomed)
	slices.SortFunc(sorted, func(a, b gid.GID) int {
		return bytes.Compare(a[:], b[:])
	})

	for _, id := range sorted {
		if err := LockSearchResource(ctx, conn, id); err != nil {
			return 0, fmt.Errorf("cannot lock orphan device: %w", err)
		}
	}

	q := `
WITH doomed AS (
    SELECT d.id
    FROM devices d
    WHERE
        d.id = ANY(@device_ids::text[])
        AND d.state IN (@pending_state, @revoked_state)
        AND d.api_key_hash IS NULL
        AND NOT EXISTS (
            SELECT 1
            FROM device_postures p
            WHERE p.device_id = d.id
        )
        AND NOT EXISTS (
            SELECT 1
            FROM device_enrollment_tokens t
            WHERE t.device_id = d.id
              AND t.expires_at >= @now
        )
),
deleted_index AS (
    DELETE FROM search_resources
    WHERE resource_id IN (SELECT id FROM doomed)
),
deleted_tags AS (
    DELETE FROM tag_assignments
    WHERE resource_id IN (SELECT id FROM doomed)
)
DELETE FROM devices
WHERE id IN (SELECT id FROM doomed)
`

	args := pgx.StrictNamedArgs{
		"device_ids":    doomed,
		"pending_state": DeviceStatePending,
		"revoked_state": DeviceStateRevoked,
		"now":           now,
	}

	result, err := conn.Exec(ctx, q, args)
	if err != nil {
		return 0, fmt.Errorf("cannot delete orphan devices: %w", err)
	}

	return result.RowsAffected(), nil
}

func loadOrphanDeviceIDs(
	ctx context.Context,
	conn pg.Querier,
	now time.Time,
) ([]gid.GID, error) {
	q := `
SELECT
    d.id
FROM
    devices d
WHERE
    d.state IN (@pending_state, @revoked_state)
    AND d.api_key_hash IS NULL
    AND NOT EXISTS (
        SELECT 1
        FROM device_postures p
        WHERE p.device_id = d.id
    )
    AND NOT EXISTS (
        SELECT 1
        FROM device_enrollment_tokens t
        WHERE t.device_id = d.id
          AND t.expires_at >= @now
    )
`

	args := pgx.StrictNamedArgs{
		"pending_state": DeviceStatePending,
		"revoked_state": DeviceStateRevoked,
		"now":           now,
	}

	rows, err := conn.Query(ctx, q, args)
	if err != nil {
		return nil, fmt.Errorf("cannot query orphan devices: %w", err)
	}

	ids, err := pgx.CollectRows(rows, pgx.RowTo[gid.GID])
	if err != nil {
		return nil, fmt.Errorf("cannot collect orphan devices: %w", err)
	}

	return ids, nil
}

func (c *Devices) DeleteByOrganizationID(
	ctx context.Context,
	conn pg.Tx,
	scope Scoper,
	organizationID gid.GID,
) error {
	q := `
DELETE FROM devices
WHERE
	%s
	AND organization_id = @organization_id
`

	q = fmt.Sprintf(q, scope.SQLFragment())

	args := pgx.StrictNamedArgs{"organization_id": organizationID}
	maps.Copy(args, scope.SQLArguments())

	_, err := conn.Exec(ctx, q, args)
	if err != nil {
		return fmt.Errorf("cannot delete devices: %w", err)
	}

	return nil
}
