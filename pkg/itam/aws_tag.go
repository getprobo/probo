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

package itam

import (
	"bytes"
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

	// proboTagNameMaxLength matches pkg/tag nameMaxLength. A longer AWS tag is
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

func awsImportedTagName(key, value string) string {
	return awsImportedTagPrefix + key + ":" + value
}

func validProboTagName(name string) bool {
	return validator.SafeText(proboTagNameMaxLength)(name) == nil
}

// importedTagNames builds the Probo tag names for one discovered asset.
// accountID is the connector account's external account id.
func importedTagNames(observation AssetObservation, accountID string) (names []string, skipped int) {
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

		add(awsImportedTagName(tag.Key, tag.Value))
	}

	if observation.Region != nil && *observation.Region != "" {
		add(awsImportedTagName("region", *observation.Region))
	}

	if accountID != "" {
		add(awsImportedTagName("account", accountID))
	}

	return names, skipped
}

func (h *assetSyncHandler) assignDiscoveredTags(
	ctx context.Context,
	tx pg.Tx,
	scope coredata.Scoper,
	account *coredata.ConnectorAccount,
	pending []pendingAsset,
	written coredata.Assets,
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

		names, rejected := importedTagNames(observation, account.ExternalAccountID)
		skipped += rejected

		tagged = append(tagged, taggedAsset{asset: asset, names: names})

		for _, name := range names {
			nameSet[name] = struct{}{}
		}
	}

	if skipped > 0 {
		h.logger.WarnCtx(
			ctx,
			"skipped aws tags that are not valid probo tag names",
			log.String("connector_account_id", account.ID.String()),
			log.Int("count", skipped),
		)
	}

	ids := make([]gid.GID, len(tagged))
	for i, item := range tagged {
		ids[i] = item.asset.ID
	}

	slices.SortFunc(ids, func(a, b gid.GID) int {
		return bytes.Compare(a[:], b[:])
	})

	for _, id := range ids {
		if err := coredata.LockSearchResource(ctx, tx, id); err != nil {
			return err
		}
	}

	for _, item := range tagged {
		if err := coredata.UpsertSearchResource(
			ctx,
			tx,
			item.asset.ID,
			item.asset.OrganizationID,
			item.asset.Name,
			item.asset.SearchText(),
		); err != nil {
			return fmt.Errorf("cannot sync search: %w", err)
		}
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

	if err := assignments.InsertNew(ctx, tx, scope); err != nil {
		return err
	}

	resourceIDs := make([]gid.GID, len(tagged))
	for i, item := range tagged {
		resourceIDs[i] = item.asset.ID
	}

	var removed coredata.TagAssignments
	if err := removed.DeleteAWSImportedExcept(
		ctx,
		tx,
		scope,
		account.OrganizationID,
		resourceIDs,
		desiredResourceIDs,
		desiredNames,
	); err != nil {
		return err
	}

	if err := coredata.RefreshSearchTagVectors(ctx, tx, resourceIDs); err != nil {
		return fmt.Errorf("cannot refresh search tag vectors: %w", err)
	}

	return nil
}

func discoveredTagKey(organizationID, connectorID gid.GID, kind, externalID string) string {
	return organizationID.String() + "\x00" + connectorID.String() + "\x00" + kind + "\x00" + externalID
}
