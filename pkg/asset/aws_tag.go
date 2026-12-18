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

package asset

import (
	"context"
	"fmt"
	"slices"
	"time"

	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/validator"
)

const (
	// awsImportedTagPrefix marks tags this sync owns. Other tags on the asset stay.
	awsImportedTagPrefix = "aws/"

	// githubImportedTagPrefix marks tags this sync owns. Other tags on the asset stay.
	githubImportedTagPrefix = "github/"

	// proboTagNameMaxLength matches pkg/tag nameMaxLength. A longer cloud tag is
	// not a valid catalog name, so the sync leaves it off the asset.
	proboTagNameMaxLength = 100
)

func pointerTags[T any](items []T, pair func(T) (*string, *string)) []AssetTag {
	if len(items) == 0 {
		return nil
	}

	tags := make([]AssetTag, 0, len(items))

	for _, item := range items {
		key, value := pair(item)

		name := stringOrEmpty(key)
		if name == "" {
			continue
		}

		tags = append(tags, AssetTag{Key: name, Value: stringOrEmpty(value)})
	}

	if len(tags) == 0 {
		return nil
	}

	return tags
}

func mapTags(values map[string]string) []AssetTag {
	if len(values) == 0 {
		return nil
	}

	keys := make([]string, 0, len(values))
	for key := range values {
		if key == "" {
			continue
		}

		keys = append(keys, key)
	}

	slices.Sort(keys)

	tags := make([]AssetTag, 0, len(keys))
	for _, key := range keys {
		tags = append(tags, AssetTag{Key: key, Value: values[key]})
	}

	if len(tags) == 0 {
		return nil
	}

	return tags
}

func importedTagName(prefix, key, value string) string {
	return prefix + key + ":" + value
}

func validProboTagName(name string) bool {
	return validator.SafeText(proboTagNameMaxLength)(name) == nil
}

// importedTagNames builds the Probo tag names for one discovered asset.
// accountID is the connector account's external account id.
func importedTagNames(observation AssetObservation, accountID, prefix string) (names []string, skipped int) {
	seen := make(map[string]struct{})

	add := func(name string) {
		if _, ok := seen[name]; ok {
			return
		}

		if !validProboTagName(name) {
			skipped++

			return
		}

		seen[name] = struct{}{}
		names = append(names, name)
	}

	for _, tag := range observation.Tags {
		if tag.Key == "" {
			continue
		}

		add(importedTagName(prefix, tag.Key, tag.Value))
	}

	if observation.Region != nil && *observation.Region != "" {
		add(importedTagName(prefix, "region", *observation.Region))
	}

	if accountID != "" {
		add(importedTagName(prefix, "account", accountID))
	}

	return names, skipped
}

