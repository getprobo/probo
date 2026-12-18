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

package accessreview

import (
	"context"
	"fmt"
	"time"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
	"go.probo.inc/probo/pkg/validator"
)

const (
	snapshotNameMaxLength = 255
	snapshotNoteMaxLength = 2000

	snapshotCaptureFailureMessage = "We couldn't capture this inventory snapshot. Try again."
)

type RequestAccessInventorySnapshotInput struct {
	OrganizationID gid.GID
	Name           string
	Note           *string
}

func (input *RequestAccessInventorySnapshotInput) Validate() error {
	v := validator.New()

	v.Check(
		input.OrganizationID,
		"organization_id",
		validator.Required(),
		validator.GID(coredata.OrganizationEntityType),
	)
	v.Check(input.Name, "name", validator.SafeTextNoNewLine(snapshotNameMaxLength))

	if input.Note != nil {
		v.Check(*input.Note, "note", validator.SafeTextNoNewLine(snapshotNoteMaxLength))
	}

	return v.Error()
}

// RequestAccessInventorySnapshot inserts named snapshot metadata and a QUEUED
// capture attempt. The capture worker materialises live inventory into the
// snapshot; this path does not write change events.
func (s *Service) RequestAccessInventorySnapshot(
	ctx context.Context,
	scope *coredata.Scope,
	input RequestAccessInventorySnapshotInput,
) (*coredata.AccessInventorySnapshot, *coredata.AccessInventorySnapshotCapture, error) {
	if err := input.Validate(); err != nil {
		return nil, nil, fmt.Errorf("cannot validate snapshot request: %w", err)
	}

	now := time.Now()
	tenantID := scope.GetTenantID()

	snapshot := &coredata.AccessInventorySnapshot{
		ID:             gid.New(tenantID, coredata.AccessInventorySnapshotEntityType),
		OrganizationID: input.OrganizationID,
		Name:           input.Name,
		Note:           input.Note,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	capture := &coredata.AccessInventorySnapshotCapture{
		ID:             gid.New(tenantID, coredata.AccessInventorySnapshotCaptureEntityType),
		OrganizationID: input.OrganizationID,
		SnapshotID:     snapshot.ID,
		Status:         coredata.AccessInventorySnapshotCaptureStatusQueued,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := snapshot.Insert(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot insert access inventory snapshot: %w", err)
			}

			if err := capture.Insert(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot insert access inventory snapshot capture: %w", err)
			}

			return nil
		},
	); err != nil {
		return nil, nil, err
	}

	return snapshot, capture, nil
}

// CaptureAccessInventorySnapshot copies live inventory into the snapshot in one
// transaction and marks the capture SUCCESS. It does not write change events
// and does not invent history. Unfinished work rolls back with the transaction.
func (s *Service) CaptureAccessInventorySnapshot(
	ctx context.Context,
	scope *coredata.Scope,
	capture *coredata.AccessInventorySnapshotCapture,
) error {
	capturedAt := time.Now()

	return s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if _, err := tx.Exec(
				ctx,
				`SET TRANSACTION ISOLATION LEVEL REPEATABLE READ`,
			); err != nil {
				return fmt.Errorf("cannot set snapshot capture isolation: %w", err)
			}

			snapshot := &coredata.AccessInventorySnapshot{}
			if err := snapshot.LoadByID(ctx, tx, scope, capture.SnapshotID); err != nil {
				return fmt.Errorf("cannot load access inventory snapshot: %w", err)
			}

			principalIDs, principalsCaptured, err := s.captureSnapshotPrincipals(
				ctx,
				tx,
				scope,
				snapshot,
				capture.ID,
				capturedAt,
			)
			if err != nil {
				return err
			}

			resourceIDs, resourcesCaptured, err := s.captureSnapshotResources(
				ctx,
				tx,
				scope,
				snapshot,
				capture.ID,
				capturedAt,
			)
			if err != nil {
				return err
			}

			grantsCaptured, err := s.captureSnapshotGrants(
				ctx,
				tx,
				scope,
				snapshot,
				capture.ID,
				capturedAt,
				principalIDs,
				resourceIDs,
			)
			if err != nil {
				return err
			}

			completedAt := time.Now()

			snapshot.CapturedAt = &capturedAt
			snapshot.UpdatedAt = completedAt

			if err := snapshot.Update(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot update access inventory snapshot: %w", err)
			}

			capture.Status = coredata.AccessInventorySnapshotCaptureStatusSuccess
			capture.PrincipalsCapturedCount = principalsCaptured
			capture.ResourcesCapturedCount = resourcesCaptured
			capture.GrantsCapturedCount = grantsCaptured
			capture.Error = nil
			capture.CompletedAt = &completedAt
			capture.UpdatedAt = completedAt

			if err := capture.Update(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot update access inventory snapshot capture: %w", err)
			}

			return nil
		},
	)
}

