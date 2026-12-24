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
	"time"

	"github.com/jackc/pgx/v5"

	"go.probo.inc/probo/pkg/gid"
)

type (
	InventoryAssetFilter struct {
		query                *string
		tagNames             []string
		providers            []ConnectorProvider
		kinds                []string
		ownerID              *gid.GID
		exclude              bool
		recentlyDiscovered   bool
		recentlyDiscoveredAt *time.Time
	}
)

func NewInventoryAssetFilter(
	query *string,
	providers []ConnectorProvider,
	kinds []string,
	ownerID *gid.GID,
) *InventoryAssetFilter {
	return &InventoryAssetFilter{
		query:     query,
		providers: providers,
		kinds:     kinds,
		ownerID:   ownerID,
	}
}

func (f *InventoryAssetFilter) SQLArguments() pgx.StrictNamedArgs {
	if f == nil {
		f = NewInventoryAssetFilter(nil, nil, nil, nil)
	}

	return pgx.StrictNamedArgs{
		"filter_query":                     f.query,
		"filter_tag_names":                 filterStrings(f.tagNames),
		"filter_tag_count":                 len(f.tagNames),
		"filter_exclude":                   f.exclude,
		"filter_providers":                 filterStrings(f.providers),
		"filter_kinds":                     filterStrings(f.kinds),
		"filter_owner_id":                  f.ownerID,
		"filter_recently_discovered":       f.recentlyDiscovered,
		"filter_recently_discovered_since": f.recentlyDiscoveredAt,
	}
}

// WithRecentlyDiscovered keeps discovered rows whose created_at is at or
// after since. A nil since matches no rows: there is no successful sync
// to measure from. Manual rows never match.
func (f *InventoryAssetFilter) WithRecentlyDiscovered(since *time.Time) *InventoryAssetFilter {
	if f == nil {
		f = NewInventoryAssetFilter(nil, nil, nil, nil)
	}

	f.recentlyDiscovered = true
	f.recentlyDiscoveredAt = since

	return f
}

// WithTagQuery keeps rows that carry every tag name. exclude matches no rows.
// A repeated name is still that one tag. The SQL counts distinct names.
func (f *InventoryAssetFilter) WithTagQuery(names []string, exclude bool) *InventoryAssetFilter {
	if f == nil {
		f = NewInventoryAssetFilter(nil, nil, nil, nil)
	}

	if len(names) == 0 {
		f.tagNames = nil
	} else {
		f.tagNames = append([]string(nil), names...)
	}

	f.exclude = exclude

	return f
}

func (f *InventoryAssetFilter) SQLFragment() string {
	return `
(
	CASE
		WHEN @filter_exclude::boolean THEN FALSE
		ELSE TRUE
	END
)
AND
(
	CASE
		WHEN @filter_query::text IS NULL OR btrim(@filter_query::text) = '' THEN TRUE
		ELSE position(lower(@filter_query::text) IN lower(name)) > 0
	END
)
AND
(
	CASE
		WHEN @filter_tag_count::integer = 0 THEN TRUE
		ELSE id IN (
			SELECT
				resource_id
			FROM
				tag_assignments
			WHERE
				organization_id = @organization_id
				AND tag_id IN (
					SELECT
						id
					FROM
						tags
					WHERE
						organization_id = @organization_id
						AND name = ANY(@filter_tag_names::text[])
				)
			GROUP BY
				resource_id
			HAVING
				COUNT(DISTINCT tag_id) = (
					SELECT COUNT(DISTINCT n)
					FROM unnest(@filter_tag_names::text[]) AS n
				)
		)
	END
)
AND
(
	CASE
		WHEN @filter_providers::connector_provider[] IS NULL THEN TRUE
		ELSE connector_id IN (
			SELECT id
			FROM connectors
			WHERE tenant_id = @tenant_id
				AND organization_id = @organization_id
				AND provider = ANY(@filter_providers::connector_provider[])
		)
	END
)
AND
(
	CASE
		WHEN @filter_kinds::text[] IS NULL THEN TRUE
		ELSE kind = ANY(@filter_kinds::text[])
	END
)
AND
(
	CASE
		WHEN @filter_owner_id::text IS NULL THEN TRUE
		ELSE owner_profile_id = @filter_owner_id::text
	END
)
AND
(
	CASE
		WHEN @filter_recently_discovered::boolean IS NOT TRUE THEN TRUE
		WHEN @filter_recently_discovered_since::timestamptz IS NULL THEN FALSE
		ELSE connector_id IS NOT NULL
			AND kind IS NOT NULL
			AND external_id IS NOT NULL
			AND created_at >= @filter_recently_discovered_since::timestamptz
	END
)`
}
