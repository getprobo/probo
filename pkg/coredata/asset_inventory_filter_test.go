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

package coredata_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.probo.inc/probo/pkg/coredata"
)

func TestInventoryAssetFilter_SQLFragment_CastsProvidersAsConnectorProvider(t *testing.T) {
	t.Parallel()

	fragment := coredata.NewInventoryAssetFilter(nil, nil, nil, nil).SQLFragment()

	assert.Contains(t, fragment, "@filter_providers::connector_provider[] IS NULL")
	assert.Contains(t, fragment, "provider = ANY(@filter_providers::connector_provider[])")
	assert.NotContains(t, fragment, "@filter_providers::text[]")
	assert.Contains(t, fragment, "name = ANY(@filter_tag_names::text[])")
	assert.Contains(t, fragment, "@filter_tag_count::integer = 0")
	assert.Contains(t, fragment, "COUNT(DISTINCT tag_id) = (")
	assert.Contains(t, fragment, "SELECT COUNT(DISTINCT n)")
	assert.Contains(t, fragment, "FROM unnest(@filter_tag_names::text[]) AS n")
	assert.NotContains(t, fragment, "COUNT(DISTINCT tag_id) = @filter_tag_count")
	assert.Contains(t, fragment, "@filter_exclude::boolean")
	assert.Contains(t, fragment, "@filter_recently_discovered::boolean IS NOT TRUE")
	assert.Contains(t, fragment, "created_at >= @filter_recently_discovered_since::timestamptz")
}

func TestInventoryAssetFilter_SQLArguments_IncludesRecentlyDiscovered(t *testing.T) {
	t.Parallel()

	plain := coredata.NewInventoryAssetFilter(nil, nil, nil, nil).SQLArguments()
	assert.Equal(t, false, plain["filter_recently_discovered"])
	assert.Nil(t, plain["filter_recently_discovered_since"])

	recent := coredata.NewInventoryAssetFilter(nil, nil, nil, nil).
		WithRecentlyDiscovered(nil).
		SQLArguments()
	assert.Equal(t, true, recent["filter_recently_discovered"])
	assert.Nil(t, recent["filter_recently_discovered_since"])
}

func TestInventoryAssetFilter_SQLArguments_IncludesTagQuery(t *testing.T) {
	t.Parallel()

	name := "laptop"
	filter := coredata.NewInventoryAssetFilter(&name, nil, nil, nil).
		WithTagQuery([]string{"Production", "EU"}, false)
	args := filter.SQLArguments()

	assert.Equal(t, &name, args["filter_query"])
	assert.Equal(t, []string{"Production", "EU"}, args["filter_tag_names"])
	assert.Equal(t, 2, args["filter_tag_count"])
	assert.Equal(t, false, args["filter_exclude"])

	untagged := coredata.NewInventoryAssetFilter(nil, nil, nil, nil).SQLArguments()
	assert.Nil(t, untagged["filter_tag_names"])
	assert.Equal(t, 0, untagged["filter_tag_count"])
	assert.Equal(t, false, untagged["filter_exclude"])

	repeated := coredata.NewInventoryAssetFilter(nil, nil, nil, nil).
		WithTagQuery([]string{"Production", "Production", "EU", "Production"}, false)
	repeatedArgs := repeated.SQLArguments()

	assert.Equal(t, []string{"Production", "Production", "EU", "Production"}, repeatedArgs["filter_tag_names"])
	assert.Equal(t, 4, repeatedArgs["filter_tag_count"])

	excluded := coredata.NewInventoryAssetFilter(nil, nil, nil, nil).
		WithTagQuery([]string{"Production"}, true)
	excludedArgs := excluded.SQLArguments()

	assert.Equal(t, []string{"Production"}, excludedArgs["filter_tag_names"])
	assert.Equal(t, 1, excludedArgs["filter_tag_count"])
	assert.Equal(t, true, excludedArgs["filter_exclude"])
}