func (h *assetSyncHandler) assignDiscoveredTags(
	ctx context.Context,
	tx pg.Tx,
	scope coredata.Scoper,
	account *coredata.ConnectorAccount,
	prefix string,
	pending []pendingAsset,
	written coredata.Assets,
	syncID gid.GID,
) error {
	if len(written) == 0 {
		return nil
	}

	observations := make(map[string]AssetObservation, len(pending))
	for _, item := range pending {
		observations[discoveredTagKey(
			account.OrganizationID,
			account.ConnectorID,
			item.kind,
			item.observation.ExternalID,
		)] = item.observation
	}

	type taggedAsset struct {
		asset *coredata.Asset
		names []string
	}

	tagged := make([]taggedAsset, 0, len(written))
	skipped := 0
	nameSet := make(map[string]struct{})

	for _, asset := range written {
		if asset.Kind == nil || asset.ExternalID == nil || asset.ConnectorID == nil {
			continue
		}

		observation, ok := observations[discoveredTagKey(
			asset.OrganizationID,
			*asset.ConnectorID,
			*asset.Kind,
			*asset.ExternalID,
		)]
		if !ok {
			observation = AssetObservation{Region: asset.Region}
		}

		names, rejected := importedTagNames(observation, account.ExternalAccountID, prefix)
		skipped += rejected

		tagged = append(tagged, taggedAsset{asset: asset, names: names})

		for _, name := range names {
			nameSet[name] = struct{}{}
		}
	}

	if skipped > 0 {
		h.logger.WarnCtx(
			ctx,
			"skipped imported tags that are not valid probo tag names",
			log.String("connector_account_id", account.ID.String()),
			log.Int("count", skipped),
		)
	}

	ids := make([]gid.GID, len(tagged))
	rows := make([]coredata.SearchResourceRow, len(tagged))

	for i, item := range tagged {
		title := ""

		if item.asset.DisplayName != nil {
			title = *item.asset.DisplayName
		}

		ids[i] = item.asset.ID
		rows[i] = coredata.SearchResourceRow{
			ID:             item.asset.ID,
			OrganizationID: item.asset.OrganizationID,
			Title:          title,
			Body:           item.asset.SearchText(),
		}
	}

	if err := coredata.LockSearchResources(ctx, tx, ids); err != nil {
		return err
	}

	if err := coredata.UpsertSearchResources(ctx, tx, rows); err != nil {
		return fmt.Errorf("cannot sync search: %w", err)
	}

	names := make([]string, 0, len(nameSet))
	for name := range nameSet {
		names = append(names, name)
	}

	slices.Sort(names)

	now := time.Now()

	var tags coredata.Tags
	if err := tags.UpsertByOrganizationAndNames(
		ctx,
		tx,
		scope,
		account.OrganizationID,
		names,
		now,
	); err != nil {
		return err
	}

	tagIDByName := make(map[string]gid.GID, len(tags))
	for _, tag := range tags {
		tagIDByName[tag.Name] = tag.ID
	}

	assignments := make(coredata.TagAssignments, 0)
	desiredResourceIDs := make([]string, 0)
	desiredNames := make([]string, 0)
	seenPairs := make(map[string]struct{})

	for _, item := range tagged {
		for _, name := range item.names {
			tagID, ok := tagIDByName[name]
			if !ok {
				return fmt.Errorf("cannot assign imported tag")
			}

			pair := item.asset.ID.String() + "\x00" + tagID.String()
			if _, ok := seenPairs[pair]; ok {
				continue
			}

			seenPairs[pair] = struct{}{}

			assignments = append(assignments, &coredata.TagAssignment{
				ID:             gid.New(scope.GetTenantID(), coredata.TagAssignmentEntityType),
				OrganizationID: account.OrganizationID,
				ResourceID:     item.asset.ID,
				TagID:          tagID,
				CreatedAt:      now,
			})
			desiredResourceIDs = append(desiredResourceIDs, item.asset.ID.String())

			desiredNames = append(desiredNames, name)
		}
	}

	inserted, err := assignments.InsertNew(ctx, tx, scope)
	if err != nil {
		return err
	}

	resourceIDs := make([]gid.GID, len(tagged))
	for i, item := range tagged {
		resourceIDs[i] = item.asset.ID
	}

	removed, err := coredata.DeleteTagAssignmentsByPrefixExcept(
		ctx,
		tx,
		scope,
		account.OrganizationID,
		resourceIDs,
		prefix,
		desiredResourceIDs,
		desiredNames,
	)
	if err != nil {
		return err
	}

	if err := recordImportedTagChanges(
		ctx,
		tx,
		scope,
		account.OrganizationID,
		syncID,
		now,
		inserted,
		removed,
		tagIDByName,
	); err != nil {
		return err
	}

	if err := coredata.RefreshSearchTagVectors(ctx, tx, resourceIDs); err != nil {
		return fmt.Errorf("cannot refresh search tag vectors: %w", err)
	}

	return nil
}

func recordImportedTagChanges(
	ctx context.Context,
	tx pg.Tx,
	scope coredata.Scoper,
	organizationID gid.GID,
	syncID gid.GID,
	observedAt time.Time,
	inserted coredata.TagAssignments,
	removed []coredata.TagAssignmentRemoval,
	tagIDByName map[string]gid.GID,
) error {
	nameByID := make(map[gid.GID]string, len(tagIDByName))
	for name, id := range tagIDByName {
		nameByID[id] = name
	}

	changes := make([]coredata.AssetTagChange, 0, len(inserted)+len(removed))

	for _, assignment := range inserted {
		name, ok := nameByID[assignment.TagID]
		if !ok {
			return fmt.Errorf("cannot record imported tag change")
		}

		changes = append(changes, coredata.AssetTagChange{
			AssetID: assignment.ResourceID,
			Name:    name,
			Added:   true,
		})
	}

	for _, item := range removed {
		changes = append(changes, coredata.AssetTagChange{
			AssetID: item.ResourceID,
			Name:    item.Name,
			Added:   false,
		})
	}

	assetIDs := make([]gid.GID, 0, len(changes))
	seenAssets := make(map[gid.GID]struct{}, len(changes))

	for _, change := range changes {
		if _, ok := seenAssets[change.AssetID]; ok {
			continue
		}

		seenAssets[change.AssetID] = struct{}{}
		assetIDs = append(assetIDs, change.AssetID)
	}

	names, err := coredata.TagNamesByResourceID(ctx, tx, scope, assetIDs)
	if err != nil {
		return err
	}

	events, err := coredata.NewAssetTagChangeEvents(
		scope.GetTenantID(),
		organizationID,
		changes,
		names,
		&syncID,
		nil,
		observedAt,
	)
	if err != nil {
		return err
	}

	if err := events.Insert(ctx, tx, scope); err != nil {
		return fmt.Errorf("cannot insert asset tag change events: %w", err)
	}

	return nil
}

func discoveredTagKey(organizationID, connectorID gid.GID, kind, externalID string) string {
	return organizationID.String() + "\x00" + connectorID.String() + "\x00" + kind + "\x00" + externalID
}
