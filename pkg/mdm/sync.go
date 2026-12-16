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

package mdm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	depclient "github.com/micromdm/nanodep/client"
	"github.com/micromdm/nanodep/godep"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

const depAssignBatch = 100

type SyncResult struct {
	Created int
	Seen    int
}

func (e *Engine) SyncAssignedMacs(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
) (*SyncResult, error) {
	connection := &coredata.MDMConnection{}

	err := e.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := connection.LoadByOrganizationID(ctx, conn, scope, organizationID); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return ErrDEPTokenMissing
				}

				return fmt.Errorf("cannot load MDM connection: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	tokenJSON, err := decryptString(connection.EncryptedDEPServerToken, e.key)
	if err != nil {
		return nil, err
	}

	if tokenJSON == "" {
		return nil, ErrDEPTokenMissing
	}

	var tokens depclient.OAuth1Tokens
	if err := json.Unmarshal([]byte(tokenJSON), &tokens); err != nil {
		return nil, fmt.Errorf("cannot parse Apple Business Manager token: %w", err)
	}

	name := organizationID.String()
	store := depTokenStore{name: name, tokens: &tokens}
	client := godep.NewClient(
		store,
		godep.WithClient(e.httpClient),
		godep.WithUserAgent("probo-mdm"),
	)

	macs, err := fetchAssignedMacs(ctx, e.httpClient, name, []byte(tokenJSON))
	if err != nil {
		return nil, err
	}

	checkinURL, err := CheckinURL(e.baseURL, organizationID)
	if err != nil {
		return nil, err
	}

	result := &SyncResult{Seen: len(macs)}
	serials := make([]string, 0, len(macs))

	err = e.pg.WithTx(
		ctx,
		func(ctx context.Context, conn pg.Tx) error {
			if err := connection.LoadByOrganizationID(ctx, conn, scope, organizationID); err != nil {
				return fmt.Errorf("cannot reload MDM connection: %w", err)
			}

			created, err := insertAssignedMacs(ctx, conn, scope, organizationID, macs)
			if err != nil {
				return err
			}

			result.Created = created

			if connection.DEPOrgMagic == nil || *connection.DEPOrgMagic == "" {
				orgMagic := uuid.NewString()
				connection.DEPOrgMagic = &orgMagic

				connection.UpdatedAt = time.Now()
				if err := connection.Update(ctx, conn, scope); err != nil {
					return err
				}
			}

			for _, mac := range macs {
				serials = append(serials, mac.SerialNumber)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	if connection.DEPProfileUUID == nil || *connection.DEPProfileUUID == "" {
		err = e.pg.WithTx(
			ctx,
			func(ctx context.Context, conn pg.Tx) error {
				// Serialize profile creation without holding the connection
				// row, so saving credentials is not blocked on the Apple call.
				if _, err := conn.Exec(
					ctx,
					`SELECT pg_advisory_xact_lock(hashtext('mdm-dep-profile:' || @organization_id::text))`,
					pgx.StrictNamedArgs{"organization_id": organizationID.String()},
				); err != nil {
					return fmt.Errorf("cannot lock MDM enrollment profile: %w", err)
				}

				if err := connection.LoadByOrganizationID(ctx, conn, scope, organizationID); err != nil {
					return fmt.Errorf("cannot reload MDM connection: %w", err)
				}

				if connection.DEPProfileUUID != nil && *connection.DEPProfileUUID != "" {
					return nil
				}

				profileUUID, err := defineEnrollmentProfile(ctx, client, name, checkinURL, *connection.DEPOrgMagic)
				if err != nil {
					return err
				}

				stored, err := connection.SetDEPProfileUUIDIfEmpty(ctx, conn, scope, profileUUID)
				if err != nil {
					return err
				}

				if stored {
					return nil
				}

				return connection.LoadByOrganizationID(ctx, conn, scope, organizationID)
			},
		)
		if err != nil {
			return nil, err
		}
	}

	if len(serials) == 0 {
		return result, nil
	}

	if err := assignEnrollmentProfile(ctx, client, name, *connection.DEPProfileUUID, serials); err != nil {
		return nil, err
	}

	return result, nil
}

func insertAssignedMacs(
	ctx context.Context,
	conn pg.Tx,
	scope coredata.Scoper,
	organizationID gid.GID,
	macs []godep.Device,
) (int, error) {
	created := 0
	platform := coredata.DevicePlatformDarwin

	for _, mac := range macs {
		existing := &coredata.Device{}

		err := existing.LoadByOrganizationAndSerial(ctx, conn, scope, organizationID, mac.SerialNumber)
		if err == nil {
			continue
		}

		if !errors.Is(err, coredata.ErrResourceNotFound) {
			return 0, err
		}

		now := time.Now()
		serial := mac.SerialNumber
		device := &coredata.Device{
			ID:             gid.New(scope.GetTenantID(), coredata.DeviceEntityType),
			TenantID:       scope.GetTenantID(),
			OrganizationID: organizationID,
			State:          coredata.DeviceStatePending,
			SerialNumber:   &serial,
			Platform:       &platform,
			CreatedAt:      now,
			UpdatedAt:      now,
		}

		insertErr := conn.Savepoint(
			ctx,
			func(ctx context.Context, sp pg.Tx) error {
				return device.Insert(ctx, sp, scope)
			},
		)
		if insertErr != nil {
			if isSerialConflict(insertErr) {
				continue
			}

			return 0, insertErr
		}

		if err := coredata.UpsertSearchResource(
			ctx,
			conn,
			device.ID,
			device.OrganizationID,
			device.SearchTitle(),
			device.SearchText(),
		); err != nil {
			return 0, fmt.Errorf("cannot sync search: %w", err)
		}

		created++
	}

	return created, nil
}

func isSerialConflict(err error) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return false
	}

	return pgErr.Code == "23505" && pgErr.ConstraintName == "devices_org_serial_number_idx"
}

func defineEnrollmentProfile(
	ctx context.Context,
	client *godep.Client,
	name string,
	checkinURL string,
	orgMagic string,
) (string, error) {
	resp, err := client.DefineProfile(
		ctx,
		name,
		&godep.Profile{
			ProfileName:    "Probo",
			URL:            checkinURL,
			AllowPairing:   true,
			IsSupervised:   true,
			IsMDMRemovable: false,
			OrgMagic:       orgMagic,
		},
	)
	if err != nil {
		return "", fmt.Errorf("cannot define Apple enrollment profile: %w", err)
	}

	if resp.ProfileUUID == "" {
		return "", fmt.Errorf("the Apple enrollment profile did not return an identifier")
	}

	return resp.ProfileUUID, nil
}

func assignEnrollmentProfile(
	ctx context.Context,
	client *godep.Client,
	name string,
	profileUUID string,
	serials []string,
) error {
	failed := 0

	for start := 0; start < len(serials); start += depAssignBatch {
		end := min(start+depAssignBatch, len(serials))

		resp, err := client.AssignProfile(ctx, name, profileUUID, serials[start:end]...)
		if err != nil {
			return fmt.Errorf("cannot assign Apple enrollment profile: %w", err)
		}

		for _, status := range resp.Devices {
			if status != "SUCCESS" {
				failed++
			}
		}
	}

	if failed > 0 {
		return fmt.Errorf("cannot assign Apple enrollment profile to %d devices", failed)
	}

	return nil
}