// ExpireAccessInventorySnapshots is a Phase 3 retention hook. It currently
// deletes nothing.
func (s *Service) ExpireAccessInventorySnapshots(ctx context.Context) error {
	_ = ctx
	_ = s

	return nil
}

func (s *Service) captureSnapshotPrincipals(
	ctx context.Context,
	tx pg.Tx,
	scope *coredata.Scope,
	snapshot *coredata.AccessInventorySnapshot,
	captureRunID gid.GID,
	capturedAt time.Time,
) (map[gid.GID]gid.GID, int, error) {
	tenantID := scope.GetTenantID()
	idMap := make(map[gid.GID]gid.GID)
	count := 0

	err := page.WalkAll(
		ctx,
		page.OrderBy[coredata.AccessInventoryPrincipalOrderField]{
			Field:     coredata.AccessInventoryPrincipalOrderFieldCreatedAt,
			Direction: page.OrderDirectionAsc,
		},
		func(
			ctx context.Context,
			cursor *page.Cursor[coredata.AccessInventoryPrincipalOrderField],
		) ([]*coredata.AccessInventoryPrincipal, error) {
			var batch coredata.AccessInventoryPrincipals
			if err := batch.LoadByOrganizationID(
				ctx,
				tx,
				scope,
				snapshot.OrganizationID,
				cursor,
				&coredata.AccessInventoryPrincipalFilter{},
			); err != nil {
				return nil, err
			}

			return batch, nil
		},
		func(rows []*coredata.AccessInventoryPrincipal) error {
			frozen := make(coredata.AccessInventorySnapshotPrincipals, 0, len(rows))
			for _, live := range rows {
				snapshotPrincipalID := gid.New(
					tenantID,
					coredata.AccessInventorySnapshotPrincipalEntityType,
				)
				idMap[live.ID] = snapshotPrincipalID
				captureID := captureRunID

				frozen = append(
					frozen,
					&coredata.AccessInventorySnapshotPrincipal{
						ID:                   snapshotPrincipalID,
						OrganizationID:       snapshot.OrganizationID,
						SnapshotID:           snapshot.ID,
						SourcePrincipalID:    live.ID,
						AccessReviewSourceID: live.AccessReviewSourceID,
						PrincipalKey:         live.PrincipalKey,
						Email:                live.Email,
						FullName:             live.FullName,
						ExternalID:           live.ExternalID,
						JobTitle:             live.JobTitle,
						IsAdmin:              live.IsAdmin,
						MFAStatus:            live.MFAStatus,
						AuthMethod:           live.AuthMethod,
						AccountType:          live.AccountType,
						Active:               live.Active,
						LastLogin:            live.LastLogin,
						AccountCreatedAt:     live.AccountCreatedAt,
						FirstSeenAt:          live.FirstSeenAt,
						LastSeenAt:           live.LastSeenAt,
						CaptureRunID:         &captureID,
						CreatedAt:            capturedAt,
					},
				)
			}

			if err := frozen.BulkInsert(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot insert snapshot principals: %w", err)
			}

			count += len(frozen)

			return nil
		},
	)
	if err != nil {
		return nil, 0, fmt.Errorf("cannot walk live principals for snapshot: %w", err)
	}

	return idMap, count, nil
}

