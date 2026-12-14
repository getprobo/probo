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
	"github.com/jackc/pgx/v5"

	"go.probo.inc/probo/pkg/gid"
)

type (
	InventoryAssetFilter struct {
		query     *string
		providers []ConnectorProvider
		kinds     []string
		ownerID   *gid.GID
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
		"filter_query":     f.query,
		"filter_providers": filterStrings(f.providers),
		"filter_kinds":     filterStrings(f.kinds),
		"filter_owner_id":  f.ownerID,
	}
}

func (f *InventoryAssetFilter) SQLFragment() string {
	return `
(
	CASE
		WHEN @filter_query::text IS NULL OR btrim(@filter_query::text) = '' THEN TRUE
		ELSE position(lower(@filter_query::text) IN lower(name)) > 0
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
)`
}