func (s *Service) captureSnapshotResources(
	ctx context.Context,
	tx pg.Tx,
	scope *coredata.Scope,
	snapshot *coredata.AccessInventorySnapshot,
	captureRunID gid.GID,
	capturedAt time.Time,
) (map[gid.GID]gid.GID, int, error) {
	tenantID := scope.GetTenantID()
	idMap := make(map[gid.GID]gid.GID)
	count := 0

	err := page.WalkAll(
		ctx,
		page.OrderBy[coredata.AccessInventoryResourceOrderField]{
			Field:     coredata.AccessInventoryResourceOrderFieldCreatedAt,
			Direction: page.OrderDirectionAsc,
		},
		func(
			ctx context.Context,
			cursor *page.Cursor[coredata.AccessInventoryResourceOrderField],
		) ([]*coredata.AccessInventoryResource, error) {
			var batch coredata.AccessInventoryResources
			if err := batch.LoadByOrganizationID(
				ctx,
				tx,
				scope,
				snapshot.OrganizationID,
				cursor,
				&coredata.AccessInventoryResourceFilter{},
			); err != nil {
				return nil, err
			}

			return batch, nil
		},
		func(rows []*coredata.AccessInventoryResource) error {
			frozen := make(coredata.AccessInventorySnapshotResources, 0, len(rows))
			for _, live := range rows {
				snapshotResourceID := gid.New(
					tenantID,
					coredata.AccessInventorySnapshotResourceEntityType,
				)
				idMap[live.ID] = snapshotResourceID
				captureID := captureRunID

				frozen = append(
					frozen,
					&coredata.AccessInventorySnapshotResource{
						ID:                   snapshotResourceID,
						OrganizationID:       snapshot.OrganizationID,
						SnapshotID:           snapshot.ID,
						SourceResourceID:     live.ID,
						AccessReviewSourceID: live.AccessReviewSourceID,
						ResourceKey:          live.ResourceKey,
						DisplayName:          live.DisplayName,
						Kind:                 live.Kind,
						FirstSeenAt:          live.FirstSeenAt,
						LastSeenAt:           live.LastSeenAt,
						CaptureRunID:         &captureID,
						CreatedAt:            capturedAt,
					},
				)
			}

			if err := frozen.BulkInsert(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot insert snapshot resources: %w", err)
			}

			count += len(frozen)

			return nil
		},
	)
	if err != nil {
		return nil, 0, fmt.Errorf("cannot walk live resources for snapshot: %w", err)
	}

	return idMap, count, nil
}

func (s *Service) captureSnapshotGrants(
	ctx context.Context,
	tx pg.Tx,
	scope *coredata.Scope,
	snapshot *coredata.AccessInventorySnapshot,
	captureRunID gid.GID,
	capturedAt time.Time,
	principalIDs map[gid.GID]gid.GID,
	resourceIDs map[gid.GID]gid.GID,
) (int, error) {
	tenantID := scope.GetTenantID()
	count := 0
	includeDisappeared := true
	filter := &coredata.AccessInventoryGrantFilter{
		IncludeDisappeared: &includeDisappeared,
	}

	err := page.WalkAll(
		ctx,
		page.OrderBy[coredata.AccessInventoryGrantOrderField]{
			Field:     coredata.AccessInventoryGrantOrderFieldCreatedAt,
			Direction: page.OrderDirectionAsc,
		},
		func(
			ctx context.Context,
			cursor *page.Cursor[coredata.AccessInventoryGrantOrderField],
		) ([]*coredata.AccessInventoryGrant, error) {
			var batch coredata.AccessInventoryGrants
			if err := batch.LoadByOrganizationID(
				ctx,
				tx,
				scope,
				snapshot.OrganizationID,
				cursor,
				filter,
			); err != nil {
				return nil, err
			}

			return batch, nil
		},
		func(rows []*coredata.AccessInventoryGrant) error {
			frozen := make(coredata.AccessInventorySnapshotGrants, 0, len(rows))
			for _, live := range rows {
				snapshotPrincipalID, ok := principalIDs[live.PrincipalID]
				if !ok {
					return fmt.Errorf(
						"cannot map live principal %s for snapshot grant %s",
						live.PrincipalID,
						live.ID,
					)
				}

				snapshotResourceID, ok := resourceIDs[live.ResourceID]
				if !ok {
					return fmt.Errorf(
						"cannot map live resource %s for snapshot grant %s",
						live.ResourceID,
						live.ID,
					)
				}

				captureID := captureRunID
				frozen = append(
					frozen,
					&coredata.AccessInventorySnapshotGrant{
						ID: gid.New(
							tenantID,
							coredata.AccessInventorySnapshotGrantEntityType,
						),
						OrganizationID:          snapshot.OrganizationID,
						SnapshotID:              snapshot.ID,
						SourceGrantID:           live.ID,
						AccessReviewSourceID:    live.AccessReviewSourceID,
						PrincipalID:             snapshotPrincipalID,
						ResourceID:              snapshotResourceID,
						PrincipalKey:            live.PrincipalKey,
						ResourceKey:             live.ResourceKey,
						EntitlementKey:          live.EntitlementKey,
						EntitlementDisplayName:  live.EntitlementDisplayName,
						Presence:                live.Presence,
						ConsecutiveMissingSyncs: live.ConsecutiveMissingSyncs,
						FirstSeenAt:             live.FirstSeenAt,
						LastSeenAt:              live.LastSeenAt,
						ProviderChangedAt:       live.ProviderChangedAt,
						CaptureRunID:            &captureID,
						CreatedAt:               capturedAt,
					},
				)
			}

			if err := frozen.BulkInsert(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot insert snapshot grants: %w", err)
			}

			count += len(frozen)

			return nil
		},
	)
	if err != nil {
		return 0, fmt.Errorf("cannot walk live grants for snapshot: %w", err)
	}

	return count, nil
}
